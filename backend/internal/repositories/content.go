package repositories

import (
	"context"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

// ContentRepository reads and writes what a test contains: stimuli and questions.
type ContentRepository struct{ db *gorm.DB }

// ── stimuli ────────────────────────────────────────────────────────────────

// Stimulus returns ErrNotFound when the stimulus is not part of the section.
func (r ContentRepository) Stimulus(ctx context.Context, id, sectionID uint) (*models.Stimulus, error) {
	var s models.Stimulus
	if err := r.db.WithContext(ctx).Where("id = ? AND section_id = ?", id, sectionID).First(&s).Error; err != nil {
		return nil, err
	}

	return &s, nil
}

// Stimuli returns the section's stimuli in display order.
func (r ContentRepository) Stimuli(ctx context.Context, sectionID uint) ([]models.Stimulus, error) {
	var rows []models.Stimulus
	err := r.db.WithContext(ctx).Where("section_id = ?", sectionID).Order("position, id").Find(&rows).Error

	return rows, err
}

// QuestionsPerStimulus counts the section's questions by the stimulus they hang on.
func (r ContentRepository) QuestionsPerStimulus(ctx context.Context, sectionID uint) (map[uint]int64, error) {
	var rows []struct {
		StimulusID uint
		N          int64
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT stimulus_id, count(*) AS n FROM questions WHERE section_id = ? AND stimulus_id IS NOT NULL GROUP BY 1`, sectionID).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make(map[uint]int64, len(rows))
	for _, row := range rows {
		out[row.StimulusID] = row.N
	}

	return out, nil
}

// CountStimulusQuestions counts the questions on one stimulus.
func (r ContentRepository) CountStimulusQuestions(ctx context.Context, stimulusID uint) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Question{}).Where("stimulus_id = ?", stimulusID).Count(&n).Error

	return n, err
}

// NextStimulusPosition is one past the section's last stimulus.
func (r ContentRepository) NextStimulusPosition(ctx context.Context, sectionID uint) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`SELECT COALESCE(max(position), 0) + 1 FROM stimuli WHERE section_id = ?`, sectionID).Scan(&n).Error

	return n, err
}

// CreateStimulus inserts a stimulus.
func (r ContentRepository) CreateStimulus(ctx context.Context, s *models.Stimulus) error {
	return r.db.WithContext(ctx).Create(s).Error
}

// UpdateStimulus writes changes to the stimulus.
func (r ContentRepository) UpdateStimulus(ctx context.Context, s *models.Stimulus, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(s).Updates(changes).Error
}

// ReloadStimulus reads the row again into s.
func (r ContentRepository) ReloadStimulus(ctx context.Context, s *models.Stimulus) error {
	return r.db.WithContext(ctx).First(s, s.ID).Error
}

// DeleteStimulus removes a stimulus.
func (r ContentRepository) DeleteStimulus(ctx context.Context, s *models.Stimulus) error {
	return r.db.WithContext(ctx).Delete(s).Error
}

// AudioPaths lists the storage keys a package's stimuli point at.
func (r ContentRepository) AudioPaths(ctx context.Context, tryoutID uint) ([]string, error) {
	var keys []string
	err := r.db.WithContext(ctx).Raw(`SELECT st.audio_path FROM stimuli st JOIN tryout_sections s ON s.id = st.section_id
		WHERE s.tryout_id = ? AND st.audio_path IS NOT NULL`, tryoutID).Scan(&keys).Error

	return keys, err
}

// AudioInUse reports whether any stimulus still points at key.
func (r ContentRepository) AudioInUse(ctx context.Context, key string) (bool, error) {
	var used bool
	err := r.db.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM stimuli WHERE audio_path = ?)`, key).Scan(&used).Error

	return used, err
}

// AudioStimulus finds an audio stimulus of the package. SectionID is 0 when there is none.
func (r ContentRepository) AudioStimulus(ctx context.Context, id, tryoutID uint) (sectionID uint, audioPath *string, err error) {
	var row struct {
		SectionID uint
		AudioPath *string
	}
	err = r.db.WithContext(ctx).Raw(`
		SELECT s.section_id, s.audio_path FROM stimuli s JOIN tryout_sections ts ON ts.id = s.section_id
		WHERE s.id = ? AND ts.tryout_id = ? AND s.kind = 'audio'`, id, tryoutID).Scan(&row).Error

	return row.SectionID, row.AudioPath, err
}

// HasStimulus reports whether the section has a stimulus with this id and kind.
func (r ContentRepository) HasStimulus(ctx context.Context, id, sectionID uint, kind string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Stimulus{}).Where("id = ? AND section_id = ? AND kind = ?", id, sectionID, kind).Count(&n).Error

	return n > 0, err
}

// ReviewStimulus is a stimulus with the transcript, which only the review page and admins see.
type ReviewStimulus struct {
	ID         uint
	SectionID  uint
	Kind       string
	Title      *string
	Passage    *string
	HasAudio   bool
	Transcript *string
}

