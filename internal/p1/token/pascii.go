package token

import (
	"strings"
	"unicode/utf8"
)

// FromUTF8 returns the text the lexer reads for text, the UTF-8 a preprocess
// produces. The text is Parallax's character set, one byte a character: a
// character of the Parallax font is its byte, and any other character is 0xFF.
// A "\n" becomes "\r" unless it follows a "\r", where it is dropped, and the
// byte order mark is dropped wherever it is.
//
// The characters are decoded as 16-bit units. A sequence of four to six bytes
// keeps the low 16 bits of the code point it spells, a byte that cannot start a
// sequence is a character of its own value read as two bytes, and a sequence
// cut short by the end of the text reads 0 for its missing bytes.
func FromUTF8(text string) []byte {
	return fromUTF8(text, nil)
}

// LineStarts returns where each line of FromUTF8(text) starts in text, as the
// lexer numbers the lines: line n starts at LineStarts(text)[n-1]. The first
// starts at 0, and each other just after the line end of the line before it:
// a character FromUTF8 makes a "\r", and the "\n" after a "\r", which it
// drops. A text that ends with a line end has a last line that starts at its
// end.
func LineStarts(text string) []int {
	if asciiAndMarks(text) {
		return asciiLineStarts(text)
	}
	return decodedLineStarts(text)
}

// byteOrderMark is U+FEFF in UTF-8, which a preprocess puts before the first
// line of each file it reads.
const byteOrderMark = "\xEF\xBB\xBF"

// asciiAndMarks reports whether text is valid UTF-8 whose every character is
// a byte below 0x80 or the byte order mark: each mark is one character of
// three bytes, and any other character of more than one byte makes the count
// of characters smaller still.
func asciiAndMarks(text string) bool {
	return utf8.ValidString(text) &&
		utf8.RuneCountInString(text) == len(text)-2*strings.Count(text, byteOrderMark)
}

// asciiLineStarts is LineStarts for text of bytes below 0x80 and byte order
// marks. Each such byte is its own character, of which only "\r" is a line
// end in the font, and no byte of a mark is "\r" or "\n", so it looks only at
// the line ends: a "\n" ends the line the "\r" just before it ended, and a
// "\n" after a mark ends a line of its own, as it does when decoded.
func asciiLineStarts(text string) []int {
	starts := []int{0}
	for i := 0; ; i++ {
		k := strings.IndexAny(text[i:], "\r\n")
		if k < 0 {
			return starts
		}
		i += k
		if text[i] == '\n' && i > 0 && text[i-1] == '\r' {
			starts[len(starts)-1] = i + 1
		} else {
			starts = append(starts, i+1)
		}
	}
}

// decodedLineStarts is LineStarts for any text: it decodes every character.
func decodedLineStarts(text string) []int {
	starts := []int{0}
	fromUTF8(text, func(next int, again bool) {
		if again {
			starts[len(starts)-1] = next
			return
		}
		starts = append(starts, next)
	})
	return starts
}

// fromUTF8 is FromUTF8, and tells ended, when it is not nil, where each line
// after the first starts in text: next is the offset after the character it
// made a "\r" of, and, again, after the "\n" it then drops, which ends the
// same line.
func fromUTF8(text string, ended func(next int, again bool)) []byte {
	out := make([]byte, 0, len(text))
	var prev uint16
	for i := 0; i < len(text); {
		c, size := decodeUnit(text, i)
		i += size
		n := len(out)
		switch c {
		case '\n':
			if prev != '\r' {
				out = append(out, '\r')
			} else if ended != nil {
				ended(min(i, len(text)), true)
			}
		case 0xFEFF:
		default:
			out = append(out, pasciiOf(c))
		}
		if ended != nil && len(out) > n && out[n] == '\r' {
			ended(min(i, len(text)), false)
		}
		prev = c
	}
	return out
}

// FromFile returns the text the lexer reads for data, the bytes of a source
// file compiled without the preprocessor, read as OpenSpin reads such a file
// (OpenSpin d1991aa textconvert.cpp:172-262). It returns false for a file
// that starts with the UTF-16 big-endian byte order mark, an encoding
// OpenSpin does not read.
//
// A file that starts with the UTF-16 little-endian byte order mark, or of
// more than two bytes whose second byte is 0, is read as UTF-16
// little-endian, a last odd byte as a unit whose high byte is 0. A file of
// more than two bytes that starts with the UTF-8 byte order mark is read as
// FromUTF8 reads text. Both are mapped to Parallax's character set. Any other
// file is taken byte for byte, in no character set, up to its first NUL. In
// every form a "\n" becomes "\r" unless it follows a "\r", where it is
// dropped.
func FromFile(data []byte) ([]byte, bool) {
	var first uint16
	if len(data) > 0 {
		first = uint16(data[0])
	}
	if len(data) > 1 {
		first |= uint16(data[1]) << 8
	}
	switch {
	case first == 0xFFFE:
		return nil, false
	case first == 0xFEFF || len(data) > 2 && data[1] == 0:
		return fromUTF16(data), true
	case len(data) > 2 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF:
		return FromUTF8(string(data)), true
	}
	out := make([]byte, 0, len(data))
	for i, c := range data {
		switch {
		case c == 0:
			return out, true
		case c != '\n':
			out = append(out, c)
		case i == 0 || data[i-1] != '\r':
			out = append(out, '\r')
		}
	}
	return out, true
}

