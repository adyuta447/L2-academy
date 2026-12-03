// Package router wires the HTTP routes.
package router

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/controllers"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
)

const maxJSONBody = 1 << 20 // 1 MiB

// New builds the Gin engine with every route under /api.
// Every response, including 404, 405 and panics, uses the JSend envelope.
func New(ct *controllers.Controller) *gin.Engine {
	if ct.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.Use(middleware.RequestLogger(), gin.CustomRecovery(recoverJSON), middleware.SecureHeaders(), middleware.BodyLimit(maxJSONBody))

	// Entries are validated by config.Load; on failure trust no proxy rather than all.
	if err := r.SetTrustedProxies(ct.Config.TrustedProxies); err != nil {
		slog.Error("trusted proxies rejected, trusting none", "error", err)
		_ = r.SetTrustedProxies(nil)
	}

	r.NoRoute(func(c *gin.Context) { jsend.FailMessage(c, http.StatusNotFound, "Not found.") })
	r.NoMethod(func(c *gin.Context) { jsend.FailMessage(c, http.StatusMethodNotAllowed, "Method not allowed.") })

	api := r.Group("/api")
	api.Use(middleware.SameOrigin(ct.Config), middleware.Authenticate(ct.Services.Auth))
	api.GET("/health", ct.Health)

	api.POST("/auth/register", ct.Register)
	api.POST("/auth/login", ct.Login)
	api.POST("/auth/logout", ct.Logout)
	api.POST("/auth/refresh", ct.Refresh)
	api.GET("/auth/me", ct.Me)
	api.POST("/auth/forgot-password", ct.ForgotPassword)
	api.POST("/auth/reset-password", ct.ResetPassword)
	api.GET("/auth/email/verify", ct.VerifyEmail)
	api.GET("/files/*path", ct.ServeFile)

	authed := api.Group("", middleware.RequireAuth())
	authed.POST("/auth/confirm-password", ct.ConfirmPassword)
	authed.POST("/auth/email/verification-notification", ct.SendVerificationEmail)

	authed.GET("/profile", ct.ShowProfile)
	authed.PATCH("/profile", ct.UpdateProfile)
	authed.DELETE("/profile", ct.DestroyProfile)
	authed.POST("/profile/avatar", ct.UploadAvatar)
	authed.DELETE("/profile/avatar", ct.DeleteAvatar)
	authed.GET("/settings/security", ct.ShowSecurity)
	authed.PUT("/settings/password", ct.UpdatePassword)

	authed.GET("/dashboard", ct.Dashboard)
	authed.GET("/learn", ct.LearnIndex)
	authed.GET("/learn/:lesson", ct.LearnShow)
	authed.POST("/learn/:lesson/quiz", ct.LearnQuiz)

	authed.GET("/tryouts", ct.TryoutIndex)
	authed.GET("/tryouts/history", ct.TryoutHistory)
	authed.GET("/tryouts/:code", ct.TryoutShow)
	authed.POST("/tryouts/:code/start", ct.TryoutStart)
	authed.GET("/tryout_toefl_itp/:token", ct.TryoutToeflItpShow)
	authed.POST("/tryout_toefl_itp/:token/answer", ct.TryoutToeflItpAnswer)
	authed.POST("/tryout_toefl_itp/:token/next-section", ct.TryoutToeflItpNextSection)
	authed.POST("/tryout_toefl_itp/:token/finish", ct.TryoutToeflItpFinish)
	authed.POST("/tryout_toefl_itp/:token/events", ct.TryoutToeflItpEvent)
	authed.GET("/tryout_toefl_itp/:token/stimuli/:stimulus/audio", ct.TryoutToeflItpAudio)
	authed.GET("/results/:token", ct.Result)
	authed.GET("/evaluations/:token", ct.Evaluation)

	admin := authed.Group("/admin", middleware.RequireRole(models.RoleAdmin))
	admin.GET("/defaults", ct.AdminDefaults)
	admin.GET("/tryouts", ct.AdminTryoutIndex)
	admin.POST("/tryouts", ct.AdminTryoutStore)
	admin.GET("/tryouts/:tryout", ct.AdminTryoutShow)
	admin.PUT("/tryouts/:tryout", ct.AdminTryoutUpdate)
	admin.DELETE("/tryouts/:tryout", ct.AdminTryoutDestroy)
	admin.GET("/tryouts/:tryout/sections", ct.AdminSectionIndex)
	admin.PUT("/tryouts/:tryout/sections/:section", ct.AdminSectionUpdate)
	admin.GET("/tryouts/:tryout/sections/:section/stimuli", ct.AdminStimulusIndex)
	admin.POST("/tryouts/:tryout/sections/:section/stimuli", ct.AdminStimulusStore)
	admin.PUT("/tryouts/:tryout/sections/:section/stimuli/:stimulus", ct.AdminStimulusUpdate)
	admin.DELETE("/tryouts/:tryout/sections/:section/stimuli/:stimulus", ct.AdminStimulusDestroy)
	admin.POST("/tryouts/:tryout/sections/:section/stimuli/:stimulus/audio", ct.AdminStimulusAudioUpload)
	admin.GET("/tryouts/:tryout/sections/:section/stimuli/:stimulus/audio", ct.AdminStimulusAudio)
	admin.GET("/tryouts/:tryout/sections/:section/questions", ct.AdminQuestionIndex)
	admin.POST("/tryouts/:tryout/sections/:section/questions", ct.AdminQuestionStore)
	admin.PUT("/tryouts/:tryout/sections/:section/questions/:question", ct.AdminQuestionUpdate)
	admin.DELETE("/tryouts/:tryout/sections/:section/questions/:question", ct.AdminQuestionDestroy)
	admin.GET("/tryouts/:tryout/participants", ct.AdminParticipants)
	admin.GET("/tryouts/:tryout/item-stats", ct.AdminItemStats)
	admin.GET("/score-conversions", ct.AdminScoreConversionIndex)
	admin.PUT("/score-conversions/:kind", ct.AdminScoreConversionUpdate)

	return r
}

func recoverJSON(c *gin.Context, recovered any) {
	slog.Error("panic recovered", "request_id", middleware.RequestID(c), "panic", recovered, "path", c.Request.URL.Path, "stack", string(debug.Stack()))
	jsend.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
}
