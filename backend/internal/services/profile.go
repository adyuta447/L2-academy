package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/storage"
)

const avatarURLPrefix = "/api/files/"

// ProfileService manages the signed-in user's own account.
type ProfileService struct {
	Store   *repositories.Store
	Auth    *AuthService
	Storage storage.Storage
}

// Access is the user's current plan or class.
type Access struct {
	Kind      string  `json:"kind"`
	Plan      *string `json:"plan,omitempty"`
	ClassName *string `json:"class_name,omitempty"`
	EndsAt    string  `json:"ends_at"`
}

// placement is the user's CEFR level: that of their latest completed attempt (A-17), or nil.
func placement(ctx context.Context, store *repositories.Store, userID uint) (*string, error) {
	level, err := store.TryoutToeflItp.LatestCefr(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load placement: %w", err)
	}

	return level, nil
}

// access returns the user's latest unexpired plan or class, or nil.
func access(ctx context.Context, store *repositories.Store, userID uint, now time.Time) (*Access, error) {
	grant, err := store.Users.ActiveAccess(ctx, userID, now)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load access: %w", err)
	}

	return &Access{Kind: grant.Kind, Plan: grant.Plan, ClassName: grant.ClassName, EndsAt: formatTime(grant.EndsAt)}, nil
}

// Summary is the placement level and access plan shown next to the profile form.
func (s *ProfileService) Summary(ctx context.Context, userID uint) (*string, *Access, error) {
	level, err := placement(ctx, s.Store, userID)
	if err != nil {
		return nil, nil, err
	}
	plan, err := access(ctx, s.Store, userID, s.Auth.Tokens.Now())

	return level, plan, err
}

// ProfileInput is the editable part of an account.
type ProfileInput struct {
	Name        string
	Username    *string
	Email       string
	PhoneNumber *string
	Bio         *string
}

// conflicts reports which unique fields already belong to another user.
func (s *ProfileService) conflicts(ctx context.Context, userID uint, email string, username, phone *string) (ValidationError, error) {
	taken := ValidationError{}
	checks := []struct {
		field string
		value *string
	}{{"email", &email}, {"username", username}, {"phone_number", phone}} // each field name is also its column

	for _, ck := range checks {
		if ck.value == nil {
			continue
		}

		used, err := s.Store.Users.ValueTaken(ctx, ck.field, *ck.value, userID)
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", ck.field, err)
		}
		if used {
			taken[ck.field] = "The " + strings.ReplaceAll(ck.field, "_", " ") + " has already been taken."
		}
	}

	return taken, nil
}

// Update saves the profile. A changed email becomes unverified and gets a new verification link.
func (s *ProfileService) Update(ctx context.Context, user *models.User, in ProfileInput) error {
	name, email := strings.TrimSpace(in.Name), NormalizeEmail(in.Email)
	username, phone, bio := blankToNil(in.Username), blankToNil(in.PhoneNumber), blankToNil(in.Bio)
	if name == "" {
		return invalid("name", "The name field is required.")
	}

	taken, err := s.conflicts(ctx, user.ID, email, username, phone)
	if err != nil {
		return fmt.Errorf("conflicts: %w", err)
	}
	if len(taken) > 0 {
		return taken
	}

	changes := map[string]any{"name": name, "username": username, "email": email, "phone_number": phone, "bio": bio}
	emailChanged := email != user.Email
	if emailChanged {
		changes["email_verified_at"] = nil
	}

	err = s.Store.Users.Update(ctx, user, changes)
	if errors.Is(err, repositories.ErrDuplicate) { // another request took the value between the check and the write
		taken, cerr := s.conflicts(ctx, user.ID, email, username, phone)
		if cerr != nil {
			return fmt.Errorf("conflicts after duplicate: %w", cerr)
		}
		if len(taken) > 0 {
			return taken
		}
	}
	if err != nil {
		return fmt.Errorf("save: %w", err)
	}

	if emailChanged {
		s.Auth.SendVerification(ctx, user)
	}

	return nil
}

// Delete removes the account (rows cascade) after confirming the password.
func (s *ProfileService) Delete(ctx context.Context, user *models.User, password string) error {
	if err := s.Auth.ConfirmPassword(user, password); err != nil {
		return err
	}

	old := avatarOf(user)
	if err := s.Store.Users.Delete(ctx, user); err != nil {
		return fmt.Errorf("delete: %w", err)
	}

	s.deleteAvatarFile(old) // after the commit: a failed delete must never resurrect the account

	return nil
}

// SetAvatar stores an image whose type the caller has verified (ext is its extension) and returns its URL.
func (s *ProfileService) SetAvatar(ctx context.Context, user *models.User, ext string, image io.Reader) (string, error) {
	key := "avatars/" + strconv.FormatUint(uint64(user.ID), 10) + "-" + strings.ToLower(rand.Text()) + "." + ext
	if err := s.Storage.Put(key, image); err != nil {
		return "", fmt.Errorf("store: %w", err)
	}

	url := avatarURLPrefix + key
	old := avatarOf(user) // a value copy: Update writes through user.Avatar's pointer, so a *string would see the new URL
	if err := s.Store.Users.Update(ctx, user, map[string]any{"avatar": url}); err != nil {
		if derr := s.Storage.Delete(key); derr != nil {
			slog.Error("upload avatar: clean up after failed save", "key", key, "error", derr)
		}

		return "", fmt.Errorf("save: %w", err)
	}

	s.deleteAvatarFile(old)

	return url, nil
}

// RemoveAvatar clears the photo.
func (s *ProfileService) RemoveAvatar(ctx context.Context, user *models.User) error {
	old := avatarOf(user)

	if err := s.Store.Users.Update(ctx, user, map[string]any{"avatar": nil}); err != nil {
		return fmt.Errorf("save: %w", err)
	}

	s.deleteAvatarFile(old)

	return nil
}

// avatarOf copies the user's avatar URL ("" when none).
func avatarOf(u *models.User) string {
	if u.Avatar == nil {
		return ""
	}

	return *u.Avatar
}

// deleteAvatarFile removes a stored avatar given its URL. It is best effort and runs only after the database
// change committed, so a failure leaves at worst an orphaned file, which is logged.
func (s *ProfileService) deleteAvatarFile(avatar string) {
	if !strings.HasPrefix(avatar, avatarURLPrefix) {
		return
	}

	key := strings.TrimPrefix(avatar, avatarURLPrefix)
	if err := s.Storage.Delete(key); err != nil {
		slog.Error("delete avatar file", "key", key, "error", err)
	}
}
