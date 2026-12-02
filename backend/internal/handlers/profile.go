package handlers

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

const (
	maxAvatarBytes  = 2 << 20 // 2 MiB
	avatarURLPrefix = "/api/files/"
	multipartSlack  = 64 << 10 // multipart framing on top of the file itself
)

// avatarTypes maps a sniffed content type to the file extension (and so the only types accepted).
var avatarTypes = map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}

// ShowProfile: GET /api/profile returns the placement level and access plan shown next to the form.
func (h *Handler) ShowProfile(c *gin.Context) {
	ctx, user := c.Request.Context(), middleware.CurrentUser(c)

	level, err := h.userLevel(ctx, user.ID)
	if err != nil {
		serverError(c, "profile: level", err)
		return
	}
	access, err := h.userAccess(ctx, user.ID)
	if err != nil {
		serverError(c, "profile: access", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"level": level, "access": access})
}

type profileRequest struct {
	Name        string  `json:"name" binding:"required,max=255"`
	Username    *string `json:"username" binding:"omitempty,max=255"`
	Email       string  `json:"email" binding:"required,email,max=255"`
	PhoneNumber *string `json:"phone_number" binding:"omitempty,max=20"`
	Bio         *string `json:"bio" binding:"omitempty,max=5000"`
}

// blankToNil turns an empty or whitespace-only optional field into NULL.
func blankToNil(s *string) *string {
	if s == nil {
		return nil
	}
	if v := strings.TrimSpace(*s); v != "" {
		return &v
	}

	return nil
}

// profileConflicts reports which unique fields already belong to another user.
func (h *Handler) profileConflicts(c *gin.Context, userID uint, email string, username, phone *string) (map[string]string, error) {
	taken := map[string]string{}
	checks := []struct {
		field, column string
		value         *string
	}{{"email", "email", &email}, {"username", "username", username}, {"phone_number", "phone_number", phone}}

	for _, ck := range checks {
		if ck.value == nil {
			continue
		}

		var n int64
		err := h.DB.WithContext(c.Request.Context()).Model(&models.User{}).
			Where(ck.column+" = ? AND id <> ?", *ck.value, userID).Count(&n).Error
		if err != nil {
			return nil, fmt.Errorf("check %s: %w", ck.field, err)
		}
		if n > 0 {
			taken[ck.field] = "The " + strings.ReplaceAll(ck.field, "_", " ") + " has already been taken."
		}
	}

	return taken, nil
}

// UpdateProfile: PATCH /api/profile. A changed email becomes unverified and gets a new verification link.
func (h *Handler) UpdateProfile(c *gin.Context) {
	var req profileRequest
	if !bindJSON(c, &req) {
		return
	}

	user := middleware.CurrentUser(c)
	name, email := strings.TrimSpace(req.Name), normalizeEmail(req.Email)
	username, phone, bio := blankToNil(req.Username), blankToNil(req.PhoneNumber), blankToNil(req.Bio)
	if name == "" {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"name": "The name field is required."})
		return
	}

	taken, err := h.profileConflicts(c, user.ID, email, username, phone)
	if err != nil {
		serverError(c, "update profile: conflicts", err)
		return
	}
	if len(taken) > 0 {
		jsend.Fail(c, http.StatusUnprocessableEntity, taken)
		return
	}

	changes := map[string]any{"name": name, "username": username, "email": email, "phone_number": phone, "bio": bio}
	emailChanged := email != user.Email
	if emailChanged {
		changes["email_verified_at"] = nil
	}

	err = h.DB.WithContext(c.Request.Context()).Model(user).Updates(changes).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) { // another request took the value between the check and the write
		taken, cerr := h.profileConflicts(c, user.ID, email, username, phone)
		if cerr != nil {
			serverError(c, "update profile: conflicts after duplicate", cerr)
			return
		}
		if len(taken) > 0 {
			jsend.Fail(c, http.StatusUnprocessableEntity, taken)
			return
		}
	}
	if err != nil {
		serverError(c, "update profile: save", err)
		return
	}

	if emailChanged {
		h.sendVerification(c.Request.Context(), user)
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Profile updated."})
}

