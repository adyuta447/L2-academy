package toefl

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// A Written Expression prompt marks four candidate segments as [A]text[/A] ... [D]text[/D].
// Exactly four, in order, with matching tags and no nesting. The options are derived from the segments.

var (
	segmentPattern = regexp.MustCompile(`\[([A-D])\](.+?)\[/([A-D])\]`)
	tagPattern     = regexp.MustCompile(`\[/?[A-D]\]`)
)

// ErrMarkup means a Written Expression prompt does not follow the underline markup.
var ErrMarkup = errors.New("invalid underline markup")

// ParseUnderlines returns the text of segments A, B, C and D.
func ParseUnderlines(prompt string) ([4]string, error) {
	var out [4]string // returned only on success, so a caller never sees half a parse next to an error

	found := segmentPattern.FindAllStringSubmatchIndex(prompt, -1)
	if len(found) != 4 {
		return [4]string{}, fmt.Errorf("%w: want 4 segments, found %d", ErrMarkup, len(found))
	}

	rest := prompt
	for i, m := range found {
		open, text, closing := prompt[m[2]:m[3]], prompt[m[4]:m[5]], prompt[m[6]:m[7]]
		want := string(rune('A' + i))

		switch {
		case open != closing:
			return [4]string{}, fmt.Errorf("%w: [%s] closed by [/%s]", ErrMarkup, open, closing)
		case open != want:
			return [4]string{}, fmt.Errorf("%w: segment %d is [%s], want [%s]", ErrMarkup, i+1, open, want)
		case strings.ContainsAny(text, "[]"):
			return [4]string{}, fmt.Errorf("%w: segment %s contains a bracket (nested or stray tag)", ErrMarkup, want)
		case strings.TrimSpace(text) == "":
			return [4]string{}, fmt.Errorf("%w: segment %s is empty", ErrMarkup, want)
		}

		out[i] = text
		rest = strings.Replace(rest, prompt[m[0]:m[1]], "", 1)
	}

	if tagPattern.MatchString(rest) {
		return [4]string{}, fmt.Errorf("%w: stray tag outside the segments", ErrMarkup)
	}

	return out, nil
}

// StripUnderlines removes the tags, leaving plain text for previews.
func StripUnderlines(prompt string) string {
	return tagPattern.ReplaceAllString(strings.NewReplacer("[/A]", "", "[/B]", "", "[/C]", "", "[/D]", "").Replace(prompt), "")
}
