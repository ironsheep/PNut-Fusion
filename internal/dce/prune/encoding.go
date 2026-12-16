package prune

import (
	"bytes"
	"unicode/utf16"
)

// encoding is how a source file's bytes are text, and so how its text is bytes
// again: a byte order mark and, for UTF-16, the byte order.
type encoding struct {
	// mark is the byte order mark the file starts with, written back first.
	mark []byte
	// utf16 is set for UTF-16 text, and bigEndian for its byte order.
	utf16, bigEndian bool
}

// utf16Probe is how many bytes at the start of a file with no mark are read for
// the look of UTF-16 little-endian text.
const utf16Probe = 512

// decode returns the text of a source file's bytes and how they were encoded: a
// UTF-8 mark is set aside, and the rest is taken byte for byte, as the compiler
// takes it. A file with a UTF-16 mark, or whose start has a NUL in each odd
// byte, is UTF-16.
func decode(data []byte) (string, encoding) {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return string(data[3:]), encoding{mark: data[:3]}
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return decodeUTF16(data[2:], false), encoding{mark: data[:2], utf16: true}
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return decodeUTF16(data[2:], true), encoding{mark: data[:2], utf16: true, bigEndian: true}
	case looksLikeUTF16(data):
		return decodeUTF16(data, false), encoding{utf16: true}
	}
	return string(data), encoding{}
}

// encode is text as the bytes of a file of encoding e.
func (e encoding) encode(text string) []byte {
	out := append([]byte(nil), e.mark...)
	if !e.utf16 {
		return append(out, text...)
	}
	for _, u := range utf16.Encode([]rune(text)) {
		if e.bigEndian {
			out = append(out, byte(u>>8), byte(u))
		} else {
			out = append(out, byte(u), byte(u>>8))
		}
	}
	return out
}

func decodeUTF16(data []byte, bigEndian bool) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		lo, hi := data[2*i], data[2*i+1]
		if bigEndian {
			lo, hi = hi, lo
		}
		units[i] = uint16(lo) | uint16(hi)<<8
	}
	return string(utf16.Decode(units))
}

// looksLikeUTF16 reports whether the start of data is UTF-16 little-endian text
// with no mark: within the first utf16Probe bytes no NUL is at an even offset,
// and at least three of every four odd offsets are NUL.
func looksLikeUTF16(data []byte) bool {
	pairs := min(len(data), utf16Probe) / 2
	if pairs == 0 {
		return false
	}
	nuls := 0
	for p := range pairs {
		if data[2*p] == 0 {
			return false
		}
		if data[2*p+1] == 0 {
			nuls++
		}
	}
	return nuls*4 >= pairs*3
}
