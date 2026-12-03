package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/pdf"
	"github.com/l2-academy/backend/internal/repositories"
)

const (
	msgSetNotFound     = "Exercise not found."
	msgAttemptNotFound = "Attempt not found."
	msgKeyReused       = "That attempt id was used for another exercise."
	msgPretestTaken    = "You have already taken the placement test."
	maxBlankRunes      = 500
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// PracticeService runs untimed exercises and the placement test. Nothing is stored until the final submission.
type PracticeService struct {
	Store    *repositories.Store
	Now      func() time.Time
	Location *time.Location
}

// PracticeSummary is a set in the catalogue.
type PracticeSummary struct {
	ID        uint   `json:"id"`
	Skill     string `json:"skill"`
	Title     string `json:"title"`
	Questions int    `json:"questions_count"`
	Attempted bool   `json:"attempted"`
}

// List returns the active exercises, of one skill when it is given.
func (s *PracticeService) List(ctx context.Context, userID uint, skill string) ([]PracticeSummary, error) {
	skills := models.PracticeSkills
	if skill != "" {
		if !slices.Contains(skills, skill) {
			return nil, invalid("skill", "The selected skill is invalid.")
		}
		skills = []string{skill}
	}

	sets, err := s.Store.Practice.Sets(ctx, skills, true)
	if err != nil {
		return nil, fmt.Errorf("list sets: %w", err)
	}
	counts, err := s.Store.Practice.QuestionCounts(ctx)
	if err != nil {
		return nil, fmt.Errorf("count questions: %w", err)
	}
	done, err := s.Store.Practice.AttemptedSetIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("attempted sets: %w", err)
	}

	out := make([]PracticeSummary, len(sets))
	for i, set := range sets {
		out[i] = PracticeSummary{ID: set.ID, Skill: set.Skill, Title: set.Title, Questions: counts[set.ID], Attempted: slices.Contains(done, set.ID)}
	}

	return out, nil
}

// PracticeItem is a question as asked: no key, no discussion.
type PracticeItem struct {
	ID       uint     `json:"id"`
	Position int      `json:"position"`
	Type     string   `json:"type"`
	Prompt   string   `json:"prompt"`
	Options  []string `json:"options"`
}

// PracticeDetail is what a student needs to do an exercise. It never carries the transcript.
type PracticeDetail struct {
	ID        uint           `json:"id"`
	Skill     string         `json:"skill"`
	Title     string         `json:"title"`
	Passage   *string        `json:"passage"`
	HasAudio  bool           `json:"-"`
	AudioURL  *string        `json:"audio_url"`
	Questions []PracticeItem `json:"questions"`
}

func (s *PracticeService) detail(ctx context.Context, set *models.PracticeSet, audioURL string) (*PracticeDetail, error) {
	questions, err := s.Store.Practice.Questions(ctx, set.ID)
	if err != nil {
		return nil, fmt.Errorf("questions: %w", err)
	}

	out := &PracticeDetail{ID: set.ID, Skill: set.Skill, Title: set.Title, Passage: set.Passage, Questions: make([]PracticeItem, len(questions))}
	if set.AudioPath != nil {
		out.AudioURL = &audioURL
	}
	for i, q := range questions {
		out.Questions[i] = PracticeItem{ID: q.ID, Position: q.Position, Type: q.Type, Prompt: q.Prompt, Options: q.Options}
	}

	return out, nil
}

// exercise returns an active set that is not the placement test.
func (s *PracticeService) exercise(ctx context.Context, id uint) (*models.PracticeSet, error) {
	set, err := s.Store.Practice.Set(ctx, id)
	if err != nil {
		return nil, notFound(err, msgSetNotFound)
	}
	if !set.Active || set.Skill == models.SkillPretest {
		return nil, &NotFoundError{Message: msgSetNotFound}
	}

	return set, nil
}

