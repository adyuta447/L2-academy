package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	passwordRules = "minlength: 8; maxlength: 72;"

	msgBadCredentials = "These credentials do not match our records."
	msgEmailTaken     = "The email has already been taken."
	msgResetInvalid   = "This password reset link is invalid or has expired."
	msgSessionExpired = "Your session has expired. Please log in again."
)

// dummyHash lets Login spend the same bcrypt time for unknown emails, so response time does not reveal which emails exist.
var dummyHash = sync.OnceValue(func() string {
	h, _ := auth.HashPassword("timing-equaliser")
	return h
})

type authSuccess struct {
	User        *models.User `json:"user"`
	AccessToken string       `json:"access_token"`
	ExpiresAt   string       `json:"expires_at"`
	Redirect    string       `json:"redirect"`
}

func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// appURL joins a path onto the frontend origin (also the origin of every email link, since the browser reaches /api through it).
func (h *Handler) appURL(path string) string {
	return strings.TrimRight(h.Config.AppURL, "/") + path
}

// rejectLongPassword replies 422 when password exceeds bcrypt's 72-byte limit (validator tags count characters, not bytes).
func rejectLongPassword(c *gin.Context, field, password string) bool {
	if len(password) <= auth.MaxPasswordBytes {
		return false
	}

	jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{field: "The " + strings.ReplaceAll(field, "_", " ") + " may not be greater than 72 bytes."})

	return true
}

// ── cookies ────────────────────────────────────────────────────────────────

func (h *Handler) setCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: h.Config.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

// setAuthCookies sets l2_access and, when refresh is not empty, l2_refresh. Without "remember" the
// refresh cookie is a session cookie; the server-side TTL (7 days) still bounds it.
func (h *Handler) setAuthCookies(c *gin.Context, access, refresh string, remember bool) {
	h.setCookie(c, middleware.AccessCookie, access, int(auth.AccessTTL.Seconds()))

	if refresh == "" {
		return
	}

	maxAge := 0
	if remember {
		maxAge = int(auth.RefreshMaxAge(true).Seconds())
	}
	h.setCookie(c, middleware.RefreshCookie, refresh, maxAge)
}

func (h *Handler) clearAuthCookies(c *gin.Context) {
	h.setCookie(c, middleware.AccessCookie, "", -1)
	h.setCookie(c, middleware.RefreshCookie, "", -1)
}

// startSession issues a fresh access/refresh pair for user and sets both cookies.
func (h *Handler) startSession(c *gin.Context, user *models.User, remember bool) (access string, expiresAt time.Time, err error) {
	ctx := c.Request.Context()

	if err := h.Auth.DeleteExpired(ctx, h.DB, user.ID); err != nil {
		return "", time.Time{}, err
	}

	access, expiresAt, err = h.Auth.IssueAccess(user)
	if err != nil {
		return "", time.Time{}, err
	}

	refresh, err := h.Auth.IssueRefresh(ctx, h.DB, user.ID, remember, nil)
	if err != nil {
		return "", time.Time{}, err
	}

	h.setAuthCookies(c, access, refresh, remember)

	return access, expiresAt, nil
}

