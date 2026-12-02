package seed

import (
	"encoding/binary"
	"net/http"
	"testing"
)

func TestSilentWAV(t *testing.T) {
	got := silentWAV(placeholderSeconds, placeholderRate)

	if want := 44 + placeholderSeconds*placeholderRate; len(got) != want {
		t.Fatalf("len = %d, want %d", len(got), want)
	}
	if string(got[0:4]) != "RIFF" || string(got[8:16]) != "WAVEfmt " || string(got[36:40]) != "data" {
		t.Errorf("header = %q", got[:44])
	}
	if size := binary.LittleEndian.Uint32(got[4:8]); int(size) != len(got)-8 {
		t.Errorf("RIFF size = %d, want %d", size, len(got)-8)
	}
	if rate := binary.LittleEndian.Uint32(got[24:28]); rate != placeholderRate {
		t.Errorf("sample rate = %d", rate)
	}
	if n := binary.LittleEndian.Uint32(got[40:44]); int(n) != placeholderSeconds*placeholderRate {
		t.Errorf("data size = %d", n)
	}
	for i, s := range got[44:] {
		if s != 0x80 {
			t.Fatalf("sample %d = %#x, want 0x80 (silence for unsigned 8-bit)", i, s)
		}
	}

	// The upload endpoints in F5 sniff the type, so the placeholder must pass that same check.
	if ct := http.DetectContentType(got); ct != "audio/wave" {
		t.Errorf("sniffed type = %q, want audio/wave", ct)
	}
}