// fromUTF16 is FromFile for a file in UTF-16 little-endian.
func fromUTF16(data []byte) []byte {
	out := make([]byte, 0, len(data)/2+1)
	var prev uint16
	for i := 0; i < len(data); i += 2 {
		c := uint16(data[i])
		if i+1 < len(data) {
			c |= uint16(data[i+1]) << 8
		}
		switch c {
		case '\n':
			if prev != '\r' {
				out = append(out, '\r')
			}
		case 0xFEFF:
		default:
			out = append(out, pasciiOf(c))
		}
		prev = c
	}
	return out
}

// decodeUnit decodes the character at text[i] and returns it, cut to 16 bits,
// and the number of bytes it takes.
func decodeUnit(text string, i int) (uint16, int) {
	b := func(k int) uint32 {
		if i+k < len(text) {
			return uint32(text[i+k])
		}
		return 0
	}
	c := b(0)
	switch {
	case c < 0x80:
		return uint16(c), 1
	case 0xC0 <= c && c <= 0xDF:
		return uint16((c&0x1F)<<6 | b(1)&0x3F), 2
	case 0xE0 <= c && c <= 0xEF:
		return uint16((c&0x0F)<<12 | (b(1)&0x3F)<<6 | b(2)&0x3F), 3
	case 0xF0 <= c && c <= 0xF7:
		return uint16((c&0x07)<<18 | (b(1)&0x3F)<<12 | (b(2)&0x3F)<<6 | b(3)&0x3F), 4
	case 0xF8 <= c && c <= 0xFB:
		return uint16((c&0x03)<<24 | (b(1)&0x3F)<<18 | (b(2)&0x3F)<<12 | (b(3)&0x3F)<<6 | b(4)&0x3F), 5
	case 0xFC <= c && c <= 0xFD:
		return uint16((c&0x01)<<30 | (b(1)&0x3F)<<24 | (b(2)&0x3F)<<18 | (b(3)&0x3F)<<12 | (b(4)&0x3F)<<6 | b(5)&0x3F), 6
	}
	return uint16(c), 2
}

// pasciiOf returns the byte of character c. The table is indexed by the low
// 11 bits of c, with the characters 0x20xx moved to 0x1xx and 0x22xx to 0x3xx
// so that they do not land on the Latin-1 ones.
func pasciiOf(c uint16) byte {
	u := uint32(c)
	return pasciiMap[(u|(u>>5)&^(u>>4)&0x100)&0x7FF]
}

// pasciiMap is the byte of each character the font has, by the index
// pasciiOf makes of it; 0xFF for every other.
var pasciiMap = func() (m [0x800]byte) {
	for i := range m {
		m[i] = 0xFF
	}
	for _, r := range [][2]int{{0x16, 0x8F}, {0xA0, 0xA3}, {0xA5, 0xFE}} {
		for c := r[0]; c <= r[1]; c++ {
			m[c] = byte(c)
		}
	}
	m['\t'], m['\n'], m['\r'] = '\t', '\n', '\r'
	for _, p := range [][2]int{
		{0x122, 0x0F}, {0x123, 0x0E}, // bullets
		{0x190, 0x02}, {0x191, 0x04}, {0x192, 0x03}, {0x193, 0x05}, // arrows
		{0x1AC, 0xA4},                // euro sign
		{0x31A, 0x15}, {0x348, 0x14}, // square root, almost equal
		{0x394, 0x10}, {0x3A3, 0x12}, {0x3A9, 0x13}, {0x3C0, 0x11}, // Greek
		{0x500, 0x90}, {0x502, 0x91}, {0x50C, 0x9F}, {0x510, 0x9E}, // box drawing
		{0x514, 0x9D}, {0x518, 0x9C}, {0x51C, 0x95}, {0x523, 0x99},
		{0x524, 0x94}, {0x52B, 0x98}, {0x52C, 0x97}, {0x533, 0x9B},
		{0x534, 0x96}, {0x53B, 0x9A}, {0x53C, 0x92}, {0x54B, 0x93},
		{0x5B6, 0x07}, {0x5C0, 0x06}, // triangles
	} {
		m[p[0]] = byte(p[1])
	}
	return m
}()
