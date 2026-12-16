package prune

import "strings"

// docComment is the depth maskLine gives a line that ends inside a {{ comment.
const docComment = -1

// maskLine returns line with every comment and string blanked to spaces, so
// that the columns of what is left are the columns of line, and the depth of
// the brace comment the line ends in, given the depth it starts in. A { comment
// nests and its depth is positive. A {{ comment does not nest and ends at the
// first }}: a line inside one has depth docComment.
func maskLine(line string, depth int) (string, int) {
	m := []byte(line)
	for i := 0; i < len(m); i++ {
		c := m[i]
		switch {
		case depth == docComment:
			m[i] = ' '
			if c == '}' && i+1 < len(m) && m[i+1] == '}' {
				m[i+1] = ' '
				i++
				depth = 0
			}
		case depth == 0 && c == '{' && i+1 < len(m) && m[i+1] == '{':
			m[i], m[i+1] = ' ', ' '
			i++
			depth = docComment
		case depth > 0:
			switch c {
			case '{':
				depth++
			case '}':
				depth--
			}
			m[i] = ' '
		case c == '\'':
			for j := i; j < len(m); j++ {
				m[j] = ' '
			}
			return string(m), depth
		case c == '{':
			depth = 1
			m[i] = ' '
		case c == '"':
			j := i + 1
			for j < len(m) && m[j] != '"' {
				j++
			}
			for k := i; k <= j && k < len(m); k++ {
				m[k] = ' '
			}
			i = j
		}
	}
	return string(m), depth
}

// isWord reports whether c can be in a name.
func isWord(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// isNameStart reports whether c can start a name.
func isNameStart(c byte) bool {
	return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// wordAt returns the end of the run of name characters that starts at i.
func wordAt(s string, i int) int {
	for i < len(s) && isWord(s[i]) {
		i++
	}
	return i
}

// words adds the upper-cased name of every word of text to into.
func words(text string, into map[string]bool) {
	for i := 0; i < len(text); {
		if !isWord(text[i]) {
			i++
			continue
		}
		j := wordAt(text, i)
		into[strings.ToUpper(text[i:j])] = true
		i = j
	}
}

// blocks are the words that begin a block.
var blocks = map[string]bool{"CON": true, "VAR": true, "OBJ": true, "DAT": true, "PUB": true, "PRI": true}

// leadWord returns the first word of a masked line, upper-cased, and the
// column it starts at; "" when the line holds none.
func leadWord(masked string) (string, int) {
	i := 0
	for i < len(masked) && (masked[i] == ' ' || masked[i] == '\t') {
		i++
	}
	if i == len(masked) || !isNameStart(masked[i]) {
		return "", i
	}
	return strings.ToUpper(masked[i:wordAt(masked, i)]), i
}

// blank reports whether a masked line holds nothing.
func blank(masked string) bool { return strings.TrimSpace(masked) == "" }

// continues reports whether a masked line ends in the line continuation, which
// joins the next line to it.
func continues(masked string) bool {
	return strings.HasSuffix(strings.TrimRight(masked, " \t\r"), "...")
}

// afterMemberDot reports whether the name that starts at column i of a masked
// line comes after a single dot, as a member of something, and not after the
// two dots of a range.
func afterMemberDot(masked string, i int) bool {
	return i > 0 && masked[i-1] == '.' && (i < 2 || masked[i-2] != '.')
}
