package toefl

import "testing"

func TestTotal(t *testing.T) {
	tests := []struct{ l, s, r, want int }{
		{31, 31, 31, 310}, {68, 68, 67, 677}, {50, 50, 49, 497}, {55, 53, 55, 543}, {53, 54, 53, 533},
	}
	for _, tt := range tests {
		if got := Total(tt.l, tt.s, tt.r); got != tt.want {
			t.Errorf("Total(%d, %d, %d) = %d, want %d", tt.l, tt.s, tt.r, got, tt.want)
		}
	}
}

func TestCEFR(t *testing.T) {
	tests := []struct {
		total int
		want  string
	}{
		{677, "C1"}, {620, "C1"}, {619, "B2"}, {543, "B2"}, {542, "B1"}, {433, "B1"}, {432, "A2"}, {343, "A2"}, {342, "A1"}, {310, "A1"},
	}
	for _, tt := range tests {
		if got := CEFR(CefrCuts, tt.total); got != tt.want {
			t.Errorf("CEFR(%d) = %s, want %s", tt.total, got, tt.want)
		}
	}
}

func TestSectionCEFR(t *testing.T) {
	tests := []struct {
		kind   SectionKind
		scaled int
		want   string
	}{
		{Listening, 62, "C1"}, {Listening, 61, "B2"}, {Listening, 38, "A2"}, {Listening, 37, "A1"},
		{Structure, 64, "C1"}, {Structure, 63, "B2"}, {Structure, 32, "A2"}, {Structure, 31, "A1"},
		{Reading, 60, "C1"}, {Reading, 59, "B2"}, {Reading, 41, "B1"}, {Reading, 40, "A2"}, {Reading, 33, "A2"}, {Reading, 32, "A1"},
	}
	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			if got := SectionCEFR(CefrCuts, tt.kind, tt.scaled); got != tt.want {
				t.Errorf("SectionCEFR(%s, %d) = %s, want %s", tt.kind, tt.scaled, got, tt.want)
			}
		})
	}
}

func TestConvert(t *testing.T) {
	table := map[int]ConversionRow{0: {31, true}, 1: {33, false}}

	if s, est, err := Convert(table, 1); err != nil || s != 33 || est {
		t.Errorf("Convert(1) = %d, %v, %v", s, est, err)
	}
	if s, est, err := Convert(table, 0); err != nil || s != 31 || !est {
		t.Errorf("Convert(0) = %d, %v, %v", s, est, err)
	}
	if _, _, err := Convert(table, 2); err == nil {
		t.Error("a missing row must be an error, not a zero score")
	}
}

// The seeded estimate tables and the cut scores must agree with the worked example in the plan:
// 30 listening, 25 structure and 30 reading correct place a student at 533, B1.
func TestDemoScoreFromEstimateTables(t *testing.T) {
	scaled := func(kind SectionKind, correct int) int { return EstimateTable(kind)[correct] }

	l, s, r := scaled(Listening, 30), scaled(Structure, 25), scaled(Reading, 30)
	if l != 53 || s != 54 || r != 53 {
		t.Fatalf("scaled = %d/%d/%d, want 53/54/53", l, s, r)
	}
	if total := Total(l, s, r); total != 533 || CEFR(CefrCuts, total) != "B1" {
		t.Errorf("total = %d (%s), want 533 B1", total, CEFR(CefrCuts, total))
	}
}
