// Package pdf renders the plain documents the API exports: a title followed by headed blocks of text.
package pdf

import (
	"bytes"
	"fmt"

	"codeberg.org/go-pdf/fpdf"
)

// Block is a heading and the text under it; either may be empty.
type Block struct{ Heading, Text string }

// Render lays the blocks out on A4 pages. Text outside Windows-1252 (the range of the built-in fonts) is
// replaced, which is enough for English material.
func Render(title string, blocks []Block) ([]byte, error) {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetCompression(false) // the documents are small, and plain streams can be checked by tests
	tr := doc.UnicodeTranslatorFromDescriptor("")

	doc.SetTitle(title, true)
	doc.SetMargins(18, 18, 18)
	doc.SetAutoPageBreak(true, 18)
	doc.AddPage()
	doc.SetFont("Helvetica", "B", 15)
	doc.MultiCell(0, 7, tr(title), "", "L", false)
	doc.Ln(3)

	for _, b := range blocks {
		if b.Heading != "" {
			doc.SetFont("Helvetica", "B", 11)
			doc.MultiCell(0, 6, tr(b.Heading), "", "L", false)
		}
		if b.Text != "" {
			doc.SetFont("Helvetica", "", 11)
			doc.MultiCell(0, 5.5, tr(b.Text), "", "L", false)
		}
		doc.Ln(3)
	}

	var out bytes.Buffer
	if err := doc.Output(&out); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}

	return out.Bytes(), nil
}
