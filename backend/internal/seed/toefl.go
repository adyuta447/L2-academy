package seed

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/storage"
	"github.com/l2-academy/backend/internal/toefl"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const itp01Code = "ITP-SIM-01"

// ensurePlaceholderAudio writes the silent clip the seeded listening stimuli point at (A-36), unless it exists.
func ensurePlaceholderAudio(files storage.Storage) error {
	f, err := files.Open(placeholderKey)
	if err == nil {
		return f.Close()
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return fmt.Errorf("check %s: %w", placeholderKey, err)
	}

	return files.Put(placeholderKey, bytes.NewReader(silentWAV(placeholderSeconds, placeholderRate)))
}

// seedReferenceData inserts the estimated score tables and CEFR cut scores.
// ON CONFLICT DO NOTHING keeps whatever an admin has edited since.
func seedReferenceData(tx *gorm.DB) error {
	var conversions []models.ScoreConversion
	for _, spec := range toefl.Level1 {
		for raw, scaled := range toefl.EstimateTable(spec.Kind) {
			conversions = append(conversions, models.ScoreConversion{
				SectionKind: string(spec.Kind), CorrectCount: raw, ScaledScore: scaled, IsEstimate: true,
			})
		}
	}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&conversions).Error; err != nil {
		return fmt.Errorf("score conversions: %w", err)
	}

	cuts := make([]models.CefrCutScore, len(toefl.CefrCuts))
	for i, c := range toefl.CefrCuts {
		cuts[i] = models.CefrCutScore{
			Level: c.Level, TotalMin: c.TotalMin, ListeningMin: c.ListeningMin, StructureMin: c.StructureMin,
			ReadingMin: c.ReadingMin, Source: toefl.CefrSource,
		}
	}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&cuts).Error; err != nil {
		return fmt.Errorf("cefr cut scores: %w", err)
	}

	return nil
}

// seedTryout inserts the ITP-SIM-01 package, or nothing when its code already exists: once a package is
// in the database it belongs to the admins, and re-seeding must not undo their edits (or duplicate questions).
func seedTryout(tx *gorm.DB) error {
	var existing int64
	if err := tx.Model(&models.Tryout{}).Where("code = ?", itp01Code).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}

	pack, err := loadPack(itp01, "data/itp-01")
	if err != nil {
		return err
	}

	description := "A full-length TOEFL ITP-style simulation: 140 original questions in 115 minutes. This is practice material, not an official ETS test. " +
		"Listening plays a silent placeholder clip until real recordings are uploaded."
	tryout := models.Tryout{Code: itp01Code, Title: "L2 ITP-Style Practice Test 1", Description: &description, IsActive: true}
	if err := tx.Create(&tryout).Error; err != nil {
		return fmt.Errorf("create tryout: %w", err)
	}

	for i, spec := range toefl.Level1 {
		section := models.TryoutSection{TryoutID: tryout.ID, Kind: string(spec.Kind), Position: spec.Position, Title: spec.Title, DurationSeconds: spec.DurationSeconds}
		if err := tx.Create(&section).Error; err != nil {
			return fmt.Errorf("create %s section: %w", spec.Kind, err)
		}
		if err := insertSection(tx, section, pack[i]); err != nil {
			return fmt.Errorf("%s: %w", spec.Kind, err)
		}
	}

	return nil
}

func insertSection(tx *gorm.DB, section models.TryoutSection, pack packSection) error {
	position := 0
	insert := func(stimulusID *uint, q packQuestion) error {
		position++

		row, err := questionRow(section.ID, stimulusID, position, q)
		if err != nil {
			return fmt.Errorf("question %d: %w", position, err)
		}

		return tx.Create(&row).Error
	}

	for _, q := range pack.Questions {
		if err := insert(nil, q); err != nil {
			return err
		}
	}

	for i, st := range pack.Stimuli {
		row := models.Stimulus{SectionID: section.ID, Kind: st.Kind, Position: i + 1, Title: &st.Title}
		switch st.Kind {
		case "audio":
			audio, seconds := placeholderKey, placeholderSeconds
			row.AudioPath, row.AudioDurationSeconds, row.Transcript = &audio, &seconds, &st.Transcript
		default:
			row.Passage = &st.Passage
		}
		if err := tx.Create(&row).Error; err != nil {
			return fmt.Errorf("stimulus %d: %w", i+1, err)
		}

		for _, q := range st.Questions {
			if err := insert(&row.ID, q); err != nil {
				return err
			}
		}
	}

	return nil
}

// questionRow converts a pack question. Written Expression options are the four underlined segments.
func questionRow(sectionID uint, stimulusID *uint, position int, q packQuestion) (models.Question, error) {
	row := models.Question{
		SectionID: sectionID, StimulusID: stimulusID, Position: position, Prompt: q.Prompt,
		AnswerKey: q.AnswerKey, Explanation: &q.Explanation,
	}
	if q.Part != "" {
		row.Part = &q.Part
	}
	if q.QuestionType != "" {
		row.QuestionType = &q.QuestionType
	}

	if q.Part == toefl.PartWrittenExpression {
		segments, err := toefl.ParseUnderlines(q.Prompt)
		if err != nil {
			return row, err
		}
		row.OptionA, row.OptionB, row.OptionC, row.OptionD = segments[0], segments[1], segments[2], segments[3]

		return row, nil
	}

	row.OptionA, row.OptionB, row.OptionC, row.OptionD = q.Options["A"], q.Options["B"], q.Options["C"], q.Options["D"]

	return row, nil
}
