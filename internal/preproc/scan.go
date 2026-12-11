package preproc

import (
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// A line is scanned as UTF-16 code units, because the columns it keeps and the
// positions of its comments are those of the text the author wrote, in which a
// character outside the first plane takes two.

// toUnits is the UTF-16 form of s.
func toUnits(s string) []uint16 { return utf16.Encode([]rune(s)) }

// fromUnits is the string of the code units u.
func fromUnits(u []uint16) string { return string(utf16.Decode(u)) }

// spanKind is the kind of non-code text a scan finds in a line.
type spanKind int

const (
	spanBrace  spanKind = iota // a { } comment; it nests
	spanDoc                    // a {{ }} comment; it does not nest
	spanTick                   // a tick comment, to the end of the line
	spanString                 // a double-quoted string, quotes included
)

// span is one run of non-code characters in a line.
type span struct {
	kind       spanKind
	start, end int // the first character, and the one after the last
	// closes says the closing brace or quote is inside the span; it is false
	// when the span runs on to the end of the line, and for a tick comment.
	closes bool
}

// lineScan is what one line holds: the comments and strings in it, left to
// right and not overlapping. Everything between them is code.
type lineScan struct {
	// carriedIn says the line began inside a comment opened on an earlier
	// line; spans[0] is its continuation and starts at 0.
	carriedIn bool
	spans     []span
}

// commentState is the comment a line begins inside. A document has one,
// advanced once for each line of its file, whether or not the line is kept.
type commentState struct {
	// braceDepth is the nesting depth of the { } comment the next line begins
	// inside, or 0.
	braceDepth int
	// doc says the next line begins inside a {{ }} comment, which the first
	// "}}" closes. It is never set together with braceDepth.
	doc bool
}

// block is the block comment the next line begins inside.
func (st *commentState) block() source.BlockComment {
	switch {
	case st.doc:
		return source.BlockComment{Kind: source.DocComment, Depth: 1}
	case st.braceDepth > 0:
		return source.BlockComment{Kind: source.PlainComment, Depth: st.braceDepth}
	}
	return source.BlockComment{}
}

// scan finds the comments and strings of a line and advances the state past
// it. The rules are the ones the lexer applies, because the two must agree
// about which lines hold code:
//   - Inside a { } comment only braces count: they nest, and a tick or a
//     quote is comment text.
//   - Inside a {{ }} comment only "}}" counts: the first closes it.
//   - Outside a comment a tick starts a line comment, and the rest of the line
//     is not looked at, so braces after it open and close nothing.
//   - Outside a comment a double-quoted string runs to the next double quote,
//     with no escapes, and braces in it are string text. It never runs on to
//     the next line.
//   - A "}" with no open comment is code, for the lexer to report.
//   - Outside a comment a backtick, which starts the text of a DEBUG string,
//     lets braces open comments as anywhere else. A quote or a backtick in
//     that text is text, and a tick ends the scan of the line.
//   - "{{" opens a doc comment and "{" a plain one.
func (st *commentState) scan(line []uint16) lineScan {
	var spans []span
	carried := st.braceDepth > 0 || st.doc
	n := len(line)

	docComment := func(start, from int) int {
		at := indexOfPair(line, '}', from)
		end := n
		if at >= 0 {
			end = at + 2
		}
		st.doc = at < 0
		spans = append(spans, span{kind: spanDoc, start: start, end: end, closes: at >= 0})
		return end
	}
	braceComment := func(start, from int) int {
		end := from
		for end < n && st.braceDepth > 0 {
			switch line[end] {
			case '{':
				st.braceDepth++
			case '}':
				st.braceDepth--
			}
			end++
		}
		spans = append(spans, span{kind: spanBrace, start: start, end: end, closes: st.braceDepth == 0})
		return end
	}

	i := 0
	switch {
	case st.doc:
		i = docComment(0, 0)
	case st.braceDepth > 0:
		i = braceComment(0, 0)
	}
	tickText := false
	for i < n {
		switch c := line[i]; {
		case c == '"' && !tickText:
			end := n
			closes := false
			for j := i + 1; j < n; j++ {
				if line[j] == '"' {
					end, closes = j+1, true
					break
				}
			}
			spans = append(spans, span{kind: spanString, start: i, end: end, closes: closes})
			i = end
		case c == '\'' && !tickText:
			spans = append(spans, span{kind: spanTick, start: i, end: n})
			i = n
		case c == '\'':
			// A tick in the text of a DEBUG string ends what the lexer looks
			// at, so a brace after it opens nothing. It leaves no span.
			i = n
		case c == '`':
			tickText = true
			i++
		case c == '{' && i+1 < n && line[i+1] == '{':
			i = docComment(i, i+2)
		case c == '{':
			st.braceDepth = 1
			i = braceComment(i, i+1)
		default:
			i++
		}
	}
	return lineScan{carriedIn: carried, spans: spans}
}

// Code returns the code of line, one line read from outside any comment, by
// the rules scan applies, which are the lexer's: a tick comment and the rest
// of the line are left out, and so is each { } and {{ }} comment, with the
// blanks around it, one space left where code is on both sides of it. A
// string, a tick or a brace in it included, is code.
func Code(line string) string {
	u := toUnits(line)
	var st commentState
	var parts [][]uint16
	from := 0
	for _, s := range st.scan(u).spans {
		if s.kind == spanString {
			continue
		}
		parts = append(parts, u[from:s.start])
		from = s.end
	}
	parts = append(parts, u[from:])
	var out []uint16
	for i, part := range parts {
		if i > 0 {
			part = trimBlanks(part, true)
		}
		if i < len(parts)-1 {
			part = trimBlanks(part, false)
		}
		if len(part) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, ' ')
		}
		out = append(out, part...)
	}
	return fromUnits(out)
}

