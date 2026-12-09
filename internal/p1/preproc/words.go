package preproc

import "strings"

// A line is cut into words, and a word is one of: a double-quoted run, to the
// closing quote or the end of the line; a run of white space; a run of
// identifier characters; or one other character. Directives and macro
// substitution both read a line by these words.

type charClass uint8

const (
	classSpace charClass = iota
	classIdent
	classOther
)

func isSpace(b byte) bool { return b == ' ' || (b >= '\t' && b <= '\r') }

func isAlpha(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') }

func isIdent(b byte) bool { return isAlpha(b) || (b >= '0' && b <= '9') || b == '_' }

// classOf is the class of a byte. Only ASCII is a letter, a digit or a space.
func classOf(b byte) charClass {
	switch {
	case isSpace(b):
		return classSpace
	case isIdent(b):
		return classIdent
	}
	return classOther
}

// wordEnd returns the end of the word that starts at s[i], which must be
// inside s.
func wordEnd(s string, i int) int {
	if s[i] == '"' {
		j := i + 1
		for j < len(s) && s[j] != '"' {
			j++
		}
		if j < len(s) {
			j++
		}
		return j
	}
	class := classOf(s[i])
	j := i + 1
	if class != classOther {
		for j < len(s) && classOf(s[j]) == class {
			j++
		}
	}
	return j
}

// cursor reads one line a piece at a time.
type cursor struct {
	s   string
	pos int
}

// skipSpaces passes white space, a line's own "\n" among it.
func (c *cursor) skipSpaces() {
	for c.pos < len(c.s) && isSpace(c.s[c.pos]) {
		c.pos++
	}
}

// word returns the next word, or "" at the end of the line.
func (c *cursor) word() string {
	if c.pos >= len(c.s) {
		return ""
	}
	end := wordEnd(c.s, c.pos)
	w := c.s[c.pos:end]
	c.pos = end
	return w
}

// wordAfterSpaces is word after skipSpaces.
func (c *cursor) wordAfterSpaces() string {
	c.skipSpaces()
	return c.word()
}

// restOfLine returns what is left of the line, up to its "\n".
func (c *cursor) restOfLine() string {
	rest := c.s[c.pos:]
	if i := strings.IndexByte(rest, '\n'); i >= 0 {
		rest = rest[:i]
	}
	c.pos += len(rest)
	return rest
}

// quoted returns the text between the next double quotes, after any white
// space, and false when the line has no such pair.
func (c *cursor) quoted() (string, bool) {
	c.skipSpaces()
	if c.pos >= len(c.s) || c.s[c.pos] != '"' {
		return "", false
	}
	rest := c.s[c.pos+1:]
	end := strings.IndexByte(rest, '"')
	if end < 0 {
		return "", false
	}
	c.pos += end + 2
	return rest[:end], true
}

// opensComment reports whether a word opens a brace comment: it holds a "{"
// anywhere, a quoted string or an operator among them.
func opensComment(word string) bool { return strings.Contains(word, "{") }

// closesComment reports whether a word closes a brace comment: it holds a "}"
// anywhere.
func closesComment(word string) bool { return strings.Contains(word, "}") }

// substitutable reports whether a word may be replaced by a definition: its
// first character is a letter. A name that starts with an underscore or a digit
// can be defined and tested, and is never replaced.
func substitutable(word string) bool { return isAlpha(word[0]) }

// expand returns line with its words substituted, and counts the brace
// comments it opens and closes in r.inComment. A word inside a brace comment is
// left as it is. Substitution is a single pass: the value a name stands for is
// not read again. In the alternate rules a name defined as nothing is left as
// it is. The line's own "\n" is part of it.
func (r *run) expand(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		end := wordEnd(line, i)
		word := line[i:end]
		i = end
		switch {
		case r.inComment > 0:
			switch {
			case closesComment(word):
				r.inComment--
			case opensComment(word):
				r.inComment++
			}
			out.WriteString(word)
		case substitutable(word):
			value, ok := r.defs.Lookup(word)
			if !ok || (r.env.Options.Alternate && value == "") {
				value = word
			}
			out.WriteString(value)
		default:
			if opensComment(word) {
				r.inComment++
			}
			out.WriteString(word)
		}
	}
	return out.String()
}