func (h *Handler) rateLimited(c *gin.Context, retry time.Duration) {
	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
	jsend.FailMessage(c, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
}

// limited counts a hit on key and answers 429 when it is over limit within span.
func (h *Handler) limited(c *gin.Context, key string, limit int, span time.Duration) bool {
	if ok, retry := h.Limits.Allow(key, limit, span); !ok {
		h.rateLimited(c, retry)
		return true
	}

	return false
}

// allowBoth counts a hit on both keys (so neither under-counts) and reports whether both are within their limits.
func (h *Handler) allowBoth(keyA string, limitA int, keyB string, limitB int, span time.Duration) (bool, time.Duration) {
	okA, retryA := h.Limits.Allow(keyA, limitA, span)
	okB, retryB := h.Limits.Allow(keyB, limitB, span)

	return okA && okB, max(retryA, retryB)
}

// ── register / login / logout / refresh / me ───────────────────────────────

type registerRequest struct {
	Name                 string `json:"name" binding:"required,max=255"`
	Email                string `json:"email" binding:"required,email,max=255"`
	Password             string `json:"password" binding:"required,min=8,max=72"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required,eqfield=Password"`
}

// Register: POST /api/auth/register creates a student account and logs it in.
func (h *Handler) Register(c *gin.Context) {
	if h.limited(c, "register:"+c.ClientIP(), 10, time.Hour) {
		return
	}

	var req registerRequest
	if !bindJSON(c, &req) || rejectLongPassword(c, "password", req.Password) {
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"name": "The name field is required."})
		return
	}

	ctx := c.Request.Context()
	email := normalizeEmail(req.Email)

	var taken int64
	if err := h.DB.WithContext(ctx).Model(&models.User{}).Where("email = ?", email).Count(&taken).Error; err != nil {
		serverError(c, "register: check email", err)
		return
	}
	if taken > 0 {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"email": msgEmailTaken})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		serverError(c, "register: hash password", err)
		return
	}

	user := models.User{Name: name, Email: email, Password: hash, Role: models.RoleUser}
	if err := h.DB.WithContext(ctx).Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) { // lost a race with the same email
			jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"email": msgEmailTaken})
			return
		}
		serverError(c, "register: create user", err)
		return
	}

	access, expiresAt, err := h.startSession(c, &user, false)
	if err != nil {
		serverError(c, "register: start session", err)
		return
	}

	h.sendVerification(ctx, &user)
	jsend.Success(c, http.StatusCreated, authSuccess{User: &user, AccessToken: access, ExpiresAt: rfc3339(expiresAt), Redirect: "/dashboard"})
}

type loginRequest struct {
	Email    string   `json:"email" binding:"required,email"`
	Password string   `json:"password" binding:"required"`
	Remember flexBool `json:"remember"`
}

// Login: POST /api/auth/login.
func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if !bindJSON(c, &req) {
		return
	}

	email, ip := normalizeEmail(req.Email), c.ClientIP()
	if ok, retry := h.allowBoth("login:"+ip+"|"+email, 5, "login-ip:"+ip, 30, time.Minute); !ok {
		h.rateLimited(c, retry)
		return
	}

	ctx := c.Request.Context()

	var user models.User
	err := h.DB.WithContext(ctx).Where("email = ?", email).Take(&user).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		auth.CheckPassword(dummyHash(), req.Password)
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"email": msgBadCredentials})
		return
	case err != nil:
		serverError(c, "login: find user", err)
		return
	case !auth.CheckPassword(user.Password, req.Password):
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"email": msgBadCredentials})
		return
	}

	now := h.Auth.Now()
	if err := h.DB.WithContext(ctx).Model(&user).Update("last_active_at", now).Error; err != nil {
		serverError(c, "login: touch last_active_at", err)
		return
	}

	remember := req.Remember.Value != nil && *req.Remember.Value
	access, expiresAt, err := h.startSession(c, &user, remember)
	if err != nil {
		serverError(c, "login: start session", err)
		return
	}

	jsend.Success(c, http.StatusOK, authSuccess{User: &user, AccessToken: access, ExpiresAt: rfc3339(expiresAt), Redirect: "/dashboard"})
}

// Logout: POST /api/auth/logout revokes this browser's refresh-token family and clears the cookies.
func (h *Handler) Logout(c *gin.Context) {
	if raw, err := c.Cookie(middleware.RefreshCookie); err == nil && raw != "" {
		if err := h.Auth.RevokeFamily(c.Request.Context(), h.DB, raw); err != nil {
			serverError(c, "logout: revoke refresh family", err)
			return
		}
	}

	h.clearAuthCookies(c)
	jsend.Success(c, http.StatusOK, gin.H{"redirect": "/"})
}

func (h *Handler) sessionExpired(c *gin.Context) {
	h.clearAuthCookies(c)
	jsend.FailRedirect(c, http.StatusUnauthorized, msgSessionExpired, "/login")
}

