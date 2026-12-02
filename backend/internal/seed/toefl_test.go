package seed

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/l2-academy/backend/internal/toefl"
)

// These tests guard the content pack itself: the seeder will happily insert a pack with 139 questions
// or a leaked answer pattern, so the rules of PLAN Lampiran B are enforced here, without a database.

func mustPack(t *testing.T) []packSection {
	t.Helper()

	p, err := loadPack(itp01, "data/itp-01")
	if err != nil {
		t.Fatalf("loadPack: %v", err)
	}

	return p
}

var speakerLabel = regexp.MustCompile(`^(?:W|M|NARRATOR):\s*`)

// spokenWords counts the words a listener hears: speaker labels are not spoken.
func spokenWords(text string) int {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		n += len(strings.Fields(speakerLabel.ReplaceAllString(line, "")))
	}

	return n
}

func inRange(t *testing.T, what string, got, lo, hi int) {
	t.Helper()

	if got < lo || got > hi {
		t.Errorf("%s = %d words, want %d-%d", what, got, lo, hi)
	}
}

func TestPackTotals(t *testing.T) {
	p := mustPack(t)

	total := 0
	for i, s := range p {
		got := len(s.flatten())
		if want := toefl.Level1[i].QuestionCount; got != want {
			t.Errorf("%s has %d questions, want %d", s.Kind, got, want)
		}
		total += got
	}
	if total != toefl.TotalQuestions() {
		t.Errorf("pack has %d questions, want %d", total, toefl.TotalQuestions())
	}
}

func TestPackQuestionsAreWellFormed(t *testing.T) {
	for _, s := range mustPack(t) {
		for i, q := range s.flatten() {
			where := fmt.Sprintf("%s #%d", s.Kind, i+1)

			if strings.TrimSpace(q.Prompt) == "" || strings.TrimSpace(q.Explanation) == "" {
				t.Errorf("%s: empty prompt or explanation", where)
			}
			if !strings.Contains("ABCD", q.AnswerKey) || len(q.AnswerKey) != 1 {
				t.Errorf("%s: answer_key %q", where, q.AnswerKey)
			}

			if q.Part == toefl.PartWrittenExpression {
				if len(q.Options) != 0 {
					t.Errorf("%s: written expression must not carry options (derived from markup)", where)
				}
				if _, err := toefl.ParseUnderlines(q.Prompt); err != nil {
					t.Errorf("%s: %v", where, err)
				}

				continue
			}

			seen := map[string]bool{}
			for _, label := range []string{"A", "B", "C", "D"} {
				opt := strings.TrimSpace(q.Options[label])
				if opt == "" {
					t.Errorf("%s: option %s is empty", where, label)
				}
				if seen[strings.ToLower(opt)] {
					t.Errorf("%s: duplicate option %q", where, opt)
				}
				seen[strings.ToLower(opt)] = true

				if l := strings.ToLower(opt); strings.Contains(l, "all of the above") || strings.Contains(l, "none of the above") {
					t.Errorf("%s: option %q", where, opt)
				}
			}
			if len(q.Options) != 4 {
				t.Errorf("%s: %d options", where, len(q.Options))
			}
		}
	}
}

