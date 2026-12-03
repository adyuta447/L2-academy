package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
)

// PostShow: GET /api/posts/:slug returns a published article.
func (ct *Controller) PostShow(c *gin.Context) {
	post, err := ct.Services.Dashboard.Post(c.Request.Context(), c.Param("slug"))
	if err != nil {
		fail(c, "post", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"post": gin.H{
		"id": post.ID, "slug": post.Slug, "title": post.Title, "excerpt": post.Excerpt, "body": post.Body,
		"category": post.Category, "image": post.Image, "alt": post.Alt, "published_at": timeStringPtr(&post.PublishedAt),
	}})
}

func participantView(u *models.User) gin.H {
	return gin.H{"id": u.ID, "name": u.Name, "email": u.Email}
}

// AdminSummary: GET /api/admin/summary aggregates every student.
func (ct *Controller) AdminSummary(c *gin.Context) {
	overview, err := ct.Services.Dashboard.Overview(c.Request.Context())
	if err != nil {
		serverError(c, "admin summary", err)
		return
	}

	jsend.Success(c, http.StatusOK, overview)
}

// AdminUserIndex: GET /api/admin/users lists students.
func (ct *Controller) AdminUserIndex(c *gin.Context) {
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}

	users, total, err := ct.Services.Dashboard.Students(c.Request.Context(), page, perPage)
	if err != nil {
		serverError(c, "admin users", err)
		return
	}

	views := make([]gin.H, len(users))
	for i := range users {
		views[i] = participantView(&users[i])
	}

	jsend.Success(c, http.StatusOK, gin.H{"users": views, "meta": pageMeta(page, perPage, total)})
}

// AdminUserProgress: GET /api/admin/users/:user/progress is one student's summary and work.
func (ct *Controller) AdminUserProgress(c *gin.Context) {
	progress, err := ct.Services.Dashboard.Participant(c.Request.Context(), pathID(c, "user"))
	if err != nil {
		fail(c, "admin user progress", err)
		return
	}

	attempts := make([]gin.H, len(progress.PracticeAttempts))
	for i, a := range progress.PracticeAttempts {
		attempts[i] = gin.H{
			"id": a.ID, "set_id": a.SetID, "skill": a.Skill, "title": a.Title, "score": a.Score, "total": a.Total,
			"level": a.Level, "submitted_at": timeStringPtr(&a.SubmittedAt),
		}
	}
	tests := make([]gin.H, len(progress.MockTests))
	for i, m := range progress.MockTests {
		tests[i] = gin.H{
			"token": m.Token, "code": m.Code, "title": m.Title, "total_score": m.TotalScore, "cefr_level": m.CefrLevel,
			"finish_reason": m.FinishReason, "completed_at": timeStringPtr(&m.CompletedAt),
		}
	}

	progress.Summary.FeaturedPosts, progress.Summary.Admin = nil, nil

	jsend.Success(c, http.StatusOK, gin.H{
		"user": participantView(progress.User), "summary": progress.Summary, "practice_attempts": attempts, "mock_tests": tests,
	})
}