// Show returns one exercise.
func (s *PracticeService) Show(ctx context.Context, id uint) (*PracticeDetail, error) {
	set, err := s.exercise(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.detail(ctx, set, "/api/practice/"+strconv.FormatUint(uint64(set.ID), 10)+"/audio")
}

// Audio returns the storage key of an exercise's audio. It may be played as often as the student likes.
func (s *PracticeService) Audio(ctx context.Context, id uint) (string, error) {
	set, err := s.exercise(ctx, id)
	if err != nil {
		return "", err
	}
	if set.AudioPath == nil {
		return "", &NotFoundError{Message: "This exercise has no audio."}
	}

	return *set.AudioPath, nil
}

// PretestState says whether the user has taken the placement test, their level, and the test still to take.
type PretestState struct {
	Taken bool            `json:"taken"`
	Level *string         `json:"level"` // null until taken; "A1" is a result, not the absence of one
	Test  *PracticeDetail `json:"test"`  // null once taken, or when no placement test is published
}

// Pretest returns the placement state of the user.
func (s *PracticeService) Pretest(ctx context.Context, userID uint) (*PretestState, error) {
	level, err := placement(ctx, s.Store, userID)
	if err != nil {
		return nil, err
	}
	out := &PretestState{Taken: level != nil, Level: level}

	if out.Taken {
		return out, nil
	}

	set, err := s.Store.Practice.ActivePretest(ctx)
	if errors.Is(err, repositories.ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("active pretest: %w", err)
	}
	out.Test, err = s.detail(ctx, set, "/api/pretest/audio")

	return out, err
}

// PretestAudio returns the storage key of the placement test's audio.
func (s *PracticeService) PretestAudio(ctx context.Context) (string, error) {
	set, err := s.Store.Practice.ActivePretest(ctx)
	if err != nil {
		return "", notFound(err, "There is no placement test.")
	}
	if set.AudioPath == nil {
		return "", &NotFoundError{Message: "The placement test has no audio."}
	}

	return *set.AudioPath, nil
}

// SubmittedAnswer is one answer of a final submission.
type SubmittedAnswer struct {
	QuestionID uint
	Selected   *int
	Text       *string
}

// Submission is a final answer sheet. Key names the sitting, so sending it twice stores one result.
type Submission struct {
	Key     string
	Answers []SubmittedAnswer
}

func normalizeBlank(s string) string {
	s = strings.NewReplacer("’", "'", "‘", "'").Replace(strings.ToLower(s))

	return strings.TrimRight(strings.Join(strings.Fields(s), " "), ".")
}

// grade marks a submission against the questions. Unanswered questions count as wrong.
func grade(questions []models.PracticeQuestion, answers []SubmittedAnswer) (graded []models.GradedAnswer, score int, err error) {
	byID := make(map[uint]models.PracticeQuestion, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}

	given := make(map[uint]SubmittedAnswer, len(answers))
	for i, a := range answers {
		field := "answers." + strconv.Itoa(i)
		q, ok := byID[a.QuestionID]
		_, twice := given[a.QuestionID]
		switch {
		case !ok || twice:
			return nil, 0, invalid(field, "Each answer must be for a different question of this exercise.")
		case q.Type == models.QuestionMCQ && a.Selected != nil && (*a.Selected < 0 || *a.Selected >= len(q.Options)):
			return nil, 0, invalid(field, "The selected option does not exist.")
		case a.Text != nil && len([]rune(*a.Text)) > maxBlankRunes:
			return nil, 0, invalid(field, "The text is too long.")
		}
		given[a.QuestionID] = a
	}

	graded = make([]models.GradedAnswer, len(questions))
	for i, q := range questions {
		a := given[q.ID]
		g := models.GradedAnswer{QuestionID: q.ID}
		switch q.Type {
		case models.QuestionMCQ:
			g.Selected = a.Selected
			g.Correct = a.Selected != nil && q.CorrectIndex != nil && *a.Selected == *q.CorrectIndex
		case models.QuestionFillBlank:
			g.Text = a.Text
			g.Correct = a.Text != nil && slices.ContainsFunc(q.Accepted, func(w string) bool { return normalizeBlank(w) == normalizeBlank(*a.Text) })
		}
		if g.Correct {
			score++
		}
		graded[i] = g
	}

	return graded, score, nil
}

// levelFor applies the set's rules: the highest level whose threshold the percentage reaches, else A1.
// A set without rules gives no level.
func levelFor(rules []models.LevelRule, score, total int) *string {
	if len(rules) == 0 || total == 0 {
		return nil
	}

	level, best := cefrLevels[0], 0
	for _, r := range rules {
		if score*100 >= r.MinPercent*total && r.MinPercent > best {
			level, best = r.Level, r.MinPercent
		}
	}

	return &level
}

// submit stores one result. The answers, the mark and the day's activity are one transaction.
func (s *PracticeService) submit(ctx context.Context, userID uint, set *models.PracticeSet, in Submission) (*models.PracticeAttempt, bool, error) {
	questions, err := s.Store.Practice.Questions(ctx, set.ID)
	if err != nil {
		return nil, false, fmt.Errorf("questions: %w", err)
	}
	if len(questions) == 0 {
		return nil, false, &ConflictError{Message: "This exercise has nothing to submit."}
	}
	graded, score, err := grade(questions, in.Answers)
	if err != nil {
		return nil, false, err
	}

	now := s.Now()
	attempt := &models.PracticeAttempt{
		UserID: userID, SetID: set.ID, Key: in.Key, Answers: graded, Score: score, Total: len(questions),
		Level: levelFor(set.LevelRules, score, len(questions)), SubmittedAt: now,
	}

	created := false
	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		// Placement is taken once: it unlocks levels, so retakes would let a user guess their way up. The lock
		// makes two submissions at once queue up.
		if set.Skill == models.SkillPretest {
			if err := tx.Users.Lock(ctx, userID); err != nil {
				return fmt.Errorf("lock user: %w", err)
			}
			level, err := placement(ctx, tx, userID)
			if err != nil {
				return err
			}
			if level != nil {
				if same, err := tx.Practice.AttemptByKey(ctx, userID, in.Key); err == nil && same.SetID == set.ID {
					return nil // the same sitting sent twice at once
				}

				return &ConflictError{Message: msgPretestTaken}
			}
		}

		var err error
		if created, err = tx.Practice.CreateAttempt(ctx, attempt); err != nil {
			return fmt.Errorf("store attempt: %w", err)
		}
		if !created { // another request with this key got there first
			return nil
		}

		return recordActivity(ctx, tx, userID, now, s.Location)
	})
	if err != nil {
		return nil, false, err
	}
	if !created {
		attempt, err = s.Store.Practice.AttemptByKey(ctx, userID, in.Key)
		if err != nil {
			return nil, false, fmt.Errorf("re-read attempt: %w", err)
		}
		if attempt.SetID != set.ID {
			return nil, false, &ConflictError{Message: msgKeyReused}
		}
	}

	return attempt, created, nil
}

