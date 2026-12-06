package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/mail"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

const (
	msgBadCredentials = "These credentials do not match our records."
	msgEmailTaken     = "The email has already been taken."
	msgResetInvalid   = "This password reset link is invalid or has expired."
	msgWrongPassword  = "The password is incorrect."
)

// dummyHash lets Login spend the same bcrypt time for unknown emails, so response time does not reveal which emails exist.
var dummyHash = sync.OnceValue(func() string {
	h, _ := auth.HashPassword("timing-equaliser")
	return h
})

// AuthService signs users up and in, and manages their tokens and passwords.
type AuthService struct {
	Store  *repositories.Store
	Tokens *auth.Tokens
	Mail   mail.Sender
	AppURL string // the frontend origin, also the origin of every email link since the browser reaches /api through it
}

// Session is what a signed-in client receives. Refresh is empty when the browser already holds the newer one.
type Session struct {
	User      *models.User
	Access    string
	ExpiresAt time.Time
	Refresh   string
	Remember  bool
}

// NormalizeEmail is how addresses are stored and compared.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// AppLink joins a path onto the frontend origin.
func (s *AuthService) AppLink(path string) string { return strings.TrimRight(s.AppURL, "/") + path }

// NewSession signs user in on one device: every earlier sign-in of the account stops working at once (A-61).
func (s *AuthService) NewSession(ctx context.Context, user *models.User, remember bool) (*Session, error) {
	sid := auth.NewSessionID()

	var refresh string
	err := s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		// The row lock makes simultaneous logins take turns, so exactly one of them survives.
		if err := tx.Users.Lock(ctx, user.ID); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		if err := tx.Tokens.DeleteExpired(ctx, user.ID, s.Tokens.Now()); err != nil {
			return fmt.Errorf("delete expired refresh tokens: %w", err)
		}
		if err := s.endSessions(ctx, tx, user.ID); err != nil {
			return err
		}
		if err := tx.Users.SetSession(ctx, user.ID, &sid); err != nil {
			return fmt.Errorf("set session: %w", err)
		}

		var err error
		refresh, err = s.issueRefresh(ctx, tx, user.ID, remember, &sid)

		return err
	})
	if err != nil {
		return nil, err
	}
	user.SessionID = &sid

	access, expiresAt, err := s.Tokens.IssueAccess(user, sid)
	if err != nil {
		return nil, err
	}

	return &Session{User: user, Access: access, ExpiresAt: expiresAt, Refresh: refresh, Remember: remember}, nil
}

// Register creates a student account, signs it in and mails the verification link.
func (s *AuthService) Register(ctx context.Context, name, email, password string) (*Session, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, invalid("name", "The name field is required.")
	}
	email = NormalizeEmail(email)

	taken, err := s.Store.Users.ValueTaken(ctx, "email", email, 0)
	if err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if taken {
		return nil, invalid("email", msgEmailTaken)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := models.User{Name: name, Email: email, Password: hash, Role: models.RoleUser}
	if err := s.Store.Users.Create(ctx, &user); err != nil {
		if errors.Is(err, repositories.ErrDuplicate) { // lost a race with the same email
			return nil, invalid("email", msgEmailTaken)
		}

		return nil, fmt.Errorf("create user: %w", err)
	}

	session, err := s.NewSession(ctx, &user, false)
	if err != nil {
		return nil, fmt.Errorf("start session: %w", err)
	}

	s.SendVerification(ctx, &user)

	return session, nil
}

// Login checks the credentials and starts a session.
func (s *AuthService) Login(ctx context.Context, email, password string, remember bool) (*Session, error) {
	user, err := s.Store.Users.FindByEmail(ctx, NormalizeEmail(email))
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		auth.CheckPassword(dummyHash(), password)
		return nil, invalid("email", msgBadCredentials)
	case err != nil:
		return nil, fmt.Errorf("find user: %w", err)
	case !auth.CheckPassword(user.Password, password):
		return nil, invalid("email", msgBadCredentials)
	}

	if err := s.Store.Users.Update(ctx, user, map[string]any{"last_active_at": s.Tokens.Now()}); err != nil {
		return nil, fmt.Errorf("touch last_active_at: %w", err)
	}

	session, err := s.NewSession(ctx, user, remember)
	if err != nil {
		return nil, fmt.Errorf("start session: %w", err)
	}

	return session, nil
}

// UserFromAccessToken returns the user behind a valid access token, or nil when the request is anonymous.
// The role is read from the database, never from the token.
func (s *AuthService) UserFromAccessToken(ctx context.Context, raw string) (*models.User, error) {
	claims, err := s.Tokens.ParseAccess(raw)
	if err != nil {
		return nil, nil //nolint:nilerr // a bad token is simply anonymous
	}
	id, err := claims.UserID()
	if err != nil {
		return nil, nil //nolint:nilerr // likewise
	}

	user, err := s.Store.Users.Find(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load user %d: %w", id, err)
	}
	if user.SessionID == nil || *user.SessionID != claims.SessionID { // signed out, or replaced by a newer login
		return nil, nil
	}

	return user, nil
}

