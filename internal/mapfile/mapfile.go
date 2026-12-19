// Package mapfile writes the .map file: the memory map of a compiled program,
// for either Propeller, which says which objects the image holds, where each
// lies and where every instance keeps its variables. The format is specified
// in docs/internals/MAP-File-Format.md; a map is written from the layout of the
// program (package layout) and nothing else.
package mapfile

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/layout"
)

// rule is the line of = signs that opens and closes the header.
const rule = "================================================================================"

// timestamp is how the Generated: line writes the time: ISO 8601 in UTC with
// milliseconds.
const timestamp = "2006-01-02T15:04:05.000Z"

// legend is the fixed text that ends the summary. The line for a VAR block says
// of its first long only what the program's target says of it.
func legend(l *layout.Layout) []string {
	ownVar := "  own VAR     each instance has its own VAR block"
	if l.ReservedVar {
		ownVar += "; the first long of it is reserved"
	}
	return []string{
		"  image       compiled code and DAT, shared by every instance that uses it",
		"  instance    the top object, or one OBJ declaration or array element below it",
		"  shared DAT  an image holds its DAT once; all of its instances use the same bytes",
		ownVar,
		"  #n          image number: #1 is the top object, the rest ascend in address order",
		"  path        instance name: (top) A A.LEAF D[1] A.D[1].LEAF; D[0..4] means D[0] to D[4]",
		"  address     offset from the first byte of the top object image; hub address = address + hub base",
	}
}

// Render writes the map of the program l describes. language is the second line
// of the header, which names the language and, for Spin2, the version of the
// top file; at is the time the map is made, which the header gives.
func Render(l *layout.Layout, language string, at time.Time) []byte {
	w := writeSections(l, language, at)
	return []byte(w.b.String())
}

// writeSections writes the header and the six sections every map has.
func writeSections(l *layout.Layout, language string, at time.Time) *writer {
	w := &writer{}
	w.header(l, language, at)
	w.summary(l)
	w.objectTree(l)
	w.memoryLayout(l)
	w.objectDetails(l)
	facts := collect(l)
	w.addressIndex(facts)
	w.symbolIndex(facts)
	return w
}

// Removed is one item dead-code removal left out of the program: its kind, as
// the REMOVED section names it (METHOD, OBJECT, VAR or DAT), its name or "-"
// for an item with none, and the file and line that declare it.
type Removed struct {
	Kind, Name string
	File       string
	Line       int
}

// RenderRemoved writes the map of the program l describes, as Render does,
// and after its last section the REMOVED section: what removal left out, in the
// order given, or "(none)".
func RenderRemoved(l *layout.Layout, language string, at time.Time, removed []Removed) []byte {
	w := writeSections(l, language, at)
	w.removed(removed)
	return []byte(w.b.String())
}

// removed writes the REMOVED section.
func (w *writer) removed(items []Removed) {
	w.line("=== REMOVED ===")
	w.line("")
	if len(items) == 0 {
		w.line("  (none)")
		w.line("")
		return
	}
	w.table([]string{"Kind", "Name", "Source"}, rowsOf(items, func(r Removed) []string {
		return []string{r.Kind, r.Name, escape(r.File) + ":" + strconv.Itoa(r.Line)}
	}))
}

// ObjectTree writes the OBJECT TREE section of the map of the program l
// describes, as the map has it: the section's heading, a blank line, the rows,
// and a blank line.
func ObjectTree(l *layout.Layout) []byte {
	w := &writer{}
	w.objectTree(l)
	return []byte(w.b.String())
}

type writer struct{ b strings.Builder }

func (w *writer) line(s string) {
	w.b.WriteString(s)
	w.b.WriteByte('\n')
}

func (w *writer) lines(ls []string) {
	for _, s := range ls {
		w.line(s)
	}
}

// Token forms: an offset and a cog address; an address is layout.Hex.

func offset5(v int) string { return fmt.Sprintf("+$%05X", uint32(v)) }
func cog3(v int) string    { return fmt.Sprintf("$%03X", uint32(v)) }

// escape writes a source file name for a table cell: every control character,
// space, % , comma or DEL becomes % and two upper-case hex digits.
func escape(name string) string {
	var b strings.Builder
	for i := range len(name) {
		c := name[i]
		if c <= 0x20 || c == '%' || c == ',' || c == 0x7F {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func escapeAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = escape(n)
	}
	return out
}

// join is a comma-separated list, or - when it is empty.
func join(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	return strings.Join(items, ",")
}

// arrayItem splits an item that ends in [digits] into what comes before the
// bracket and the index.
func arrayItem(s string) (prefix string, index int, ok bool) {
	if !strings.HasSuffix(s, "]") {
		return "", 0, false
	}
	open := strings.LastIndexByte(s, '[')
	digits := s[open+1 : len(s)-1]
	if open < 0 || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return "", 0, false
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return "", 0, false
	}
	return s[:open], n, true
}