// previous returns the stored result of a repeated submission, or nil for a new key.
func (s *PracticeService) previous(ctx context.Context, userID, setID uint, key string) (*models.PracticeAttempt, error) {
	if !uuidPattern.MatchString(key) {
		return nil, invalid("attempt_id", "The attempt id must be a lowercase UUID.")
	}
	attempt, err := s.Store.Practice.AttemptByKey(ctx, userID, key)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find attempt: %w", err)
	}
	if attempt.SetID != setID {
		return nil, &ConflictError{Message: msgKeyReused}
	}

	return attempt, nil
}

// Submit grades an exercise. Sending the same attempt id again returns the stored result (created is false).
func (s *PracticeService) Submit(ctx context.Context, userID, setID uint, in Submission) (*PracticeResult, bool, error) {
	// The placement test must not get through here, or replaying its attempt id would hand out its keys.
	if set, err := s.Store.Practice.Set(ctx, setID); err != nil {
		return nil, false, notFound(err, msgSetNotFound)
	} else if set.Skill == models.SkillPretest {
		return nil, false, &NotFoundError{Message: msgSetNotFound}
	}

	attempt, err := s.previous(ctx, userID, setID, in.Key)
	if err != nil {
		return nil, false, err
	}

	created := false
	if attempt == nil {
		set, err := s.exercise(ctx, setID)
		if err != nil {
			return nil, false, err
		}
		if attempt, created, err = s.submit(ctx, userID, set, in); err != nil {
			return nil, false, err
		}
	}
	out, err := s.result(ctx, attempt)

	return out, created, err
}

// PretestResult is what the placement test tells the student: no keys, the test is reused for placement.
type PretestResult struct {
	Score int     `json:"score"`
	Total int     `json:"total"`
	Level *string `json:"level"`
}

// SubmitPretest scores the placement test and sets the user's level.
func (s *PracticeService) SubmitPretest(ctx context.Context, userID, setID uint, in Submission) (*PretestResult, bool, error) {
	attempt, err := s.previous(ctx, userID, setID, in.Key)
	if err != nil {
		return nil, false, err
	}

	created := false
	if attempt == nil {
		set, err := s.Store.Practice.ActivePretest(ctx)
		if err != nil {
			return nil, false, notFound(err, "There is no placement test.")
		}
		if set.ID != setID {
			return nil, false, &ConflictError{Message: "The placement test has changed. Load it again."}
		}
		if attempt, created, err = s.submit(ctx, userID, set, in); err != nil {
			return nil, false, err
		}
	}

	return &PretestResult{Score: attempt.Score, Total: attempt.Total, Level: attempt.Level}, created, nil
}

// ResultItem is one question with the student's answer, the key and the discussion.
type ResultItem struct {
	PracticeItem
	Selected     *int     `json:"selected"`
	Text         *string  `json:"text"`
	Correct      bool     `json:"correct"`
	CorrectIndex *int     `json:"correct_index"`
	Accepted     []string `json:"accepted"`
	Explanation  string   `json:"explanation"`
}

