package toefl

import (
	"errors"
	"testing"
)

func TestParseUnderlines(t *testing.T) {
	tests := []struct {
		name    string
		prompt  string
		want    [4]string
		wantErr bool
	}{
		{"valid", "The [A]migration[/A] of the birds [B]are[/B] [C]closely[/C] linked to [D]seasonal[/D] changes.",
			[4]string{"migration", "are", "closely", "seasonal"}, false},
		{"segments may hold several words", "[A]Most of[/A] the [B]students in the class[/B] [C]has finished[/C] [D]their work[/D].",
			[4]string{"Most of", "students in the class", "has finished", "their work"}, false},
		{"too few segments", "The [A]cat[/A] [B]sat[/B] on the [C]mat[/C].", [4]string{}, true},
		{"too many segments", "[A]a[/A] [B]b[/B] [C]c[/C] [D]d[/D] [A]e[/A]", [4]string{}, true},
		{"wrong order", "[B]a[/B] [A]b[/A] [C]c[/C] [D]d[/D]", [4]string{}, true},
		{"mismatched closing tag", "[A]a[/B] [B]b[/B] [C]c[/C] [D]d[/D]", [4]string{}, true},
		{"nested", "[A]a [B]b[/B] c[/A] [C]c[/C] [D]d[/D]", [4]string{}, true},
		{"unclosed tag", "[A]a[/A] [B]b[/B] [C]c[/C] [D]d", [4]string{}, true},
		{"stray closing tag", "[A]a[/A] [B]b[/B] [C]c[/C] [D]d[/D] [/A]", [4]string{}, true},
		{"empty segment", "[A][/A] [B]b[/B] [C]c[/C] [D]d[/D]", [4]string{}, true},
		{"no markup", "A plain sentence.", [4]string{}, true},
		{"bracket inside a segment", "[A]a[1][/A] [B]b[/B] [C]c[/C] [D]d[/D]", [4]string{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseUnderlines(tt.prompt)

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrMarkup) {
				t.Errorf("error %v does not wrap ErrMarkup", err)
			}
			if got != tt.want {
				t.Errorf("segments = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStripUnderlines(t *testing.T) {
	got := StripUnderlines("The [A]migration[/A] of the birds [B]are[/B] [C]closely[/C] linked to [D]seasonal[/D] changes.")
	if want := "The migration of the birds are closely linked to seasonal changes."; got != want {
		t.Errorf("StripUnderlines = %q, want %q", got, want)
	}
}