// Refresh: POST /api/auth/refresh trades the refresh cookie for a new access token (and a rotated refresh cookie).
func (h *Handler) Refresh(c *gin.Context) {
	var body struct{}
	if !bindOptionalJSON(c, &body) {
		return
	}

	raw, err := c.Cookie(middleware.RefreshCookie)
	if err != nil || raw == "" {
		h.sessionExpired(c)
		return
	}

	ctx := c.Request.Context()

	rotation, err := h.Auth.RotateRefresh(ctx, h.DB, raw)
	if errors.Is(err, auth.ErrInvalidRefresh) {
		h.sessionExpired(c)
		return
	}
	if err != nil {
		serverError(c, "refresh: rotate", err)
		return
	}

	var user models.User
	err = h.DB.WithContext(ctx).Take(&user, rotation.UserID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		h.sessionExpired(c)
		return
	}
	if err != nil {
		serverError(c, "refresh: load user", err)
		return
	}

	access, expiresAt, err := h.Auth.IssueAccess(&user)
	if err != nil {
		serverError(c, "refresh: issue access token", err)
		return
	}

	h.setAuthCookies(c, access, rotation.Refresh, rotation.Remember)
	jsend.Success(c, http.StatusOK, gin.H{"access_token": access, "expires_at": rfc3339(expiresAt)})
}

// Me: GET /api/auth/me is public: it always answers 200, with user null for anonymous requests.
func (h *Handler) Me(c *gin.Context) {
	jsend.Success(c, http.StatusOK, gin.H{"user": middleware.CurrentUser(c), "password_rules": passwordRules})
}

// ── forgot / reset / confirm password ──────────────────────────────────────

type forgotRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ForgotPassword: POST /api/auth/forgot-password always answers 200 so it cannot be used to discover which emails exist.
func (h *Handler) ForgotPassword(c *gin.Context) {
	var req forgotRequest
	if !bindJSON(c, &req) {
		return
	}

	email, ip := normalizeEmail(req.Email), c.ClientIP()
	if ok, retry := h.allowBoth("forgot:"+ip+"|"+email, 3, "forgot-ip:"+ip, 10, 15*time.Minute); !ok {
		h.rateLimited(c, retry)
		return
	}

	ctx := c.Request.Context()

	var user models.User
	err := h.DB.WithContext(ctx).Where("email = ?", email).Take(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		serverError(c, "forgot password: find user", err)
		return
	}

	if err == nil {
		raw, hash := auth.NewResetToken()
		row := models.PasswordResetToken{UserID: user.ID, TokenHash: hash, CreatedAt: h.Auth.Now()}

		err := h.DB.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"token_hash", "created_at"}),
		}).Create(&row).Error
		if err != nil {
			serverError(c, "forgot password: store token", err)
			return
		}

		link := h.appURL("/reset-password/"+raw) + "?email=" + url.QueryEscape(user.Email)
		h.send(ctx, user.Email, "Reset your password",
			"Use this link to choose a new password. It works for 60 minutes.\n\n"+link+"\n\nIf you did not ask for this, ignore this email.")
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "If that email address is registered, a reset link is on its way."})
}

type resetRequest struct {
	Token                string `json:"token" binding:"required"`
	Email                string `json:"email" binding:"required,email"`
	Password             string `json:"password" binding:"required,min=8,max=72"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required,eqfield=Password"`
}

