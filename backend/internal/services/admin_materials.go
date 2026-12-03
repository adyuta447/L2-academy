package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// MaterialInput is a video material as an admin edits it.
type MaterialInput struct {
	Skill, Level string
	Position     int
	Title        string
	Intro        string
	Minutes      int // 0 derives it from the video length
	Published    bool
}

// MaterialQuestion is one quiz question with its key and discussion.
type MaterialQuestion struct {
	Prompt       string
	Options      []string
	CorrectIndex int
	Explanation  string
}

// Material returns a draft or published material.
func (s *AdminService) Material(ctx context.Context, id uint) (*models.Lesson, []models.LessonQuizQuestion, error) {
	lesson, err := s.Store.Learn.Lesson(ctx, id)
	if err != nil {
		return nil, nil, notFound(err, msgLessonNotFound)
	}
	questions, err := s.Store.Learn.Quiz(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("quiz: %w", err)
	}

	return lesson, questions, nil
}

// Materials lists drafts and published materials in learning order.
func (s *AdminService) Materials(ctx context.Context, skill, level string) ([]models.Lesson, error) {
	lessons, err := s.Store.Learn.FilterLessons(ctx, skill, level)
	if err != nil {
		return nil, fmt.Errorf("list materials: %w", err)
	}
	sortLessons(lessons)

	return lessons, nil
}

// completeQuestion reports whether a stored question can be asked and discussed.
func completeQuestion(q models.LessonQuizQuestion) bool {
	return strings.TrimSpace(q.Prompt) != "" && strings.TrimSpace(q.Explanation) != "" &&
		len(q.Options) >= 2 && q.CorrectIndex >= 0 && q.CorrectIndex < len(q.Options) &&
		!slices.ContainsFunc(q.Options, func(o string) bool { return strings.TrimSpace(o) == "" })
}

func publishable(lesson *models.Lesson, questions []models.LessonQuizQuestion) error {
	switch {
	case lesson.VideoPath == nil || lesson.VideoSeconds == nil:
		return invalid("published", "Upload the video before publishing.")
	case len(questions) != quizQuestions || slices.ContainsFunc(questions, func(q models.LessonQuizQuestion) bool { return !completeQuestion(q) }):
		return invalid("published", "A material needs exactly three complete quiz questions, each with a key and explanation.")
	}

	return nil
}

// SaveMaterial creates a material (id 0) or updates it. A new material is always a draft.
func (s *AdminService) SaveMaterial(ctx context.Context, id uint, in MaterialInput) (*models.Lesson, error) {
	lesson := &models.Lesson{Sections: []models.LessonSection{}}
	var questions []models.LessonQuizQuestion
	if id != 0 {
		var err error
		if lesson, questions, err = s.Material(ctx, id); err != nil {
			return nil, err
		}
	}

	problems := ValidationError{}
	if !slices.Contains(models.MaterialSkills, in.Skill) {
		problems["skill"] = "The skill must be listening, reading or writing."
	}
	if levelIndex(in.Level) < 0 {
		problems["level"] = "The level must be A1, A2, B1, B2 or C1."
	}
	if in.Position < 1 || in.Position > 1000 {
		problems["position"] = "The position must be between 1 and 1000."
	}
	if strings.TrimSpace(in.Title) == "" {
		problems["title"] = "The title field is required."
	}
	if len(problems) > 0 {
		return nil, problems
	}

	lesson.Skill, lesson.Level, lesson.Position = in.Skill, in.Level, in.Position
	lesson.Title, lesson.Intro = strings.TrimSpace(in.Title), strings.TrimSpace(in.Intro)
	switch {
	case in.Minutes > 0:
		lesson.Minutes = in.Minutes
	case lesson.VideoSeconds != nil:
		lesson.Minutes = (*lesson.VideoSeconds + 59) / 60
	case lesson.Minutes == 0:
		lesson.Minutes = 1
	}

	if in.Published && id == 0 {
		return nil, invalid("published", "Save the draft, add the video and the quiz, then publish.")
	}
	lesson.Published = in.Published
	if in.Published {
		if err := publishable(lesson, questions); err != nil {
			return nil, err
		}
	}

	err := s.Store.Learn.SaveLesson(ctx, lesson)
	if errors.Is(err, repositories.ErrDuplicate) {
		return nil, invalid("position", "That position is already used for this skill and level.")
	}
	if err != nil {
		return nil, fmt.Errorf("save material: %w", err)
	}

	return lesson, nil
}

