package docgen

import (
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// conBlock is a CON block marked {Spin2_Doc_CON}: what the document lists of
// it.
type conBlock struct {
	heading    string // the comment on the CON line; empty for none
	constants  []constant
	structures []structure
	facts      *Facts // what the compile found
}

// constant is a documented constant: an enumerated name with the value the
// compile gave it, or a NAME = value constant with its value as written.
type constant struct {
	name, value string
	comment     string   // the quote comment after the value
	doc         []string // the comment lines just above it
}

// structure is a documented STRUCT and the size the compile gave it.
type structure struct {
	name      string
	signature string // the declaration as written, without its comment
	members   []member
	size      int
	doc       []string // the comment lines just above it
}

// member is one member of a structure as written: its type as the document
// names it, and its element count, empty for a member that is not an array.
type member struct {
	typ, name, count string
}

func (b *conBlock) empty() bool { return len(b.constants) == 0 && len(b.structures) == 0 }

// add reads a trimmed code line of the block, the comment lines just above it
// in doc. A STRUCT declaration and the constants of the line are documented,
// the first of them taking doc. add returns the comment lines still waiting
// for a line to document: doc after a line that names nothing, and none after
// anything else, a blank line included.
//
// A CON line is a list of items between commas, as the compiler reads it: an
// enumeration's start ("#value" or "#value[step]"), a NAME = value constant,
// or a name the enumeration numbers, with a count in brackets or without. The
// items are read from the line's code, as facts.Code gives it, so a value is
// the expression the compiler reads, without the comments in it or after it.
// The comment after the line's last item is the text after the line's first
// quote outside a string (trailingComment).
func (b *conBlock) add(line string, doc []string) []string {
	switch {
	case line == "":
		return nil
	case strings.HasPrefix(jsstr.ToUpper(line), "STRUCT "):
		if s, ok := b.structure(line); ok {
			s.doc = doc
			b.structures = append(b.structures, s)
		}
		return nil
	}
	code := b.facts.code(line)
	var items []string
	for _, item := range splitItems(code) {
		if item != "" && item[0] != '#' {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return doc
	}
	if m := assignment.FindStringSubmatch(line); m != nil && len(items) == 1 {
		value := m[2]
		if c := assignment.FindStringSubmatch(code); c != nil {
			value = c[2]
		}
		b.constants = append(b.constants, constant{name: m[1], value: jsstr.Trim(value), comment: trailingComment(m[2]), doc: doc})
		return nil
	}
	comment := trailingComment(line)
	first := true
	for i, item := range items {
		c, ok := b.item(item)
		if !ok {
			continue
		}
		if i == len(items)-1 {
			c.comment = comment
		}
		if first {
			c.doc, first = doc, false
		}
		b.constants = append(b.constants, c)
	}
	return nil
}

// item reads one item of a CON line that is not an enumeration's start: a
// NAME = value constant, its value as written, or an enumerated name, as
// written, with the value the compile gave it. It reports false for anything
// else, and for a name the compile gave no integer value.
func (b *conBlock) item(text string) (constant, bool) {
	if m := assignment.FindStringSubmatch(text); m != nil {
		return constant{name: m[1], value: jsstr.Trim(m[2])}, true
	}
	m := enumName.FindStringSubmatch(text)
	if m == nil {
		return constant{}, false
	}
	value, ok := b.facts.constant(m[1])
	if !ok {
		return constant{}, false
	}
	return constant{name: text, value: strconv.Itoa(int(value))}, true
}

// splitItems splits the code of a CON line at the commas outside brackets,
// parentheses and strings, each item trimmed.
func splitItems(code string) []string {
	var items []string
	depth, start := 0, 0
	inString := false
	for i := 0; i < len(code); i++ {
		switch c := code[i]; {
		case c == '"':
			inString = !inString
		case inString:
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case c == ',' && depth == 0:
			items = append(items, jsstr.Trim(code[start:i]))
			start = i + 1
		}
	}
	return append(items, jsstr.Trim(code[start:]))
}

// structure reads a STRUCT declaration as written, with the size the compile
// gave the structure. It reports false for a declaration it cannot read, and
// for a structure the compile did not define.
func (b *conBlock) structure(line string) (structure, bool) {
	m := structDecl.FindStringSubmatch(line)
	if m == nil {
		return structure{}, false
	}
	size, ok := b.facts.structSize(m[1])
	if !ok {
		return structure{}, false
	}
	s := structure{name: m[1], signature: codePart(line), size: size}
	for _, part := range strings.Split(m[2], ",") {
		if part = jsstr.Trim(part); part != "" {
			s.members = append(s.members, parseMember(part))
		}
	}
	return s, true
}

// parseMember reads one member as written: "BYTE x", "WORD y[4]", "point_t
// a", or a bare name, which is a LONG.
func parseMember(text string) member {
	tokens := strings.FieldsFunc(text, jsstr.IsSpace)
	m := member{typ: "LONG", name: tokens[0]}
	if len(tokens) >= 2 {
		m.typ, m.name = tokens[0], tokens[1]
		if upper := jsstr.ToUpper(m.typ); upper == "BYTE" || upper == "WORD" || upper == "LONG" {
			m.typ = upper
		}
	}
	if a := arrayMember.FindStringSubmatch(m.name); a != nil {
		m.name, m.count = a[1], a[2]
	}
	return m
}
