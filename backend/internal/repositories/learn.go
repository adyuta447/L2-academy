package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LearnRepository reads lessons, quizzes and dashboard posts, and stores a user's progress.
type LearnRepository struct{ db *gorm.DB }

// Lessons returns every lesson, in no particular order.
func (r LearnRepository) Lessons(ctx context.Context) ([]models.Lesson, error) {
	var lessons []models.Lesson
	err := r.db.WithContext(ctx).Find(&lessons).Error

	return lessons, err
}

// CompletedLessonIDs lists the lessons whose quiz the user has passed.
func (r LearnRepository) CompletedLessonIDs(ctx context.Context, userID uint) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Model(&models.LessonProgress{}).
		Where("user_id = ? AND completed_at IS NOT NULL", userID).Pluck("lesson_id", &ids).Error

	return ids, err
}

// RecordVisit notes that the user opened the lesson.
func (r LearnRepository) RecordVisit(ctx context.Context, userID, lessonID uint, at time.Time) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "lesson_id"}},
		DoUpdates: clause.Assignments(map[string]any{"last_viewed_at": at, "updated_at": at}),
	}).Create(&models.LessonProgress{UserID: userID, LessonID: lessonID, LastViewedAt: &at, UpdatedAt: at}).Error
}

// Quiz returns the lesson's questions in order, including the correct answers.
func (r LearnRepository) Quiz(ctx context.Context, lessonID uint) ([]models.LessonQuizQuestion, error) {
	var questions []models.LessonQuizQuestion
	err := r.db.WithContext(ctx).Where("lesson_id = ?", lessonID).Order("position").Find(&questions).Error

	return questions, err
}

// SaveQuizAttempt counts an attempt, keeps the best score and never un-completes a lesson.
func (r LearnRepository) SaveQuizAttempt(ctx context.Context, userID, lessonID uint, score int, completedAt *time.Time, now time.Time) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO lesson_progress (user_id, lesson_id, last_viewed_at, quiz_attempts, best_score, completed_at, updated_at)
		VALUES (?, ?, ?, 1, ?, ?, ?)
		ON CONFLICT (user_id, lesson_id) DO UPDATE SET
			quiz_attempts  = lesson_progress.quiz_attempts + 1,
			best_score     = GREATEST(lesson_progress.best_score, EXCLUDED.best_score),
			completed_at   = COALESCE(lesson_progress.completed_at, EXCLUDED.completed_at),
			last_viewed_at = COALESCE(lesson_progress.last_viewed_at, EXCLUDED.last_viewed_at),
			updated_at     = EXCLUDED.updated_at`,
		userID, lessonID, now, score, completedAt, now).Error
}

// ProgressCounts counts the lessons the user finished and the quizzes they tried.
func (r LearnRepository) ProgressCounts(ctx context.Context, userID uint) (materialsDone, practicesDone int64, err error) {
	var out struct{ MaterialsDone, PracticesDone int64 }
	err = r.db.WithContext(ctx).Raw(`
		SELECT count(*) FILTER (WHERE completed_at IS NOT NULL) AS materials_done,
		       count(*) FILTER (WHERE quiz_attempts > 0)        AS practices_done
		FROM lesson_progress WHERE user_id = ?`, userID).Scan(&out).Error

	return out.MaterialsDone, out.PracticesDone, err
}

// Totals counts the lessons and the lessons that have a quiz.
func (r LearnRepository) Totals(ctx context.Context) (lessons, practiceSets int64, err error) {
	db := r.db.WithContext(ctx)
	if err := db.Model(&models.Lesson{}).Count(&lessons).Error; err != nil {
		return 0, 0, fmt.Errorf("count lessons: %w", err)
	}
	if err := db.Model(&models.LessonQuizQuestion{}).Distinct("lesson_id").Count(&practiceSets).Error; err != nil {
		return 0, 0, fmt.Errorf("count practice sets: %w", err)
	}

	return lessons, practiceSets, nil
}

// LastViewedLesson returns the lesson the user opened most recently, or ErrNotFound.
func (r LearnRepository) LastViewedLesson(ctx context.Context, userID uint) (*models.Lesson, error) {
	var lesson models.Lesson
	err := r.db.WithContext(ctx).
		Joins("JOIN lesson_progress lp ON lp.lesson_id = lessons.id").
		Where("lp.user_id = ? AND lp.last_viewed_at IS NOT NULL", userID).
		Order("lp.last_viewed_at DESC").Take(&lesson).Error
	if err != nil {
		return nil, err
	}

	return &lesson, nil
}

// FeaturedPosts returns the newest featured posts.
func (r LearnRepository) FeaturedPosts(ctx context.Context, limit int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.WithContext(ctx).Where("is_featured").Order("published_at DESC").Limit(limit).Find(&posts).Error

	return posts, err
}