func TestPackListening(t *testing.T) {
	s := mustPack(t)[0]

	var counts = map[string]int{}
	var stimuliByPart = map[string]int{}
	transcripts := map[string]bool{}

	for i, st := range s.Stimuli {
		where := fmt.Sprintf("stimulus %d (%s)", i+1, st.Title)

		if st.Kind != "audio" || strings.TrimSpace(st.Transcript) == "" || strings.TrimSpace(st.Title) == "" {
			t.Errorf("%s: want an audio stimulus with a title and a transcript", where)
		}
		if transcripts[st.Transcript] {
			t.Errorf("%s: duplicate transcript", where)
		}
		transcripts[st.Transcript] = true

		part := st.Questions[0].Part
		stimuliByPart[part]++
		for _, q := range st.Questions {
			if q.Part != part {
				t.Errorf("%s mixes parts %s and %s", where, part, q.Part)
			}
			counts[q.Part]++
		}

		lines := strings.Split(st.Transcript, "\n")
		switch part {
		case toefl.PartA:
			if len(st.Questions) != 1 || len(lines) != 3 {
				t.Errorf("%s: Part A wants 1 question and 3 transcript lines, got %d and %d", where, len(st.Questions), len(lines))
				continue
			}
			if !strings.HasPrefix(lines[0], "W:") && !strings.HasPrefix(lines[0], "M:") || lines[0][:2] == lines[1][:min(2, len(lines[1]))] {
				t.Errorf("%s: want two turns by different speakers, got %q / %q", where, lines[0], lines[1])
			}
			if want := "NARRATOR: " + st.Questions[0].Prompt; lines[2] != want {
				t.Errorf("%s: last line %q, want %q", where, lines[2], want)
			}
			inRange(t, where, spokenWords(strings.Join(lines[:2], "\n")), 15, 40)
		case toefl.PartB:
			if len(st.Questions) != 4 {
				t.Errorf("%s: Part B wants 4 questions, got %d", where, len(st.Questions))
			}
			inRange(t, where, spokenWords(st.Transcript), 180, 260)
			if !strings.Contains(st.Transcript, "W:") || !strings.Contains(st.Transcript, "M:") {
				t.Errorf("%s: a conversation needs both speakers", where)
			}
		case toefl.PartC:
			if len(st.Questions) != 4 {
				t.Errorf("%s: Part C wants 4 questions, got %d", where, len(st.Questions))
			}
			inRange(t, where, spokenWords(st.Transcript), 220, 320)
			if speakerLabel.MatchString(st.Transcript) || strings.Contains(st.Transcript, "\nW:") || strings.Contains(st.Transcript, "\nM:") {
				t.Errorf("%s: a talk has a single speaker and no labels", where)
			}
		default:
			t.Errorf("%s: unexpected part %q", where, part)
		}
	}

	for _, p := range toefl.Level1[0].Parts {
		if counts[p.Key] != p.Count {
			t.Errorf("part %s has %d questions, want %d", p.Key, counts[p.Key], p.Count)
		}
	}
	if stimuliByPart["A"] != 30 || stimuliByPart["B"] != 2 || stimuliByPart["C"] != 3 {
		t.Errorf("stimuli per part = %v, want A:30 B:2 C:3", stimuliByPart)
	}

	// Parts must come in order, because the audio plays in that order.
	order := ""
	for _, st := range s.Stimuli {
		if p := st.Questions[0].Part; !strings.HasSuffix(order, p) {
			order += p
		}
	}
	if order != "ABC" {
		t.Errorf("parts appear in order %q, want ABC", order)
	}
}

func TestPackStructure(t *testing.T) {
	s := mustPack(t)[1]

	if len(s.Stimuli) != 0 {
		t.Errorf("structure has %d stimuli, want none", len(s.Stimuli))
	}

	counts := map[string]int{}
	prompts := map[string]bool{}
	for i, q := range s.Questions {
		counts[q.Part]++
		if prompts[q.Prompt] {
			t.Errorf("#%d: duplicate prompt", i+1)
		}
		prompts[q.Prompt] = true

		if q.Part == toefl.PartStructure && strings.Count(q.Prompt, "_____") != 1 {
			t.Errorf("#%d: a structure question needs exactly one blank (_____): %q", i+1, q.Prompt)
		}
	}

	for _, p := range toefl.Level1[1].Parts {
		if counts[p.Key] != p.Count {
			t.Errorf("part %s has %d questions, want %d", p.Key, counts[p.Key], p.Count)
		}
	}

	// The 15 structure questions come first, as in the real test.
	for i, q := range s.Questions {
		if want := map[bool]string{true: toefl.PartStructure, false: toefl.PartWrittenExpression}[i < 15]; q.Part != want {
			t.Errorf("#%d is %s, want %s", i+1, q.Part, want)
		}
	}
}

