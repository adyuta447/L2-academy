package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

const (
	activityDays        = 140 // days shown on the activity heatmap
	activeLearnerWindow = 30  // days of activity that make a learner "active" for the admin summary
	featuredPosts       = 3
)

// DashboardService assembles the landing page after login.
type DashboardService struct {
	Store    *repositories.Store
	Now      func() time.Time
	Location *time.Location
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
	days := activeDates(counts)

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

// activeDates lists every day with learning activity, oldest first.
func activeDates(counts map[string]int) []string {
	days := make([]string, 0, len(counts))
	for d, n := range counts {
		if n > 0 {
			days = append(days, d)
		}
	}
	slices.Sort(days) // ISO dates sort chronologically

	return days
}

// activityWindow returns the per-day counts of the last n days ending today, oldest first.
func activityWindow(counts map[string]int, today time.Time, n int) []int {
	out := make([]int, n)
	for i := range n {
		out[i] = counts[today.AddDate(0, 0, i-(n-1)).Format(time.DateOnly)]
	}

	return out
}

// Dashboard is the whole page.
type Dashboard struct {
	Level        *string `json:"level"` // null until the placement test is taken; "A1" is a result
	PretestTaken bool    `json:"pretest_taken"`
	Progress     struct {
		MaterialsDone  int64 `json:"materials_done"`
		MaterialsTotal int64 `json:"materials_total"`
		PracticesDone  int64 `json:"practices_done"`
		PracticesTotal int64 `json:"practices_total"`
		MockTestsDone  int64 `json:"mock_tests_done"`
	} `json:"progress"`
	Streak struct {
		Current     int      `json:"current"`
		Longest     int      `json:"longest"`
		Activity    []int    `json:"activity"`
		ActiveDates []string `json:"active_dates"` // in the product's time zone, oldest first
	} `json:"streak"`
	Access        *Access        `json:"access"`
	LastActivity  *LastActivity  `json:"last_activity"`
	FeaturedPosts []FeaturedPost `json:"featured_posts"`
	Admin         *AdminSummary  `json:"admin"` // null for students
}

// LastActivity is the material the user opened most recently, finished or not.
type LastActivity struct {
	Kind     string `json:"kind"`
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Skill    string `json:"skill"`
	Level    string `json:"level"`
	OpenedAt string `json:"opened_at"`
}

// FeaturedPost is a post card.
type FeaturedPost struct {
	ID       uint   `json:"id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Excerpt  string `json:"excerpt"`
	Category string `json:"category"`
	Image    string `json:"image"`
	Alt      string `json:"alt"`
}

// AdminSummary is the extra block admins see.
type AdminSummary struct {
	Materials      int64 `json:"materials"`
	PracticeSets   int64 `json:"practice_sets"`
	MockTests      int64 `json:"mock_tests"`
	ActiveLearners int64 `json:"active_learners"`
}

// Show builds the dashboard for user.
func (s *DashboardService) Show(ctx context.Context, user *models.User) (*Dashboard, error) {
	out := &Dashboard{}
	var err error

	if out.Level, err = placement(ctx, s.Store, user.ID); err != nil {
		return nil, fmt.Errorf("level: %w", err)
	}
	out.PretestTaken = out.Level != nil

	p := &out.Progress
	if p.MockTestsDone, err = s.Store.TryoutToeflItp.CountCompletedByUser(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("mock tests done: %w", err)
	}
	if p.MaterialsDone, err = s.Store.Learn.ProgressCounts(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("progress: %w", err)
	}
	if p.MaterialsTotal, err = s.Store.Learn.Totals(ctx); err != nil {
		return nil, fmt.Errorf("totals: %w", err)
	}
	var practicesLeft int64
	if p.PracticesDone, practicesLeft, p.PracticesTotal, err = s.Store.Practice.PracticeProgress(ctx, user.ID); err != nil {
		return nil, fmt.Errorf("practice progress: %w", err)
	}

	counts, err := s.Store.Activity.Days(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("activity: %w", err)
	}
	today := localDate(s.Now(), s.Location)
	out.Streak.Current, out.Streak.Longest = currentStreak(counts, today), longestStreak(counts)
	out.Streak.Activity = activityWindow(counts, today, activityDays)
	out.Streak.ActiveDates = activeDates(counts)

	if out.Access, err = access(ctx, s.Store, user.ID, s.Now(), s.Location); err != nil {
		return nil, fmt.Errorf("access: %w", err)
	}
	if a := out.Access; a != nil {
		// What is left inside the plan: null when no running grant covers that kind of content.
		if _, ok := a.Coverage[models.FeatureMaterials]; ok {
			left := p.MaterialsTotal - p.MaterialsDone
			a.MaterialsRemaining = &left
		}
		if _, ok := a.Coverage[models.FeaturePractice]; ok {
			a.PracticesRemaining = &practicesLeft
		}
	}

	lesson, err := s.Store.Learn.LastViewedLesson(ctx, user.ID)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
	case err != nil:
		return nil, fmt.Errorf("last activity: %w", err)
	default:
		out.LastActivity = &LastActivity{
			Kind: "material", ID: lesson.ID, Title: lesson.Title, Skill: lesson.Skill, Level: lesson.Level, OpenedAt: formatTime(lesson.LastViewedAt),
		}
	}

	posts, err := s.Store.Learn.FeaturedPosts(ctx, s.Now(), featuredPosts)
	if err != nil {
		return nil, fmt.Errorf("posts: %w", err)
	}
	out.FeaturedPosts = make([]FeaturedPost, len(posts))
	for i, post := range posts {
		out.FeaturedPosts[i] = FeaturedPost{ID: post.ID, Slug: post.Slug, Title: post.Title, Excerpt: post.Excerpt, Category: post.Category, Image: post.Image, Alt: post.Alt}
	}

	if user.IsAdmin() {
		if out.Admin, err = s.adminSummary(ctx, p.MaterialsTotal, p.PracticesTotal, today); err != nil {
			return nil, fmt.Errorf("admin summary: %w", err)
		}
	}

	return out, nil
}

func (s *DashboardService) adminSummary(ctx context.Context, lessons, practiceSets int64, today time.Time) (*AdminSummary, error) {
	active, err := s.Store.Activity.CountActive(ctx, models.RoleUser, today.AddDate(0, 0, -activeLearnerWindow).Format(time.DateOnly))
	if err != nil {
		return nil, fmt.Errorf("count active learners: %w", err)
	}

	tests, err := s.Store.Tryouts.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("count tryouts: %w", err)
	}

	return &AdminSummary{Materials: lessons, PracticeSets: practiceSets, MockTests: tests, ActiveLearners: active}, nil
}
