// Package jsstr reproduces the JavaScript string, regular-expression and
// Node path semantics that PNut-TS's observable behaviour depends on, so the
// compiler and its regression harness can match it exactly where Go's
// standard library differs.
//
// Strings are Go strings holding UTF-8. JavaScript counts UTF-16 code units,
// but every helper here splits or slices only at ASCII characters or at
// whole runes, so the pieces are the same text the JavaScript would give.
package jsstr

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// SpaceClass is the JavaScript \s class written for an RE2 (Go regexp)
// pattern. RE2's own \s is ASCII-only.
const SpaceClass = `[\t\n\v\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]`

// DotClass is the JavaScript "." without the s flag, written for an RE2
// pattern: any character but a line terminator. RE2's own "." excludes
// only \n.
const DotClass = `[^\n\r\x{2028}\x{2029}]`

// IsSpace reports whether r is in ECMAScript's WhiteSpace or LineTerminator
// sets: the characters \s matches and trim() removes. Unlike Go's
// unicode.IsSpace it includes U+FEFF (BOM) and excludes U+0085 (NEL).
func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ',
		0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// Trim is String.prototype.trim: it removes leading and trailing IsSpace
// characters. strings.TrimSpace differs on U+0085 and U+FEFF.
func Trim(s string) string {
	return strings.TrimFunc(s, IsSpace)
}

// Len is s.length: the number of UTF-16 code units, two for a character
// above U+FFFF.
func Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// SplitLines is s.split(/\r\n|\r|\n/): CRLF, CR and LF each end a line,
// and text after the last terminator, empty or not, is the last piece.
func SplitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\r':
			lines = append(lines, s[start:i])
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			start = i + 1
		case '\n':
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	return append(lines, s[start:])
}

// SplitSpaceLF is s.split(/\s*\r?\n/). A separator is a run of whitespace
// up to and including the run's last LF, so trailing whitespace and blank
// lines vanish with it; whitespace after that LF starts the next piece.
func SplitSpaceLF(s string) []string {
	return splitAtSpaceRuns(s, func(run string) int {
		if k := strings.LastIndexByte(run, '\n'); k >= 0 {
			return k + 1
		}
		return -1
	})
}

// SplitSpaceCR is s.split(/\s*\r\n|\s*\r/). A run holding a CRLF is cut
// after its last CRLF; otherwise a run holding a CR is cut after its last
// CR. A bare LF never separates.
func SplitSpaceCR(s string) []string {
	return splitAtSpaceRuns(s, func(run string) int {
		if k := strings.LastIndex(run, "\r\n"); k >= 0 {
			return k + 2
		}
		if k := strings.LastIndexByte(run, '\r'); k >= 0 {
			return k + 1
		}
		return -1
	})
}

// splitAtSpaceRuns implements String.split for a regex of the form
// "\s* then a terminator". Such a match always starts at the beginning of a
// run of whitespace and, \s* being greedy, ends within that run. matchEnd
// gets the whole run and returns the length of the match, or -1 when the
// run holds no terminator.
func splitAtSpaceRuns(s string, matchEnd func(run string) int) []string {
	var pieces []string
	pieceStart := 0
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !IsSpace(r) {
			i += size
			continue
		}
		j := i
		for j < len(s) {
			r2, size2 := utf8.DecodeRuneInString(s[j:])
			if !IsSpace(r2) {
				break
			}
			j += size2
		}
		n := matchEnd(s[i:j])
		if n < 0 {
			i = j
			continue
		}
		pieces = append(pieces, s[pieceStart:i])
		pieceStart = i + n
		i = pieceStart
	}
	return append(pieces, s[pieceStart:])
}
