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
	r.Use(middleware.RequestLogger(), gin.CustomRecovery(recoverJSON), middleware.SecureHeaders(), middleware.CORS(ct.Config), middleware.BodyLimit(maxJSONBody))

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

	// Catalogues are open to every signed-in user; the content behind them needs a running grant.
	materials := authed.Group("", middleware.RequireFeature(ct.Services.Access, models.FeatureMaterials))
	mockTests := authed.Group("", middleware.RequireFeature(ct.Services.Access, models.FeatureMockTest))
	practice := authed.Group("", middleware.RequireFeature(ct.Services.Access, models.FeaturePractice))

	authed.GET("/pretest", ct.PretestShow) // placement is free for every account
	authed.GET("/pretest/audio", ct.PretestAudio)
	authed.POST("/pretest/attempts", ct.PretestSubmit)
	authed.GET("/practice", ct.PracticeIndex)
	practice.GET("/practice/:set", ct.PracticeShow)
	practice.GET("/practice/:set/audio", ct.PracticeAudio)
	practice.GET("/practice/:set/export", ct.PracticeExport)
	practice.POST("/practice/:set/attempts", ct.PracticeSubmit)
	practice.GET("/practice-attempts/:attempt", ct.PracticeResult)

	authed.GET("/dashboard", ct.Dashboard)
	authed.GET("/posts/:slug", ct.PostShow)
	authed.GET("/learn", ct.LearnIndex)
	materials.GET("/learn/:lesson", ct.LearnShow)
	materials.GET("/learn/:lesson/video", ct.LearnVideo)
	materials.POST("/learn/:lesson/progress", ct.LearnProgress)
	materials.GET("/learn/:lesson/quiz", ct.LearnQuiz)
	materials.POST("/learn/:lesson/quiz/:question", ct.LearnAnswer)

	authed.GET("/tryouts", ct.TryoutIndex)
	authed.GET("/tryouts/history", ct.TryoutHistory)
	authed.GET("/tryouts/:code", ct.TryoutShow)
	mockTests.POST("/tryouts/:code/start", ct.TryoutStart)
	mockTests.GET("/tryout_toefl_itp/:token", ct.TryoutToeflItpShow)
	mockTests.POST("/tryout_toefl_itp/:token/answer", ct.TryoutToeflItpAnswer)
	mockTests.POST("/tryout_toefl_itp/:token/next-section", ct.TryoutToeflItpNextSection)
	mockTests.POST("/tryout_toefl_itp/:token/finish", ct.TryoutToeflItpFinish)
	mockTests.POST("/tryout_toefl_itp/:token/events", ct.TryoutToeflItpEvent)
	mockTests.GET("/tryout_toefl_itp/:token/stimuli/:stimulus/audio", ct.TryoutToeflItpAudio)
	mockTests.GET("/tryout_toefl_itp/:token/export", ct.TryoutToeflItpExport)
	authed.GET("/results/:token", ct.Result) // one's own scores stay readable after access ends
	mockTests.GET("/evaluations/:token", ct.Evaluation)

	admin := authed.Group("/admin", middleware.RequireRole(models.RoleAdmin))
	admin.GET("/defaults", ct.AdminDefaults)
	admin.GET("/practice-sets", ct.AdminPracticeIndex)
	admin.POST("/practice-sets", ct.AdminPracticeStore)
	admin.GET("/practice-sets/:set", ct.AdminPracticeShow)
	admin.PUT("/practice-sets/:set", ct.AdminPracticeUpdate)
	admin.DELETE("/practice-sets/:set", ct.AdminPracticeDestroy)
	admin.PUT("/practice-sets/:set/questions", ct.AdminPracticeQuestions)
	admin.GET("/practice-sets/:set/audio", ct.AdminPracticeAudio)
	admin.POST("/practice-sets/:set/audio", ct.AdminPracticeAudioUpload)
	admin.POST("/practice-sets/:set/duplicate", ct.AdminPracticeDuplicate)
	admin.GET("/materials", ct.AdminMaterialIndex)
	admin.POST("/materials", ct.AdminMaterialStore)
	admin.GET("/materials/:lesson", ct.AdminMaterialShow)
	admin.PUT("/materials/:lesson", ct.AdminMaterialUpdate)
	admin.DELETE("/materials/:lesson", ct.AdminMaterialDestroy)
	admin.PUT("/materials/:lesson/quiz", ct.AdminMaterialQuiz)
	admin.POST("/materials/:lesson/video", ct.AdminMaterialVideoUpload)
	admin.GET("/materials/:lesson/video", ct.AdminMaterialVideo)
	admin.GET("/summary", ct.AdminSummary)
	admin.GET("/users", ct.AdminUserIndex)
	admin.GET("/users/:user/progress", ct.AdminUserProgress)
	admin.GET("/users/:user/access-grants", ct.AdminGrantIndex)
	admin.POST("/users/:user/access-grants", ct.AdminGrantStore)
	admin.DELETE("/users/:user/access-grants/:grant", ct.AdminGrantDestroy)
	admin.GET("/tryouts", ct.AdminTryoutIndex)
	admin.POST("/tryouts", ct.AdminTryoutStore)
	admin.GET("/tryouts/:tryout", ct.AdminTryoutShow)
	admin.PUT("/tryouts/:tryout", ct.AdminTryoutUpdate)
	admin.DELETE("/tryouts/:tryout", ct.AdminTryoutDestroy)
	admin.POST("/tryouts/:tryout/duplicate", ct.AdminTryoutDuplicate)
	admin.PUT("/tryouts/:tryout/section-order", ct.AdminSectionOrder)
	admin.GET("/tryouts/:tryout/participants/:token/events", ct.AdminAttemptEvents)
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
