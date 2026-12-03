package services

import (
	"context"
	"strconv"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
)

// ScoreTables returns every conversion row and the CEFR cut scores, highest first.
func (s *AdminService) ScoreTables(ctx context.Context) ([]models.ScoreConversion, []models.CefrCutScore, error) {
	conversions, err := s.Store.Scores.Conversions(ctx)
	if err != nil {
		return nil, nil, err
	}
	cuts, err := s.Store.Scores.CutScores(ctx)
	if err != nil {
		return nil, nil, err
	}

	return conversions, cuts, nil
}

// ConversionPair maps a number of correct answers to a scaled score.
type ConversionPair struct{ CorrectCount, ScaledScore int }

// ReplaceConversions replaces one section's whole table. Rows must cover 0..n once each, stay within the
// section's scale and never decrease. Finished attempts keep the score they were given (A-11), so this only
// affects attempts finished afterwards.
func (s *AdminService) ReplaceConversions(ctx context.Context, spec toefl.SectionSpec, isEstimate bool, in []ConversionPair) error {
	n := spec.QuestionCount
	coverage := invalid("rows", "The rows must list every correct count from 0 to "+strconv.Itoa(n)+" exactly once.")
	if len(in) != n+1 {
		return coverage
	}

	scaled := make([]int, n+1)
	seen := make([]bool, n+1)
	for _, r := range in {
		cc := r.CorrectCount
		if cc < 0 || cc > n || seen[cc] {
			return coverage
		}
		if r.ScaledScore < spec.MinScaled || r.ScaledScore > spec.MaxScaled {
			return invalid("rows", "Every scaled score must be between "+strconv.Itoa(spec.MinScaled)+" and "+strconv.Itoa(spec.MaxScaled)+".")
		}

		seen[cc], scaled[cc] = true, r.ScaledScore
	}
	for cc := 1; cc <= n; cc++ {
		if scaled[cc] < scaled[cc-1] {
			return invalid("rows", "The scaled score must not decrease as the correct count rises.")
		}
	}

	rows := make([]models.ScoreConversion, n+1)
	for cc := range rows {
		rows[cc] = models.ScoreConversion{SectionKind: string(spec.Kind), CorrectCount: cc, ScaledScore: scaled[cc], IsEstimate: isEstimate}
	}

	return s.Store.Scores.ReplaceConversions(ctx, string(spec.Kind), rows)
}