// runs is a comma-separated list in which three or more consecutive elements
// of one array, their indices ascending by one, are written as a run:
// NAME[first..last]. It is - when the list is empty.
func runs(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	var out []string
	for i := 0; i < len(items); {
		if prefix, first, ok := arrayItem(items[i]); ok {
			j, last := i, first
			for j+1 < len(items) {
				p, n, ok := arrayItem(items[j+1])
				if !ok || p != prefix || n != last+1 {
					break
				}
				j, last = j+1, n
			}
			if j-i+1 >= 3 {
				out = append(out, fmt.Sprintf("%s[%d..%d]", prefix, first, last))
				i = j + 1
				continue
			}
		}
		out = append(out, items[i])
		i++
	}
	return strings.Join(out, ",")
}

// table renders a table: the header, a rule and the rows, each line indented
// two spaces and its cells separated by two. A column is as wide as its widest
// cell, counted as JavaScript counts a string, since a file name may hold
// characters of several bytes; the Size column is right-aligned, the others
// left-aligned, and the last cell of a line is not padded.
func table(headers []string, rows [][]string) []string {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = jsstr.Len(h)
		for _, r := range rows {
			widths[i] = max(widths[i], jsstr.Len(r[i]))
		}
	}
	render := func(cells []string) string {
		var b strings.Builder
		b.WriteString("  ")
		for i, c := range cells {
			if i > 0 {
				b.WriteString("  ")
			}
			if i == len(cells)-1 {
				b.WriteString(c)
				break
			}
			pad := strings.Repeat(" ", widths[i]-jsstr.Len(c))
			if headers[i] == "Size" {
				b.WriteString(pad + c)
			} else {
				b.WriteString(c + pad)
			}
		}
		return b.String()
	}
	dashes := make([]string, len(headers))
	for i, w := range widths {
		dashes[i] = strings.Repeat("-", w)
	}
	out := []string{render(headers), render(dashes)}
	for _, r := range rows {
		out = append(out, render(r))
	}
	return out
}

// section writes a table and the blank line after it.
func (w *writer) table(headers []string, rows [][]string) {
	w.lines(table(headers, rows))
	w.line("")
}

func (w *writer) header(l *layout.Layout, language string, at time.Time) {
	w.line(rule)
	w.line("PNut-Fusion Memory Map: " + l.TopSource)
	w.line(language)
	w.line("Generated: " + at.UTC().Format(timestamp))
	w.line(rule)
	w.line("")
}

func (w *writer) summary(l *layout.Layout) {
	w.line("=== SUMMARY ===")
	w.line("")
	w.line("  " + sentence(l))
	w.line("")
	total := l.ImageBytes + l.VarBytes
	width := len(strconv.Itoa(max(l.ImageBytes, l.VarBytes, total)))
	count := func(label string, n int) {
		w.line(fmt.Sprintf("  %-16s%*d", label, width, n))
	}
	count("Code/DAT bytes", l.ImageBytes)
	count("VAR bytes", l.VarBytes)
	count("Total bytes", total)
	w.line(fmt.Sprintf("  %-16s%s", "Hub base", layout.Hex(l.HubBase)))
	if l.Stack != nil {
		w.line(fmt.Sprintf("  %-16s%s", "Stack base", layout.Hex(l.Stack.Base)))
	}
	w.line("")
	w.lines(legend(l))
	w.line("")
}

// plural is the word with an s on it unless n is 1.
func plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

func sentence(l *layout.Layout) string {
	switch {
	case l.Pasm:
		return "This PASM-only program is 1 image with no objects, so it has no instances and no VAR."
	case l.Declarations == 0:
		return "The top object became 1 instance, built from 1 image; no image is shared."
	}
	shared := 0
	for _, img := range l.Images {
		if len(img.Users) > 1 {
			shared++
		}
	}
	var s string
	switch shared {
	case 0:
		s = "no image is shared"
	case 1:
		s = "1 image is shared by more than one instance"
	default:
		s = fmt.Sprintf("%d images are shared by more than one instance", shared)
	}
	return fmt.Sprintf("The top object and %d OBJ %s became %d %s, built from %d %s; %s.",
		l.Declarations, plural(l.Declarations, "declaration"),
		len(l.Instances), plural(len(l.Instances), "instance"),
		len(l.Images), plural(len(l.Images), "image"), s)
}

