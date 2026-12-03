package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/toefl"
)

// ── stimuli ────────────────────────────────────────────────────────────────

// StimulusWithCount is a stimulus and how many questions hang on it.
type StimulusWithCount struct {
	models.Stimulus
	Questions int64
}

// Stimuli returns the section's stimuli with their question counts.
func (s *AdminService) Stimuli(ctx context.Context, sectionID uint) ([]StimulusWithCount, error) {
	rows, err := s.Store.Content.Stimuli(ctx, sectionID)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	counts, err := s.Store.Content.QuestionsPerStimulus(ctx, sectionID)
	if err != nil {
		return nil, fmt.Errorf("counts: %w", err)
	}

	out := make([]StimulusWithCount, len(rows))
	for i, row := range rows {
		out[i] = StimulusWithCount{Stimulus: row, Questions: counts[row.ID]}
	}

	return out, nil
}

// StimulusInput is a stimulus as an admin submits it.
type StimulusInput struct {
	Kind                 string
	Title                *string
	Passage              *string
	Transcript           *string
	AudioDurationSeconds *int
	Position             *int
}

// checkStimulus applies the per-section rules: listening takes audio, reading takes passages, structure takes none.
func checkStimulus(sectionKind string, in StimulusInput) error {
	switch toefl.SectionKind(sectionKind) {
	case toefl.Structure:
		return invalid("kind", "Structure questions do not use stimuli.")
	case toefl.Listening:
		if in.Kind != "audio" {
			return invalid("kind", "Listening stimuli must be audio.")
		}
	case toefl.Reading:
		if in.Kind != "passage" {
			return invalid("kind", "Reading stimuli must be passages.")
		}
		if blankToNil(in.Passage) == nil {
			return invalid("passage", "The passage field is required.")
		}
	}

	return nil
}

// CreateStimulus adds a stimulus, at the end of the section unless a position is given.
func (s *AdminService) CreateStimulus(ctx context.Context, section *models.TryoutSection, in StimulusInput) (*models.Stimulus, error) {
	if err := checkStimulus(section.Kind, in); err != nil {
		return nil, err
	}

	row := models.Stimulus{SectionID: section.ID, Kind: in.Kind, Title: blankToNil(in.Title)}
	if in.Kind == "audio" {
		row.Transcript, row.AudioDurationSeconds = blankToNil(in.Transcript), in.AudioDurationSeconds
	} else {
		row.Passage = blankToNil(in.Passage)
	}

	if in.Position != nil {
		row.Position = *in.Position
	} else {
		position, err := s.Store.Content.NextStimulusPosition(ctx, section.ID)
		if err != nil {
			return nil, fmt.Errorf("position: %w", err)
		}
		row.Position = position
	}

	if err := s.Store.Content.CreateStimulus(ctx, &row); err != nil {
		return nil, err
	}

	return &row, nil
}

// UpdateStimulus saves the stimulus and returns its question count. The kind is fixed by the section.
func (s *AdminService) UpdateStimulus(ctx context.Context, section *models.TryoutSection, row *models.Stimulus, in StimulusInput) (int64, error) {
	if err := checkStimulus(section.Kind, in); err != nil {
		return 0, err
	}

	updates := map[string]any{"title": blankToNil(in.Title)}
	if row.Kind == "audio" {
		updates["transcript"] = blankToNil(in.Transcript)
		if in.AudioDurationSeconds != nil {
			updates["audio_duration_seconds"] = *in.AudioDurationSeconds
		}
	} else {
		updates["passage"] = blankToNil(in.Passage)
	}
	if in.Position != nil {
		updates["position"] = *in.Position
	}

	if err := s.Store.Content.UpdateStimulus(ctx, row, updates); err != nil {
		return 0, err
	}
	if err := s.Store.Content.ReloadStimulus(ctx, row); err != nil {
		return 0, fmt.Errorf("reload: %w", err)
	}

	return s.Store.Content.CountStimulusQuestions(ctx, row.ID)
}

// DeleteStimulus is refused while the stimulus still has questions or the package has attempts.
func (s *AdminService) DeleteStimulus(ctx context.Context, tryoutID uint, row *models.Stimulus) error {
	has, err := s.HasSessions(ctx, tryoutID)
	if err != nil {
		return fmt.Errorf("sessions: %w", err)
	}
	if has {
		return &ConflictError{Message: msgHasAttempts}
	}

	n, err := s.Store.Content.CountStimulusQuestions(ctx, row.ID)
	if err != nil {
		return fmt.Errorf("count questions: %w", err)
	}
	if n > 0 {
		return &ConflictError{Message: "This stimulus still has questions. Delete or move them first."}
	}

	if err := s.Store.Content.DeleteStimulus(ctx, row); err != nil {
		return err
	}

	if row.AudioPath != nil {
		s.releaseAudio(ctx, *row.AudioPath)
	}

	return nil
}

