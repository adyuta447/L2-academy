package seed

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"

	"github.com/l2-academy/backend/internal/toefl"
)

//go:embed data/itp-01/*.json
var itp01 embed.FS

// packQuestion, packStimulus and packSection mirror the JSON of a content pack (PLAN F4 step 5).
type packQuestion struct {
	Part         string            `json:"part"`
	QuestionType string            `json:"question_type"`
	Prompt       string            `json:"prompt"`
	Options      map[string]string `json:"options"`
	AnswerKey    string            `json:"answer_key"`
	Explanation  string            `json:"explanation"`
}

type packStimulus struct {
	Kind       string         `json:"kind"`
	Title      string         `json:"title"`
	Transcript string         `json:"transcript"`
	Passage    string         `json:"passage"`
	Questions  []packQuestion `json:"questions"`
}

type packSection struct {
	Kind      toefl.SectionKind `json:"kind"`
	Stimuli   []packStimulus    `json:"stimuli"`
	Questions []packQuestion    `json:"questions"` // structure has questions without stimuli
}

// loadPack reads one pack directory and returns its sections in blueprint order.
// Unknown JSON fields are an error so a typo in the content cannot silently drop data.
func loadPack(fsys fs.FS, dir string) ([]packSection, error) {
	sections := make([]packSection, 0, len(toefl.Level1))

	for _, spec := range toefl.Level1 {
		path := fmt.Sprintf("%s/%s.json", dir, spec.Kind)

		raw, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()

		var s packSection
		if err := dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		if s.Kind != spec.Kind {
			return nil, fmt.Errorf("%s declares kind %q, want %q", path, s.Kind, spec.Kind)
		}

		sections = append(sections, s)
	}

	return sections, nil
}

// flatten lists a section's questions in the order a student meets them.
func (s packSection) flatten() []packQuestion {
	out := append([]packQuestion(nil), s.Questions...)
	for _, st := range s.Stimuli {
		out = append(out, st.Questions...)
	}

	return out
}