// ResetPassword: POST /api/auth/reset-password finishes the email flow and signs the user out everywhere.
func (h *Handler) ResetPassword(c *gin.Context) {
	if h.limited(c, "reset:"+c.ClientIP(), 10, 15*time.Minute) {
		return
	}

	var req resetRequest
	if !bindJSON(c, &req) || rejectLongPassword(c, "password", req.Password) {
		return
	}

	ctx := c.Request.Context()
	invalid := func() { jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"email": msgResetInvalid}) }

	var user models.User
	err := h.DB.WithContext(ctx).Where("email = ?", normalizeEmail(req.Email)).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		invalid()
		return
	}
	if err != nil {
		serverError(c, "reset password: find user", err)
		return
	}

	var reset models.PasswordResetToken
	err = h.DB.WithContext(ctx).Where("user_id = ?", user.ID).Take(&reset).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		invalid()
		return
	}
	if err != nil {
		serverError(c, "reset password: find token", err)
		return
	}

	if h.Auth.Now().Sub(reset.CreatedAt) > auth.ResetTTL || !auth.ResetTokenMatches(reset.TokenHash, req.Token) {
		invalid()
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		serverError(c, "reset password: hash", err)
		return
	}

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&user).Update("password", hash).Error; err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := tx.Where("user_id = ?", user.ID).Delete(&models.PasswordResetToken{}).Error; err != nil {
			return fmt.Errorf("delete reset token: %w", err)
		}

		return h.Auth.RevokeAllForUser(ctx, tx, user.ID)
	})
	if err != nil {
		serverError(c, "reset password: save", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Your password has been reset.", "redirect": "/login"})
}

type confirmRequest struct {
	Password string `json:"password" binding:"required"`
}

// ConfirmPassword: POST /api/auth/confirm-password only verifies the password (A-27).
func (h *Handler) ConfirmPassword(c *gin.Context) {
	if h.limited(c, "confirm:"+strconv.FormatUint(uint64(middleware.CurrentUser(c).ID), 10), 6, time.Minute) {
		return
	}

	var req confirmRequest
	if !bindJSON(c, &req) {
		return
	}

	if !auth.CheckPassword(middleware.CurrentUser(c).Password, req.Password) {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"password": "The password is incorrect."})
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"redirect": "/dashboard"})
}

// ── email verification ─────────────────────────────────────────────────────

// SendVerificationEmail: POST /api/auth/email/verification-notification.
func (h *Handler) SendVerificationEmail(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if h.limited(c, "verification:"+strconv.FormatUint(uint64(user.ID), 10), 6, time.Minute) {
		return
	}

	if user.EmailVerifiedAt != nil {
		jsend.Success(c, http.StatusOK, gin.H{"message": "Your email address is already verified.", "redirect": "/dashboard"})
		return
	}

	h.sendVerification(c.Request.Context(), user)
	jsend.Success(c, http.StatusOK, gin.H{"message": "A new verification link has been sent to your email address."})
}

// VerifyEmail: GET /api/auth/email/verify follows the signed link from the email. It replies 302 (not JSend) because a browser lands here.
func (h *Handler) VerifyEmail(c *gin.Context) {
	failed := h.appURL("/verify-email")

	id, errID := strconv.ParseUint(c.Query("id"), 10, 64)
	expires, errExp := strconv.ParseInt(c.Query("expires"), 10, 64)
	if errID != nil || errExp != nil {
		c.Redirect(http.StatusFound, failed)
		return
	}

	ctx := c.Request.Context()

	var user models.User
	err := h.DB.WithContext(ctx).Take(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.Redirect(http.StatusFound, failed)
		return
	}
	if err != nil {
		serverError(c, "verify email: find user", err)
		return
	}

	if !h.Auth.CheckVerification(user.ID, user.Email, expires, c.Query("signature")) {
		c.Redirect(http.StatusFound, failed)
		return
	}

	if user.EmailVerifiedAt == nil {
		if err := h.DB.WithContext(ctx).Model(&user).Update("email_verified_at", h.Auth.Now()).Error; err != nil {
			serverError(c, "verify email: save", err)
			return
		}
	}

	c.Redirect(http.StatusFound, h.appURL("/dashboard?verified=1"))
}

// sendVerification mails the signed link. A delivery failure is logged and never fails the request (A-29).
func (h *Handler) sendVerification(ctx context.Context, user *models.User) {
	expires := h.Auth.Now().Add(auth.VerificationTTL)

	q := url.Values{}
	q.Set("id", strconv.FormatUint(uint64(user.ID), 10))
	q.Set("expires", strconv.FormatInt(expires.Unix(), 10))
	q.Set("signature", h.Auth.SignVerification(user.ID, user.Email, expires))

	h.send(ctx, user.Email, "Verify your email address",
		"Use this link to verify your email address. It works for 60 minutes.\n\n"+h.appURL("/api/auth/email/verify")+"?"+q.Encode())
}

func (h *Handler) send(ctx context.Context, to, subject, body string) {
	if err := h.Mail.Send(ctx, to, subject, body); err != nil {
		slog.Error("send email", "subject", subject, "error", err)
	}
}
