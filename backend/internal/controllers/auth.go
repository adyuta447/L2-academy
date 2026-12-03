package controllers

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

const (
	passwordRules = "minlength: 8; maxlength: 72;"

	msgSessionExpired = "Your session has expired. Please log in again."
)

type authSuccess struct {
	User        *models.User `json:"user"`
	AccessToken string       `json:"access_token"`
	ExpiresAt   string       `json:"expires_at"`
	Redirect    string       `json:"redirect"`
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

func (ct *Controller) setCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: ct.Config.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
}

// setAuthCookies sets l2_access and, when there is a new refresh token, l2_refresh. Without "remember" the
// refresh cookie is a session cookie; the server-side TTL (7 days) still bounds it.
func (ct *Controller) setAuthCookies(c *gin.Context, session *services.Session) {
	ct.setCookie(c, middleware.AccessCookie, session.Access, int(auth.AccessTTL.Seconds()))

	if session.Refresh == "" {
		return
	}

	maxAge := 0
	if session.Remember {
		maxAge = int(auth.RefreshMaxAge(true).Seconds())
	}
	ct.setCookie(c, middleware.RefreshCookie, session.Refresh, maxAge)
}

func (ct *Controller) clearAuthCookies(c *gin.Context) {
	ct.setCookie(c, middleware.AccessCookie, "", -1)
	ct.setCookie(c, middleware.RefreshCookie, "", -1)
}

func (ct *Controller) signedIn(c *gin.Context, status int, session *services.Session) {
	ct.setAuthCookies(c, session)
	jsend.Success(c, status, authSuccess{User: session.User, AccessToken: session.Access, ExpiresAt: timeString(session.ExpiresAt), Redirect: "/dashboard"})
}

// ── rate limits ────────────────────────────────────────────────────────────

func (ct *Controller) rateLimited(c *gin.Context, retry time.Duration) {
	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(retry.Seconds()))))
	jsend.FailMessage(c, http.StatusTooManyRequests, "Too many attempts. Please try again later.")
}

// limited counts a hit on key and answers 429 when it is over limit within span.
func (ct *Controller) limited(c *gin.Context, key string, limit int, span time.Duration) bool {
	if ok, retry := ct.Limits.Allow(key, limit, span); !ok {
		ct.rateLimited(c, retry)
		return true
	}

	return false
}

