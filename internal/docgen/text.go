package docgen

import (
	"bytes"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// maxWidth is the widest line the document writes before it wraps one.
const maxWidth = 100

// ruleWidth is the column the rule of a section heading reaches.
const ruleWidth = 60

// The document measures and cuts text in UTF-16 code units, so a character
// outside the Basic Multilingual Plane counts twice. The helpers below do so
// wherever a length or a position is not that of an ASCII character the code
// searched for.

// units is the length of s in UTF-16 code units.
func units(s string) int {
	n := 0
	for _, r := range s {
		n++
		if r > 0xFFFF {
			n++
		}
	}
	return n
}

// encode returns the UTF-16 code units of s.
func encode(s string) []uint16 { return utf16.Encode([]rune(s)) }

// decode returns the text of UTF-16 code units. A surrogate a cut left alone
// becomes U+FFFD.
func decode(u []uint16) string { return string(utf16.Decode(u)) }

// substring is s.substring(start, end): positions in code units, each held to
// the length of s, and taken in order whichever is given first.
func substring(s string, start, end int) string {
	u := encode(s)
	start, end = min(max(start, 0), len(u)), min(max(end, 0), len(u))
	if start > end {
		start, end = end, start
	}
	return decode(u[start:end])
}

// padEnd and padStart add spaces after or before s up to width code units.
func padEnd(s string, width int) string {
	return s + strings.Repeat(" ", max(width-units(s), 0))
}

func padStart(s string, width int) string {
	return strings.Repeat(" ", max(width-units(s), 0)) + s
}

// wrap cuts text into lines of at most maxWidth code units where it can: at
// the last space at or before the limit, or, when that space would leave the
// line no longer than the indent, at the first space after the limit. Each
// line after the first starts with indent. A line with no space to cut at
// stays long. An indent wider than maxWidth would never let a line get
// shorter, so the text is then left whole.
func wrap(text, indent string) []string {
	rest := encode(text)
	if len(rest) <= maxWidth {
		return []string{text}
	}
	lead := encode(indent)
	if len(lead) > maxWidth {
		return []string{text}
	}
	var lines []string
	for len(rest) > maxWidth {
		cut := lastSpace(rest[:maxWidth+1])
		if cut <= len(lead) {
			cut = nextSpace(rest, maxWidth)
			if cut < 0 {
				break
			}
		}
		lines = append(lines, decode(rest[:cut]))
		rest = append(append([]uint16{}, lead...), rest[cut+1:]...)
	}
	return append(lines, decode(rest))
}

func lastSpace(u []uint16) int {
	for i := len(u) - 1; i >= 0; i-- {
		if u[i] == ' ' {
			return i
		}
	}
	return -1
}

func nextSpace(u []uint16, from int) int {
	for i := from; i < len(u); i++ {
		if u[i] == ' ' {
			return i
		}
	}
	return -1
}

// rule is the heading of a section of the document: the title in a
// horizontal rule that reaches ruleWidth.
func rule(title string) string {
	return "── " + title + " " + strings.Repeat("─", ruleWidth-units(title))
}

// section is the kind of block a line begins.
type section int

const (
	noSection section = iota
	conSection
	datSection
	objSection
	pubSection
	priSection
	varSection
)

var sectionNames = map[string]section{
	"CON": conSection, "DAT": datSection, "OBJ": objSection,
	"PUB": pubSection, "PRI": priSection, "VAR": varSection,
}

// sectionOf returns the block line begins: its first three characters name
// the block, in any case, and the fourth, if any, is a space, a tab, a quote
// or an open brace. The line is taken as written, so an indented block name
// begins nothing.
func sectionOf(line string) section {
	if units(line) <= 2 {
		return noSection
	}
	var head []rune
	for _, r := range line {
		if len(head) == 4 {
			break
		}
		head = append(head, r)
	}
	u := utf16.Encode(head)
	if len(u) > 3 && !strings.ContainsRune(" \t'{", rune(u[3])) {
		return noSection
	}
	return sectionNames[jsstr.ToUpper(decode(u[:3]))]
}

// The patterns the document reads, written so that a letter matches itself
// in either case and nothing else, and a blank is any of jsstr's white space.
var (
	docConDirective = regexp.MustCompile(`\{` + jsstr.SpaceClass + `*[Ss][Pp][Ii][Nn]2_[Dd][Oo][Cc]_[Cc][Oo][Nn]` + jsstr.SpaceClass + `*\}`)
	structDecl      = regexp.MustCompile(`^[Ss][Tt][Rr][Uu][Cc][Tt]` + jsstr.SpaceClass + `+([a-zA-Z_][a-zA-Z0-9_]*)` + jsstr.SpaceClass + `*\(([^)]*)\)`)
	arrayMember     = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*)\[([0-9]+)\]$`)
	assignment      = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*)` + jsstr.SpaceClass + `*=` + jsstr.SpaceClass + `*(` + jsstr.DotClass + `*)`)
	// enumName is a name an enumeration numbers, with the count after it in
	// brackets that it may have.
	enumName = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*)` + jsstr.SpaceClass + `*(?:\[` + jsstr.DotClass + `*\])?$`)
)

// stripDocCon removes every {Spin2_Doc_CON} directive from text, and the
// space around what is left.
func stripDocCon(text string) string {
	return jsstr.Trim(docConDirective.ReplaceAllString(text, ""))
}

// maskStrings returns line with each double-quoted string, quotes and all,
// replaced by as many '#' bytes, so a quote inside a string is not taken for
// a comment and every position in the line stays where it was. An unclosed
// quote is left as it is.
func maskStrings(line string) string {
	b := []byte(line)
	for from := 0; ; {
		open := bytes.IndexByte(b[from:], '"')
		if open < 0 {
			return string(b)
		}
		open += from
		end := bytes.IndexByte(b[open+1:], '"')
		if end < 0 {
			return string(b)
		}
		end += open + 1
		for i := open; i <= end; i++ {
			b[i] = '#'
		}
		from = end + 1
	}
}

// codePart is the code of a trimmed line, without its comment: the text
// before the first quote outside a string, or, with no such quote, before the
// first open brace; then, if what is left holds a whole brace comment, the
// first one is taken out.
func codePart(line string) string {
	if line == "" {
		return ""
	}
	end := strings.IndexByte(line, '\'')
	if end >= 0 && strings.IndexByte(line, '"') >= 0 {
		end = strings.IndexByte(maskStrings(line), '\'')
	}
	if end < 0 {
		end = strings.IndexByte(line, '{')
	}
	if end < 0 {
		end = len(line)
	}
	code := jsstr.Trim(line[:end])
	if open := strings.IndexByte(code, '{'); open >= 0 {
		if n := strings.IndexByte(code[open:], '}'); n >= 0 {
			code = jsstr.Trim(strings.Replace(code, code[open:open+n+1], "", 1))
		}
	}
	return code
}

// signature is a trimmed PUB or PRI line as the document shows it: its code,
// cut before the local variables. The cut also takes the character before
// the bar, which is the space that usually stands there.
func signature(line string) string {
	sig := codePart(line)
	if bar := strings.IndexByte(sig, '|'); bar >= 0 {
		sig = jsstr.TrimEnd(substring(sig, 0, units(sig[:bar])-1))
	}
	return sig
}

// trailingDocComment is the doc comment written on a trimmed PUB line itself:
// the text after a double quote, or else the text between the first "{{"
// and the character before the first "}}"; empty when there is none.
func trailingDocComment(line string) string {
	if tic := strings.Index(line, "''"); tic >= 0 {
		if source.KeepMarker(line[tic+2:]) != source.NotKeep {
			return ""
		}
		return jsstr.Trim(line[tic+2:])
	}
	open, end := strings.Index(line, "{{"), strings.Index(line, "}}")
	if open < 0 || end < 0 {
		return ""
	}
	return jsstr.Trim(substring(line, units(line[:open])+2, units(line[:end])-1))
}

// sectionComment is the heading a CON line gives its block: the text of a
// brace comment on the line, unless it is a directive such as
// {Spin2_Doc_CON}, or else the text of its quote comment, with any
// {Spin2_Doc_CON} directive taken out.
func sectionComment(line string) string {
	t := jsstr.Trim(line)
	if open := strings.IndexByte(t, '{'); open >= 0 {
		if n := strings.IndexByte(t[open+1:], '}'); n >= 0 {
			inner := jsstr.Trim(t[open+1 : open+1+n])
			if !jsstr.HasPrefixFold(inner, "spin2_") {
				return stripDocCon(inner)
			}
		}
	}
	if tic := strings.IndexByte(t, '\''); tic >= 0 {
		return stripDocCon(jsstr.Trim(t[tic+1:]))
	}
	return ""
}

// trailingComment is the quote comment at the end of a constant's value,
// without any {Spin2_Doc_CON} directive; empty when there is none.
func trailingComment(value string) string {
	tic := strings.IndexByte(maskStrings(value), '\'')
	if tic < 0 {
		return ""
	}
	return stripDocCon(jsstr.Trim(value[tic+1:]))
}

// titleCase makes the first letter or digit of each word capital, a word
// being a run of ASCII letters, digits and underscores.
func titleCase(text string) string {
	b := []byte(text)
	for i, c := range b {
		if isWordByte(c) && (i == 0 || !isWordByte(b[i-1])) && 'a' <= c && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}

func isWordByte(c byte) bool {
	return c == '_' || ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}
