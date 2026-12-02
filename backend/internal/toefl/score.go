package toefl

import (
	"fmt"
	"math"
)

// Total turns the three scaled section scores into the 310-677 total: the sum of the sections, times 10/3, rounded.
func Total(listening, structure, reading int) int {
	return int(math.Round(float64(listening+structure+reading) * 10 / 3))
}

// CEFR returns the highest level whose total cut score is met, or A1 below them all.
// cuts must run from the highest level to the lowest, which is how they are stored and loaded.
func CEFR(cuts []CefrCut, total int) string {
	for _, c := range cuts {
		if total >= c.TotalMin {
			return c.Level
		}
	}

	return "A1"
}

// SectionCEFR is CEFR for one section's scaled score, using that section's own cut scores.
func SectionCEFR(cuts []CefrCut, kind SectionKind, scaled int) string {
	for _, c := range cuts {
		var min int
		switch kind {
		case Listening:
			min = c.ListeningMin
		case Structure:
			min = c.StructureMin
		case Reading:
			min = c.ReadingMin
		}

		if scaled >= min {
			return c.Level
		}
	}

	return "A1"
}

// ConversionRow is one line of a section's raw-to-scaled table.
type ConversionRow struct {
	Scaled   int
	Estimate bool
}

// Convert looks up the scaled score for a raw correct count. A missing row is an error, never a zero:
// silently scoring someone 0 because a table was edited badly would be far worse than a failed request.
func Convert(table map[int]ConversionRow, correct int) (scaled int, estimate bool, err error) {
	row, ok := table[correct]
	if !ok {
		return 0, false, fmt.Errorf("no conversion row for %d correct", correct)
	}

	return row.Scaled, row.Estimate, nil
}
