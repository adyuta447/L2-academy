package exam

import (
	"encoding/json"
	"fmt"
	"math"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
	"gorm.io/gorm"
)

const (
	disclaimer         = "Unofficial TOEFL ITP-style practice score. Not an ETS score."
	disclaimerEstimate = " Score conversion is an estimate."
)

// Report is the score snapshot stored with a finished session and served as the result page. It is computed
// once, at finish, so a later edit to a conversion table never changes a score someone already received (A-11).
type Report struct {
	Score      ScoreSummary    `json:"score"`
	Sections   []SectionResult `json:"sections"`
	Breakdown  []BreakdownRow  `json:"breakdown"`
	Disclaimer string          `json:"disclaimer"`
}

type ScoreSummary struct {
	Total      int    `json:"total"`
	Min        int    `json:"min"`
	Max        int    `json:"max"`
	Cefr       string `json:"cefr"`
	IsEstimate bool   `json:"is_estimate"`
}

type SectionResult struct {
	ID               uint   `json:"id"`
	Kind             string `json:"kind"`
	Title            string `json:"title"`
	Correct          int    `json:"correct"`
	Wrong            int    `json:"wrong"`
	Unanswered       int    `json:"unanswered"`
	TotalQuestions   int    `json:"total_questions"`
	ScaledScore      int    `json:"scaled_score"`
	Min              int    `json:"min"`
	Max              int    `json:"max"`
	Cefr             string `json:"cefr"`
	TimeSpentSeconds int    `json:"time_spent_seconds"`
}

type BreakdownRow struct {
	Section  string  `json:"section"`
	Group    string  `json:"group"` // part | question_type
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Correct  int     `json:"correct"`
	Total    int     `json:"total"`
	Accuracy float64 `json:"accuracy"`
}

// Percent is part/whole as 0-100 with one decimal, and 0 for an empty whole.
func Percent(part, whole int) float64 {
	if whole == 0 {
		return 0
	}

	return math.Round(float64(part)*1000/float64(whole)) / 10
}

type scoreRow struct {
	SectionID    uint
	Kind         string
	Position     int
	Title        string
	Part         string
	QuestionType string
	Total        int
	Answered     int
	Correct      int
	TimeSpent    int
}

// score grades a session whose answers have just been marked and stores the result. It runs inside finish's
// transaction: if a conversion table is incomplete the error rolls the whole finish back and the student can retry
// once an admin has fixed the table, instead of being handed a wrong score.
func (s *Service) score(tx *gorm.DB, sess *models.ExamSession) error {
	var rows []scoreRow
	err := tx.Raw(`
		SELECT s.id AS section_id, s.kind, s.position, s.title, COALESCE(q.part, '') AS part, COALESCE(q.question_type, '') AS question_type,
		       count(*) AS total,
		       count(*) FILTER (WHERE a.selected IS NOT NULL) AS answered,
		       count(*) FILTER (WHERE a.is_correct) AS correct,
		       COALESCE(sum(a.time_spent_seconds), 0) AS time_spent
		FROM questions q
		JOIN tryout_sections s ON s.id = q.section_id
		LEFT JOIN exam_answers a ON a.question_id = q.id AND a.session_id = ?
		WHERE s.tryout_id = ?
		GROUP BY s.id, s.kind, s.position, s.title, q.part, q.question_type`, sess.ID, sess.TryoutID).Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("aggregate answers: %w", err)
	}

	var conversions []models.ScoreConversion
	if err := tx.Find(&conversions).Error; err != nil {
		return fmt.Errorf("load conversion tables: %w", err)
	}
	tables := map[toefl.SectionKind]map[int]toefl.ConversionRow{}
	for _, c := range conversions {
		kind := toefl.SectionKind(c.SectionKind)
		if tables[kind] == nil {
			tables[kind] = map[int]toefl.ConversionRow{}
		}
		tables[kind][c.CorrectCount] = toefl.ConversionRow{Scaled: c.ScaledScore, Estimate: c.IsEstimate}
	}

	var cutRows []models.CefrCutScore
	if err := tx.Order("total_min DESC").Find(&cutRows).Error; err != nil {
		return fmt.Errorf("load cut scores: %w", err)
	}
	cuts := make([]toefl.CefrCut, len(cutRows))
	for i, c := range cutRows {
		cuts[i] = toefl.CefrCut{Level: c.Level, TotalMin: c.TotalMin, ListeningMin: c.ListeningMin, StructureMin: c.StructureMin, ReadingMin: c.ReadingMin}
	}

	report, scaled, err := buildReport(rows, tables, cuts)
	if err != nil {
		return err
	}

	raw, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("encode score report: %w", err)
	}

	return s.set(tx, sess, map[string]any{
		"listening_score": scaled[toefl.Listening], "structure_score": scaled[toefl.Structure], "reading_score": scaled[toefl.Reading],
		"total_score": report.Score.Total, "cefr_level": report.Score.Cefr, "score_report": raw,
	})
}

