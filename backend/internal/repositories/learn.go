package repositories

import (
	"context"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LearnRepository reads lessons, quizzes and dashboard posts, and stores a user's progress.
type LearnRepository struct{ db *gorm.DB }

// PublishedLessons returns the materials students can see, in no particular order.
func (r LearnRepository) PublishedLessons(ctx context.Context) ([]models.Lesson, error) {
	var lessons []models.Lesson
	err := r.db.WithContext(ctx).Where("published").Find(&lessons).Error

	return lessons, err
}

// FilterLessons returns drafts and published materials; an empty skill or level matches all.
func (r LearnRepository) FilterLessons(ctx context.Context, skill, level string) ([]models.Lesson, error) {
	q := r.db.WithContext(ctx).Order("skill, level, position, id")
	if skill != "" {
		q = q.Where("skill = ?", skill)
	}
	if level != "" {
		q = q.Where("level = ?", level)
	}
	var lessons []models.Lesson
	err := q.Find(&lessons).Error

	return lessons, err
}

// Lesson returns ErrNotFound for an unknown id.
func (r LearnRepository) Lesson(ctx context.Context, id uint) (*models.Lesson, error) {
	var lesson models.Lesson
	if err := r.db.WithContext(ctx).Take(&lesson, id).Error; err != nil {
		return nil, err
	}

	return &lesson, nil
}

// SaveLesson inserts or rewrites a material. A taken (skill, level, position) is ErrDuplicate.
func (r LearnRepository) SaveLesson(ctx context.Context, lesson *models.Lesson) error {
	return r.db.WithContext(ctx).Save(lesson).Error
}

// DeleteLesson removes a material with its quiz.
func (r LearnRepository) DeleteLesson(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Lesson{}, id).Error
}

// HasProgress reports whether any user has opened the material.
func (r LearnRepository) HasProgress(ctx context.Context, lessonID uint) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.LessonProgress{}).Where("lesson_id = ?", lessonID).Count(&n).Error

	return n > 0, err
}

// CompletedLessonIDs lists the materials the user has finished.
func (r LearnRepository) CompletedLessonIDs(ctx context.Context, userID uint) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Model(&models.LessonProgress{}).
		Where("user_id = ? AND completed_at IS NOT NULL", userID).Pluck("lesson_id", &ids).Error

	return ids, err
}

// RecordVisit notes that the user opened the material, and when they first did.
func (r LearnRepository) RecordVisit(ctx context.Context, userID, lessonID uint, at time.Time) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "lesson_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"last_viewed_at": at, "updated_at": at,
			"video_started_at": gorm.Expr("COALESCE(lesson_progress.video_started_at, ?)", at),
		}),
	}).Create(&models.LessonProgress{UserID: userID, LessonID: lessonID, LastViewedAt: &at, VideoStartedAt: &at, UpdatedAt: at}).Error
}

// Progress returns ErrNotFound when the user never opened the material.
func (r LearnRepository) Progress(ctx context.Context, userID, lessonID uint) (*models.LessonProgress, error) {
	var row models.LessonProgress
	if err := r.db.WithContext(ctx).Where("user_id = ? AND lesson_id = ?", userID, lessonID).Take(&row).Error; err != nil {
		return nil, err
	}

	return &row, nil
}

// LockProgress is Progress holding the row until the transaction ends.
func (r LearnRepository) LockProgress(ctx context.Context, userID, lessonID uint) (*models.LessonProgress, error) {
	var row models.LessonProgress
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND lesson_id = ?", userID, lessonID).Take(&row).Error
	if err != nil {
		return nil, err
	}

	return &row, nil
}

// SaveProgress writes a progress row that already exists.
func (r LearnRepository) SaveProgress(ctx context.Context, row *models.LessonProgress) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// Quiz returns the material's questions in order, including the correct answers.
func (r LearnRepository) Quiz(ctx context.Context, lessonID uint) ([]models.LessonQuizQuestion, error) {
	var questions []models.LessonQuizQuestion
	err := r.db.WithContext(ctx).Where("lesson_id = ?", lessonID).Order("position").Find(&questions).Error

	return questions, err
}

