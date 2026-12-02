package handlers

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/activity"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	msgLessonLocked   = "Finish the lessons before this one to unlock it."
	quizPassNumerator = 2 // a lesson is done when score*3 >= total*2 (A-18)
	quizPassDenom     = 3
)

var cefrLevels = []string{"A1", "A2", "B1", "B2", "C1"}

func levelIndex(level string) int { return slices.Index(cefrLevels, level) }

// paramID parses a numeric path parameter, answering 404 with notFound when it is not one.
func paramID(c *gin.Context, name, notFound string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		jsend.FailMessage(c, http.StatusNotFound, notFound)
		return 0, false
	}

	return uint(id), true
}

// lessonStatuses applies A-18. lessons must be ordered by position within each level.
//
// Levels below the working level are fully open (done/open). From the working level up, a level is
// sequential (done, then one current, the rest locked) and opens only once the level before it is
// fully done. A completed lesson always shows as done. unlocked reports, per level, whether it is open.
func lessonStatuses(lessons []models.Lesson, working int, done map[uint]bool) (statuses map[uint]string, unlocked []bool) {
	byLevel := make([][]models.Lesson, len(cefrLevels))
	for _, l := range lessons {
		if i := levelIndex(l.Level); i >= 0 {
			byLevel[i] = append(byLevel[i], l)
		}
	}

	statuses = make(map[uint]string, len(lessons))
	unlocked = make([]bool, len(cefrLevels))
	open := true

	for i, ls := range byLevel {
		if i < working {
			unlocked[i] = true
			for _, l := range ls {
				statuses[l.ID] = map[bool]string{true: "done", false: "open"}[done[l.ID]]
			}

			continue
		}

		if i > working {
			open = open && allDone(byLevel[i-1], done)
		}
		unlocked[i] = open

		hasCurrent := false
		for _, l := range ls {
			switch {
			case done[l.ID]:
				statuses[l.ID] = "done"
			case !open, hasCurrent:
				statuses[l.ID] = "locked"
			default:
				statuses[l.ID] = "current"
				hasCurrent = true
			}
		}
	}

	return statuses, unlocked
}

func allDone(ls []models.Lesson, done map[uint]bool) bool {
	for _, l := range ls {
		if !done[l.ID] {
			return false
		}
	}

	return true
}

type learnState struct {
	placement *string
	working   int
	lessons   []models.Lesson
	statuses  map[uint]string
	unlocked  []bool
}

func (s *learnState) find(id uint) *models.Lesson {
	for i := range s.lessons {
		if s.lessons[i].ID == id {
			return &s.lessons[i]
		}
	}

	return nil
}

func (h *Handler) learnState(ctx context.Context, userID uint) (*learnState, error) {
	var lessons []models.Lesson
	if err := h.DB.WithContext(ctx).Find(&lessons).Error; err != nil {
		return nil, fmt.Errorf("load lessons: %w", err)
	}
	slices.SortFunc(lessons, func(a, b models.Lesson) int {
		if d := levelIndex(a.Level) - levelIndex(b.Level); d != 0 {
			return d
		}

		return a.Position - b.Position
	})

	var completed []uint
	err := h.DB.WithContext(ctx).Model(&models.LessonProgress{}).
		Where("user_id = ? AND completed_at IS NOT NULL", userID).Pluck("lesson_id", &completed).Error
	if err != nil {
		return nil, fmt.Errorf("load progress: %w", err)
	}
	done := make(map[uint]bool, len(completed))
	for _, id := range completed {
		done[id] = true
	}

	placement, err := h.userLevel(ctx, userID)
	if err != nil {
		return nil, err
	}

	working := 0 // A-17: no placement means A1
	if placement != nil {
		working = max(levelIndex(*placement), 0)
	}

	statuses, unlocked := lessonStatuses(lessons, working, done)

	return &learnState{placement: placement, working: working, lessons: lessons, statuses: statuses, unlocked: unlocked}, nil
}

