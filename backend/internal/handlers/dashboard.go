package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

const (
	activityDays        = 140 // days shown on the activity heatmap
	activeLearnerWindow = 30  // days of activity that make a learner "active" for the admin summary
	featuredPosts       = 3
)

// userLevel is the user's CEFR placement: the level of their latest completed exam session (A-17).
func (h *Handler) userLevel(ctx context.Context, userID uint) (*string, error) {
	var level []string

	err := h.DB.WithContext(ctx).Raw(`
		SELECT cefr_level FROM exam_sessions
		WHERE user_id = ? AND status = 'completed' AND cefr_level IS NOT NULL
		ORDER BY completed_at DESC, id DESC LIMIT 1`, userID).Scan(&level).Error
	if err != nil {
		return nil, fmt.Errorf("load placement: %w", err)
	}
	if len(level) == 0 {
		return nil, nil
	}

	return &level[0], nil
}

// localDate returns the calendar date of t in loc as midnight UTC, so dates can be stepped with AddDate.
func localDate(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// currentStreak counts consecutive active days ending today, or ending yesterday when today has no activity yet.
func currentStreak(counts map[string]int, today time.Time) int {
	day := today
	if counts[day.Format(time.DateOnly)] == 0 {
		day = day.AddDate(0, 0, -1)
	}

	n := 0
	for counts[day.Format(time.DateOnly)] > 0 {
		n++
		day = day.AddDate(0, 0, -1)
	}

	return n
}

// longestStreak is the longest run of consecutive active days in the whole history.
func longestStreak(counts map[string]int) int {
	var days []string
	for d, n := range counts {
		if n > 0 {
			days = append(days, d)
		}
	}
	slices.Sort(days) // ISO dates sort chronologically

	best, run := 0, 0
	var prev time.Time
	for _, d := range days {
		cur, err := time.Parse(time.DateOnly, d)
		if err != nil {
			continue
		}

		if run > 0 && prev.AddDate(0, 0, 1).Equal(cur) {
			run++
		} else {
			run = 1
		}
		best, prev = max(best, run), cur
	}

	return best
}

// activityWindow returns the per-day counts of the last n days ending today, oldest first.
func activityWindow(counts map[string]int, today time.Time, n int) []int {
	out := make([]int, n)
	for i := range n {
		out[i] = counts[today.AddDate(0, 0, i-(n-1)).Format(time.DateOnly)]
	}

	return out
}

type accessView struct {
	Kind      string  `json:"kind"`
	Plan      *string `json:"plan,omitempty"`
	ClassName *string `json:"class_name,omitempty"`
	EndsAt    string  `json:"ends_at"`
}

// userAccess returns the user's latest unexpired plan or class, or nil.
func (h *Handler) userAccess(ctx context.Context, userID uint) (*accessView, error) {
	var grant models.AccessGrant

	err := h.DB.WithContext(ctx).Where("user_id = ? AND ends_at > ?", userID, h.Auth.Now()).Order("ends_at DESC").Take(&grant).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load access: %w", err)
	}

	return &accessView{Kind: grant.Kind, Plan: grant.Plan, ClassName: grant.ClassName, EndsAt: rfc3339(grant.EndsAt)}, nil
}