func (w *writer) objectTree(l *layout.Layout) {
	w.line("=== OBJECT TREE ===")
	w.line("")
	if l.Pasm || len(l.Instances) == 0 {
		w.line("  (none)")
		w.line("")
		return
	}
	headers := []string{"Instance", "Image", "Source"}
	if l.Overrides {
		headers = append(headers, "Overrides")
	}
	rows := make([][]string, len(l.Instances))
	for i, in := range l.Instances {
		rows[i] = []string{
			strings.Repeat("  ", in.Depth) + in.Path,
			fmt.Sprintf("#%d", in.Image.Number),
			escape(in.Source),
		}
		if l.Overrides {
			rows[i] = append(rows[i], overrides(in.Overrides))
		}
	}
	w.table(headers, rows)
}

func (w *writer) memoryLayout(l *layout.Layout) {
	w.line("=== MEMORY LAYOUT ===")
	w.line("")
	w.line("  Images")
	rows := make([][]string, len(l.Images))
	for i, img := range l.Images {
		users := "-"
		if !l.Pasm {
			paths := make([]string, len(img.Users))
			for j, u := range img.Users {
				paths[j] = u.Path
			}
			users = runs(paths)
		}
		rows[i] = []string{
			layout.Hex(img.Base) + "-" + layout.Hex(img.Base+img.Size-1),
			strconv.Itoa(img.Size),
			fmt.Sprintf("#%d", img.Number),
			join(escapeAll(img.Sources)),
			users,
		}
	}
	w.table([]string{"Range", "Size", "Image", "Source", "Instances"}, rows)
	if l.Pasm {
		return
	}
	w.line("  VAR blocks")
	rows = make([][]string, len(l.Instances))
	for i, in := range l.Instances {
		rows[i] = []string{
			span(in.VarBase, in.VarBytes),
			strconv.Itoa(in.VarBytes),
			fmt.Sprintf("#%d", in.Image.Number),
			in.Path,
		}
	}
	w.table([]string{"Range", "Size", "Image", "Instance"}, rows)
	if l.Stack != nil {
		w.line("  Stack")
		w.table([]string{"Range", "Size", "Name"}, [][]string{{span(l.Stack.Base, l.Stack.Bytes), strconv.Itoa(l.Stack.Bytes), "STACK"}})
	}
}

// span is the range of the n bytes from base, or - for no bytes.
func span(base, n int) string {
	if n <= 0 {
		return "-"
	}
	return layout.Hex(base) + "-" + layout.Hex(base+n-1)
}

func (w *writer) objectDetails(l *layout.Layout) {
	w.line("=== OBJECT DETAILS ===")
	w.line("")
	for _, img := range l.Images {
		w.line(fmt.Sprintf("--- #%d %s ---", img.Number, join(escapeAll(img.Sources))))
		w.line("")
		s := img.Symbols
		if len(s.Methods) > 0 {
			w.line("  Methods")
			w.table([]string{"Name", "Offset", "Address"}, rowsOf(s.Methods, func(m layout.MethodSymbol) []string {
				return []string{m.Name, offset5(m.Offset), layout.Hex(img.Base + m.Offset)}
			}))
		}
		if len(s.Dat) > 0 {
			w.line("  DAT")
			w.table([]string{"Type", "Name", "Offset", "Address"}, rowsOf(s.Dat, func(d layout.DatSymbol) []string {
				return []string{d.Type, d.Name, offset5(d.Offset), layout.Hex(img.Base + d.Offset)}
			}))
		}
		cogRow := func(c layout.CogLabel) []string {
			cog := "-"
			if !c.Hub {
				cog = cog3(c.Cog)
			}
			return []string{c.Name, cog, offset5(c.Offset), layout.Hex(img.Base + c.Offset)}
		}
		if len(s.Pasm) > 0 {
			w.line("  PASM labels")
			w.table([]string{"Name", "Cog", "Offset", "Address"}, rowsOf(s.Pasm, cogRow))
		}
		if len(s.Inline) > 0 {
			w.line("  Inline PASM")
			w.table([]string{"Name", "Cog", "Offset", "Address"}, rowsOf(s.Inline, cogRow))
		}
		if len(img.Slots) > 0 {
			w.line("  Child slots")
			w.table([]string{"Slot", "Name", "Image", "VAR"}, rowsOf(img.Slots, func(sl layout.Slot) []string {
				return []string{strconv.Itoa(sl.Index), runs(sl.Names), fmt.Sprintf("#%d", sl.Image.Number), offset5(sl.VarOffset)}
			}))
		}
		var vars [][]string
		for _, u := range img.Users {
			for _, v := range u.VarSymbols {
				vars = append(vars, []string{u.Path, v.Type, v.Name, strconv.Itoa(v.Size), offset5(v.Offset), layout.Hex(u.VarBase + v.Offset)})
			}
		}
		if len(vars) > 0 {
			w.line("  VAR")
			w.table([]string{"Instance", "Type", "Name", "Size", "Offset", "Address"}, vars)
		}
	}
}

