package docgen

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Facts are what the compile of the object found that the document states.
// A nil function finds nothing.
type Facts struct {
	// Version is the language version the document states the object
	// requires; 0 for none.
	Version int
	// Constant looks up the value the compile gave one of the object's own
	// integer constants, by its name in any case.
	Constant func(name string) (int32, bool)
	// StructSize looks up the size in bytes the compile gave one of the
	// object's own structures, by its name in any case.
	StructSize func(name string) (int, bool)
	// Lines is what the compile's preprocessor decided about the source's
	// lines: the document reads only the active ones, and names as features
	// the symbols its conditionals tested.
	Lines source.Activity
	// Code returns the code of a line as the compiler reads it, its comments
	// left out. With no Code, the whole line is code.
	Code func(line string) string
	// After returns the text of a line after the block comment the line
	// begins inside closes on it, as the compiler reads it, and whether it
	// closes there. With no After, a comment never closes on such a line.
	After func(line string, in source.BlockComment) (rest string, closes bool)
	// Removed reports whether the PUB method declared on the line numbered n,
	// from 1, is left out of the program the compile built. The document names
	// no such method and states none of its doc comments. With no Removed,
	// every method is in the program.
	Removed func(n int) bool
}

// removed reports whether the method declared on line n, from 1, is left out
// of the program.
func (f *Facts) removed(n int) bool { return f.Removed != nil && f.Removed(n) }

func (f *Facts) constant(name string) (int32, bool) {
	if f.Constant == nil {
		return 0, false
	}
	return f.Constant(name)
}

func (f *Facts) structSize(name string) (int, bool) {
	if f.StructSize == nil {
		return 0, false
	}
	return f.StructSize(name)
}

func (f *Facts) code(line string) string {
	if f.Code == nil {
		return line
	}
	return f.Code(line)
}

// active reports whether the line numbered n, from 1, is active.
func (f *Facts) active(n int) bool { return f.Lines.LineActive(n) }

// features returns the symbols the conditionals tested, each once and in
// upper case, and of those the ones a test found defined, sorted.
func (f *Facts) features() (tested, defined []string) {
	seen, on := map[string]bool{}, map[string]bool{}
	for _, t := range f.Lines.Tests {
		name := jsstr.ToUpper(t.Name)
		if !seen[name] {
			seen[name] = true
			tested = append(tested, name)
		}
		if t.Defined && !on[name] {
			on[name] = true
			defined = append(defined, name)
		}
	}
	slices.SortFunc(defined, func(a, b string) int { return slices.Compare(encode(a), encode(b)) })
	return tested, defined
}

// Generate returns the interface document of the object named name, whose
// source text is text, each line ending with LF. Every value, size and
// version the document states, which lines it reads and which features it
// names, is one of facts.
//
// The source is read twice: once for the
// interface (the top comments, the documented CON blocks and the PUB
// signatures), and once for the methods' doc comments.
func Generate(name, text string, facts Facts) []byte {
	lines := jsstr.SplitLines(text)
	o := readOutline(lines, &facts)
	var p page
	o.write(&p, name, &facts)
	writeMethods(&p, lines, &facts)
	return []byte(p.String())
}

// page is the document as it is written, line by line.
type page struct{ strings.Builder }

func (p *page) line(s string) {
	p.WriteString(s)
	p.WriteByte('\n')
}

// wrapped writes s, wrapped with indent.
func (p *page) wrapped(s, indent string) {
	for _, l := range wrap(s, indent) {
		p.line(l)
	}
}

// comments returns the kind of block comment the line numbered n, from 1,
// begins inside and the kind it ends inside, as the compile's record says.
func (f *Facts) comments(n int) (begins, ends source.CommentKind) {
	return f.Lines.CommentAt(n).Kind, f.Lines.CommentAt(n + 1).Kind
}

// split divides line, the line numbered n, from 1, at the close of the block
// comment it begins inside: inside is the text up to the close, or the whole
// line when the comment does not close on it, and rest the text after it. A
// line that begins outside any comment is all rest.
func (f *Facts) split(n int, line string) (inside, rest string, closes bool) {
	in := f.Lines.CommentAt(n)
	if in.Kind == source.NoComment {
		return "", line, true
	}
	if f.After == nil {
		return line, "", false
	}
	if rest, closes = f.After(line, in); !closes {
		return line, "", false
	}
	return strings.TrimSuffix(line, rest), rest, true
}