// Dashboard: GET /api/dashboard.
func (h *Handler) Dashboard(c *gin.Context) {
	ctx, user := c.Request.Context(), middleware.CurrentUser(c)
	db := h.DB.WithContext(ctx)
	fail := func(op string, err error) { serverError(c, "dashboard: "+op, err) }

	level, err := h.userLevel(ctx, user.ID)
	if err != nil {
		fail("level", err)
		return
	}

	var mockTestsDone int64
	if err := db.Model(&models.ExamSession{}).Where("user_id = ? AND status = 'completed'", user.ID).Count(&mockTestsDone).Error; err != nil {
		fail("mock tests done", err)
		return
	}

	var progress struct{ MaterialsDone, PracticesDone int64 }
	err = db.Raw(`
		SELECT count(*) FILTER (WHERE completed_at IS NOT NULL) AS materials_done,
		       count(*) FILTER (WHERE quiz_attempts > 0)        AS practices_done
		FROM lesson_progress WHERE user_id = ?`, user.ID).Scan(&progress).Error
	if err != nil {
		fail("progress", err)
		return
	}

	var materialsTotal, practicesTotal int64
	if err := db.Model(&models.Lesson{}).Count(&materialsTotal).Error; err != nil {
		fail("lesson count", err)
		return
	}
	if err := db.Model(&models.LessonQuizQuestion{}).Distinct("lesson_id").Count(&practicesTotal).Error; err != nil {
		fail("practice count", err)
		return
	}

	var rows []struct {
		Day   string
		Count int
	}
	if err := db.Raw(`SELECT to_char(day, 'YYYY-MM-DD') AS day, count FROM activity_days WHERE user_id = ?`, user.ID).Scan(&rows).Error; err != nil {
		fail("activity", err)
		return
	}
	counts := make(map[string]int, len(rows))
	for _, r := range rows {
		counts[r.Day] = r.Count
	}
	today := localDate(h.Auth.Now(), h.Config.Location)

	access, err := h.userAccess(ctx, user.ID)
	if err != nil {
		fail("access", err)
		return
	}

	lastActivity, err := h.lastActivity(ctx, user.ID)
	if err != nil {
		fail("last activity", err)
		return
	}

	var posts []models.Post
	if err := db.Where("is_featured").Order("published_at DESC").Limit(featuredPosts).Find(&posts).Error; err != nil {
		fail("posts", err)
		return
	}
	featured := make([]gin.H, len(posts))
	for i, p := range posts {
		featured[i] = gin.H{"slug": p.Slug, "title": p.Title, "excerpt": p.Excerpt, "category": p.Category, "image": p.Image, "alt": p.Alt}
	}

	var admin gin.H
	if user.IsAdmin() {
		if admin, err = h.adminSummary(ctx, materialsTotal, practicesTotal, today); err != nil {
			fail("admin summary", err)
			return
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{
		"level": level,
		"progress": gin.H{
			"materials_done": progress.MaterialsDone, "materials_total": materialsTotal,
			"practices_done": progress.PracticesDone, "practices_total": practicesTotal,
			"mock_tests_done": mockTestsDone,
		},
		"streak": gin.H{
			"current": currentStreak(counts, today), "longest": longestStreak(counts),
			"activity": activityWindow(counts, today, activityDays),
		},
		"access":         access,
		"last_activity":  lastActivity,
		"featured_posts": featured,
		"admin":          admin,
	})
}

// lastActivity is the lesson the user opened most recently (A-19: only lessons, no practice or mock-test routes exist yet).
func (h *Handler) lastActivity(ctx context.Context, userID uint) (gin.H, error) {
	var lesson models.Lesson

	err := h.DB.WithContext(ctx).
		Joins("JOIN lesson_progress lp ON lp.lesson_id = lessons.id").
		Where("lp.user_id = ? AND lp.last_viewed_at IS NOT NULL", userID).
		Order("lp.last_viewed_at DESC").Take(&lesson).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load last lesson: %w", err)
	}

	return gin.H{"kind": "material", "id": lesson.ID, "title": lesson.Title, "skill": lesson.Skill, "level": lesson.Level}, nil
}

func (h *Handler) adminSummary(ctx context.Context, lessons, practiceSets int64, today time.Time) (gin.H, error) {
	var active int64
	err := h.DB.WithContext(ctx).Raw(`
		SELECT count(DISTINCT a.user_id) FROM activity_days a
		JOIN users u ON u.id = a.user_id
		WHERE u.role = ? AND a.count > 0 AND a.day >= ?::date`,
		models.RoleUser, today.AddDate(0, 0, -activeLearnerWindow).Format(time.DateOnly)).Scan(&active).Error
	if err != nil {
		return nil, fmt.Errorf("count active learners: %w", err)
	}

	var tests int64
	if err := h.DB.WithContext(ctx).Model(&models.Tryout{}).Count(&tests).Error; err != nil {
		return nil, fmt.Errorf("count tryouts: %w", err)
	}

	return gin.H{"materials": lessons, "practice_sets": practiceSets, "mock_tests": tests, "active_learners": active}, nil
}
