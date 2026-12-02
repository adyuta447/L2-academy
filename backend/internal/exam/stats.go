package exam

import (
	"context"
	"fmt"
	"math"

	"gorm.io/gorm"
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
func (s *Service) ItemStats(ctx context.Context, tryoutID uint) (completed int, items []ItemStat, err error) {
	db := s.DB.WithContext(ctx)
	return itemStats(db, tryoutID)
}

func itemStats(db *gorm.DB, tryoutID uint) (int, []ItemStat, error) {
	var completed int
	if err := db.Raw(`SELECT count(*) FROM exam_sessions WHERE tryout_id = ? AND status = 'completed'`, tryoutID).Scan(&completed).Error; err != nil {
		return 0, nil, fmt.Errorf("count completed sessions: %w", err)
	}

	var rows []struct { // flat on purpose: GORM would read the nested Picks struct as a relation
		QuestionID   uint
		SectionID    uint
		SectionKind  string
		Part         *string
		QuestionType *string
		AnswerKey    string
		A, B, C, D   int
		Correct      int
	}
	err := db.Raw(`
		SELECT q.id AS question_id, s.id AS section_id, s.kind AS section_kind, q.part, q.question_type, q.answer_key,
		       count(*) FILTER (WHERE a.selected = 'A') AS a, count(*) FILTER (WHERE a.selected = 'B') AS b,
		       count(*) FILTER (WHERE a.selected = 'C') AS c, count(*) FILTER (WHERE a.selected = 'D') AS d,
		       count(*) FILTER (WHERE a.is_correct) AS correct
		FROM questions q
		JOIN tryout_sections s ON s.id = q.section_id
		LEFT JOIN exam_answers a ON a.question_id = q.id
		     AND a.session_id IN (SELECT id FROM exam_sessions WHERE tryout_id = ? AND status = 'completed')
		WHERE s.tryout_id = ?
		GROUP BY q.id, s.id, s.position, s.kind
		ORDER BY s.position, q.position, q.id`, tryoutID, tryoutID).Scan(&rows).Error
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