// outline is what the first reading of the source finds for the document's
// interface.
type outline struct {
	header  []string   // the top comments, before the first PUB
	blocks  []conBlock // the documented CON blocks that document something
	methods []string   // the PUB signatures
}

// readOutline reads the interface of the source from its active lines. The
// values and sizes it states are those of facts.
func readOutline(lines []string, facts *Facts) outline {
	var o outline
	var (
		header     = true // no PUB has been reached yet
		inCon      = true // a file starts in a CON block
		documented bool   // the CON block is marked {Spin2_Doc_CON}
		block      *conBlock
		pending    []string // comment lines waiting for the line they document
	)
	keep := func() {
		if block != nil && documented && !block.empty() {
			o.blocks = append(o.blocks, *block)
		}
	}
	for i, line := range lines {
		if !facts.active(i + 1) {
			continue
		}
		begins, ends := facts.comments(i + 1)
		sec := noSection
		if begins == source.NoComment {
			sec = sectionOf(line)
		} else {
			inside, rest, closes := facts.split(i+1, line)
			// The line that closes the doc comment is kept unless it holds
			// little more than the closing braces.
			if t := jsstr.Trim(inside); begins == source.DocComment && header && (!closes || units(t) > 2) {
				o.header = append(o.header, t)
			}
			// What follows the close on the line is read as any other text,
			// though never as the start of a section, which is in the first
			// column.
			if line = rest; jsstr.Trim(line) == "" {
				continue
			}
		}
		trimmed := jsstr.Trim(line)
		if sec != noSection {
			keep()
			block, documented = nil, false
			inCon = sec == conSection
			if inCon {
				pending = nil
				block = &conBlock{heading: sectionComment(line), facts: facts}
				documented = docConDirective.MatchString(line)
			}
		}
		switch {
		case strings.HasPrefix(trimmed, "{{"):
			// A doc comment that stays open past the line starts the header's
			// block; one that closes on it is not part of the header.
			if ends == source.DocComment && header && units(trimmed) > 2 {
				o.header = append(o.header, trimmed)
			}
			continue
		case strings.HasPrefix(trimmed, "{"):
			if inCon && docConDirective.MatchString(trimmed) {
				documented = true
			}
			continue
		case strings.HasPrefix(trimmed, "''"):
			if header && units(trimmed) > 2 && source.KeepMarker(trimmed[2:]) == source.NotKeep {
				o.header = append(o.header, trimmed[2:])
			}
			continue
		case strings.HasPrefix(trimmed, "'"):
			if text := jsstr.Trim(trimmed[1:]); inCon && documented && text != "" {
				pending = append(pending, text)
			}
			continue
		}
		if sec == pubSection {
			header = false
			if !facts.removed(i + 1) {
				o.methods = append(o.methods, signature(trimmed))
			}
		}
		if inCon && documented && sec == noSection && block != nil {
			pending = block.add(trimmed, pending)
		}
	}
	keep()
	return o
}

// write writes the interface: the header, the object's name, the language
// version and the features in force, then the summaries and the details of
// the constants and structures, and the heading of the method details.
func (o *outline) write(p *page, name string, facts *Facts) {
	for _, l := range o.header {
		p.wrapped(l, "  ")
	}
	p.line("")
	p.line(`Object "` + name + `" Interface:`)
	if facts.Version > 0 {
		p.line("  (Requires Spin2 Language v" + strconv.Itoa(facts.Version) + ")")
	}
	if tested, active := facts.features(); len(tested) > 0 {
		if len(active) > 0 {
			p.wrapped("  (Active features: "+strings.Join(active, ", ")+")", "    ")
		} else {
			p.line("  (No optional features active)")
		}
	}
	p.line("")

	var names []string
	var structures []structure
	for _, b := range o.blocks {
		for _, c := range b.constants {
			names = append(names, c.name)
		}
		structures = append(structures, b.structures...)
	}
	if len(names) > 0 {
		p.line(rule("Public Constants"))
		p.line("")
		p.wrapped("  "+strings.Join(names, ", "), "  ")
		p.line("")
	}
	if len(structures) > 0 {
		p.line(rule("Public Structures"))
		p.line("")
		for _, s := range structures {
			p.line("  " + s.signature)
		}
		p.line("")
	}
	if len(o.methods) > 0 {
		p.line(rule("Public Methods"))
		p.line("")
		for _, sig := range o.methods {
			p.line(sig)
		}
		p.line("")
	}
	if len(names) > 0 {
		p.detailsHeading("Constant Details")
		p.line("")
		for _, b := range o.blocks {
			if len(b.constants) > 0 {
				p.constants(b)
			}
		}
	}
	if len(structures) > 0 {
		p.detailsHeading("Structure Details")
		p.line("")
		for _, s := range structures {
			p.structure(s)
		}
	}
	if len(o.methods) > 0 {
		p.detailsHeading("Method Details")
	}
}

