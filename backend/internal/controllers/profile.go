package controllers

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/services"
)

const (
	maxAvatarBytes = 2 << 20  // 2 MiB
	multipartSlack = 64 << 10 // multipart framing on top of the file itself
)

// avatarTypes maps a sniffed content type to the file extension (and so the only types accepted).
var avatarTypes = map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}

// ShowProfile: GET /api/profile returns the placement level and access plan shown next to the form.
func (ct *Controller) ShowProfile(c *gin.Context) {
	level, access, err := ct.Services.Profile.Summary(c.Request.Context(), middleware.CurrentUser(c).ID)
	if err != nil {
		serverError(c, "profile", err)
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
	// CurrentPassword is only checked when the email changes: it stops a stolen session from re-pointing password resets.
	CurrentPassword string `json:"current_password"`
}

// UpdateProfile: PATCH /api/profile. A changed email becomes unverified and gets a new verification link.
func (ct *Controller) UpdateProfile(c *gin.Context) {
	var req profileRequest
	if !bindJSON(c, &req) {
		return
	}

	in := services.ProfileInput{Name: req.Name, Username: req.Username, Email: req.Email, PhoneNumber: req.PhoneNumber, Bio: req.Bio, CurrentPassword: req.CurrentPassword}
	if err := ct.Services.Profile.Update(c.Request.Context(), middleware.CurrentUser(c), in); err != nil {
		fail(c, "update profile", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Profile updated."})
}

type destroyRequest struct {
	Password string `json:"password" binding:"required"`
}

// DestroyProfile: DELETE /api/profile removes the account (rows cascade) after confirming the password.
func (ct *Controller) DestroyProfile(c *gin.Context) {
	var req destroyRequest
	if !bindJSON(c, &req) {
		return
	}

	if err := ct.Services.Profile.Delete(c.Request.Context(), middleware.CurrentUser(c), req.Password); err != nil {
		fail(c, "destroy profile", err)
		return
	}

	ct.clearAuthCookies(c)
	jsend.Success(c, http.StatusOK, gin.H{"redirect": "/"})
}

// UploadAvatar: POST /api/profile/avatar accepts a PNG, JPEG or WebP up to 2 MiB.
func (ct *Controller) UploadAvatar(c *gin.Context) {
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

	url, err := ct.Services.Profile.SetAvatar(c.Request.Context(), middleware.CurrentUser(c), ext, io.LimitReader(file, maxAvatarBytes))
	if err != nil {
		serverError(c, "upload avatar", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Photo updated.", "avatar": url})
}

// DeleteAvatar: DELETE /api/profile/avatar.
func (ct *Controller) DeleteAvatar(c *gin.Context) {
	if err := ct.Services.Profile.RemoveAvatar(c.Request.Context(), middleware.CurrentUser(c)); err != nil {
		serverError(c, "delete avatar", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Photo removed."})
}
