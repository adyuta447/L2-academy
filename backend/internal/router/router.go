// Package router wires the HTTP routes.
package router

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/handlers"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
)

const maxJSONBody = 1 << 20 // 1 MiB

// New builds the Gin engine with every route under /api.
// Every response, including 404, 405 and panics, uses the JSend envelope.
func New(h *handlers.Handler) *gin.Engine {
	if h.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(middleware.RequestLogger(), gin.CustomRecovery(recoverJSON), middleware.SecureHeaders(), middleware.BodyLimit(maxJSONBody))

	// Entries are validated by config.Load; on failure trust no proxy rather than all.
	if err := r.SetTrustedProxies(h.Config.TrustedProxies); err != nil {
		slog.Error("trusted proxies rejected, trusting none", "error", err)
		_ = r.SetTrustedProxies(nil)
	}

	r.NoRoute(func(c *gin.Context) { jsend.FailMessage(c, http.StatusNotFound, "Not found.") })
	r.NoMethod(func(c *gin.Context) { jsend.FailMessage(c, http.StatusMethodNotAllowed, "Method not allowed.") })

	api := r.Group("/api")
	api.Use(middleware.SameOrigin(h.Config), middleware.Authenticate(h.DB, h.Auth))
	api.GET("/health", h.Health)

	api.POST("/auth/register", h.Register)
	api.POST("/auth/login", h.Login)
	api.POST("/auth/logout", h.Logout)
	api.POST("/auth/refresh", h.Refresh)
	api.GET("/auth/me", h.Me)
	api.POST("/auth/forgot-password", h.ForgotPassword)
	api.POST("/auth/reset-password", h.ResetPassword)
	api.GET("/auth/email/verify", h.VerifyEmail)
	api.GET("/files/*path", h.ServeFile)

	authed := api.Group("", middleware.RequireAuth())
	authed.POST("/auth/confirm-password", h.ConfirmPassword)
	authed.POST("/auth/email/verification-notification", h.SendVerificationEmail)

	authed.GET("/profile", h.ShowProfile)
	authed.PATCH("/profile", h.UpdateProfile)
	authed.DELETE("/profile", h.DestroyProfile)
	authed.POST("/profile/avatar", h.UploadAvatar)
	authed.DELETE("/profile/avatar", h.DeleteAvatar)
	authed.GET("/settings/security", h.ShowSecurity)
	authed.PUT("/settings/password", h.UpdatePassword)

	authed.GET("/dashboard", h.Dashboard)
	authed.GET("/learn", h.LearnIndex)
	authed.GET("/learn/:lesson", h.LearnShow)
	authed.POST("/learn/:lesson/quiz", h.LearnQuiz)

	authed.GET("/tryouts", h.TryoutIndex)
	authed.GET("/tryouts/history", h.TryoutHistory)
	authed.GET("/tryouts/:code", h.TryoutShow)
	authed.POST("/tryouts/:code/start", h.TryoutStart)
	authed.GET("/exams/:token", h.ExamShow)
	authed.POST("/exams/:token/answer", h.ExamAnswer)
	authed.POST("/exams/:token/next-section", h.ExamNextSection)
	authed.POST("/exams/:token/finish", h.ExamFinish)
	authed.POST("/exams/:token/events", h.ExamEvent)
	authed.GET("/exams/:token/stimuli/:stimulus/audio", h.ExamAudio)
	authed.GET("/results/:token", h.Result)
	authed.GET("/evaluations/:token", h.Evaluation)

	admin := authed.Group("/admin", middleware.RequireRole(models.RoleAdmin))
	admin.GET("/defaults", h.AdminDefaults)
	admin.GET("/tryouts", h.AdminTryoutIndex)
	admin.POST("/tryouts", h.AdminTryoutStore)
	admin.GET("/tryouts/:tryout", h.AdminTryoutShow)
	admin.PUT("/tryouts/:tryout", h.AdminTryoutUpdate)
	admin.DELETE("/tryouts/:tryout", h.AdminTryoutDestroy)
	admin.GET("/tryouts/:tryout/sections", h.AdminSectionIndex)
	admin.PUT("/tryouts/:tryout/sections/:section", h.AdminSectionUpdate)
	admin.GET("/tryouts/:tryout/sections/:section/stimuli", h.AdminStimulusIndex)
	admin.POST("/tryouts/:tryout/sections/:section/stimuli", h.AdminStimulusStore)
	admin.PUT("/tryouts/:tryout/sections/:section/stimuli/:stimulus", h.AdminStimulusUpdate)
	admin.DELETE("/tryouts/:tryout/sections/:section/stimuli/:stimulus", h.AdminStimulusDestroy)
	admin.POST("/tryouts/:tryout/sections/:section/stimuli/:stimulus/audio", h.AdminStimulusAudioUpload)
	admin.GET("/tryouts/:tryout/sections/:section/stimuli/:stimulus/audio", h.AdminStimulusAudio)
	admin.GET("/tryouts/:tryout/sections/:section/questions", h.AdminQuestionIndex)
	admin.POST("/tryouts/:tryout/sections/:section/questions", h.AdminQuestionStore)
	admin.PUT("/tryouts/:tryout/sections/:section/questions/:question", h.AdminQuestionUpdate)
	admin.DELETE("/tryouts/:tryout/sections/:section/questions/:question", h.AdminQuestionDestroy)
	admin.GET("/tryouts/:tryout/participants", h.AdminParticipants)
	admin.GET("/tryouts/:tryout/item-stats", h.AdminItemStats)
	admin.GET("/score-conversions", h.AdminScoreConversionIndex)
	admin.PUT("/score-conversions/:kind", h.AdminScoreConversionUpdate)

	return r
}

func recoverJSON(c *gin.Context, recovered any) {
	slog.Error("panic recovered", "request_id", middleware.RequestID(c), "panic", recovered, "path", c.Request.URL.Path, "stack", string(debug.Stack()))
	jsend.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
}