// ReviewStimuli lists every stimulus of a package in test order.
func (r ContentRepository) ReviewStimuli(ctx context.Context, tryoutID uint) ([]ReviewStimulus, error) {
	var rows []ReviewStimulus
	err := r.db.WithContext(ctx).Raw(`
		SELECT st.id, st.section_id, st.kind, st.title, st.passage, st.audio_path IS NOT NULL AS has_audio, st.transcript
		FROM stimuli st JOIN tryout_sections s ON s.id = st.section_id
		WHERE s.tryout_id = ? ORDER BY s.position, st.position, st.id`, tryoutID).Scan(&rows).Error

	return rows, err
}

// ── questions ──────────────────────────────────────────────────────────────

// QuestionCount is the number of questions for one (section kind, part, question type).
type QuestionCount struct {
	Kind         string
	Part         string
	QuestionType string
	N            int
	NoStimulus   int
}

// QuestionCounts is the basis of every completeness view of a package.
func (r ContentRepository) QuestionCounts(ctx context.Context, tryoutID uint) ([]QuestionCount, error) {
	var rows []QuestionCount
	err := r.db.WithContext(ctx).Raw(`
		SELECT s.kind, COALESCE(q.part, '') AS part, COALESCE(q.question_type, '') AS question_type, count(*) AS n,
		       count(*) FILTER (WHERE s.kind <> 'structure' AND q.stimulus_id IS NULL) AS no_stimulus
		FROM questions q JOIN tryout_sections s ON s.id = q.section_id
		WHERE s.tryout_id = ? GROUP BY 1, 2, 3`, tryoutID).Scan(&rows).Error

	return rows, err
}

// CountSectionQuestions counts a section's questions.
func (r ContentRepository) CountSectionQuestions(ctx context.Context, sectionID uint) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`SELECT count(*) FROM questions WHERE section_id = ?`, sectionID).Scan(&n).Error

	return n, err
}

// Question returns ErrNotFound when the question is not part of the section.
func (r ContentRepository) Question(ctx context.Context, id, sectionID uint) (*models.Question, error) {
	var q models.Question
	if err := r.db.WithContext(ctx).Where("id = ? AND section_id = ?", id, sectionID).First(&q).Error; err != nil {
		return nil, err
	}

	return &q, nil
}

// Questions returns the section's questions in display order, including the answer keys.
func (r ContentRepository) Questions(ctx context.Context, sectionID uint) ([]models.Question, error) {
	var rows []models.Question
	err := r.db.WithContext(ctx).Where("section_id = ?", sectionID).Order("position, id").Find(&rows).Error

	return rows, err
}

// StimulusChoices returns the section's stimuli with only what a picker needs.
func (r ContentRepository) StimulusChoices(ctx context.Context, sectionID uint) ([]models.Stimulus, error) {
	var rows []models.Stimulus
	err := r.db.WithContext(ctx).Select("id", "kind", "title", "position").Where("section_id = ?", sectionID).Order("position, id").Find(&rows).Error

	return rows, err
}

// QuestionNumber is the 1-based place of q among its section's questions, ordered by (position, id).
func (r ContentRepository) QuestionNumber(ctx context.Context, q *models.Question) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`SELECT count(*) FROM questions WHERE section_id = ? AND (position, id) <= (?, ?)`, q.SectionID, q.Position, q.ID).Scan(&n).Error

	return n, err
}

// NextQuestionPosition is one past the section's last question.
func (r ContentRepository) NextQuestionPosition(ctx context.Context, sectionID uint) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`SELECT COALESCE(max(position), 0) + 1 FROM questions WHERE section_id = ?`, sectionID).Scan(&n).Error

	return n, err
}

// CreateQuestion inserts a question.
func (r ContentRepository) CreateQuestion(ctx context.Context, q *models.Question) error {
	return r.db.WithContext(ctx).Create(q).Error
}

// UpdateQuestion writes changes to the question.
func (r ContentRepository) UpdateQuestion(ctx context.Context, q *models.Question, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(q).Updates(changes).Error
}

// ReloadQuestion reads the row again into q.
func (r ContentRepository) ReloadQuestion(ctx context.Context, q *models.Question) error {
	return r.db.WithContext(ctx).First(q, q.ID).Error
}

// DeleteQuestion removes a question; a saved answer makes it fail with ErrForeignKey.
func (r ContentRepository) DeleteQuestion(ctx context.Context, q *models.Question) error {
	return r.db.WithContext(ctx).Delete(q).Error
}

// QuestionSection returns the section of a question of the package, or 0.
func (r ContentRepository) QuestionSection(ctx context.Context, questionID, tryoutID uint) (uint, error) {
	var id uint
	err := r.db.WithContext(ctx).Raw(`SELECT q.section_id FROM questions q JOIN tryout_sections ts ON ts.id = q.section_id WHERE q.id = ? AND ts.tryout_id = ?`, questionID, tryoutID).Scan(&id).Error

	return id, err
}

// IDsInSection filters ids down to the questions of the section.
func (r ContentRepository) IDsInSection(ctx context.Context, sectionID uint, ids []uint) ([]uint, error) {
	var found []uint
	err := r.db.WithContext(ctx).Raw(`SELECT id FROM questions WHERE section_id = ? AND id IN ?`, sectionID, ids).Scan(&found).Error

	return found, err
}
