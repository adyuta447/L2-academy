package services

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

const (
	msgLessonLocked   = "Finish the lessons before this one to unlock it."
	quizPassNumerator = 2 // a lesson is done when score*3 >= total*2 (A-18)
	quizPassDenom     = 3
)

var cefrLevels = []string{"A1", "A2", "B1", "B2", "C1"}

func levelIndex(level string) int { return slices.Index(cefrLevels, level) }

// LearnService runs the lesson path: which lessons are open, and what a quiz is worth.
type LearnService struct {
	Store    *repositories.Store
	Now      func() time.Time
	Location *time.Location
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

func (s *LearnService) state(ctx context.Context, userID uint) (*learnState, error) {
	lessons, err := s.Store.Learn.Lessons(ctx)
	if err != nil {
		return nil, fmt.Errorf("load lessons: %w", err)
	}
	slices.SortFunc(lessons, func(a, b models.Lesson) int {
		if d := levelIndex(a.Level) - levelIndex(b.Level); d != 0 {
			return d
		}

		return a.Position - b.Position
	})

	completed, err := s.Store.Learn.CompletedLessonIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("load progress: %w", err)
	}
	done := make(map[uint]bool, len(completed))
	for _, id := range completed {
		done[id] = true
	}

	level, err := placement(ctx, s.Store, userID)
	if err != nil {
		return nil, err
	}

	working := 0 // A-17: no placement means A1
	if level != nil {
		working = max(levelIndex(*level), 0)
	}

	statuses, unlocked := lessonStatuses(lessons, working, done)

	return &learnState{placement: level, working: working, lessons: lessons, statuses: statuses, unlocked: unlocked}, nil
}

// open returns the lesson if it exists and the user may open it.
func (s *learnState) open(id uint) (*models.Lesson, error) {
	for i := range s.lessons {
		if s.lessons[i].ID != id {
			continue
		}
		if s.statuses[id] == "locked" {
			return nil, &ForbiddenError{Message: msgLessonLocked, Redirect: "/learn?level=" + s.lessons[i].Level}
		}

		return &s.lessons[i], nil
	}

	return nil, &NotFoundError{Message: "Lesson not found."}
}

