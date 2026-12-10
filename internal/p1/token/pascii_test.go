package token_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// The inputs are written as UTF-8 bytes; the comments name the characters.
func TestFromUTF8(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []byte
	}{
		{"line ends", "a\nb\r\nc\rd\n\n", []byte("a\rb\rc\rd\r\r")},
		// U+FEFF, the byte order mark, anywhere.
		{"byte order marks", "\xEF\xBB\xBFa\n\xEF\xBB\xBF\nb", []byte("a\r\rb")},
		{"mark before a line feed", "\r\xEF\xBB\xBF\n", []byte("\r\r")},
		// U+00E9, U+00FF, U+00A4.
		{"Latin-1 letters", "caf\xC3\xA9 \xC3\xBF \xC2\xA4", []byte("caf\xE9 \xFF \xFF")},
		// U+2022, U+2023, U+2190, U+2192, U+2191, U+2193, U+20AC, U+221A,
		// U+2248, U+0394, U+03A3, U+03A9, U+03C0, U+25B6, U+25C0, U+221E.
		{"font symbols", "\xE2\x80\xA2\xE2\x80\xA3\xE2\x86\x90\xE2\x86\x92\xE2\x86\x91\xE2\x86\x93\xE2\x82\xAC\xE2\x88\x9A" +
			"\xE2\x89\x88\xCE\x94\xCE\xA3\xCE\xA9\xCF\x80\xE2\x96\xB6\xE2\x97\x80\xE2\x88\x9E",
			[]byte{0x0F, 0x0E, 0x02, 0x03, 0x04, 0x05, 0xA4, 0x15, 0x14, 0x10, 0x12, 0x13, 0x11, 0x07, 0x06, 0xFF}},
		// U+2500, U+2502, U+253C, U+254B, U+2524, U+251C, U+2534, U+252C,
		// U+252B, U+2523, U+253B, U+2533, U+2518, U+2514, U+2510, U+250C.
		{"box drawing", "\xE2\x94\x80\xE2\x94\x82\xE2\x94\xBC\xE2\x95\x8B\xE2\x94\xA4\xE2\x94\x9C\xE2\x94\xB4\xE2\x94\xAC" +
			"\xE2\x94\xAB\xE2\x94\xA3\xE2\x94\xBB\xE2\x94\xB3\xE2\x94\x98\xE2\x94\x94\xE2\x94\x90\xE2\x94\x8C",
			[]byte{0x90, 0x91, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9A, 0x9B, 0x9C, 0x9D, 0x9E, 0x9F}},
		{"control characters", "\x00\x01\x08\t\x0B\x0C\x0E\x15\x16\x1F\x7F",
			[]byte{0xFF, 0xFF, 0xFF, '\t', 0xFF, 0xFF, 0xFF, 0xFF, 0x16, 0x1F, 0x7F}},
		// U+F016, U+F01F, U+F07F, U+F08F, U+F0A0.
		{"private-use characters", "\xEF\x80\x96\xEF\x80\x9F\xEF\x81\xBF\xEF\x82\x8F\xEF\x82\xA0",
			[]byte{0x16, 0x1F, 0x7F, 0x8F, 0xA0}},
		// U+4E00, U+0100.
		{"not in the font", "\xE4\xB8\x80\xC4\x80", []byte{0xFF, 0xFF}},
		// U+1FEFF keeps its low 16 bits, a mark; U+10041 keeps "A".
		{"long sequences", "\xF0\x9F\xBB\xBFx\xF0\x90\x81\x81", []byte{'x', 'A'}},
		// A byte that cannot start a sequence is a character of two bytes.
		{"stray continuation byte", "\x80xy", []byte{0x80, 'y'}},
		{"cut short", "x\xE2\x80", []byte{'x', 0xFF}},
	} {
		if got := token.FromUTF8(tc.in); !bytes.Equal(got, tc.want) {
			t.Errorf("%s: FromUTF8(%q) = % X, want % X", tc.name, tc.in, got, tc.want)
		}
	}
}

// Each line of FromUTF8's text starts where LineStarts says, after the line
// end of the one before: a "\r", a "\n", or the two together, and a character
// the font takes as "\r". There are as many starts as the lexer counts lines,
// one more than the "\r"s of FromUTF8's text, a last line that starts at the
// end of the text among them.
func TestLineStarts(t *testing.T) {
	for _, tc := range []struct {
		name, in string
		want     []int
	}{
		{"no line end", "ab", []int{0}},
		{"line ends", "a\nb\r\nc\rd\n\n", []int{0, 2, 5, 7, 9, 10}},
		{"a mark before a line feed", "\r\xEF\xBB\xBF\n", []int{0, 1, 5}},
		// U+080D, which the font takes as "\r".
		{"a character the font takes as a line end", "a\xE0\xA0\x8Db", []int{0, 4}},
		// A byte that cannot start a sequence takes the line feed after it.
		{"a line feed in a stray byte's two", "a\x80\nb\nc", []int{0, 5}},
	} {
		got := token.LineStarts(tc.in)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: LineStarts(%q) = %v, want %v", tc.name, tc.in, got, tc.want)
		}
		if n := bytes.Count(token.FromUTF8(tc.in), []byte{'\r'}) + 1; n != len(got) {
			t.Errorf("%s: %d starts, and %d lines in FromUTF8's text", tc.name, len(got), n)
		}
	}
}

// LineStarts finds the lines of text that is ASCII and byte order marks
// without decoding it, and finds them where decoding every character does:
// every text of up to six of "a", "\r", "\n" and the mark is tried.
func TestLineStartsOfASCIIAreTheDecodedOnes(t *testing.T) {
	texts := []string{""}
	for range 6 {
		var longer []string
		for _, s := range texts {
			longer = append(longer, s+"a", s+"\r", s+"\n", s+"\xEF\xBB\xBF")
		}
		for _, s := range longer {
			if got, want := token.LineStarts(s), token.DecodedLineStarts(s); !slices.Equal(got, want) {
				t.Fatalf("LineStarts(%q) = %v, want %v", s, got, want)
			}
		}
		texts = longer
	}
}

// A file read without the preprocessor is taken by its first bytes: UTF-16
// big-endian is refused, UTF-16 little-endian and UTF-8 with its mark are
// mapped to the font, and anything else is its bytes to the first NUL.
func TestFromFile(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []byte
		want []byte
		ok   bool
	}{
		{"UTF-16 big-endian", []byte{0xFE, 0xFF, 0x00, 'a'}, nil, false},
		{"UTF-16 little-endian, marked", []byte{0xFF, 0xFE, 'a', 0, '\n', 0, 0xE9, 0}, []byte{'a', '\r', 0xE9}, true},
		{"UTF-16 little-endian, unmarked", []byte{'a', 0, '\r', 0, '\n', 0, 'b'}, []byte{'a', '\r', 'b'}, true},
		{"UTF-8, marked", []byte("\xEF\xBB\xBFcaf\xC3\xA9\n"), []byte("caf\xE9\r"), true},
		{"bytes", []byte("a\nb\r\n\xC3\xA9\x00c"), []byte("a\rb\r\xC3\xA9"), true},
		{"two bytes", []byte{'a', 0}, []byte{'a'}, true},
	} {
		got, ok := token.FromFile(tc.in)
		if ok != tc.ok || !bytes.Equal(got, tc.want) {
			t.Errorf("%s: FromFile(% X) = % X, %v; want % X, %v", tc.name, tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
