package preproc

import (
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// blankComments replaces the characters of every { } comment on line with
// spaces, for a line that starts at nesting depth depthIn (above 0 when the
// line begins inside a comment opened on an earlier line). It returns the
// line, the depth at its end, and whether a {{ doc comment was left open.
//
// The rules are the ones the lexer applies, because the two must agree about
// which lines hold code:
//   - Inside a { } comment only braces count: they nest, and a tick or a
//     quote is comment text.
//   - Outside one, a tick starts a line comment, and the rest of the line is
//     not looked at, so braces after it open and close nothing.
//   - Outside one, a double-quoted string runs to the next double quote, with
//     no escapes, and braces in it are string text.
//   - A "}" with no open comment is left in place for the lexer to report.
//   - "{{" opens a doc comment that the first "}}" closes. Closed on this
//     line it is blanked; left open its text is kept for the lexer, which
//     reads a doc comment of several lines itself.
//
// A character that took two UTF-16 units in the source is blanked as two
// spaces, so columns stay what they were there.
func blankComments(line string, depthIn int) (blanked string, depth int, enteredDoc bool) {
	runes := []rune(line)
	depth = depthIn
	insideString := false
	var out strings.Builder
	blank := func(r rune) {
		out.WriteByte(' ')
		if r > 0xFFFF {
			out.WriteByte(' ')
		}
	}
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		switch {
		case depth > 0:
			switch c {
			case '{':
				depth++
			case '}':
				depth--
			}
			blank(c)
		case insideString:
			insideString = c != '"'
			out.WriteRune(c)
		case c == '"':
			insideString = true
			out.WriteRune(c)
		case c == '\'':
			out.WriteString(string(runes[i:]))
			return out.String(), depth, enteredDoc
		case c == '{' && i+1 < len(runes) && runes[i+1] == '{':
			end := closeOfDoc(runes, i+2)
			if end < 0 {
				out.WriteString(string(runes[i:]))
				return out.String(), depth, true
			}
			for j := i; j < end+2; j++ {
				blank(runes[j])
			}
			i = end + 1
		case c == '{':
			depth = 1
			blank(c)
		default:
			out.WriteRune(c)
		}
	}
	return out.String(), depth, false
}

// closeOfDoc returns the index in runes of the first "}}" at or after from,
// or -1.
func closeOfDoc(runes []rune, from int) int {
	for i := from; i+1 < len(runes); i++ {
		if runes[i] == '}' && runes[i+1] == '}' {
			return i
		}
	}
	return -1
}

// versionTag returns N for the first "{Spin2_vNN}" in text, N being the two
// digits, in any case of the letters.
func versionTag(text string) (int, bool) {
	for from := 0; from < len(text); {
		at := strings.IndexByte(text[from:], '{')
		if at < 0 {
			return 0, false
		}
		start := from + at
		from = start + 1
		rest := text[start+1:]
		const tag = "spin2_v"
		if !jsstr.HasPrefixFold(rest, tag) {
			continue
		}
		rest = rest[len(tag):]
		if len(rest) >= 3 && isDigit(rest[0]) && isDigit(rest[1]) && rest[2] == '}' {
			return int(rest[0]-'0')*10 + int(rest[1]-'0'), true
		}
	}
	return 0, false
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// isNameByte reports whether c is an ASCII letter or underscore: [A-Za-z_].
func isNameByte(c byte) bool {
	return ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || c == '_'
}

// isWordByte reports whether c can continue a word: [A-Za-z0-9_].
func isWordByte(c byte) bool { return isNameByte(c) || isDigit(c) }