// TakesAudio refuses an audio upload for anything but an audio stimulus.
func (s *AdminService) TakesAudio(row *models.Stimulus) error {
	if row.Kind != "audio" {
		return invalid("audio", "Only audio stimuli take an audio file.")
	}

	return nil
}

// ReplaceAudio stores a file whose type the caller has verified (ext is its extension), points the stimulus at
// it and returns the question count. duration is nil when unknown.
func (s *AdminService) ReplaceAudio(ctx context.Context, row *models.Stimulus, ext string, duration *int, audio io.Reader) (int64, error) {
	key := fmt.Sprintf("audio/%d-%s.%s", row.ID, strings.ToLower(rand.Text()), ext)
	if err := s.Storage.Put(key, audio); err != nil {
		return 0, fmt.Errorf("store: %w", err)
	}

	oldKey := ""
	if row.AudioPath != nil {
		oldKey = *row.AudioPath
	}

	// A new file's length is unknown unless the admin says so; keeping the old length would mislabel it.
	if err := s.Store.Content.UpdateStimulus(ctx, row, map[string]any{"audio_path": key, "audio_duration_seconds": duration}); err != nil {
		if derr := s.Storage.Delete(key); derr != nil {
			slog.Error("admin audio upload: clean up after failed save", "key", key, "error", derr)
		}

		return 0, fmt.Errorf("save: %w", err)
	}

	s.releaseAudio(ctx, oldKey)
	if err := s.Store.Content.ReloadStimulus(ctx, row); err != nil {
		return 0, fmt.Errorf("reload: %w", err)
	}

	return s.Store.Content.CountStimulusQuestions(ctx, row.ID)
}

// ── questions ──────────────────────────────────────────────────────────────

// Questions returns the section's questions, with keys, and the stimuli a question may hang on.
func (s *AdminService) Questions(ctx context.Context, sectionID uint) ([]models.Question, []models.Stimulus, error) {
	questions, err := s.Store.Content.Questions(ctx, sectionID)
	if err != nil {
		return nil, nil, fmt.Errorf("list: %w", err)
	}
	stimuli, err := s.Store.Content.StimulusChoices(ctx, sectionID)
	if err != nil {
		return nil, nil, fmt.Errorf("stimuli: %w", err)
	}

	return questions, stimuli, nil
}

// QuestionInput is a question as an admin submits it.
type QuestionInput struct {
	StimulusID   *uint
	Part         *string
	QuestionType *string
	Position     *int
	Prompt       string
	Options      map[string]string
	AnswerKey    string
	Explanation  *string
}

var optionLabels = []string{"A", "B", "C", "D"}

// questionFrom validates a question against its section (PLAN §5.4) and returns the row to save.
// Position is left for the caller to default.
func (s *AdminService) questionFrom(ctx context.Context, section *models.TryoutSection, in QuestionInput) (models.Question, error) {
	problems := ValidationError{}

	prompt := strings.TrimSpace(in.Prompt)
	if prompt == "" {
		problems["prompt"] = "The prompt field is required."
	}

	var allowedParts []string
	stimulusKind := "" // the kind of stimulus this section's questions must hang on; empty means none

	switch toefl.SectionKind(section.Kind) {
	case toefl.Listening:
		allowedParts, stimulusKind = []string{toefl.PartA, toefl.PartB, toefl.PartC}, "audio"
	case toefl.Structure:
		allowedParts = []string{toefl.PartStructure, toefl.PartWrittenExpression}
	case toefl.Reading:
		if in.Part != nil {
			problems["part"] = "The part must be empty for this section."
		}
		if in.QuestionType == nil {
			problems["question_type"] = "The question type field is required."
		}
		stimulusKind = "passage"
	}

	if allowedParts != nil {
		switch {
		case in.Part == nil:
			problems["part"] = "The part field is required."
		case !slices.Contains(allowedParts, *in.Part):
			problems["part"] = "The selected part is invalid."
		}
		if in.QuestionType != nil {
			problems["question_type"] = "The question type must be empty for this section."
		}
	}

	switch {
	case stimulusKind == "" && in.StimulusID != nil:
		problems["stimulus_id"] = "The stimulus id must be empty for this section."
	case stimulusKind != "" && in.StimulusID == nil:
		problems["stimulus_id"] = "The stimulus id field is required."
	case stimulusKind != "":
		ok, err := s.Store.Content.HasStimulus(ctx, *in.StimulusID, section.ID, stimulusKind)
		if err != nil {
			return models.Question{}, fmt.Errorf("stimulus lookup: %w", err)
		}
		if !ok {
			problems["stimulus_id"] = "The selected stimulus id is invalid."
		}
	}

	row := models.Question{
		SectionID: section.ID, StimulusID: in.StimulusID, Part: in.Part, QuestionType: in.QuestionType,
		Prompt: prompt, AnswerKey: in.AnswerKey, Explanation: blankToNil(in.Explanation),
	}

	if in.Part != nil && *in.Part == toefl.PartWrittenExpression {
		segments, err := toefl.ParseUnderlines(prompt)
		if err != nil {
			problems["prompt"] = "The prompt must mark four underlined parts, [A]…[/A] to [D]…[/D], in order."
		}
		row.OptionA, row.OptionB, row.OptionC, row.OptionD = segments[0], segments[1], segments[2], segments[3]
	} else {
		validateOptions(in.Options, &row, problems)
	}

	if len(problems) > 0 {
		return models.Question{}, problems
	}

	return row, nil
}