// LevelSummary is one level of the path.
type LevelSummary struct {
	Level  string `json:"level"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Locked bool   `json:"locked"`
}

// LessonSummary is one lesson in a level's list.
type LessonSummary struct {
	ID      uint   `json:"id"`
	Title   string `json:"title"`
	Skill   string `json:"skill"`
	Minutes int    `json:"minutes"`
	Status  string `json:"status"`
}

// LearnIndex is the levels and the lessons of one level.
type LearnIndex struct {
	Placement *string         `json:"placement"`
	Level     string          `json:"level"`
	Levels    []LevelSummary  `json:"levels"`
	Lessons   []LessonSummary `json:"lessons"`
}

// Index lists the lessons of the requested level, or of the user's working level when requested is not one.
func (s *LearnService) Index(ctx context.Context, userID uint, requested string) (*LearnIndex, error) {
	st, err := s.state(ctx, userID)
	if err != nil {
		return nil, err
	}

	out := &LearnIndex{Placement: st.placement, Level: cefrLevels[st.working], Levels: make([]LevelSummary, len(cefrLevels)), Lessons: []LessonSummary{}}
	if levelIndex(requested) >= 0 {
		out.Level = requested
	}
	for i, name := range cefrLevels {
		out.Levels[i] = LevelSummary{Level: name, Locked: !st.unlocked[i]}
	}

	for _, l := range st.lessons {
		i := levelIndex(l.Level)
		if i < 0 {
			continue
		}
		out.Levels[i].Total++
		if st.statuses[l.ID] == "done" {
			out.Levels[i].Done++
		}
		if l.Level == out.Level {
			out.Lessons = append(out.Lessons, LessonSummary{ID: l.ID, Title: l.Title, Skill: l.Skill, Minutes: l.Minutes, Status: st.statuses[l.ID]})
		}
	}

	return out, nil
}

// QuizQuestion is a question without its correct answer.
type QuizQuestion struct {
	ID      uint     `json:"id"`
	Prompt  string   `json:"prompt"`
	Options []string `json:"options"`
}

// LessonDetail is the lesson page.
type LessonDetail struct {
	ID       uint                   `json:"id"`
	Title    string                 `json:"title"`
	Level    string                 `json:"level"`
	Skill    string                 `json:"skill"`
	Minutes  int                    `json:"minutes"`
	Position int                    `json:"position"`
	Total    int                    `json:"total"`
	Intro    string                 `json:"intro"`
	Audio    *string                `json:"audio"`
	Sections []models.LessonSection `json:"sections"`
	Quiz     []QuizQuestion         `json:"quiz"`
	Done     bool                   `json:"done"`
	NextID   *uint                  `json:"next_id"`
}

// Show returns an open lesson, without quiz answers, and records the visit.
func (s *LearnService) Show(ctx context.Context, userID, lessonID uint) (*LessonDetail, error) {
	st, err := s.state(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("state: %w", err)
	}
	lesson, err := st.open(lessonID)
	if err != nil {
		return nil, err
	}

	if err := s.Store.Learn.RecordVisit(ctx, userID, lesson.ID, s.Now()); err != nil {
		return nil, fmt.Errorf("record visit: %w", err)
	}

	questions, err := s.Store.Learn.Quiz(ctx, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("quiz: %w", err)
	}

	out := &LessonDetail{
		ID: lesson.ID, Title: lesson.Title, Level: lesson.Level, Skill: lesson.Skill, Minutes: lesson.Minutes,
		Position: lesson.Position, Intro: lesson.Intro, Audio: lesson.Audio, Sections: lesson.Sections,
		Quiz: make([]QuizQuestion, len(questions)), Done: st.statuses[lesson.ID] == "done",
	}
	if out.Sections == nil {
		out.Sections = []models.LessonSection{}
	}
	for i, q := range questions {
		out.Quiz[i] = QuizQuestion{ID: q.ID, Prompt: q.Prompt, Options: q.Options}
	}
	for i, l := range st.lessons {
		if l.Level != lesson.Level {
			continue
		}
		out.Total++
		if l.Position == lesson.Position+1 {
			out.NextID = &st.lessons[i].ID
		}
	}

	return out, nil
}

// QuizKey is the right option of one question, revealed after submitting.
type QuizKey struct {
	QuestionID uint `json:"question_id"`
	Correct    int  `json:"correct"`
}

// QuizOutcome is the result of a quiz attempt.
type QuizOutcome struct {
	Score   int       `json:"score"`
	Total   int       `json:"total"`
	Answers []QuizKey `json:"answers"`
}

// Submit grades the quiz, records progress and the day's activity. answers maps a question id to the picked index.
func (s *LearnService) Submit(ctx context.Context, userID, lessonID uint, answers map[string]int) (*QuizOutcome, error) {
	st, err := s.state(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("state: %w", err)
	}
	lesson, err := st.open(lessonID)
	if err != nil {
		return nil, err
	}

	questions, err := s.Store.Learn.Quiz(ctx, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("questions: %w", err)
	}

	out := &QuizOutcome{Total: len(questions), Answers: make([]QuizKey, len(questions))}
	for i, q := range questions {
		picked, answered := answers[strconv.FormatUint(uint64(q.ID), 10)]
		if !answered {
			return nil, invalid("answers", "Answer every question.")
		}
		if picked < 0 || picked >= len(q.Options) {
			return nil, invalid("answers", "The answers are invalid.")
		}

		if picked == q.CorrectIndex {
			out.Score++
		}
		out.Answers[i] = QuizKey{QuestionID: q.ID, Correct: q.CorrectIndex}
	}

	now := s.Now()
	var completedAt *time.Time
	if out.Score*quizPassDenom >= len(questions)*quizPassNumerator {
		completedAt = &now
	}

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Learn.SaveQuizAttempt(ctx, userID, lesson.ID, out.Score, completedAt, now); err != nil {
			return fmt.Errorf("save progress: %w", err)
		}

		return recordActivity(ctx, tx, userID, now, s.Location)
	})
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}

	return out, nil
}