// AfterComment returns the text of line after the block comment in, which the
// line begins inside, closes on it, by the rules scan applies, and whether it
// closes there. A line that begins outside any comment is all after it.
func AfterComment(line string, in source.BlockComment) (rest string, closes bool) {
	var st commentState
	switch in.Kind {
	case source.DocComment:
		st.doc = true
	case source.PlainComment:
		st.braceDepth = max(in.Depth, 1)
	default:
		return line, true
	}
	u := toUnits(line)
	first := st.scan(u).spans[0]
	if !first.closes {
		return "", false
	}
	return fromUnits(u[first.end:]), true
}

// trimBlanks returns text without the spaces and tabs at its start, with
// left, or at its end.
func trimBlanks(text []uint16, left bool) []uint16 {
	isBlank := func(c uint16) bool { return c == ' ' || c == '\t' }
	if left {
		for len(text) > 0 && isBlank(text[0]) {
			text = text[1:]
		}
		return text
	}
	for len(text) > 0 && isBlank(text[len(text)-1]) {
		text = text[:len(text)-1]
	}
	return text
}

// indexOfPair returns the index of the first two consecutive units c at or
// after from, or -1.
func indexOfPair(line []uint16, c uint16, from int) int {
	for i := from; i+1 < len(line); i++ {
		if line[i] == c && line[i+1] == c {
			return i
		}
	}
	return -1
}

// blanked returns line with comment characters replaced by spaces, so that
// every column stays where it was. With closedToo, every { } comment and every
// {{ }} comment that closes on the line is blanked; without it only a { }
// comment still open at the end of the line is, so a comment that closes on
// its own line is left as written. A doc comment left open is never blanked:
// the lexer reads a doc comment of several lines itself.
func blanked(line []uint16, scan lineScan, closedToo bool) []uint16 {
	out := line
	copied := false
	for _, s := range scan.spans {
		var blank bool
		switch s.kind {
		case spanBrace:
			blank = closedToo || !s.closes
		case spanDoc:
			blank = closedToo && s.closes
		}
		if !blank {
			continue
		}
		if !copied {
			out, copied = append([]uint16(nil), line...), true
		}
		for i := s.start; i < s.end && i < len(out); i++ {
			out[i] = ' '
		}
	}
	return out
}