// ForgotPassword mails a reset link when the address is registered. It succeeds either way, so it cannot be
// used to discover which emails exist.
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.Store.Users.FindByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	raw, hash := auth.NewResetToken()
	if err := s.Store.Tokens.SaveReset(ctx, &models.PasswordResetToken{UserID: user.ID, TokenHash: hash, CreatedAt: s.Tokens.Now()}); err != nil {
		return fmt.Errorf("store reset token: %w", err)
	}

	link := s.AppLink("/reset-password/"+raw) + "?email=" + url.QueryEscape(user.Email)
	s.send(ctx, user.Email, "Reset your password",
		"Use this link to choose a new password. It works for 60 minutes.\n\n"+link+"\n\nIf you did not ask for this, ignore this email.")

	return nil
}

// ResetPassword finishes the email flow and signs the user out everywhere.
func (s *AuthService) ResetPassword(ctx context.Context, email, token, password string) error {
	user, err := s.Store.Users.FindByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, repositories.ErrNotFound) {
		return invalid("email", msgResetInvalid)
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}

	reset, err := s.Store.Tokens.FindReset(ctx, user.ID)
	if errors.Is(err, repositories.ErrNotFound) {
		return invalid("email", msgResetInvalid)
	}
	if err != nil {
		return fmt.Errorf("find token: %w", err)
	}

	if s.Tokens.Now().Sub(reset.CreatedAt) > auth.ResetTTL || !auth.ResetTokenMatches(reset.TokenHash, token) {
		return invalid("email", msgResetInvalid)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash: %w", err)
	}

	return s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.Lock(ctx, user.ID); err != nil {
			return fmt.Errorf("lock user: %w", err)
		}
		consumed, err := tx.Tokens.ConsumeReset(ctx, user.ID, reset.TokenHash, s.Tokens.Now().Add(-auth.ResetTTL))
		if err != nil {
			return fmt.Errorf("consume reset token: %w", err)
		}
		if !consumed {
			return invalid("email", msgResetInvalid)
		}
		if err := tx.Users.Update(ctx, user, map[string]any{"password": hash}); err != nil {
			return fmt.Errorf("update password: %w", err)
		}

		return s.endSessions(ctx, tx, user.ID)
	})
}

// ConfirmPassword only verifies the password (A-27).
func (s *AuthService) ConfirmPassword(user *models.User, password string) error {
	if !auth.CheckPassword(user.Password, password) {
		return invalid("password", msgWrongPassword)
	}

	return nil
}

// ChangePassword signs every other device out and gives this one, identified by its refresh token, a fresh session.
func (s *AuthService) ChangePassword(ctx context.Context, user *models.User, current, password, refresh string) (*Session, error) {
	if !auth.CheckPassword(user.Password, current) {
		return nil, invalid("current_password", msgWrongPassword)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash: %w", err)
	}

	// Read before revoking so the new session keeps the "remember me" choice of the old one.
	remember := refresh != "" && s.rememberOf(ctx, refresh)

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.Update(ctx, user, map[string]any{"password": hash}); err != nil {
			return fmt.Errorf("save password: %w", err)
		}
		if err := tx.Tokens.DeleteReset(ctx, user.ID); err != nil { // an older reset link must not outlive the change
			return fmt.Errorf("delete reset token: %w", err)
		}

		return s.endSessions(ctx, tx, user.ID)
	})
	if err != nil {
		return nil, err
	}

	session, err := s.NewSession(ctx, user, remember)
	if err != nil {
		return nil, fmt.Errorf("new session: %w", err)
	}

	return session, nil
}

// SendVerification mails the signed link. A delivery failure is logged and never fails the request (A-29).
func (s *AuthService) SendVerification(ctx context.Context, user *models.User) {
	expires := s.Tokens.Now().Add(auth.VerificationTTL)

	q := url.Values{}
	q.Set("id", strconv.FormatUint(uint64(user.ID), 10))
	q.Set("expires", strconv.FormatInt(expires.Unix(), 10))
	q.Set("signature", s.Tokens.SignVerification(user.ID, user.Email, expires))

	s.send(ctx, user.Email, "Verify your email address",
		"Use this link to verify your email address. It works for 60 minutes.\n\n"+s.AppLink("/api/auth/email/verify")+"?"+q.Encode())
}

// VerifyEmail follows the signed link and reports false when it is not valid for any user.
func (s *AuthService) VerifyEmail(ctx context.Context, userID uint, expires int64, signature string) (bool, error) {
	user, err := s.Store.Users.Find(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find user: %w", err)
	}

	if !s.Tokens.CheckVerification(user.ID, user.Email, expires, signature) {
		return false, nil
	}

	if user.EmailVerifiedAt == nil {
		if err := s.Store.Users.Update(ctx, user, map[string]any{"email_verified_at": s.Tokens.Now()}); err != nil {
			return false, fmt.Errorf("save: %w", err)
		}
	}

	return true, nil
}

func (s *AuthService) send(ctx context.Context, to, subject, body string) {
	if err := s.Mail.Send(ctx, to, subject, body); err != nil {
		slog.Error("send email", "subject", subject, "error", err)
	}
}
