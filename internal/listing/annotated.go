package listing

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
)

// The annotated listing is the listing --list-verbose asks for: what each
// line of the source became. It is the plain listing's facts in one line,
// then a section for each distinct image of the program, in the order of the
// memory map, whose rows give each run of the image's bytes and the source
// line that put it there, then the DEBUG data and the symbols.
//
// A row shows the line's number, the hub address of its first byte, the cog
// address of a line assembled for a cog, the bytes, BytesPerRow to a row,
// and the line as written, its tabs expanded. A line of more bytes goes on in
// rows of their own, each with its own addresses. A run that is no line's,
// such as the fill between images, shows what it is in parentheses where the
// line would be. The rows of a line from another file than the section's
// heading names, or than the line before it, come after a line that names its
// file: a line an #include brought in, or any line of an image more than one
// file compiled to, whose heading names them all.

// BytesPerRow is the most bytes a row of the annotated listing shows.
const BytesPerRow = 8

// tabStop is the width of a tab in the source text the annotated listing
// shows.
const tabStop = 8

// The fixed lines of the annotated listing.
const (
	ColumnHeads    = " line  hub    cog   bytes                     source"
	SymbolsHeading = "---- symbols ----"
	DebugHeading   = "---- DEBUG data ----"
	// FileHeading begins the line that names the file of the rows after it.
	FileHeading = "---- file "
)

// Annotation is what the annotated listing shows of a program's code besides
// the plain listing's facts.
type Annotation struct {
	// Records are the line table of Code.
	Records []linetable.Record
	// Code is the bytes the records' offsets are in, the program's images laid
	// end to end, and HubBase the hub address of its first byte.
	Code    []byte
	HubBase int
	// Sections are the distinct images of Code. A record belongs to the
	// section whose run it starts in, or to the one before it when it starts
	// in padding; one before every section belongs to the first.
	Sections []Section
	// Text returns the line numbered line of the file whose ID is file, as
	// written, and false when there is none.
	Text func(file, line int) (string, bool)
	// FileName returns the name of the file whose ID is file.
	FileName func(file int) string
}

// Section is one distinct image of a program's code.
type Section struct {
	// Number is the image's number in the memory map, or 0 for a program
	// whose layout is not known.
	Number int
	// Names are the files compiled to the image.
	Names []string
	// Base and Size are where the image's own bytes are in the code, without
	// the padding after them.
	Base, Size int
}

// SectionsOf returns the sections of the images of lay, in its order. For a
// program whose layout is not known, a nil lay, or a layout with no images, it
// is one section with no image number, named top and size bytes long.
func SectionsOf(lay *layout.Layout, top string, size int) []Section {
	var out []Section
	if lay != nil {
		for _, img := range lay.Images {
			out = append(out, Section{Number: img.Number, Names: img.Sources, Base: img.Base, Size: img.Size})
		}
	}
	if len(out) == 0 {
		out = []Section{{Names: []string{top}, Size: size}}
	}
	return out
}

// Title is the name the section is headed with: its files' names, joined
// with commas. Rows of no other file need no line to name their file.
func (s Section) Title() string { return strings.Join(s.Names, ",") }

// RenderAnnotated returns the annotated listing's bytes: l's facts, a's
// sections, l's DEBUG data and l's symbols. Each line ends with a line feed.
// The source text is written as UTF-8; the symbol lines are written as the
// plain listing writes them, each character one byte.
func RenderAnnotated(l Listing, a Annotation) []byte {
	var b bytes.Buffer
	b.WriteString(headerLine(l) + "\n")
	recs := slices.Clone(a.Records)
	slices.SortStableFunc(recs, func(x, y linetable.Record) int { return cmp.Compare(x.Offset, y.Offset) })
	sections := slices.Clone(a.Sections)
	slices.SortStableFunc(sections, func(x, y Section) int { return cmp.Compare(x.Base, y.Base) })
	next := 0
	for i, s := range sections {
		end := math.MaxInt
		if i+1 < len(sections) {
			end = sections[i+1].Base
		}
		b.WriteString("\n" + sectionHeading(s, a.HubBase) + "\n" + ColumnHeads + "\n")
		file := s.Title()
		for ; next < len(recs) && recs[next].Offset < end; next++ {
			r := recs[next]
			if r.Kind == linetable.Source {
				if name := a.NameOf(r.File); name != file {
					b.WriteString(FileHeading + name + " ----\n")
					file = name
				}
			}
			a.writeRecord(&b, r)
		}
	}
	if len(l.DebugData) > 0 {
		var data strings.Builder
		dump(&data, l.DebugData)
		b.WriteString("\n" + DebugHeading + "\n" + data.String())
	}
	var syms strings.Builder
	syms.WriteString("\n" + SymbolsHeading + "\n")
	writeSymbols(&syms, l.Symbols)
	b.Write(latin1(syms.String()))
	return b.Bytes()
}

