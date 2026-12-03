package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

const maxPracticeQuestions = 100

var errPublishedSet = &ConflictError{Message: "This set has been published, so its content is fixed. Duplicate it to make changes."}

// SetInput is an exercise set as an admin edits it. Active publishes it or takes it down.
type SetInput struct {
	Skill      string
	Title      string
	Passage    *string
	Transcript *string
	LevelRules []models.LevelRule
	Active     bool
}

// QuestionDraft is a question with its key as an admin writes it.
type QuestionDraft struct {
	Type         string
	Prompt       string
	Options      []string
	CorrectIndex *int
	Accepted     []string
	Explanation  string
}

// PracticeSets lists drafts and published sets of one skill, or of all of them.
func (s *AdminService) PracticeSets(ctx context.Context, skill string) ([]models.PracticeSet, error) {
	skills := append(slices.Clone(models.PracticeSkills), models.SkillPretest)
	if skill != "" {
		skills = []string{skill}
	}

	return s.Store.Practice.Sets(ctx, skills, false)
}

// PracticeSet returns one set with its keys.
func (s *AdminService) PracticeSet(ctx context.Context, id uint) (*models.PracticeSet, []models.PracticeQuestion, error) {
	set, err := s.Store.Practice.Set(ctx, id)
	if err != nil {
		return nil, nil, notFound(err, msgSetNotFound)
	}
	questions, err := s.Store.Practice.Questions(ctx, id)
	if err != nil {
		return nil, nil, fmt.Errorf("questions: %w", err)
	}

	return set, questions, nil
}

// checkLevelRules wants distinct levels above A1 whose thresholds rise with the level.
func checkLevelRules(rules []models.LevelRule) bool {
	sorted := slices.Clone(rules)
	slices.SortFunc(sorted, func(a, b models.LevelRule) int { return levelIndex(a.Level) - levelIndex(b.Level) })
	for i, r := range sorted {
		if levelIndex(r.Level) < 1 || r.MinPercent < 1 || r.MinPercent > 100 {
			return false
		}
		if i > 0 && (r.Level == sorted[i-1].Level || r.MinPercent <= sorted[i-1].MinPercent) {
			return false
		}
	}

	return true
}

// publishableSet reports what a set still lacks before students may see it.
func publishableSet(set *models.PracticeSet, questions []models.PracticeQuestion) error {
	missing := func(what string) error { return invalid("active", "Before publishing, add "+what+".") }
	hasPassage := strings.TrimSpace(deref(set.Passage)) != ""
	allMCQ := !slices.ContainsFunc(questions, func(q models.PracticeQuestion) bool { return q.Type != models.QuestionMCQ })

	switch set.Skill {
	case models.SkillListening:
		if set.AudioPath == nil || strings.TrimSpace(deref(set.Transcript)) == "" {
			return missing("the audio and its transcript")
		}
		if len(questions) == 0 || !allMCQ {
			return missing("multiple-choice questions")
		}
	case models.SkillReading:
		if !hasPassage || len(questions) == 0 || !allMCQ {
			return missing("a passage and multiple-choice questions")
		}
	case models.SkillStructure:
		if len(questions) == 0 {
			return missing("questions")
		}
	case models.SkillWrittenExpression:
		if !hasPassage {
			return missing("the writing prompt")
		}
	case models.SkillPretest:
		if len(questions) == 0 || len(set.LevelRules) != len(cefrLevels)-1 {
			return missing("questions and a level rule for each of A2, B1, B2 and C1")
		}
	}

	return nil
}

func sameContent(set *models.PracticeSet, in SetInput) bool {
	return set.Skill == in.Skill && set.Title == strings.TrimSpace(in.Title) && deref(set.Passage) == deref(blankToNil(in.Passage)) &&
		deref(set.Transcript) == deref(blankToNil(in.Transcript)) && slices.Equal(set.LevelRules, in.LevelRules)
}