// ReplaceQuiz sets the three questions of a material.
func (s *AdminService) ReplaceQuiz(ctx context.Context, id uint, in []MaterialQuestion) ([]models.LessonQuizQuestion, error) {
	if _, _, err := s.Material(ctx, id); err != nil {
		return nil, err
	}
	if len(in) != quizQuestions {
		return nil, invalid("questions", "The quiz must have exactly three questions.")
	}

	rows := make([]models.LessonQuizQuestion, len(in))
	for i, q := range in {
		rows[i] = models.LessonQuizQuestion{
			LessonID: id, Position: i + 1, Prompt: strings.TrimSpace(q.Prompt), Options: q.Options,
			CorrectIndex: q.CorrectIndex, Explanation: strings.TrimSpace(q.Explanation),
		}
		if !completeQuestion(rows[i]) || len(q.Options) > 6 {
			return nil, invalid("questions."+strconv.Itoa(i), "Each question needs a prompt, 2 to 6 options, a correct index and an explanation.")
		}
	}

	err := s.Store.Transaction(ctx, func(tx *repositories.Store) error { return tx.Learn.ReplaceQuiz(ctx, id, rows) })
	if err != nil {
		return nil, fmt.Errorf("replace quiz: %w", err)
	}

	return s.Store.Learn.Quiz(ctx, id)
}

// ReplaceVideo stores a new video for the material. The previous file is deleted when nothing else uses it.
func (s *AdminService) ReplaceVideo(ctx context.Context, id uint, ext string, seconds int, video io.Reader) (*models.Lesson, error) {
	lesson, _, err := s.Material(ctx, id)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("video/lesson-%d-%s.%s", lesson.ID, strings.ToLower(rand.Text()), ext)
	if err := s.Storage.Put(key, video); err != nil {
		return nil, fmt.Errorf("store video: %w", err)
	}

	old := lesson.VideoPath
	lesson.VideoPath, lesson.VideoSeconds = &key, &seconds
	lesson.Minutes = (seconds + 59) / 60
	if err := s.Store.Learn.SaveLesson(ctx, lesson); err != nil {
		s.releaseVideo(ctx, key)

		return nil, fmt.Errorf("save material: %w", err)
	}
	if old != nil {
		s.releaseVideo(ctx, *old)
	}

	return lesson, nil
}

// releaseVideo deletes a file no material points at any more. A failure leaves an orphan and is only logged.
func (s *AdminService) releaseVideo(ctx context.Context, key string) {
	used, err := s.Store.Learn.VideoInUse(ctx, key)
	if err == nil && !used {
		err = s.Storage.Delete(key)
	}
	if err != nil {
		slog.Warn("release video", "key", key, "error", err)
	}
}

// DeleteMaterial removes a material nobody has opened; a used one can only be unpublished.
func (s *AdminService) DeleteMaterial(ctx context.Context, id uint) error {
	lesson, _, err := s.Material(ctx, id)
	if err != nil {
		return err
	}
	used, err := s.Store.Learn.HasProgress(ctx, id)
	if err != nil {
		return fmt.Errorf("check progress: %w", err)
	}
	if used {
		return &ConflictError{Message: "Students have already opened this material. Unpublish it instead."}
	}

	if err := s.Store.Learn.DeleteLesson(ctx, id); err != nil {
		return fmt.Errorf("delete material: %w", err)
	}
	if lesson.VideoPath != nil {
		s.releaseVideo(ctx, *lesson.VideoPath)
	}

	return nil
}