// headerLine is the plain listing's facts in one line, each its label and
// its value as the plain listing writes it, without the padding.
func headerLine(l Listing) string {
	facts := []string{l.Heading}
	for _, s := range l.Settings {
		facts = append(facts, s.Label+" "+strings.TrimSpace(s.Value))
	}
	count := func(label string, n int) { facts = append(facts, label+" "+strings.TrimSpace(Decimal(n))) }
	if l.PasmMode {
		count("Hub bytes", len(l.Image))
		return strings.Join(facts, "   ")
	}
	if l.RemovedBytes > 0 {
		count("Redundant OBJ bytes removed", l.RemovedBytes)
	}
	count("OBJ bytes", len(l.Image))
	count("VAR bytes", l.VarBytes)
	if d := l.Debug; d != nil {
		facts = append(facts,
			fmt.Sprintf("DEBUG records %s of %d (%s%%)", strings.TrimSpace(Decimal(d.Records)), d.MaxRecords, percent(d.Records, d.MaxRecords)),
			fmt.Sprintf("DEBUG data %s of %d bytes (%s%%)", strings.TrimSpace(Decimal(d.Bytes)), d.MaxBytes, percent(d.Bytes, d.MaxBytes)))
	}
	return strings.Join(facts, "   ")
}

// sectionHeading is the line a section starts with: its title, its image's
// number and the hub addresses of its own bytes.
func sectionHeading(s Section, hubBase int) string {
	where := "no bytes"
	if s.Size > 0 {
		where = fmt.Sprintf("hub $%05X-$%05X", hubBase+s.Base, hubBase+s.Base+s.Size-1)
	}
	if s.Number > 0 {
		where = fmt.Sprintf("image #%d, %s", s.Number, where)
	}
	return fmt.Sprintf("==== %s  (%s) ====", s.Title(), where)
}

// NameOf names the file whose ID is file: FileName's name for it, or "file"
// and its ID when there is no FileName.
func (a Annotation) NameOf(file int) string {
	if a.FileName == nil {
		return "file " + strconv.Itoa(file)
	}
	return a.FileName(file)
}

// writeRecord writes the rows of the record r: its bytes, read from the code,
// BytesPerRow to a row, the first row with its line and the others with
// their addresses alone. A record with no byte in the code is one row of no
// bytes.
func (a Annotation) writeRecord(b *bytes.Buffer, r linetable.Record) {
	lo := min(max(r.Offset, 0), len(a.Code))
	hi := min(max(r.End(), lo), len(a.Code))
	data := a.Code[lo:hi]
	line, text := "", "("+r.Kind.String()+")"
	if r.Kind == linetable.Source {
		line, text = strconv.Itoa(r.Line), a.sourceText(r.File, r.Line)
	}
	start := lo
	if len(data) == 0 {
		start = r.Offset
	}
	for off := 0; off == 0 || off < len(data); off += BytesPerRow {
		cog := ""
		if r.Cog != linetable.NoCog {
			cog = fmt.Sprintf("%03X", uint32((r.Cog+start-r.Offset+off)>>2))
		}
		writeRow(b, line, a.HubBase+start+off, cog, data[off:min(off+BytesPerRow, len(data))], text)
		line, text = "", ""
	}
}

// sourceText is the line numbered line of the file whose ID is file, as the
// listing shows it (ShownText), or "" when there is none.
func (a Annotation) sourceText(file, line int) string {
	if a.Text == nil {
		return ""
	}
	text, ok := a.Text(file, line)
	if !ok {
		return ""
	}
	return ShownText(text)
}

// ShownText is a line of source as the annotated listing shows it: its tabs
// expanded and the blanks at its end left off. A line that is not UTF-8 is
// read as one character to a byte.
func ShownText(text string) string {
	if !utf8.ValidString(text) {
		chars := make([]rune, len(text))
		for i := range len(text) {
			chars[i] = rune(text[i])
		}
		text = string(chars)
	}
	return strings.TrimRight(ExpandTabs(text), " \t")
}

// ExpandTabs returns s with each tab replaced by the blanks that reach the
// next tab stop, tabStop columns apart, a character a column.
func ExpandTabs(s string) string {
	if !strings.ContainsRune(s, '\t') {
		return s
	}
	var b strings.Builder
	col := 0
	for _, c := range s {
		if c == '\t' {
			n := tabStop - col%tabStop
			b.WriteString(strings.Repeat(" ", n))
			col += n
			continue
		}
		b.WriteRune(c)
		col++
	}
	return b.String()
}

// writeRow writes a row: the line's number, or blank, the hub address in five
// hexadecimal digits at least, the cog address in three at least, or blank,
// the bytes and the text, without blanks at the end. An address with more
// digits than its column holds widens the column on its own row.
func writeRow(b *bytes.Buffer, line string, hub int, cog string, data []byte, text string) {
	row := fmt.Sprintf("%5s  %05X  %3s   %-*s   %s", line, hub, cog, 3*BytesPerRow-1, fmt.Sprintf("% X", data), text)
	b.WriteString(strings.TrimRight(row, " ") + "\n")
}