// ReplaceQuiz rewrites the questions by position, so a question keeps its id (and the answers given to it).
func (r LearnRepository) ReplaceQuiz(ctx context.Context, lessonID uint, questions []models.LessonQuizQuestion) error {
	db := r.db.WithContext(ctx)
	if err := db.Where("lesson_id = ? AND position > ?", lessonID, len(questions)).Delete(&models.LessonQuizQuestion{}).Error; err != nil {
		return err
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "lesson_id"}, {Name: "position"}},
		DoUpdates: clause.AssignmentColumns([]string{"prompt", "options", "correct_index", "explanation"}),
	}).Create(&questions).Error
}

// Answers returns what the user answered in this material's quiz.
func (r LearnRepository) Answers(ctx context.Context, userID, lessonID uint) ([]models.LessonQuizAnswer, error) {
	var answers []models.LessonQuizAnswer
	err := r.db.WithContext(ctx).
		Joins("JOIN lesson_quiz_questions q ON q.id = lesson_quiz_answers.question_id").
		Where("lesson_quiz_answers.user_id = ? AND q.lesson_id = ?", userID, lessonID).Find(&answers).Error

	return answers, err
}

// SaveAnswer keeps the first answer to a question; a repeat writes nothing.
func (r LearnRepository) SaveAnswer(ctx context.Context, answer *models.LessonQuizAnswer) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(answer).Error
}

// ProgressCounts counts the published materials the user finished.
func (r LearnRepository) ProgressCounts(ctx context.Context, userID uint) (done int64, err error) {
	err = r.db.WithContext(ctx).Model(&models.LessonProgress{}).
		Joins("JOIN lessons l ON l.id = lesson_progress.lesson_id AND l.published").
		Where("lesson_progress.user_id = ? AND lesson_progress.completed_at IS NOT NULL", userID).Count(&done).Error

	return done, err
}

// Totals counts the published materials.
func (r LearnRepository) Totals(ctx context.Context) (lessons int64, err error) {
	err = r.db.WithContext(ctx).Model(&models.Lesson{}).Where("published").Count(&lessons).Error

	return lessons, err
}

// ViewedLesson is a lesson and when the user last opened it.
type ViewedLesson struct {
	models.Lesson
	LastViewedAt time.Time
}

// LastViewedLesson returns the lesson the user opened most recently, finished or not, or ErrNotFound.
func (r LearnRepository) LastViewedLesson(ctx context.Context, userID uint) (*ViewedLesson, error) {
	var viewed ViewedLesson
	err := r.db.WithContext(ctx).Model(&models.Lesson{}).Select("lessons.*, lp.last_viewed_at").
		Joins("JOIN lesson_progress lp ON lp.lesson_id = lessons.id").
		Where("lp.user_id = ? AND lp.last_viewed_at IS NOT NULL AND lessons.published", userID).
		Order("lp.last_viewed_at DESC").Take(&viewed).Error
	if err != nil {
		return nil, err
	}

	return &viewed, nil
}

// FeaturedPosts returns the newest featured posts already published at now.
func (r LearnRepository) FeaturedPosts(ctx context.Context, now time.Time, limit int) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.WithContext(ctx).Where("is_featured AND published_at <= ?", now).Order("published_at DESC").Limit(limit).Find(&posts).Error

	return posts, err
}

// PublishedPost returns the post with that slug if it is published at now, or ErrNotFound.
func (r LearnRepository) PublishedPost(ctx context.Context, slug string, now time.Time) (*models.Post, error) {
	var post models.Post
	if err := r.db.WithContext(ctx).Where("slug = ? AND published_at <= ?", slug, now).Take(&post).Error; err != nil {
		return nil, err
	}

	return &post, nil
}

// VideoInUse reports whether any material points at the stored video.
func (r LearnRepository) VideoInUse(ctx context.Context, key string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Lesson{}).Where("video_path = ?", key).Count(&n).Error

	return n > 0, err
}
