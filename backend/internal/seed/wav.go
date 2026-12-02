package seed

import (
	"bytes"
	"encoding/binary"
)

const (
	placeholderKey      = "audio/placeholder.wav"
	placeholderSeconds  = 3
	placeholderRate     = 8000
	placeholderBitDepth = 8
)

// silentWAV returns a mono, 8-bit PCM WAV file of the given length. 8-bit samples are unsigned,
// so silence is 0x80, not 0. The RIFF header is written by hand: it is 44 bytes and needs no dependency.
func silentWAV(seconds, rate int) []byte {
	data := bytes.Repeat([]byte{0x80}, seconds*rate)

	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) } // writing to a bytes.Buffer cannot fail

	b.WriteString("RIFF")
	le(uint32(36 + len(data)))
	b.WriteString("WAVEfmt ")
	le(uint32(16))                  // fmt chunk size
	le(uint16(1))                   // PCM
	le(uint16(1))                   // mono
	le(uint32(rate))                // sample rate
	le(uint32(rate))                // byte rate: rate * channels * bytes per sample
	le(uint16(1))                   // block align
	le(uint16(placeholderBitDepth)) // bits per sample
	b.WriteString("data")
	le(uint32(len(data)))
	b.Write(data)

	return b.Bytes()
}
