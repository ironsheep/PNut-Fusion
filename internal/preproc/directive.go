package preproc

import (
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// directiveKind is the directive a line holds.
type directiveKind int

const (
	notDirective directiveKind = iota
	dirDefine
	dirUndef
	dirIfdef
	dirElseifdef
	dirIfndef
	dirElseifndef
	dirIf
	dirElseif
	dirElse
	dirEndif
	dirError
	dirWarn
	dirInclude
	dirPragma
)

// classify says which directive line holds, in the order the preprocessor
// tests for them, and returns the text after it that the directive acts on
// where it acts on one: the message of #error and #warn.
//
// A directive keyword has to be followed by whitespace to count, so a
// directive written with nothing after it is not recognised here; neither
// are #else and #endif followed by a letter, digit or underscore, which
// begin an enumeration of constants named like them.
func classify(line string) (directiveKind, string) {
	for _, d := range []struct {
		word string
		kind directiveKind
	}{
		{"define", dirDefine},
		{"undef", dirUndef},
		{"ifdef", dirIfdef},
		{"elseifdef", dirElseifdef},
		{"ifndef", dirIfndef},
		{"elseifndef", dirElseifndef},
	} {
		if _, ok := spaced(line, d.word); ok {
			return d.kind, ""
		}
	}
	switch {
	case wordThenSpaceOrEnd(line, "if"):
		return dirIf, ""
	case wordThenSpaceOrEnd(line, "elseif"):
		return dirElseif, ""
	case wholeWord(line, "else"):
		return dirElse, ""
	case wholeWord(line, "endif"):
		return dirEndif, ""
	}
	if text, ok := message(line, "error"); ok {
		return dirError, text
	}
	if text, ok := message(line, "warn"); ok {
		return dirWarn, text
	}
	if _, ok := spaced(line, "include"); ok {
		return dirInclude, ""
	}
	if _, ok := spaced(line, "pragma"); ok {
		return dirPragma, ""
	}
	return notDirective, ""
}

// isDirective reports whether the preprocessor acts on line as a directive,
// which are the lines it does not substitute symbols in.
func isDirective(line string) bool {
	kind, _ := classify(line)
	return kind != notDirective
}

// commentOut is line as a comment, which is how a directive stays in the
// output.
func commentOut(line string) string { return "' " + line }

// defineParts returns the symbol and the value of a #define line. The value
// is "1" when there is none. ok is false when the line names no symbol.
func defineParts(line string) (symbol, value string, ok bool) {
	parts := words(line)
	value = "1"
	if len(parts) < 2 {
		return "", value, false
	}
	symbol = jsstr.ToUpper(parts[1])
	if len(parts) > 2 {
		// The value is everything after the symbol, not the next word, and
		// ends at the first tick or open brace outside double quotes.
		if tail, found := defineTail(line); found {
			if v := jsstr.Trim(cutComment(tail)); v != "" {
				value = v
			}
		}
	}
	return symbol, value, true
}

// defineTail is the group of /^\s*#define\s+\S+([ \t].*)$/i: what follows
// the symbol, starting with the space or tab that ends it. There is none
// when the symbol is followed by some other whitespace character, or when
// a line terminator is left in the line.
func defineTail(line string) (string, bool) {
	rest, ok := spaced(line, "define")
	if !ok {
		return "", false
	}
	end := strings.IndexFunc(rest, jsstr.IsSpace)
	if end < 0 || (rest[end] != ' ' && rest[end] != '\t') {
		return "", false
	}
	tail := rest[end:]
	if hasLineTerminator(tail) {
		return "", false
	}
	return tail, true
}

// cutComment returns text up to the first tick or open brace that is not
// inside a double-quoted string, so that a quoted file name containing one
// survives.
func cutComment(text string) string {
	inside := false
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '"':
			inside = !inside
		case !inside && (c == '\'' || c == '{'):
			return text[:i]
		}
	}
	return text
}

// symbolName returns the upper-case symbol a directive line names: its
// second word.
func symbolName(line string) (string, bool) {
	parts := words(line)
	if len(parts) < 2 {
		return "", false
	}
	return jsstr.ToUpper(parts[1]), true
}

// pragmaParts returns the command and the symbol of a #pragma line, in
// upper case; symbol is empty when the line has none.
func pragmaParts(line string) (command, symbol string) {
	parts := words(line)
	if len(parts) > 1 {
		command = jsstr.ToUpper(parts[1])
	}
	if len(parts) > 2 {
		symbol = jsstr.ToUpper(parts[2])
	}
	return command, symbol
}

// directiveMessage is the author's message of an #error or #warn: the text
// trimmed, with one surrounding pair of matching quotes removed.
func directiveMessage(text string) string {
	msg := jsstr.Trim(text)
	if n := len(msg); n >= 2 && (msg[0] == '"' || msg[0] == '\'') && msg[n-1] == msg[0] {
		msg = msg[1 : n-1]
	}
	return msg
}