type destroyRequest struct {
	Password string `json:"password" binding:"required"`
}

// DestroyProfile: DELETE /api/profile removes the account (rows cascade) after confirming the password.
func (h *Handler) DestroyProfile(c *gin.Context) {
	var req destroyRequest
	if !bindJSON(c, &req) {
		return
	}

	user := middleware.CurrentUser(c)
	if !auth.CheckPassword(user.Password, req.Password) {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"password": "The password is incorrect."})
		return
	}

	old := avatarOf(user)
	if err := h.DB.WithContext(c.Request.Context()).Delete(user).Error; err != nil {
		serverError(c, "destroy profile: delete", err)
		return
	}

	h.deleteAvatarFile(old) // after the commit: a failed delete must never resurrect the account
	h.clearAuthCookies(c)
	jsend.Success(c, http.StatusOK, gin.H{"redirect": "/"})
}

// UploadAvatar: POST /api/profile/avatar accepts a PNG, JPEG or WebP up to 2 MiB.
func (h *Handler) UploadAvatar(c *gin.Context) {
	user := middleware.CurrentUser(c)
	invalid := func(msg string) { jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"avatar": msg}) }

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAvatarBytes+multipartSlack)
	header, err := c.FormFile("avatar")
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		invalid("The avatar may not be greater than 2 MB.")
		return
	case errors.Is(err, http.ErrMissingFile), errors.Is(err, http.ErrNotMultipart):
		invalid("The avatar field is required.")
		return
	case err != nil:
		jsend.FailMessage(c, http.StatusBadRequest, "The upload could not be read.")
		return
	}
	if header.Size > maxAvatarBytes {
		invalid("The avatar may not be greater than 2 MB.")
		return
	}

	file, err := header.Open()
	if err != nil {
		serverError(c, "upload avatar: open", err)
		return
	}
	defer file.Close()

	// Trust the bytes, never the client's file name or declared type.
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		serverError(c, "upload avatar: read", err)
		return
	}
	ext, ok := avatarTypes[http.DetectContentType(head[:n])]
	if !ok {
		invalid("The avatar must be a PNG, JPEG or WebP image.")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		serverError(c, "upload avatar: rewind", err)
		return
	}

	key := "avatars/" + strconv.FormatUint(uint64(user.ID), 10) + "-" + strings.ToLower(rand.Text()) + "." + ext
	if err := h.Storage.Put(key, io.LimitReader(file, maxAvatarBytes)); err != nil {
		serverError(c, "upload avatar: store", err)
		return
	}

	url := avatarURLPrefix + key
	old := avatarOf(user) // a value copy: Update writes through user.Avatar's pointer, so a *string would see the new URL
	if err := h.DB.WithContext(c.Request.Context()).Model(user).Update("avatar", url).Error; err != nil {
		if derr := h.Storage.Delete(key); derr != nil {
			slog.Error("upload avatar: clean up after failed save", "key", key, "error", derr)
		}
		serverError(c, "upload avatar: save", err)
		return
	}

	h.deleteAvatarFile(old)
	jsend.Success(c, http.StatusOK, gin.H{"message": "Photo updated.", "avatar": url})
}

// DeleteAvatar: DELETE /api/profile/avatar.
func (h *Handler) DeleteAvatar(c *gin.Context) {
	user := middleware.CurrentUser(c)
	old := avatarOf(user)

	if err := h.DB.WithContext(c.Request.Context()).Model(user).Update("avatar", nil).Error; err != nil {
		serverError(c, "delete avatar: save", err)
		return
	}

	h.deleteAvatarFile(old)
	jsend.Success(c, http.StatusOK, gin.H{"message": "Photo removed."})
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
func (h *Handler) deleteAvatarFile(avatar string) {
	if !strings.HasPrefix(avatar, avatarURLPrefix) {
		return
	}

	key := strings.TrimPrefix(avatar, avatarURLPrefix)
	if err := h.Storage.Delete(key); err != nil {
		slog.Error("delete avatar file", "key", key, "error", err)
	}
}
