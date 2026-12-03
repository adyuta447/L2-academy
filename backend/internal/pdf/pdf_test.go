package pdf

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderWritesTheTextAcrossPages(t *testing.T) {
	long := strings.Repeat("A long passage line that has to wrap and eventually spill onto another page. ", 200)
	out, err := Render("Title (with parentheses)", []Block{{"Heading", "First marker"}, {"", long}, {"Last", "Closing marker — “quoted”"}})
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("First marker")) || !bytes.Contains(out, []byte("Closing marker")) {
		t.Fatalf("not a PDF with the text: %.80s", out)
	}
	if n := bytes.Count(out, []byte("/Type /Page\n")); n < 2 {
		t.Errorf("pages = %d, want the long text to break onto more than one", n)
	}
}