var quotedWord = regexp.MustCompile(`"([^"]+)"`)
var paragraphRef = regexp.MustCompile(`paragraph (\d)`)

func TestPackReading(t *testing.T) {
	s := mustPack(t)[2]

	if len(s.Stimuli) != 5 {
		t.Fatalf("reading has %d passages, want 5", len(s.Stimuli))
	}

	titles := map[string]bool{}
	for i, st := range s.Stimuli {
		where := fmt.Sprintf("passage %d (%s)", i+1, st.Title)

		if st.Kind != "passage" || strings.TrimSpace(st.Title) == "" || titles[st.Title] {
			t.Errorf("%s: want a passage with a unique title", where)
		}
		titles[st.Title] = true

		paragraphs := strings.Split(strings.TrimSpace(st.Passage), "\n\n")
		inRange(t, where, len(strings.Fields(st.Passage)), 300, 450)
		if len(paragraphs) < 4 || len(paragraphs) > 5 {
			t.Errorf("%s: %d paragraphs, want 4-5", where, len(paragraphs))
		}

		types := map[string]int{}
		for _, q := range st.Questions {
			types[q.QuestionType]++

			if q.QuestionType != toefl.TypeVocabulary && q.QuestionType != toefl.TypeReference {
				continue
			}

			// The question must point at a real paragraph and quote a word that is really in it.
			m, w := paragraphRef.FindStringSubmatch(q.Prompt), quotedWord.FindStringSubmatch(q.Prompt)
			if m == nil || w == nil {
				t.Errorf("%s: %q needs a quoted word and a paragraph number", where, q.Prompt)
				continue
			}
			n := int(m[1][0] - '0')
			if n < 1 || n > len(paragraphs) || !strings.Contains(paragraphs[n-1], w[1]) {
				t.Errorf("%s: %q is not in paragraph %d", where, w[1], n)
			}
		}

		want := map[string]int{toefl.TypeMainIdea: 1, toefl.TypeDetail: 3, toefl.TypeVocabulary: 2, toefl.TypeReference: 2, toefl.TypeInference: 2}
		for typ, n := range want {
			if types[typ] != n {
				t.Errorf("%s: %d %s questions, want %d", where, types[typ], typ, n)
			}
		}
		if len(st.Questions) != 10 {
			t.Errorf("%s: %d questions, want 10", where, len(st.Questions))
		}
	}
}

// The answer key must not give itself away: balanced letters, no streaks, and not always the longest option.
func TestPackKeysAreNotGuessable(t *testing.T) {
	var keys []string
	longest, mcq := 0, 0

	for _, s := range mustPack(t) {
		for _, q := range s.flatten() {
			keys = append(keys, q.AnswerKey)

			if q.Part == toefl.PartWrittenExpression {
				continue
			}
			mcq++
			if isStrictlyLongest(q) {
				longest++
			}
		}
	}

	counts := map[string]int{}
	run := 1
	for i, k := range keys {
		counts[k]++
		if i > 0 && k == keys[i-1] {
			if run++; run > 3 {
				t.Errorf("more than 3 identical keys (%s) in a row ending at question %d", k, i+1)
			}
		} else {
			run = 1
		}
	}

	for _, k := range []string{"A", "B", "C", "D"} {
		if counts[k] < 30 || counts[k] > 40 {
			t.Errorf("key %s appears %d times, want 30-40 (counts: %v)", k, counts[k], counts)
		}
	}
	if share := float64(longest) / float64(mcq); share > 0.40 {
		t.Errorf("the key is the strictly longest option in %.0f%% of questions, want at most 40%%", share*100)
	}
}

func isStrictlyLongest(q packQuestion) bool {
	key := len(q.Options[q.AnswerKey])
	for label, o := range q.Options {
		if label != q.AnswerKey && len(o) >= key {
			return false
		}
	}

	return true
}