// SavePracticeSet creates a draft (id 0) or updates a set. A published set accepts only a change of Active.
func (s *AdminService) SavePracticeSet(ctx context.Context, id uint, in SetInput) (*models.PracticeSet, error) {
	if in.LevelRules == nil {
		in.LevelRules = []models.LevelRule{}
	}
	problems := ValidationError{}
	if !slices.Contains(models.PracticeSkills, in.Skill) && in.Skill != models.SkillPretest {
		problems["skill"] = "The selected skill is invalid."
	}
	if strings.TrimSpace(in.Title) == "" {
		problems["title"] = "The title field is required."
	}
	if !checkLevelRules(in.LevelRules) {
		problems["level_rules"] = "Use distinct levels from A2 to C1 with thresholds from 1 to 100 that rise with the level."
	}
	if id == 0 && in.Active {
		problems["active"] = "Save the draft, add its content, then publish."
	}
	if len(problems) > 0 {
		return nil, problems
	}

	var out *models.PracticeSet
	err := s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		set := &models.PracticeSet{Skill: in.Skill}
		var questions []models.PracticeQuestion
		if id != 0 {
			var err error
			if set, err = tx.Practice.LockSet(ctx, id); err != nil {
				return notFound(err, msgSetNotFound)
			}
			if questions, err = tx.Practice.Questions(ctx, id); err != nil {
				return fmt.Errorf("questions: %w", err)
			}
		}

		switch {
		case set.PublishedAt != nil && !sameContent(set, in):
			return errPublishedSet
		case set.Skill != in.Skill:
			return invalid("skill", "The skill of a set cannot change.")
		case set.PublishedAt == nil:
			set.Title, set.Passage, set.Transcript, set.LevelRules = strings.TrimSpace(in.Title), blankToNil(in.Passage), blankToNil(in.Transcript), in.LevelRules
		}

		set.Active = in.Active
		if in.Active && set.PublishedAt == nil {
			if err := publishableSet(set, questions); err != nil {
				return err
			}
			now := s.Now()
			set.PublishedAt = &now
		}
		if err := tx.Practice.SaveSet(ctx, set); err != nil {
			return fmt.Errorf("save set: %w", err)
		}
		if set.Active && set.Skill == models.SkillPretest {
			if err := tx.Practice.DeactivateOtherPretests(ctx, set.ID); err != nil {
				return fmt.Errorf("withdraw other placement tests: %w", err)
			}
		}
		out = set

		return nil
	})

	return out, err
}

// draft runs fn on a set that has never been published, holding its row so it cannot be published meanwhile.
func (s *AdminService) draft(ctx context.Context, id uint, fn func(tx *repositories.Store, set *models.PracticeSet) error) error {
	return s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		set, err := tx.Practice.LockSet(ctx, id)
		if err != nil {
			return notFound(err, msgSetNotFound)
		}
		if set.PublishedAt != nil {
			return errPublishedSet
		}

		return fn(tx, set)
	})
}

func questionRow(set *models.PracticeSet, position int, q QuestionDraft) (models.PracticeQuestion, bool) {
	row := models.PracticeQuestion{
		SetID: set.ID, Position: position, Type: q.Type, Prompt: strings.TrimSpace(q.Prompt),
		Options: []string{}, Accepted: []string{}, Explanation: strings.TrimSpace(q.Explanation),
	}
	blank := func(v string) bool { return strings.TrimSpace(v) == "" }
	if row.Prompt == "" || row.Explanation == "" {
		return row, false
	}

	switch q.Type {
	case models.QuestionMCQ:
		if len(q.Options) < 2 || len(q.Options) > 6 || slices.ContainsFunc(q.Options, blank) ||
			q.CorrectIndex == nil || *q.CorrectIndex < 0 || *q.CorrectIndex >= len(q.Options) {
			return row, false
		}
		row.Options, row.CorrectIndex = q.Options, q.CorrectIndex
	case models.QuestionFillBlank:
		if len(q.Accepted) == 0 || slices.ContainsFunc(q.Accepted, blank) {
			return row, false
		}
		row.Accepted = q.Accepted
	default:
		return row, false
	}

	return row, true
}

