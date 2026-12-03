package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

const (
	msgLessonLocked   = "Finish the material before this one to unlock it."
	msgLessonNotFound = "Lesson not found."
	msgQuizLocked     = "Finish watching the video to unlock the quiz."

	quizQuestions = 3

	// Provisional until the video integration is agreed (see PLAN, open decisions).
	videoCompletePercent = 90
	maxPlaybackRate      = 2
	watchSlackSeconds    = 5
)

var cefrLevels = []string{"A1", "A2", "B1", "B2", "C1"}

func levelIndex(level string) int { return slices.Index(cefrLevels, level) }

// LearnService runs the material path: what is open, how much was watched, and the quiz.
type LearnService struct {
	Store    *repositories.Store
	Now      func() time.Time
	Location *time.Location
}

// lessonStatuses decides what is open. Each skill is its own sequence by level then position.
//
// Levels below the user's placement are open (done/open). From the placement level up, a material opens once the
// one before it in the same skill is done; it then shows as "current". A finished material always shows done.
// unlocked reports, per level, whether anything in it is open. lessons must be sorted by level then position.
func lessonStatuses(lessons []models.Lesson, working int, done map[uint]bool) (statuses map[uint]string, unlocked []bool) {
	statuses = make(map[uint]string, len(lessons))
	unlocked = make([]bool, len(cefrLevels))
	previousDone := map[string]bool{} // by skill; absent means this is the first of the sequence

	for _, l := range lessons {
		i := levelIndex(l.Level)
		if i < 0 {
			continue
		}

		open := true
		if i >= working {
			prev, seen := previousDone[l.Skill]
			open = !seen || prev
			previousDone[l.Skill] = done[l.ID]
		}

		switch {
		case done[l.ID]:
			statuses[l.ID] = "done"
		case i < working:
			statuses[l.ID] = "open"
		case open:
			statuses[l.ID] = "current"
		default:
			statuses[l.ID] = "locked"
		}
		unlocked[i] = unlocked[i] || statuses[l.ID] != "locked"
	}

	for i := range min(working+1, len(unlocked)) {
		unlocked[i] = true
	}

	return statuses, unlocked
}

type learnState struct {
	placement *string
	working   int
	lessons   []models.Lesson
	statuses  map[uint]string
	unlocked  []bool
}

func sortLessons(lessons []models.Lesson) {
	slices.SortFunc(lessons, func(a, b models.Lesson) int {
		if d := levelIndex(a.Level) - levelIndex(b.Level); d != 0 {
			return d
		}
		if d := slices.Index(models.MaterialSkills, a.Skill) - slices.Index(models.MaterialSkills, b.Skill); d != 0 {
			return d
		}

		return a.Position - b.Position
	})
}

func (s *LearnService) state(ctx context.Context, userID uint) (*learnState, error) {
	lessons, err := s.Store.Learn.PublishedLessons(ctx)
	if err != nil {
		return nil, fmt.Errorf("load lessons: %w", err)
	}
	sortLessons(lessons)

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

	working := 0 // no placement means the path starts at A1
	if level != nil {
		working = max(levelIndex(*level), 0)
	}

	statuses, unlocked := lessonStatuses(lessons, working, done)

	return &learnState{placement: level, working: working, lessons: lessons, statuses: statuses, unlocked: unlocked}, nil
}

