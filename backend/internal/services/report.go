package services

import (
	"context"
	"fmt"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// ParticipantsOverview is the aggregate over all students.
type ParticipantsOverview struct {
	repositories.Totals
	ActiveLearners int64            `json:"active_learners"`
	Levels         map[string]int64 `json:"levels"` // "untested" plus A1..C1
}

// Overview aggregates the progress of all students.
func (s *DashboardService) Overview(ctx context.Context) (*ParticipantsOverview, error) {
	totals, err := s.Store.Users.StudentTotals(ctx, s.Now())
	if err != nil {
		return nil, fmt.Errorf("totals: %w", err)
	}
	counts, err := s.Store.Users.LevelCounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("levels: %w", err)
	}
	active, err := s.Store.Activity.CountActive(ctx, models.RoleUser, localDate(s.Now(), s.Location).AddDate(0, 0, -activeLearnerWindow).Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("active learners: %w", err)
	}

	levels := map[string]int64{"untested": totals.Participants}
	for _, level := range cefrLevels {
		levels[level] = counts[level]
		levels["untested"] -= counts[level]
	}

	return &ParticipantsOverview{Totals: totals, ActiveLearners: active, Levels: levels}, nil
}

// Students lists student accounts a page at a time.
func (s *DashboardService) Students(ctx context.Context, page, perPage int) ([]models.User, int64, error) {
	return s.Store.Users.Students(ctx, perPage, (page-1)*perPage)
}

// ParticipantProgress is one student's summary with the work behind it.
type ParticipantProgress struct {
	User             *models.User
	Summary          *Dashboard
	PracticeAttempts []repositories.AttemptRow
	MockTests        []repositories.HistoryRow
}

// Participant returns one student's progress; mock tests are the latest 100.
func (s *DashboardService) Participant(ctx context.Context, userID uint) (*ParticipantProgress, error) {
	user, err := s.Store.Users.Find(ctx, userID)
	if err != nil {
		return nil, notFound(err, "User not found.")
	}

	out := &ParticipantProgress{User: user}
	if out.Summary, err = s.Show(ctx, user); err != nil {
		return nil, err
	}
	if out.PracticeAttempts, err = s.Store.Practice.Attempts(ctx, userID); err != nil {
		return nil, fmt.Errorf("practice attempts: %w", err)
	}
	if out.MockTests, err = s.Store.TryoutToeflItp.History(ctx, userID, 100, 0); err != nil {
		return nil, fmt.Errorf("mock tests: %w", err)
	}

	return out, nil
}

// Post returns a published article by its slug.
func (s *DashboardService) Post(ctx context.Context, slug string) (*models.Post, error) {
	post, err := s.Store.Learn.PublishedPost(ctx, slug, s.Now())

	return post, notFound(err, "Article not found.")
}