// validateOptions requires exactly the four labelled options, each 1 to 1000 characters.
func validateOptions(in map[string]string, row *models.Question, problems ValidationError) {
	for k := range in {
		if !slices.Contains(optionLabels, k) {
			problems["options"] = "The options may only contain A, B, C and D."
			return
		}
	}

	var texts [4]string
	for i, label := range optionLabels {
		text := strings.TrimSpace(in[label])
		switch {
		case text == "":
			problems["options."+label] = "The options." + label + " field is required."
		case len([]rune(text)) > 1000:
			problems["options."+label] = "The options." + label + " may not be greater than 1000 characters."
		}
		texts[i] = text
	}

	row.OptionA, row.OptionB, row.OptionC, row.OptionD = texts[0], texts[1], texts[2], texts[3]
}

// CreateQuestion adds a question and returns it with its number within the section.
func (s *AdminService) CreateQuestion(ctx context.Context, section *models.TryoutSection, in QuestionInput) (*models.Question, int, error) {
	row, err := s.questionFrom(ctx, section, in)
	if err != nil {
		return nil, 0, err
	}

	if in.Position != nil {
		row.Position = *in.Position
	} else if row.Position, err = s.Store.Content.NextQuestionPosition(ctx, section.ID); err != nil {
		return nil, 0, fmt.Errorf("position: %w", err)
	}

	if err := s.Store.Content.CreateQuestion(ctx, &row); err != nil {
		return nil, 0, err
	}

	number, err := s.Store.Content.QuestionNumber(ctx, &row)
	if err != nil {
		return nil, 0, fmt.Errorf("number: %w", err)
	}

	return &row, number, nil
}

// changesScoring reports whether an edit alters what a finished attempt was scored against (A-13).
func changesScoring(old, next *models.Question) bool {
	return old.AnswerKey != next.AnswerKey || !samePtr(old.Part, next.Part) || !samePtr(old.QuestionType, next.QuestionType) || !samePtr(old.StimulusID, next.StimulusID)
}

func samePtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

// UpdateQuestion saves old and returns its number. Once the package has attempts only wording and explanation may change.
func (s *AdminService) UpdateQuestion(ctx context.Context, tryoutID uint, section *models.TryoutSection, old *models.Question, in QuestionInput) (int, error) {
	row, err := s.questionFrom(ctx, section, in)
	if err != nil {
		return 0, err
	}

	if changesScoring(old, &row) {
		has, err := s.HasSessions(ctx, tryoutID)
		if err != nil {
			return 0, fmt.Errorf("sessions: %w", err)
		}
		if has {
			return 0, &ConflictError{Message: msgHasAttempts}
		}
	}

	updates := map[string]any{
		"stimulus_id": row.StimulusID, "part": row.Part, "question_type": row.QuestionType, "prompt": row.Prompt,
		"option_a": row.OptionA, "option_b": row.OptionB, "option_c": row.OptionC, "option_d": row.OptionD,
		"answer_key": row.AnswerKey, "explanation": row.Explanation,
	}
	if in.Position != nil {
		updates["position"] = *in.Position
	}

	if err := s.Store.Content.UpdateQuestion(ctx, old, updates); err != nil {
		return 0, err
	}
	if err := s.Store.Content.ReloadQuestion(ctx, old); err != nil {
		return 0, fmt.Errorf("reload: %w", err)
	}

	return s.Store.Content.QuestionNumber(ctx, old)
}

// DeleteQuestion removes a question of a package nobody has attempted.
func (s *AdminService) DeleteQuestion(ctx context.Context, tryoutID uint, q *models.Question) error {
	has, err := s.HasSessions(ctx, tryoutID)
	if err != nil {
		return fmt.Errorf("sessions: %w", err)
	}
	if has {
		return &ConflictError{Message: msgHasAttempts}
	}

	err = s.Store.Content.DeleteQuestion(ctx, q)
	if errors.Is(err, repositories.ErrForeignKey) { // an attempt started after the check above
		return &ConflictError{Message: msgHasAttempts}
	}

	return err
}
