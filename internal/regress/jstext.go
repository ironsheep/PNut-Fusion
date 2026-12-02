package regress

import (
	"strings"
	"unicode/utf8"
)

// The PNut-TS jest helpers compare text with JavaScript string operations
// (String.prototype.trim, the \s regex class, String.split). The helpers in
// this file reproduce those exact semantics so a verdict here matches the
// verdict the TypeScript suite would give for the same files.
//
// One deliberate difference: Node decodes files as UTF-8, turning malformed
// bytes into U+FFFD before comparing. We compare the raw bytes, which is
// stricter (two different malformed sequences never compare equal here).

// isJSSpace reports whether r is in ECMAScript's WhiteSpace or LineTerminator
// sets: the characters matched by \s and removed by trim(). Unlike Go's
// unicode.IsSpace it includes U+FEFF (BOM) and excludes U+0085 (NEL).
func isJSSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ',
		0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// jsTrim is String.prototype.trim.
func jsTrim(s string) string {
	return strings.TrimFunc(s, isJSSpace)
}

// splitLinesAnyEOL is s.split(/\r\n|\r|\n/).
func splitLinesAnyEOL(s string) []string {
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

// splitAtWhitespaceRuns implements String.split for the regexes
// /\s*\r?\n/ and /\s*\r\n|\s*\r/. Both have the form "\s* then a terminator",
// so a match always starts at the beginning of a run of whitespace and, the
// \s* being greedy, ends where matchEnd says within that run. matchEnd gets
// the run (which may extend past the match) and returns the length of the
// match, or -1 when the run holds no terminator.
func splitAtWhitespaceRuns(s string, matchEnd func(run string) int) []string {
	var pieces []string
	pieceStart := 0
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !isJSSpace(r) {
			i += size
			continue
		}
		j := i
		for j < len(s) {
			r2, size2 := utf8.DecodeRuneInString(s[j:])
			if !isJSSpace(r2) {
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

// splitReportLines is s.split(/\s*\r?\n/): the match runs to the last \n
// in the whitespace run.
func splitReportLines(s string) []string {
	return splitAtWhitespaceRuns(s, func(run string) int {
		if k := strings.LastIndexByte(run, '\n'); k >= 0 {
			return k + 1
		}
		return -1
	})
}

// splitGoldErrorLines is s.split(/\s*\r\n|\s*\r/): the first alternative
// wins when the run holds any \r\n (the match ends after the last one);
// otherwise the match ends after the last \r. A bare \n never splits.
func splitGoldErrorLines(s string) []string {
	return splitAtWhitespaceRuns(s, func(run string) int {
		if k := strings.LastIndex(run, "\r\n"); k >= 0 {
			return k + 2
		}
		if k := strings.LastIndexByte(run, '\r'); k >= 0 {
			return k + 1
		}
		return -1
	})
}