func rowsOf[T any](items []T, row func(T) []string) [][]string {
	out := make([][]string, len(items))
	for i, it := range items {
		out[i] = row(it)
	}
	return out
}

// fact is one named place in the map, which both indexes list.
type fact struct {
	address int
	typ     int // an index into typeNames, which is also the sort order
	name    string
	// image is the number of the image a fact of an image belongs to, and
	// instance and tree the instance and its place in the tree for a VAR fact.
	image    int
	instance string
	tree     int
}

const (
	typeImage = iota
	typeMethod
	typeDat
	typePasm
	typeInline
	typeVar
)

var typeNames = [...]string{"IMAGE", "METHOD", "DAT", "PASM", "INLINE", "VAR"}

const start = "(start)"

func collect(l *layout.Layout) []fact {
	var facts []fact
	for _, img := range l.Images {
		add := func(typ, offset int, name string) {
			facts = append(facts, fact{address: img.Base + offset, typ: typ, name: name, image: img.Number})
		}
		add(typeImage, 0, start)
		for _, m := range img.Symbols.Methods {
			add(typeMethod, m.Offset, m.Name)
		}
		for _, d := range img.Symbols.Dat {
			add(typeDat, d.Offset, d.Name)
		}
		for _, p := range img.Symbols.Pasm {
			add(typePasm, p.Offset, p.Name)
		}
		for _, p := range img.Symbols.Inline {
			add(typeInline, p.Offset, p.Name)
		}
	}
	for i, in := range l.Instances {
		if in.VarBytes > 0 {
			facts = append(facts, fact{address: in.VarBase, typ: typeVar, name: start, instance: in.Path, tree: i})
		}
		for _, v := range in.VarSymbols {
			facts = append(facts, fact{address: in.VarBase + v.Offset, typ: typeVar, name: v.Name, instance: in.Path, tree: i})
		}
	}
	return facts
}

// owner is the Owner cell of a fact: the image of an image's fact, the
// instance of a VAR fact.
func (f fact) owner() string {
	if f.typ == typeVar {
		return f.instance
	}
	return fmt.Sprintf("#%d", f.image)
}

// same orders facts of one address or one name: an instance's VAR facts by its
// place in the tree, the others by image number.
func (f fact) sameOrder(g fact) int {
	if f.typ == typeVar {
		return cmp.Compare(f.tree, g.tree)
	}
	return cmp.Compare(f.image, g.image)
}

func (w *writer) addressIndex(facts []fact) {
	w.line("=== ADDRESS INDEX ===")
	w.line("")
	sorted := slices.Clone(facts)
	slices.SortFunc(sorted, func(a, b fact) int {
		return cmp.Or(
			cmp.Compare(a.address, b.address),
			cmp.Compare(a.typ, b.typ),
			// (start) comes before any name.
			-cmp.Compare(boolInt(a.name == start), boolInt(b.name == start)),
			strings.Compare(a.name, b.name),
			a.sameOrder(b),
		)
	})
	if len(sorted) == 0 {
		w.line("  (none)")
		w.line("")
		return
	}
	w.table([]string{"Address", "Type", "Owner", "Name"}, rowsOf(sorted, func(f fact) []string {
		return []string{layout.Hex(f.address), typeNames[f.typ], f.owner(), f.name}
	}))
}

func (w *writer) symbolIndex(facts []fact) {
	w.line("=== SYMBOL INDEX ===")
	w.line("")
	var named []fact
	for _, f := range facts {
		if f.name != start {
			named = append(named, f)
		}
	}
	slices.SortFunc(named, func(a, b fact) int {
		return cmp.Or(
			strings.Compare(a.name, b.name),
			cmp.Compare(a.address, b.address),
			cmp.Compare(a.typ, b.typ),
			a.sameOrder(b),
		)
	})
	if len(named) == 0 {
		w.line("  (none)")
		w.line("")
		return
	}
	w.table([]string{"Symbol", "Type", "Owner", "Address"}, rowsOf(named, func(f fact) []string {
		return []string{f.name, typeNames[f.typ], f.owner(), layout.Hex(f.address)}
	}))
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
