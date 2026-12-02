// Package toefl holds the pure domain rules of the TOEFL ITP-style simulation: blueprint, scoring and markup.
// Nothing here touches a database, so everything is unit-testable.
package toefl

import (
	"fmt"
	"strings"
)

// Sources for the numbers below (December 2026):
//   - section counts, times and scales: ETS "TOEFL ITP Test Content" (ets.org/toefl/itp/test-content.html);
//   - the part split (30/8/12, 15/25, 5 passages of 10) comes from the project brief and is data, so it is easy to change;
//   - CEFR cut scores: see cefr.go.

// SectionKind identifies a section.
type SectionKind string

// The three sections, in the fixed order they are taken.
const (
	Listening SectionKind = "listening"
	Structure SectionKind = "structure"
	Reading   SectionKind = "reading"
)

// Total score range of the test (310-677).
const (
	TotalMin = 310
	TotalMax = 677
)

// Part keys. Reading has no fixed part sizes; its keys are question types.
const (
	PartA                 = "A"
	PartB                 = "B"
	PartC                 = "C"
	PartStructure         = "structure"
	PartWrittenExpression = "written_expression"

	TypeMainIdea   = "main_idea"
	TypeDetail     = "detail"
	TypeVocabulary = "vocabulary"
	TypeReference  = "reference"
	TypeInference  = "inference"
)

// PartSpec is a group of questions inside a section. Count is the required number of questions,
// or 0 when the part is only a label (Reading question types).
type PartSpec struct {
	Key   string
	Label string
	Count int
}

// SectionSpec describes one section of the test.
type SectionSpec struct {
	Kind            SectionKind
	Title           string
	Position        int // 1-based and fixed: Listening, then Structure, then Reading
	DurationSeconds int
	QuestionCount   int
	MinScaled       int
	MaxScaled       int
	Parts           []PartSpec
}

// Level1 is the TOEFL ITP Level 1 blueprint: 140 questions in 115 minutes.
var Level1 = []SectionSpec{
	{
		Kind: Listening, Title: "Listening Comprehension", Position: 1, DurationSeconds: 35 * 60, QuestionCount: 50, MinScaled: 31, MaxScaled: 68,
		Parts: []PartSpec{
			{PartA, "Part A: Short conversations", 30},
			{PartB, "Part B: Longer conversations", 8},
			{PartC, "Part C: Talks", 12},
		},
	},
	{
		Kind: Structure, Title: "Structure and Written Expression", Position: 2, DurationSeconds: 25 * 60, QuestionCount: 40, MinScaled: 31, MaxScaled: 68,
		Parts: []PartSpec{
			{PartStructure, "Structure", 15},
			{PartWrittenExpression, "Written Expression", 25},
		},
	},
	{
		Kind: Reading, Title: "Reading Comprehension", Position: 3, DurationSeconds: 55 * 60, QuestionCount: 50, MinScaled: 31, MaxScaled: 67,
		Parts: []PartSpec{
			{TypeMainIdea, "Main idea", 0},
			{TypeDetail, "Detail", 0},
			{TypeVocabulary, "Vocabulary", 0},
			{TypeReference, "Reference", 0},
			{TypeInference, "Inference", 0},
		},
	},
}

// SectionFor returns the spec of a section kind.
func SectionFor(kind SectionKind) (SectionSpec, bool) {
	for _, s := range Level1 {
		if s.Kind == kind {
			return s, true
		}
	}

	return SectionSpec{}, false
}

// TotalQuestions is the number of questions in a complete package.
func TotalQuestions() int {
	n := 0
	for _, s := range Level1 {
		n += s.QuestionCount
	}

	return n
}

// TotalDurationSeconds is the combined section time.
func TotalDurationSeconds() int {
	n := 0
	for _, s := range Level1 {
		n += s.DurationSeconds
	}

	return n
}

// Shortfall describes the first way a package's question counts differ from the blueprint, or "" when it is
// complete (PLAN A-12). counts is keyed "kind/part", with an empty part for reading ("reading/");
// withoutStimulus counts listening and reading questions that have no stimulus.
func Shortfall(counts map[string]int, withoutStimulus int) string {
	for _, s := range Level1 {
		if s.Kind == Reading {
			if got := counts["reading/"]; got != s.QuestionCount {
				return fmt.Sprintf("Reading needs %d questions (has %d).", s.QuestionCount, got)
			}

			continue
		}

		for _, p := range s.Parts {
			if got := counts[string(s.Kind)+"/"+p.Key]; got != p.Count {
				name, _, _ := strings.Cut(p.Label, ":")

				return fmt.Sprintf("%s needs %d questions (has %d).", name, p.Count, got)
			}
		}
	}

	if withoutStimulus > 0 {
		return "Every listening and reading question needs a stimulus."
	}

	return ""
}
