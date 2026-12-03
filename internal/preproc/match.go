package preproc

import (
	"strings"
	"unicode/utf8"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// The functions here recognise what PNut-TS recognises with regular
// expressions. They are written by hand because the expressions use
// JavaScript's whitespace, its "any character but a line terminator" and its
// case-insensitive matching of ASCII keywords, none of which Go's regexp
// package has.

// skipSpace returns the index of the first character of s that is not
// whitespace, which is where the match of /^\s*/ ends.
func skipSpace(s string) int {
	for i, r := range s {
		if !jsstr.IsSpace(r) {
			return i
		}
	}
	return len(s)
}

// startsWithSpace reports whether s begins with a whitespace character.
func startsWithSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return s != "" && jsstr.IsSpace(r)
}

// isLineTerminator reports whether r is a character JavaScript's "." does
// not match.
func isLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}

// hasLineTerminator reports whether s holds a character "." cannot match.
func hasLineTerminator(s string) bool {
	return strings.IndexFunc(s, isLineTerminator) >= 0
}

// startsTick reports whether line is a comment line: /^\s*'/.
func startsTick(line string) bool {
	i := skipSpace(line)
	return i < len(line) && line[i] == '\''
}

// startsHash reports whether line is a directive line, or something that
// looks like one: /^\s*#/.
func startsHash(line string) bool {
	i := skipSpace(line)
	return i < len(line) && line[i] == '#'
}

// afterWord returns what follows "#word" at the start of line, ignoring
// leading whitespace and the case of word, which is ASCII.
func afterWord(line, word string) (string, bool) {
	i := skipSpace(line)
	if i >= len(line) || line[i] != '#' {
		return "", false
	}
	rest := line[i+1:]
	if !jsstr.HasPrefixFold(rest, word) {
		return "", false
	}
	return rest[len(word):], true
}

// spaced is /^\s*#word\s+/i: the rest of the line after the whitespace that
// must follow the keyword.
func spaced(line, word string) (string, bool) {
	rest, ok := afterWord(line, word)
	if !ok || !startsWithSpace(rest) {
		return "", false
	}
	return rest[skipSpace(rest):], true
}

// wholeWord is /^\s*#word(?![A-Za-z0-9_])/i: the keyword, standing alone or
// followed by anything that cannot continue a word.
func wholeWord(line, word string) bool {
	rest, ok := afterWord(line, word)
	if !ok || rest == "" {
		return ok
	}
	c := rest[0]
	return !isWordByte(c)
}

// wordThenSpaceOrEnd is /^\s*#word(\s|$)/i.
func wordThenSpaceOrEnd(line, word string) bool {
	rest, ok := afterWord(line, word)
	return ok && (rest == "" || startsWithSpace(rest))
}

// message is /^\s*#word\s+(.*)$/i and returns the text of the group. The
// group cannot hold a line terminator, which only a stray carriage return in
// a file with other line endings can leave in a line, so such a line has no
// message and is not recognised.
func message(line, word string) (string, bool) {
	rest, ok := spaced(line, word)
	if !ok || hasLineTerminator(rest) {
		return "", false
	}
	return rest, true
}

// bareDirective is the name of a directive written with nothing after it,
// from /^\s*#([A-Za-z_]+)\s*$/ and the set of names the preprocessor knows,
// or "" when line is not one.
func bareDirective(line string) string {
	i := skipSpace(line)
	if i >= len(line) || line[i] != '#' {
		return ""
	}
	rest := line[i+1:]
	n := 0
	for n < len(rest) && isNameByte(rest[n]) {
		n++
	}
	if n == 0 || skipSpace(rest[n:]) != len(rest[n:]) {
		return ""
	}
	switch name := jsstr.LowerASCII(rest[:n]); name {
	case "define", "undef", "ifdef", "ifndef", "elseifdef", "elseifndef", "error", "warn", "include", "pragma":
		return name
	}
	return ""
}

// symbolTaking reports whether a bare directive wants a symbol, so that its
// absence is reported as a missing symbol.
func symbolTaking(directive string) bool {
	switch directive {
	case "define", "undef", "ifdef", "ifndef", "elseifdef", "elseifndef":
		return true
	}
	return false
}

// isEnumStart reports whether a line that starts with "#" begins a CON
// enumeration, which the preprocessor leaves alone:
// /^\s*#-*[0-9%$]+\s*,*|^\s*#_*[A-Za-z_]+\s*,*/.
func isEnumStart(line string) bool {
	i := skipSpace(line)
	if i >= len(line) || line[i] != '#' {
		return false
	}
	rest := line[i+1:]
	// After any run of "-", a digit, "%" or "$".
	j := 0
	for j < len(rest) && rest[j] == '-' {
		j++
	}
	if j < len(rest) {
		if c := rest[j]; isDigit(c) || c == '%' || c == '$' {
			return true
		}
	}
	// Or a letter or underscore, which "_*" followed by "[A-Za-z_]+" is
	// when it starts the text.
	return rest != "" && isNameByte(rest[0])
}

// words splits line on spaces, tabs and line breaks alone and drops the
// empty pieces: line.split(/[ \t\r\n]/).filter(Boolean).
func words(line string) []string {
	return strings.FieldsFunc(line, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\r' || r == '\n'
	})
}

// includeName is the file name of an #include: the text between the first
// quote after the keyword and the last quote on the line, from
// /#include\s+"(.*)"/i, which is searched for anywhere in the line. It
// reports false when no such text exists.
func includeName(line string) (string, bool) {
	for from := 0; from < len(line); from++ {
		at := strings.IndexByte(line[from:], '#')
		if at < 0 {
			return "", false
		}
		start := from + at
		from = start
		rest := line[start+1:]
		if !jsstr.HasPrefixFold(rest, "include") {
			continue
		}
		rest = rest[len("include"):]
		if !startsWithSpace(rest) {
			continue
		}
		rest = rest[skipSpace(rest):]
		if rest == "" || rest[0] != '"' {
			continue
		}
		rest = rest[1:]
		if end := strings.IndexFunc(rest, isLineTerminator); end >= 0 {
			rest = rest[:end]
		}
		if last := strings.LastIndexByte(rest, '"'); last >= 0 {
			return rest[:last], true
		}
	}
	return "", false
}