// allowBoth counts a hit on both keys (so neither under-counts) and reports whether both are within their limits.
func (ct *Controller) allowBoth(keyA string, limitA int, keyB string, limitB int, span time.Duration) (bool, time.Duration) {
	okA, retryA := ct.Limits.Allow(keyA, limitA, span)
	okB, retryB := ct.Limits.Allow(keyB, limitB, span)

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
func (ct *Controller) Register(c *gin.Context) {
	if ct.limited(c, "register:"+c.ClientIP(), 10, time.Hour) {
		return
	}

	var req registerRequest
	if !bindJSON(c, &req) || rejectLongPassword(c, "password", req.Password) {
		return
	}

	session, err := ct.Services.Auth.Register(c.Request.Context(), req.Name, req.Email, req.Password)
	if err != nil {
		fail(c, "register", err)
		return
	}

	ct.signedIn(c, http.StatusCreated, session)
}

type loginRequest struct {
	Email    string   `json:"email" binding:"required,email"`
	Password string   `json:"password" binding:"required"`
	Remember flexBool `json:"remember"`
}

// Login: POST /api/auth/login.
func (ct *Controller) Login(c *gin.Context) {
	var req loginRequest
	if !bindJSON(c, &req) {
		return
	}

	email, ip := services.NormalizeEmail(req.Email), c.ClientIP()
	if ok, retry := ct.allowBoth("login:"+ip+"|"+email, 5, "login-ip:"+ip, 30, time.Minute); !ok {
		ct.rateLimited(c, retry)
		return
	}

	remember := req.Remember.Value != nil && *req.Remember.Value
	session, err := ct.Services.Auth.Login(c.Request.Context(), email, req.Password, remember)
	if err != nil {
		fail(c, "login", err)
		return
	}

	ct.signedIn(c, http.StatusOK, session)
}

// Logout: POST /api/auth/logout revokes this browser's refresh-token family and clears the cookies.
func (ct *Controller) Logout(c *gin.Context) {
	if raw, err := c.Cookie(middleware.RefreshCookie); err == nil && raw != "" {
		if err := ct.Services.Auth.Logout(c.Request.Context(), raw); err != nil {
			serverError(c, "logout", err)
			return
		}
	} else if user := middleware.CurrentUser(c); user != nil && user.SessionID != nil { // a Bearer client has no cookie
		if err := ct.Services.Auth.EndSession(c.Request.Context(), user.ID, *user.SessionID); err != nil {
			serverError(c, "logout", err)
			return
		}
	}

	ct.clearAuthCookies(c)
	jsend.Success(c, http.StatusOK, gin.H{"redirect": "/"})
}

func (ct *Controller) sessionExpired(c *gin.Context) {
	ct.clearAuthCookies(c)
	jsend.FailRedirect(c, http.StatusUnauthorized, msgSessionExpired, "/login")
}

// Refresh: POST /api/auth/refresh trades the refresh cookie for a new access token (and a rotated refresh cookie).
func (ct *Controller) Refresh(c *gin.Context) {
	var body struct{}
	if !bindOptionalJSON(c, &body) {
		return
	}

	raw, err := c.Cookie(middleware.RefreshCookie)
	if err != nil || raw == "" {
		ct.sessionExpired(c)
		return
	}

	session, err := ct.Services.Auth.Refresh(c.Request.Context(), raw)
	if errors.Is(err, services.ErrInvalidRefresh) {
		ct.sessionExpired(c)
		return
	}
	if err != nil {
		serverError(c, "refresh", err)
		return
	}

	ct.setAuthCookies(c, session)
	jsend.Success(c, http.StatusOK, gin.H{"access_token": session.Access, "expires_at": timeString(session.ExpiresAt)})
}

// Me: GET /api/auth/me is public: it always answers 200, with user null for anonymous requests.
func (ct *Controller) Me(c *gin.Context) {
	jsend.Success(c, http.StatusOK, gin.H{"user": middleware.CurrentUser(c), "password_rules": passwordRules})
}

// ── forgot / reset / confirm password ──────────────────────────────────────

type forgotRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ForgotPassword: POST /api/auth/forgot-password always answers 200 so it cannot be used to discover which emails exist.
func (ct *Controller) ForgotPassword(c *gin.Context) {
	var req forgotRequest
	if !bindJSON(c, &req) {
		return
	}

	email, ip := services.NormalizeEmail(req.Email), c.ClientIP()
	if ok, retry := ct.allowBoth("forgot:"+ip+"|"+email, 3, "forgot-ip:"+ip, 10, 15*time.Minute); !ok {
		ct.rateLimited(c, retry)
		return
	}

	if err := ct.Services.Auth.ForgotPassword(c.Request.Context(), email); err != nil {
		serverError(c, "forgot password", err)
		return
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
func (ct *Controller) ResetPassword(c *gin.Context) {
	if ct.limited(c, "reset:"+c.ClientIP(), 10, 15*time.Minute) {
		return
	}

	var req resetRequest
	if !bindJSON(c, &req) || rejectLongPassword(c, "password", req.Password) {
		return
	}

	if err := ct.Services.Auth.ResetPassword(c.Request.Context(), req.Email, req.Token, req.Password); err != nil {
		fail(c, "reset password", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Your password has been reset.", "redirect": "/login"})
}

type confirmRequest struct {
	Password string `json:"password" binding:"required"`
}

// ConfirmPassword: POST /api/auth/confirm-password only verifies the password (A-27).
func (ct *Controller) ConfirmPassword(c *gin.Context) {
	if ct.limited(c, "confirm:"+strconv.FormatUint(uint64(middleware.CurrentUser(c).ID), 10), 6, time.Minute) {
		return
	}

	var req confirmRequest
	if !bindJSON(c, &req) {
		return
	}

	if err := ct.Services.Auth.ConfirmPassword(middleware.CurrentUser(c), req.Password); err != nil {
		fail(c, "confirm password", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"redirect": "/dashboard"})
}

// ── email verification ─────────────────────────────────────────────────────

// SendVerificationEmail: POST /api/auth/email/verification-notification.
func (ct *Controller) SendVerificationEmail(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if ct.limited(c, "verification:"+strconv.FormatUint(uint64(user.ID), 10), 6, time.Minute) {
		return
	}

	if user.EmailVerifiedAt != nil {
		jsend.Success(c, http.StatusOK, gin.H{"message": "Your email address is already verified.", "redirect": "/dashboard"})
		return
	}

	ct.Services.Auth.SendVerification(c.Request.Context(), user)
	jsend.Success(c, http.StatusOK, gin.H{"message": "A new verification link has been sent to your email address."})
}

// VerifyEmail: GET /api/auth/email/verify follows the signed link from the email. It replies 302 (not JSend) because a browser lands here.
func (ct *Controller) VerifyEmail(c *gin.Context) {
	failed := ct.Services.Auth.AppLink("/verify-email")

	id, errID := strconv.ParseUint(c.Query("id"), 10, 64)
	expires, errExp := strconv.ParseInt(c.Query("expires"), 10, 64)
	if errID != nil || errExp != nil {
		c.Redirect(http.StatusFound, failed)
		return
	}

	ok, err := ct.Services.Auth.VerifyEmail(c.Request.Context(), uint(id), expires, c.Query("signature"))
	if err != nil {
		serverError(c, "verify email", err)
		return
	}
	if !ok {
		c.Redirect(http.StatusFound, failed)
		return
	}

	c.Redirect(http.StatusFound, ct.Services.Auth.AppLink("/dashboard?verified=1"))
}