type levelSummary struct {
	Level  string `json:"level"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Locked bool   `json:"locked"`
}

type lessonSummary struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Skill   string `json:"skill"`
	Minutes int    `json:"minutes"`
	Status  string `json:"status"`
}

// LearnIndex: GET /api/learn?level=B1 lists the levels and the lessons of one level.
func (h *Handler) LearnIndex(c *gin.Context) {
	st, err := h.learnState(c.Request.Context(), middleware.CurrentUser(c).ID)
	if err != nil {
		serverError(c, "learn index", err)
		return
	}

	level := cefrLevels[st.working]
	if requested := c.Query("level"); levelIndex(requested) >= 0 {
		level = requested
	}

	levels := make([]levelSummary, len(cefrLevels))
	for i, name := range cefrLevels {
		levels[i] = levelSummary{Level: name, Locked: !st.unlocked[i]}
	}
	lessons := []lessonSummary{}

	for _, l := range st.lessons {
		i := levelIndex(l.Level)
		if i < 0 {
			continue
		}
		levels[i].Total++
		if st.statuses[l.ID] == "done" {
			levels[i].Done++
		}
		if l.Level == level {
			lessons = append(lessons, lessonSummary{ID: l.ID, Title: l.Title, Skill: l.Skill, Minutes: l.Minutes, Status: st.statuses[l.ID]})
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{"placement": st.placement, "level": level, "levels": levels, "lessons": lessons})
}

type quizQuestionView struct {
	ID      uint     `json:"id"`
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
}

// openLesson loads the lesson and answers 404 or 403 itself, returning nil in those cases.
func (h *Handler) openLesson(c *gin.Context, st *learnState) *models.Lesson {
	id, ok := paramID(c, "lesson", "Lesson not found.")
	if !ok {
		return nil
	}

	lesson := st.find(id)
	if lesson == nil {
		jsend.FailMessage(c, http.StatusNotFound, "Lesson not found.")
		return nil
	}

	if st.statuses[id] == "locked" {
		jsend.FailRedirect(c, http.StatusForbidden, msgLessonLocked, "/learn?level="+lesson.Level)
		return nil
	}

	return lesson
}

// LearnShow: GET /api/learn/:lesson returns the lesson (without quiz answers) and records the visit.
func (h *Handler) LearnShow(c *gin.Context) {
	ctx, user := c.Request.Context(), middleware.CurrentUser(c)

	st, err := h.learnState(ctx, user.ID)
	if err != nil {
		serverError(c, "learn show: state", err)
		return
	}

	lesson := h.openLesson(c, st)
	if lesson == nil {
		return
	}

	now := h.Auth.Now()
	err = h.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "lesson_id"}},
		DoUpdates: clause.Assignments(map[string]any{"last_viewed_at": now, "updated_at": now}),
	}).Create(&models.LessonProgress{UserID: user.ID, LessonID: lesson.ID, LastViewedAt: &now, UpdatedAt: now}).Error
	if err != nil {
		serverError(c, "learn show: record visit", err)
		return
	}

	var questions []models.LessonQuizQuestion
	if err := h.DB.WithContext(ctx).Where("lesson_id = ?", lesson.ID).Order("position").Find(&questions).Error; err != nil {
		serverError(c, "learn show: quiz", err)
		return
	}
	quiz := make([]quizQuestionView, len(questions))
	for i, q := range questions {
		quiz[i] = quizQuestionView{ID: q.ID, Prompt: q.Prompt, Options: q.Options}
	}

	total, nextID := 0, (*uint)(nil)
	for i, l := range st.lessons {
		if l.Level != lesson.Level {
			continue
		}
		total++
		if l.Position == lesson.Position+1 {
			nextID = &st.lessons[i].ID
		}
	}

	sections := lesson.Sections
	if sections == nil {
		sections = []models.LessonSection{}
	}

	jsend.Success(c, http.StatusOK, gin.H{
		"id": lesson.ID, "title": lesson.Title, "level": lesson.Level, "skill": lesson.Skill, "minutes": lesson.Minutes,
		"position": lesson.Position, "total": total, "intro": lesson.Intro, "audio": lesson.Audio,
		"sections": sections, "quiz": quiz, "done": st.statuses[lesson.ID] == "done", "next_id": nextID,
	})
}

type quizRequest struct {
	Answers map[string]int `json:"answers" binding:"required"`
}

// LearnQuiz: POST /api/learn/:lesson/quiz grades the quiz, records progress and the day's activity.
func (h *Handler) LearnQuiz(c *gin.Context) {
	var req quizRequest
	if !bindJSON(c, &req) {
		return
	}

	ctx, user := c.Request.Context(), middleware.CurrentUser(c)

	st, err := h.learnState(ctx, user.ID)
	if err != nil {
		serverError(c, "learn quiz: state", err)
		return
	}

	lesson := h.openLesson(c, st)
	if lesson == nil {
		return
	}

	var questions []models.LessonQuizQuestion
	if err := h.DB.WithContext(ctx).Where("lesson_id = ?", lesson.ID).Order("position").Find(&questions).Error; err != nil {
		serverError(c, "learn quiz: questions", err)
		return
	}

	score := 0
	results := make([]gin.H, len(questions))
	for i, q := range questions {
		picked, answered := req.Answers[strconv.FormatUint(uint64(q.ID), 10)]
		if !answered {
			jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"answers": "Answer every question."})
			return
		}
		if picked < 0 || picked >= len(q.Options) {
			jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"answers": "The answers are invalid."})
			return
		}

		if picked == q.CorrectIndex {
			score++
		}
		results[i] = gin.H{"question_id": q.ID, "correct": q.CorrectIndex}
	}

	now := h.Auth.Now()
	var completedAt *time.Time
	if score*quizPassDenom >= len(questions)*quizPassNumerator {
		completedAt = &now
	}

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO lesson_progress (user_id, lesson_id, last_viewed_at, quiz_attempts, best_score, completed_at, updated_at)
			VALUES (?, ?, ?, 1, ?, ?, ?)
			ON CONFLICT (user_id, lesson_id) DO UPDATE SET
				quiz_attempts  = lesson_progress.quiz_attempts + 1,
				best_score     = GREATEST(lesson_progress.best_score, EXCLUDED.best_score),
				completed_at   = COALESCE(lesson_progress.completed_at, EXCLUDED.completed_at),
				last_viewed_at = COALESCE(lesson_progress.last_viewed_at, EXCLUDED.last_viewed_at),
				updated_at     = EXCLUDED.updated_at`,
			user.ID, lesson.ID, now, score, completedAt, now).Error; err != nil {
			return fmt.Errorf("save progress: %w", err)
		}

		return activity.Record(tx, user.ID, now, h.Config.Location)
	})
	if err != nil {
		serverError(c, "learn quiz: save", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"score": score, "total": len(questions), "answers": results})
}