// ReplacePracticeQuestions sets all questions of a draft.
func (s *AdminService) ReplacePracticeQuestions(ctx context.Context, id uint, in []QuestionDraft) error {
	return s.draft(ctx, id, func(tx *repositories.Store, set *models.PracticeSet) error {
		if set.Skill == models.SkillWrittenExpression || set.Skill == models.SkillSpeaking {
			return invalid("questions", "This category has no questions.")
		}
		if len(in) > maxPracticeQuestions {
			return invalid("questions", "A set may hold at most 100 questions.")
		}

		rows := make([]models.PracticeQuestion, len(in))
		for i, q := range in {
			row, ok := questionRow(set, i+1, q)
			if !ok {
				return invalid("questions."+strconv.Itoa(i), "A question needs a prompt, an explanation and a key: 2 to 6 options with a correct index (mcq), or accepted answers (fill_blank).")
			}
			rows[i] = row
		}

		return tx.Practice.ReplaceQuestions(ctx, set.ID, rows)
	})
}

// ReplacePracticeAudio stores the audio of a draft listening set or placement test.
func (s *AdminService) ReplacePracticeAudio(ctx context.Context, id uint, ext string, audio io.Reader) error {
	key := fmt.Sprintf("audio/practice-%d-%s.%s", id, strings.ToLower(rand.Text()), ext)
	var old *string

	err := s.draft(ctx, id, func(tx *repositories.Store, set *models.PracticeSet) error {
		if set.Skill != models.SkillListening && set.Skill != models.SkillPretest {
			return invalid("audio", "This category does not take audio.")
		}
		if err := s.Storage.Put(key, audio); err != nil {
			return fmt.Errorf("store audio: %w", err)
		}
		old, set.AudioPath = set.AudioPath, &key

		return tx.Practice.SaveSet(ctx, set)
	})
	if err != nil {
		s.releasePracticeAudio(ctx, key)

		return err
	}
	if old != nil {
		s.releasePracticeAudio(ctx, *old)
	}

	return nil
}

// releasePracticeAudio deletes a file no set points at (a duplicate shares its original's).
func (s *AdminService) releasePracticeAudio(ctx context.Context, key string) {
	used, err := s.Store.Practice.AudioInUse(ctx, key)
	if err == nil && !used {
		err = s.Storage.Delete(key)
	}
	if err != nil {
		slog.Warn("release practice audio", "key", key, "error", err)
	}
}

// DuplicatePracticeSet copies a set into a new draft: the way to update published content.
func (s *AdminService) DuplicatePracticeSet(ctx context.Context, id uint) (*models.PracticeSet, error) {
	set, questions, err := s.PracticeSet(ctx, id)
	if err != nil {
		return nil, err
	}

	copied := *set
	copied.ID, copied.Active, copied.PublishedAt = 0, false, nil
	copied.CreatedAt, copied.UpdatedAt = s.Now(), s.Now()

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Practice.SaveSet(ctx, &copied); err != nil {
			return fmt.Errorf("copy set: %w", err)
		}
		for i := range questions {
			questions[i].ID, questions[i].SetID = 0, copied.ID
		}

		return tx.Practice.ReplaceQuestions(ctx, copied.ID, questions)
	})
	if err != nil {
		return nil, err
	}

	return &copied, nil
}

// DeletePracticeSet removes a draft.
func (s *AdminService) DeletePracticeSet(ctx context.Context, id uint) error {
	var audio *string
	err := s.draft(ctx, id, func(tx *repositories.Store, set *models.PracticeSet) error {
		audio = set.AudioPath

		return tx.Practice.DeleteSet(ctx, set.ID)
	})
	if err == nil && audio != nil {
		s.releasePracticeAudio(ctx, *audio)
	}

	return err
}
