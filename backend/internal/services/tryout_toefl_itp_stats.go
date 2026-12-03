package services

import (
	"context"
	"fmt"
	"math"

	"github.com/l2-academy/backend/internal/repositories"
)

// Picks counts how a cohort answered one question. Blank is everyone who finished without choosing an option.
type Picks struct {
	A     int `json:"A"`
	B     int `json:"B"`
	C     int `json:"C"`
	D     int `json:"D"`
	Blank int `json:"blank"`
}

// ItemStat is the cohort statistics of one question (PLAN §5.4): the cohort is every completed session of its test.
type ItemStat struct {
	QuestionID   uint     `json:"question_id"`
	SectionID    uint     `json:"-"`
	SectionKind  string   `json:"section_kind"`
	Number       int      `json:"number"`
	Part         *string  `json:"part"`
	QuestionType *string  `json:"question_type"`
	AnswerKey    string   `json:"answer_key"`
	PValue       *float64 `json:"p_value"`
	Picks        Picks    `json:"picks"`
}

// ItemStats returns the number of completed sessions and a row per question in display order.
// p_value is the share of the cohort that got it right, counting a blank as wrong, and null for an empty cohort.
func (s *TryoutToeflItpService) ItemStats(ctx context.Context, tryoutID uint) (completed int, items []ItemStat, err error) {
	return itemStats(ctx, s.Store, tryoutID)
}

func itemStats(ctx context.Context, store *repositories.Store, tryoutID uint) (int, []ItemStat, error) {
	completed, err := store.TryoutToeflItp.CountCompleted(ctx, tryoutID)
	if err != nil {
		return 0, nil, fmt.Errorf("count completed sessions: %w", err)
	}

	rows, err := store.TryoutToeflItp.ItemRows(ctx, tryoutID)
	if err != nil {
		return 0, nil, fmt.Errorf("item statistics: %w", err)
	}

	items, number, section := make([]ItemStat, len(rows)), 0, uint(0)
	for i, r := range rows {
		if r.SectionID != section {
			section, number = r.SectionID, 0
		}
		number++

		it := ItemStat{
			QuestionID: r.QuestionID, SectionID: r.SectionID, SectionKind: r.SectionKind, Number: number, Part: r.Part,
			QuestionType: r.QuestionType, AnswerKey: r.AnswerKey,
			Picks: Picks{A: r.A, B: r.B, C: r.C, D: r.D, Blank: completed - (r.A + r.B + r.C + r.D)},
		}
		if completed > 0 {
			p := math.Round(float64(r.Correct)*1000/float64(completed)) / 1000
			it.PValue = &p
		}

		items[i] = it
	}

	return completed, items, nil
}