// open returns the material if it is published and the user may open it. Every student read of a material, its
// video or its quiz goes through here.
func (s *LearnService) open(ctx context.Context, userID, id uint) (*learnState, *models.Lesson, error) {
	st, err := s.state(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	for i := range st.lessons {
		if st.lessons[i].ID != id {
			continue
		}
		if st.statuses[id] == "locked" {
			return nil, nil, &ForbiddenError{Message: msgLessonLocked, Redirect: "/learn?level=" + st.lessons[i].Level}
		}

		return st, &st.lessons[i], nil
	}

	return nil, nil, &NotFoundError{Message: msgLessonNotFound}
}

// LevelSummary is one level of the path.
type LevelSummary struct {
	Level  string `json:"level"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Locked bool   `json:"locked"`
}

// LessonSummary is one material in a level's list.
type LessonSummary struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Skill    string `json:"skill"`
	Position int    `json:"position"`
	Minutes  int    `json:"minutes"`
	Status   string `json:"status"`
}

// LearnIndex is the levels and the materials of one level.
type LearnIndex struct {
	Placement *string         `json:"placement"`
	Level     string          `json:"level"`
	Levels    []LevelSummary  `json:"levels"`
	Lessons   []LessonSummary `json:"lessons"`
}

// Index lists the materials of the requested level, or of the user's working level when requested is not one.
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
			out.Lessons = append(out.Lessons, LessonSummary{ID: l.ID, Title: l.Title, Skill: l.Skill, Position: l.Position, Minutes: l.Minutes, Status: st.statuses[l.ID]})
		}
	}

	return out, nil
}

// VideoState is how far the user is through a material's video.
type VideoState struct {
	URL             string `json:"url"`
	DurationSeconds int    `json:"duration_seconds"`
	WatchedSeconds  int    `json:"watched_seconds"`
	Completed       bool   `json:"completed"`
}

// QuizState is how far the user is through a material's quiz.
type QuizState struct {
	Unlocked bool `json:"unlocked"`
	Answered int  `json:"answered"`
	Total    int  `json:"total"`
}

// LessonDetail is the material page. It carries no quiz questions: those unlock after the video.
type LessonDetail struct {
	ID       uint                   `json:"id"`
	Title    string                 `json:"title"`
	Level    string                 `json:"level"`
	Skill    string                 `json:"skill"`
	Minutes  int                    `json:"minutes"`
	Position int                    `json:"position"`
	Total    int                    `json:"total"` // materials of this skill in this level
	Intro    string                 `json:"intro"`
	Audio    *string                `json:"audio"`
	Sections []models.LessonSection `json:"sections"`
	Video    VideoState             `json:"video"`
	Quiz     QuizState              `json:"quiz"`
	Done     bool                   `json:"done"`
	NextID   *uint                  `json:"next_id"` // next in the same skill; may still be locked
}

func videoURL(lessonID uint) string {
	return "/api/learn/" + strconv.FormatUint(uint64(lessonID), 10) + "/video"
}

func covered(segments [][2]int) int {
	n := 0
	for _, s := range segments {
		n += s[1] - s[0]
	}

	return n
}

// mergeSegment adds [from, to) to the sorted, non-overlapping segments.
func mergeSegment(segments [][2]int, from, to int) [][2]int {
	all := append(slices.Clone(segments), [2]int{from, to})
	slices.SortFunc(all, func(a, b [2]int) int { return a[0] - b[0] })

	out := all[:1]
	for _, s := range all[1:] {
		if last := &out[len(out)-1]; s[0] <= last[1] {
			last[1] = max(last[1], s[1])
		} else {
			out = append(out, s)
		}
	}

	return out
}

// credited is how much of the reported coverage is believable: nobody watches faster than maxPlaybackRate.
func credited(p *models.LessonProgress, now time.Time) int {
	if p.VideoStartedAt == nil {
		return 0
	}

	return min(covered(p.Watched), int(now.Sub(*p.VideoStartedAt)/time.Second)*maxPlaybackRate+watchSlackSeconds)
}

func videoState(lesson *models.Lesson, p *models.LessonProgress, now time.Time) VideoState {
	v := VideoState{URL: videoURL(lesson.ID)}
	if lesson.VideoSeconds != nil {
		v.DurationSeconds = *lesson.VideoSeconds
	}
	if p != nil {
		v.WatchedSeconds = credited(p, now)
		v.Completed = p.VideoCompletedAt != nil || p.CompletedAt != nil
	}

	return v
}

// Show returns an open material and records the visit as learning activity.
func (s *LearnService) Show(ctx context.Context, userID, lessonID uint) (*LessonDetail, error) {
	st, lesson, err := s.open(ctx, userID, lessonID)
	if err != nil {
		return nil, err
	}

	now := s.Now()
	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Learn.RecordVisit(ctx, userID, lesson.ID, now); err != nil {
			return fmt.Errorf("record visit: %w", err)
		}

		return recordActivity(ctx, tx, userID, now, s.Location)
	})
	if err != nil {
		return nil, err
	}

	progress, err := s.Store.Learn.Progress(ctx, userID, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("progress: %w", err)
	}
	questions, err := s.Store.Learn.Quiz(ctx, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("quiz: %w", err)
	}
	answers, err := s.Store.Learn.Answers(ctx, userID, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("answers: %w", err)
	}

	video := videoState(lesson, progress, now)
	out := &LessonDetail{
		ID: lesson.ID, Title: lesson.Title, Level: lesson.Level, Skill: lesson.Skill, Minutes: lesson.Minutes,
		Position: lesson.Position, Intro: lesson.Intro, Audio: lesson.Audio, Sections: lesson.Sections,
		Video: video, Quiz: QuizState{Unlocked: video.Completed, Answered: len(answers), Total: len(questions)},
		Done: st.statuses[lesson.ID] == "done",
	}
	if out.Sections == nil {
		out.Sections = []models.LessonSection{}
	}

	passed := false
	for i, l := range st.lessons {
		if l.Skill != lesson.Skill {
			continue
		}
		if l.Level == lesson.Level {
			out.Total++
		}
		if passed && out.NextID == nil {
			out.NextID = &st.lessons[i].ID
		}
		passed = passed || l.ID == lesson.ID
	}

	return out, nil
}

// Video returns the storage key of an open material's video.
func (s *LearnService) Video(ctx context.Context, userID, lessonID uint) (string, error) {
	_, lesson, err := s.open(ctx, userID, lessonID)
	if err != nil {
		return "", err
	}
	if lesson.VideoPath == nil {
		return "", &NotFoundError{Message: "This material has no video."}
	}

	return *lesson.VideoPath, nil
}

// lockedProgress opens the user's row for an update, creating it when this is the first contact.
func lockedProgress(ctx context.Context, tx *repositories.Store, userID, lessonID uint, now time.Time) (*models.LessonProgress, error) {
	p, err := tx.Learn.LockProgress(ctx, userID, lessonID)
	if errors.Is(err, repositories.ErrNotFound) {
		if err := tx.Learn.RecordVisit(ctx, userID, lessonID, now); err != nil {
			return nil, fmt.Errorf("record visit: %w", err)
		}
		p, err = tx.Learn.LockProgress(ctx, userID, lessonID)
	}
	if err != nil {
		return nil, fmt.Errorf("lock progress: %w", err)
	}

	return p, nil
}

// ReportProgress adds a watched stretch [from, to) of the video. The video counts as watched once the believable
// coverage reaches videoCompletePercent of its length.
func (s *LearnService) ReportProgress(ctx context.Context, userID, lessonID uint, from, to int) (*VideoState, error) {
	_, lesson, err := s.open(ctx, userID, lessonID)
	if err != nil {
		return nil, err
	}
	if lesson.VideoSeconds == nil {
		return nil, &NotFoundError{Message: "This material has no video."}
	}
	duration := *lesson.VideoSeconds
	if from < 0 || to <= from || from >= duration {
		return nil, invalid("to", "The watched range must lie inside the video.")
	}

	var out VideoState
	now := s.Now()
	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		p, err := lockedProgress(ctx, tx, userID, lesson.ID, now)
		if err != nil {
			return err
		}
		if p.VideoStartedAt == nil {
			p.VideoStartedAt = &now
		}

		p.Watched = mergeSegment(p.Watched, from, min(to, duration))
		if p.VideoCompletedAt == nil && credited(p, now)*100 >= duration*videoCompletePercent {
			p.VideoCompletedAt = &now
		}
		p.UpdatedAt = now
		if err := tx.Learn.SaveProgress(ctx, p); err != nil {
			return fmt.Errorf("save progress: %w", err)
		}
		out = videoState(lesson, p, now)

		return recordActivity(ctx, tx, userID, now, s.Location)
	})
	if err != nil {
		return nil, err
	}

	return &out, nil
}

// AnswerResult is what answering a question reveals.
type AnswerResult struct {
	Selected    int    `json:"selected"`
	Correct     bool   `json:"correct"`
	Explanation string `json:"explanation"`
}

// QuizQuestion is a question as asked. Result is set once the user has answered it.
type QuizQuestion struct {
	ID      uint          `json:"id"`
	Prompt  string        `json:"prompt"`
	Options []string      `json:"options"`
	Result  *AnswerResult `json:"result"`
}

// quizOpen returns the material only when its video has been watched.
func (s *LearnService) quizOpen(ctx context.Context, userID, lessonID uint) (*models.Lesson, error) {
	_, lesson, err := s.open(ctx, userID, lessonID)
	if err != nil {
		return nil, err
	}

	p, err := s.Store.Learn.Progress(ctx, userID, lesson.ID)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		return nil, fmt.Errorf("progress: %w", err)
	}
	if p == nil || (p.VideoCompletedAt == nil && p.CompletedAt == nil) {
		return nil, &ForbiddenError{Message: msgQuizLocked, Redirect: "/learn/" + strconv.FormatUint(uint64(lesson.ID), 10)}
	}

	return lesson, nil
}

// Quiz returns the questions without their keys, except for those already answered.
func (s *LearnService) Quiz(ctx context.Context, userID, lessonID uint) ([]QuizQuestion, error) {
	lesson, err := s.quizOpen(ctx, userID, lessonID)
	if err != nil {
		return nil, err
	}

	questions, err := s.Store.Learn.Quiz(ctx, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("quiz: %w", err)
	}
	answers, err := s.Store.Learn.Answers(ctx, userID, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("answers: %w", err)
	}

	given := make(map[uint]models.LessonQuizAnswer, len(answers))
	for _, a := range answers {
		given[a.QuestionID] = a
	}

	out := make([]QuizQuestion, len(questions))
	for i, q := range questions {
		out[i] = QuizQuestion{ID: q.ID, Prompt: q.Prompt, Options: q.Options}
		if a, ok := given[q.ID]; ok {
			out[i].Result = &AnswerResult{Selected: a.Selected, Correct: a.IsCorrect, Explanation: q.Explanation}
		}
	}

	return out, nil
}

// QuizReply is the answer's result and where the material now stands.
type QuizReply struct {
	AnswerResult
	Answered  int  `json:"answered"`
	Total     int  `json:"total"`
	Completed bool `json:"completed"` // the material is done and the next one is open
}

// Answer grades one question. Sending the same question again returns the first answer's result unchanged.
// The material completes when three different questions are answered, right or wrong.
func (s *LearnService) Answer(ctx context.Context, userID, lessonID, questionID uint, selected int) (*QuizReply, error) {
	lesson, err := s.quizOpen(ctx, userID, lessonID)
	if err != nil {
		return nil, err
	}

	questions, err := s.Store.Learn.Quiz(ctx, lesson.ID)
	if err != nil {
		return nil, fmt.Errorf("quiz: %w", err)
	}
	i := slices.IndexFunc(questions, func(q models.LessonQuizQuestion) bool { return q.ID == questionID })
	if i < 0 {
		return nil, &NotFoundError{Message: "Question not found."}
	}
	q := questions[i]
	if selected < 0 || selected >= len(q.Options) {
		return nil, invalid("selected", "The selected answer is invalid.")
	}

	var out *QuizReply
	now := s.Now()
	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		p, err := lockedProgress(ctx, tx, userID, lesson.ID, now) // serialises two answers arriving together
		if err != nil {
			return err
		}

		err = tx.Learn.SaveAnswer(ctx, &models.LessonQuizAnswer{
			UserID: userID, QuestionID: q.ID, Selected: selected, IsCorrect: selected == q.CorrectIndex, AnsweredAt: now,
		})
		if err != nil {
			return fmt.Errorf("save answer: %w", err)
		}
		answers, err := tx.Learn.Answers(ctx, userID, lesson.ID)
		if err != nil {
			return fmt.Errorf("answers: %w", err)
		}

		if p.CompletedAt == nil && len(answers) >= quizQuestions {
			p.CompletedAt, p.UpdatedAt = &now, now
			if err := tx.Learn.SaveProgress(ctx, p); err != nil {
				return fmt.Errorf("complete material: %w", err)
			}
		}

		for _, a := range answers {
			if a.QuestionID == q.ID {
				out = &QuizReply{
					AnswerResult: AnswerResult{Selected: a.Selected, Correct: a.IsCorrect, Explanation: q.Explanation},
					Answered:     len(answers), Total: len(questions), Completed: p.CompletedAt != nil,
				}
			}
		}

		return recordActivity(ctx, tx, userID, now, s.Location)
	})

	return out, err
}