// PracticeResult is a stored submission as it is reviewed.
type PracticeResult struct {
	ID          uint         `json:"id"`
	AttemptID   string       `json:"attempt_id"`
	SetID       uint         `json:"set_id"`
	Skill       string       `json:"skill"`
	Title       string       `json:"title"`
	Score       int          `json:"score"`
	Total       int          `json:"total"`
	Level       *string      `json:"level"`
	SubmittedAt string       `json:"submitted_at"`
	Passage     *string      `json:"passage"`
	Transcript  *string      `json:"transcript"`
	Items       []ResultItem `json:"items"`
}

func (s *PracticeService) result(ctx context.Context, attempt *models.PracticeAttempt) (*PracticeResult, error) {
	set, err := s.Store.Practice.Set(ctx, attempt.SetID)
	if err != nil {
		return nil, fmt.Errorf("set: %w", err)
	}
	questions, err := s.Store.Practice.Questions(ctx, set.ID)
	if err != nil {
		return nil, fmt.Errorf("questions: %w", err)
	}

	given := make(map[uint]models.GradedAnswer, len(attempt.Answers))
	for _, a := range attempt.Answers {
		given[a.QuestionID] = a
	}

	out := &PracticeResult{
		ID: attempt.ID, AttemptID: attempt.Key, SetID: set.ID, Skill: set.Skill, Title: set.Title, Score: attempt.Score,
		Total: attempt.Total, Level: attempt.Level, SubmittedAt: formatTime(attempt.SubmittedAt), Passage: set.Passage,
		Transcript: set.Transcript, Items: make([]ResultItem, len(questions)),
	}
	for i, q := range questions {
		a := given[q.ID]
		out.Items[i] = ResultItem{
			PracticeItem: PracticeItem{ID: q.ID, Position: q.Position, Type: q.Type, Prompt: q.Prompt, Options: q.Options},
			Selected:     a.Selected, Text: a.Text, Correct: a.Correct, CorrectIndex: q.CorrectIndex, Accepted: q.Accepted, Explanation: q.Explanation,
		}
	}

	return out, nil
}

// Result shows a submission to its owner or an admin. Placement results are not reviewable.
func (s *PracticeService) Result(ctx context.Context, user *models.User, id uint) (*PracticeResult, error) {
	attempt, err := s.Store.Practice.Attempt(ctx, id)
	if err != nil {
		return nil, notFound(err, msgAttemptNotFound)
	}
	if attempt.UserID != user.ID && !user.IsAdmin() {
		return nil, &NotFoundError{Message: msgAttemptNotFound}
	}

	out, err := s.result(ctx, attempt)
	if err != nil {
		return nil, err
	}
	if out.Skill == models.SkillPretest && !user.IsAdmin() {
		return nil, &NotFoundError{Message: msgAttemptNotFound}
	}

	return out, nil
}

func letter(i int) string { return string(rune('A' + i)) }

// Export renders the PDF of an exercise: the transcript for Listening (after a submission), the questions
// without keys for Structure, the prompt for Written Expression.
func (s *PracticeService) Export(ctx context.Context, userID, setID uint) ([]byte, error) {
	set, err := s.Store.Practice.Set(ctx, setID)
	if err != nil {
		return nil, notFound(err, msgSetNotFound)
	}
	done, err := s.Store.Practice.AttemptedSetIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("attempted sets: %w", err)
	}
	attempted := slices.Contains(done, set.ID)
	if set.PublishedAt == nil || set.Skill == models.SkillPretest || (!set.Active && !attempted) {
		return nil, &NotFoundError{Message: msgSetNotFound}
	}

	var blocks []pdf.Block
	switch set.Skill {
	case models.SkillListening:
		if !attempted {
			return nil, &ConflictError{Message: "Submit this exercise before downloading its transcript."}
		}
		blocks = []pdf.Block{{Heading: "Transcript", Text: deref(set.Transcript)}}
	case models.SkillWrittenExpression:
		blocks = []pdf.Block{{Heading: "Writing prompt", Text: deref(set.Passage)}}
	case models.SkillStructure:
		questions, err := s.Store.Practice.Questions(ctx, set.ID)
		if err != nil {
			return nil, fmt.Errorf("questions: %w", err)
		}
		if p := deref(set.Passage); p != "" {
			blocks = append(blocks, pdf.Block{Text: p})
		}
		for _, q := range questions {
			var options []string
			for i, o := range q.Options {
				options = append(options, letter(i)+". "+o)
			}
			blocks = append(blocks, pdf.Block{Heading: strconv.Itoa(q.Position) + ". " + q.Prompt, Text: strings.Join(options, "\n")})
		}
	default:
		return nil, &NotFoundError{Message: "This exercise has no PDF."}
	}

	return pdf.Render(set.Title, blocks)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