// detailsHeading starts a section of details, two blank lines below the
// last.
func (p *page) detailsHeading(title string) {
	p.line("")
	p.line("")
	p.line(rule(title))
}

// constants writes the constants of a block under its heading, in columns:
// names left-aligned, values right-aligned, comments after them, and a
// comment too long for its line continued under its own column.
func (p *page) constants(b conBlock) {
	heading := "Constants"
	if b.heading != "" {
		heading = titleCase(b.heading)
	}
	p.line(heading)
	p.line(strings.Repeat("_", units(heading)))
	nameWidth, valueWidth := 0, 0
	for _, c := range b.constants {
		nameWidth = max(nameWidth, units(c.name))
		valueWidth = max(valueWidth, units(c.value))
	}
	indent := strings.Repeat(" ", 2+nameWidth+3+valueWidth+4)
	for _, c := range b.constants {
		for _, d := range c.doc {
			p.wrapped("  "+d, "  ")
		}
		l := "  " + padEnd(c.name, nameWidth) + " = " + padStart(c.value, valueWidth)
		if c.comment != "" {
			l += "    " + c.comment
		}
		p.wrapped(l, indent)
	}
	p.line("")
}

// structure writes a structure's size, its comment and its members.
func (p *page) structure(s structure) {
	heading := "STRUCT " + s.name + " (" + strconv.Itoa(s.size) + " bytes)"
	p.line(heading)
	p.line(strings.Repeat("_", units(heading)))
	if len(s.doc) > 0 {
		for _, d := range s.doc {
			p.wrapped("  "+d, "  ")
		}
		p.line("")
	}
	p.line("  STRUCT " + s.name + " Members:")
	for _, m := range s.members {
		count := ""
		if m.count != "" {
			count = "[" + m.count + "]"
		}
		p.line("    " + padEnd(m.typ, 6) + m.name + count)
	}
	p.line("")
}

// writeMethods reads the active lines of the source a second time and writes
// each PUB method's details: its signature, the doc comment on its own line,
// and the doc comments that follow it, up to the next PUB or PRI.
func writeMethods(p *page, lines []string, facts *Facts) {
	inPub := false // the doc comments here belong to a PUB method
	for i, line := range lines {
		if !facts.active(i + 1) {
			continue
		}
		begins, ends := facts.comments(i + 1)
		sec := noSection
		if begins == source.NoComment {
			sec = sectionOf(line)
		} else {
			inside, rest, closes := facts.split(i+1, line)
			if begins == source.DocComment && inPub {
				switch {
				case !closes:
					p.wrapped(jsstr.TrimEnd(inside), " ")
				case units(jsstr.Trim(inside)) > 2:
					// The line that closes the comment, less its first two
					// characters.
					p.wrapped(jsstr.TrimEnd(substring(inside, 2, units(inside))), " ")
				}
			}
			if line = rest; jsstr.Trim(line) == "" {
				continue
			}
		}
		trimmed := jsstr.Trim(line)
		switch {
		case strings.HasPrefix(trimmed, "{{"):
			if ends == source.DocComment && inPub && units(trimmed) > 2 {
				p.wrapped(jsstr.TrimEnd(line), " ")
			}
		case strings.HasPrefix(trimmed, "{"):
		case strings.HasPrefix(trimmed, "''"):
			if inPub && units(trimmed) > 2 && source.KeepMarker(trimmed[2:]) == source.NotKeep {
				p.wrapped(trimmed[2:], " ")
			}
		case sec == priSection:
			inPub = false
		case sec == pubSection:
			if inPub = !facts.removed(i + 1); !inPub {
				continue
			}
			sig := signature(trimmed)
			p.line("")
			p.line(strings.Repeat("_", units(sig)))
			p.line(sig)
			p.line("")
			if doc := trailingDocComment(trimmed); doc != "" {
				p.line(doc)
			}
		}
	}
}
