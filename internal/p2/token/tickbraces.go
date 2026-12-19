package token

import (
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// checkTickBraces checks the braces in the text of a backtick string, which
// ends at index end of the rest, the way PNut's own reader sees them. The text
// is copied from the source as it stands, so a comment closed inside it stays
// text; but the reader that scans the line sees its braces as code:
//   - a comment closed within the text is passed over;
//   - a comment that nothing closes before the end of the file is the
//     unclosed-comment error;
//   - a comment closed on a later line ends the check, and what follows is
//     reported by the reading of that line;
//   - a "}" with no "{" is an error;
//   - a tick ends the check.
//
// So "`a {c} d" and "`don't { x" build, and "`a { b" and "`a } b" fail.
func (l *lexer) checkTickBraces(end int) error {
	for i := 0; i < end; {
		switch l.unit(i) {
		case '\'':
			return nil
		case '}':
			if err := l.soft(errtext.StrayClosingBrace); err != nil {
				return err
			}
			i++
		case '{':
			closeEnd := l.tickCommentEnd(i, end)
			if closeEnd >= 0 {
				i = closeEnd
				continue
			}
			if !l.tickCommentNeverCloses(i) {
				return nil
			}
			// Nothing closes it: skipping it reaches the end of the file and
			// says so.
			l.rest += i
			l.pos += i
			if l.hasPrefix("{{") {
				return l.skipDocComment()
			}
			return l.skipComment()
		default:
			i++
		}
	}
	return nil
}

// tickCommentEnd returns the index just past the comment that opens at index
// open of the rest, if it closes before index end, or -1.
func (l *lexer) tickCommentEnd(open, end int) int {
	if open+1 < end && l.unit(open+1) == '{' {
		for j := open + 2; j+1 < end; j++ {
			if l.unit(j) == '}' && l.unit(j+1) == '}' {
				return j + 2
			}
		}
		return -1
	}
	depth := 0
	for j := open; j < end; j++ {
		switch l.unit(j) {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	return -1
}

// tickCommentNeverCloses reports whether the comment that opens at index open
// of the rest is never closed before the end of the document. It reads ahead
// and changes nothing.
func (l *lexer) tickCommentNeverCloses(open int) bool {
	doc := l.unit(open+1) == '{'
	depth := 1
	from := open + 1
	if doc {
		from++
	}
	for k := l.index; ; {
		var rest []uint16
		if k == l.index {
			rest = l.text[min(l.rest+from, len(l.text)):]
		} else {
			rest = toUnits(l.doc.Lines[k].Text)
		}
		if doc {
			if indexOfPairUnits(rest, '}') >= 0 {
				return false
			}
		} else {
			for _, c := range rest {
				switch c {
				case '{':
					depth++
				case '}':
					depth--
					if depth == 0 {
						return false
					}
				}
			}
		}
		k++
		if k >= len(l.doc.Lines) {
			return true
		}
	}
}

// indexOfPairUnits returns the index in u of the first two c in a row, or -1.
func indexOfPairUnits(u []uint16, c uint16) int {
	for i := 0; i+1 < len(u); i++ {
		if u[i] == c && u[i+1] == c {
			return i
		}
	}
	return -1
}

func toUnits(s string) []uint16 { return utf16.Encode([]rune(s)) }
