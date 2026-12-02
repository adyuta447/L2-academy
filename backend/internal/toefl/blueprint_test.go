package toefl

import "testing"

func TestBlueprintTotals(t *testing.T) {
	if got := TotalQuestions(); got != 140 {
		t.Errorf("TotalQuestions = %d, want 140", got)
	}
	if got := TotalDurationSeconds(); got != 115*60 {
		t.Errorf("TotalDurationSeconds = %d, want %d (115 minutes)", got, 115*60)
	}
}

func TestBlueprintSectionsAreConsistent(t *testing.T) {
	for i, s := range Level1 {
		if s.Position != i+1 {
			t.Errorf("%s position = %d, want %d", s.Kind, s.Position, i+1)
		}

		partTotal := 0
		for _, p := range s.Parts {
			partTotal += p.Count
		}
		if s.Kind != Reading && partTotal != s.QuestionCount {
			t.Errorf("%s: parts add up to %d, section has %d questions", s.Kind, partTotal, s.QuestionCount)
		}
	}

	// The total scale is the sum of the three section scales times 10/3: (31+31+31)*10/3 = 310, (68+68+67)*10/3 = 676.67 -> 677.
	if lo, hi := Level1[0].MinScaled+Level1[1].MinScaled+Level1[2].MinScaled, Level1[0].MaxScaled+Level1[1].MaxScaled+Level1[2].MaxScaled; lo*10/3 != TotalMin || (hi*10+1)/3 != TotalMax {
		t.Errorf("section scales (%d..%d) do not produce %d..%d", lo, hi, TotalMin, TotalMax)
	}
}

func TestSectionFor(t *testing.T) {
	if s, ok := SectionFor(Reading); !ok || s.MaxScaled != 67 {
		t.Errorf("SectionFor(Reading) = %+v, %v", s, ok)
	}
	if _, ok := SectionFor("nonsense"); ok {
		t.Error("SectionFor accepted an unknown kind")
	}
}

func TestShortfall(t *testing.T) {
	complete := func() map[string]int {
		return map[string]int{
			"listening/A": 30, "listening/B": 8, "listening/C": 12,
			"structure/structure": 15, "structure/written_expression": 25, "reading/": 50,
		}
	}

	tests := []struct {
		name   string
		mutate func(map[string]int)
		noStim int
		want   string
	}{
		{"complete", func(map[string]int) {}, 0, ""},
		{"part A short", func(m map[string]int) { m["listening/A"] = 12 }, 0, "Part A needs 30 questions (has 12)."},
		{"part B missing", func(m map[string]int) { delete(m, "listening/B") }, 0, "Part B needs 8 questions (has 0)."},
		{"too many in part C", func(m map[string]int) { m["listening/C"] = 13 }, 0, "Part C needs 12 questions (has 13)."},
		{"written expression", func(m map[string]int) { m["structure/written_expression"] = 24 }, 0, "Written Expression needs 25 questions (has 24)."},
		{"structure", func(m map[string]int) { m["structure/structure"] = 14 }, 0, "Structure needs 15 questions (has 14)."},
		{"reading", func(m map[string]int) { m["reading/"] = 49 }, 0, "Reading needs 50 questions (has 49)."},
		{"first failure wins", func(m map[string]int) { m["reading/"] = 0; m["listening/B"] = 1 }, 0, "Part B needs 8 questions (has 1)."},
		{"stimulus missing", func(map[string]int) {}, 2, "Every listening and reading question needs a stimulus."},
		{"counts beat stimulus", func(m map[string]int) { m["reading/"] = 1 }, 2, "Reading needs 50 questions (has 1)."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := complete()
			tt.mutate(m)

			if got := Shortfall(m, tt.noStim); got != tt.want {
				t.Errorf("Shortfall = %q, want %q", got, tt.want)
			}
		})
	}
}
