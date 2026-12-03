package services

import (
	"testing"

	"github.com/l2-academy/backend/internal/models"
)

func TestGrade(t *testing.T) {
	one, zero, nine := 1, 0, 9
	text := func(s string) *string { return &s }
	questions := []models.PracticeQuestion{
		{ID: 1, Type: models.QuestionMCQ, Options: []string{"a", "b"}, CorrectIndex: &one},
		{ID: 2, Type: models.QuestionFillBlank, Accepted: []string{"hasn't been", "has not been"}},
		{ID: 3, Type: models.QuestionMCQ, Options: []string{"a", "b"}, CorrectIndex: &zero},
	}

	graded, score, err := grade(questions, []SubmittedAnswer{{QuestionID: 2, Text: text("  Hasn’t   BEEN. ")}, {QuestionID: 1, Selected: &one}})
	if err != nil || score != 2 || len(graded) != 3 || !graded[0].Correct || !graded[1].Correct || graded[2].Correct {
		t.Errorf("grade = %+v, %d, %v; want the first two right and the unanswered third wrong", graded, score, err)
	}
	if _, score, _ := grade(questions, []SubmittedAnswer{{QuestionID: 2, Text: text("hasnt been")}}); score != 0 {
		t.Error("a missing apostrophe must not pass")
	}

	for name, answers := range map[string][]SubmittedAnswer{
		"unknown question": {{QuestionID: 7}},
		"same twice":       {{QuestionID: 1}, {QuestionID: 1}},
		"no such option":   {{QuestionID: 1, Selected: &nine}},
	} {
		if _, _, err := grade(questions, answers); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestLevelFor(t *testing.T) {
	rules := []models.LevelRule{{Level: "B1", MinPercent: 50}, {Level: "A2", MinPercent: 30}, {Level: "C1", MinPercent: 90}}
	for score, want := range map[int]string{0: "A1", 2: "A1", 3: "A2", 5: "B1", 8: "B1", 9: "C1", 10: "C1"} {
		if got := levelFor(rules, score, 10); got == nil || *got != want {
			t.Errorf("levelFor(%d/10) = %v, want %s", score, got, want)
		}
	}
	if levelFor(nil, 10, 10) != nil {
		t.Error("a set without rules gives no level")
	}
}

func TestCheckLevelRules(t *testing.T) {
	rule := func(level string, p int) models.LevelRule { return models.LevelRule{Level: level, MinPercent: p} }
	if !checkLevelRules([]models.LevelRule{rule("B2", 70), rule("A2", 20)}) {
		t.Error("rising thresholds in any order are valid")
	}
	for name, rules := range map[string][]models.LevelRule{
		"A1 is the floor":       {rule("A1", 10)},
		"unknown level":         {rule("C2", 10)},
		"out of range":          {rule("A2", 101)},
		"twice":                 {rule("A2", 10), rule("A2", 20)},
		"higher level is lower": {rule("A2", 50), rule("B1", 40)},
	} {
		if checkLevelRules(rules) {
			t.Errorf("%s: want invalid", name)
		}
	}
}