// Characters of the substitution scan.
func isIdentStart(c uint16) bool {
	return ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || c == '_'
}

func isDigitUnit(c uint16) bool { return '0' <= c && c <= '9' }

func isIdent(c uint16) bool { return isIdentStart(c) || isDigitUnit(c) }

// substitute replaces the names of text symbols in line, which is the line or
// the line with its comments blanked, with their values. It is one scan from
// left to right of what is outside the line's comments, the same in code and
// in a string:
//   - A name, [A-Za-z_][A-Za-z0-9_]*, is looked up whole and in any case, so
//     with ONE defined as 5, "one" becomes "5" and "NONE" is left alone.
//   - A number, such as $ABC, %ABC, 1_000 or 1.5e-3, is passed over whole, so
//     its letters are never taken for a name.
//   - A name right after a single "." is not replaced, since it is a member
//     of an object or a structure; one after ".." is, as in 0..MAX.
//   - What was put in is not scanned again.
//
// own gives values used in place of the table's, for the symbols whose value
// is the file's own, which an include does not share. It returns the line and
// whether it changed.
func (d *defines) substitute(line []uint16, scan lineScan, own map[string]string) ([]uint16, bool) {
	if len(d.text) == 0 {
		return line, false
	}
	n := len(line)
	var out []uint16
	copied := 0
	changed := false
	codeStart := 0
	for k := 0; k <= len(scan.spans) && codeStart < n; k++ {
		codeEnd, next := n, n
		if k < len(scan.spans) {
			s := scan.spans[k]
			if s.kind == spanString {
				continue
			}
			codeEnd, next = min(s.start, n), min(s.end, n)
		}
		for i := codeStart; i < codeEnd; {
			c := line[i]
			switch {
			case isIdentStart(c):
				j := i + 1
				for j < codeEnd && isIdent(line[j]) {
					j++
				}
				member := i > 0 && line[i-1] == '.' && (i < 2 || line[i-2] != '.')
				if !member {
					key := asciiUpper(line[i:j])
					if value, ok := d.text[key]; ok {
						if v, ok := own[key]; ok {
							value = v
						}
						out = append(out, line[copied:i]...)
						out = append(out, toUnits(value)...)
						copied = j
						changed = true
					}
				}
				i = j
			case isDigitUnit(c) || c == '$' || c == '%':
				i = numberEnd(line, i, codeEnd)
			default:
				i++
			}
		}
		codeStart = next
	}
	if !changed {
		return line, false
	}
	return append(out, line[copied:]...), true
}

// asciiUpper is the upper-case string of a name made of ASCII characters.
func asciiUpper(name []uint16) string {
	b := make([]byte, len(name))
	for i, c := range name {
		if 'a' <= c && c <= 'z' {
			c -= 'a' - 'A'
		}
		b[i] = byte(c)
	}
	return string(b)
}

// numberEnd returns the index just past the number that starts at start, a
// digit, "$" or "%": its digits, letters and underscores, then for a decimal
// number a fraction and a signed exponent. It is looser than the lexer on
// purpose: it only has to keep a number's letters from being read as a name.
func numberEnd(line []uint16, start, end int) int {
	first := line[start]
	i := start + 1
	if first == '%' && i < end && line[i] == '%' {
		i++
	}
	for i < end && isIdent(line[i]) {
		i++
	}
	if !isDigitUnit(first) {
		return i
	}
	// A fraction is "." and a digit; "0..MAX" is a range.
	if i+1 < end && line[i] == '.' && isDigitUnit(line[i+1]) {
		i += 2
		for i < end && isIdent(line[i]) {
			i++
		}
	}
	// A signed exponent, as in 1.5e-3; an unsigned one went with the digits.
	last := line[i-1]
	var sign uint16
	if i < end {
		sign = line[i]
	}
	if (last == 'e' || last == 'E') && (sign == '+' || sign == '-') && i+1 < end && isDigitUnit(line[i+1]) {
		i += 2
		for i < end && isIdent(line[i]) {
			i++
		}
	}
	return i
}
