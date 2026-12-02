package toefl

import "testing"

func TestEstimateTable(t *testing.T) {
	for _, s := range Level1 {
		table := EstimateTable(s.Kind)

		if len(table) != s.QuestionCount+1 {
			t.Fatalf("%s: %d rows, want %d (0..n)", s.Kind, len(table), s.QuestionCount+1)
		}
		if table[0] != s.MinScaled || table[s.QuestionCount] != s.MaxScaled {
			t.Errorf("%s: ends at %d..%d, want %d..%d", s.Kind, table[0], table[s.QuestionCount], s.MinScaled, s.MaxScaled)
		}
		for raw := 1; raw < len(table); raw++ {
			if table[raw] < table[raw-1] {
				t.Errorf("%s: not monotonic at raw %d (%d after %d)", s.Kind, raw, table[raw], table[raw-1])
			}
		}
	}

	examples := []struct {
		kind SectionKind
		raw  int
		want int
	}{{Listening, 25, 50}, {Structure, 20, 50}, {Reading, 25, 49}}
	for _, e := range examples {
		if got := EstimateTable(e.kind)[e.raw]; got != e.want {
			t.Errorf("%s raw %d = %d, want %d", e.kind, e.raw, got, e.want)
		}
	}

	if EstimateTable("nonsense") != nil {
		t.Error("EstimateTable returned a table for an unknown kind")
	}
}
