package toefl

import "math"

// EstimateTable returns the approximate conversion scaled[raw] for raw = 0..n, linear between the section's
// minimum and maximum. Official ETS tables differ per test form and are not public (§8 #1), so rows built
// from this are flagged is_estimate and an admin can replace them.
func EstimateTable(kind SectionKind) []int {
	spec, ok := SectionFor(kind)
	if !ok {
		return nil
	}

	n := spec.QuestionCount
	table := make([]int, n+1)
	for raw := range table {
		table[raw] = spec.MinScaled + int(math.Round(float64(raw)*float64(spec.MaxScaled-spec.MinScaled)/float64(n)))
	}

	return table
}