// buildReport is the arithmetic of scoring, kept free of the database.
func buildReport(rows []scoreRow, tables map[toefl.SectionKind]map[int]toefl.ConversionRow, cuts []toefl.CefrCut) (*Report, map[toefl.SectionKind]int, error) {
	type totals struct {
		id                                  uint
		title                               string
		total, answered, correct, timeSpent int
	}
	bySection := map[toefl.SectionKind]*totals{}
	byKey := map[toefl.SectionKind]map[string]*totals{}

	for _, r := range rows {
		kind := toefl.SectionKind(r.Kind)
		if bySection[kind] == nil {
			bySection[kind], byKey[kind] = &totals{id: r.SectionID, title: r.Title}, map[string]*totals{}
		}

		key := r.Part
		if key == "" {
			key = r.QuestionType
		}
		if byKey[kind][key] == nil {
			byKey[kind][key] = &totals{}
		}

		for _, t := range []*totals{bySection[kind], byKey[kind][key]} {
			t.total += r.Total
			t.answered += r.Answered
			t.correct += r.Correct
			t.timeSpent += r.TimeSpent
		}
	}

	report := &Report{Disclaimer: disclaimer}
	scaled := map[toefl.SectionKind]int{}

	for _, spec := range toefl.Level1 {
		t := bySection[spec.Kind]
		if t == nil {
			return nil, nil, fmt.Errorf("score: test has no %s questions", spec.Kind)
		}

		value, estimate, err := toefl.Convert(tables[spec.Kind], t.correct)
		if err != nil {
			return nil, nil, fmt.Errorf("score conversion table incomplete for %s: %w", spec.Kind, err)
		}

		scaled[spec.Kind] = value
		report.Score.IsEstimate = report.Score.IsEstimate || estimate
		report.Sections = append(report.Sections, SectionResult{
			ID: t.id, Kind: string(spec.Kind), Title: t.title, Correct: t.correct, Wrong: t.answered - t.correct, Unanswered: t.total - t.answered,
			TotalQuestions: t.total, ScaledScore: value, Min: spec.MinScaled, Max: spec.MaxScaled,
			Cefr: toefl.SectionCEFR(cuts, spec.Kind, value), TimeSpentSeconds: t.timeSpent,
		})

		group := "part"
		if spec.Kind == toefl.Reading {
			group = "question_type"
		}
		for _, p := range spec.Parts {
			if k := byKey[spec.Kind][p.Key]; k != nil {
				report.Breakdown = append(report.Breakdown, BreakdownRow{
					Section: string(spec.Kind), Group: group, Key: p.Key, Label: p.Label, Correct: k.correct, Total: k.total, Accuracy: Percent(k.correct, k.total),
				})
			}
		}
	}

	report.Score.Total = toefl.Total(scaled[toefl.Listening], scaled[toefl.Structure], scaled[toefl.Reading])
	report.Score.Min, report.Score.Max = toefl.TotalMin, toefl.TotalMax
	report.Score.Cefr = toefl.CEFR(cuts, report.Score.Total)

	if report.Score.IsEstimate {
		report.Disclaimer += disclaimerEstimate
	}

	return report, scaled, nil
}
