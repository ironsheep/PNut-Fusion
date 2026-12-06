package mapcheck

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Map is a .map file read back into rows. It is read from the text the writer
// produced, by the grammar of docs/internals/MAP-File-Format.md, and never from
// the model the text was written from.
type Map struct {
	Header          Header
	SummarySentence string
	Totals          Totals
	Tree            []TreeRow
	Images          []ImageRow
	VarBlocks       []VarBlockRow
	Details         []Detail
	AddressIndex    []AddressRow
	SymbolIndex     []SymbolRow
}

// Header is the first lines of a map.
type Header struct {
	TopSource       string
	LanguageVersion int
}

// Totals are the summary's byte counts and the hub base.
type Totals struct {
	CodeData, Var, Total, HubBase int
}

// TreeRow is a row of OBJECT TREE.
type TreeRow struct {
	Depth  int
	Path   string
	Image  int
	Source string
	// Overrides is the raw cell: - or NAME=VALUE,...
	Overrides string
}

// ImageRow is a row of the Images table of MEMORY LAYOUT.
type ImageRow struct {
	Start, End int
	Size       int
	Image      int
	Source     string
	// Instances are the paths with array runs expanded.
	Instances []string
}

// VarBlockRow is a row of the VAR blocks table of MEMORY LAYOUT.
type VarBlockRow struct {
	Start, End int
	Size       int
	Image      int
	Instance   string
}

// MethodRow is a row of a Methods table.
type MethodRow struct {
	Name            string
	Offset, Address int
}

// DatRow is a row of a DAT table.
type DatRow struct {
	Type, Name      string
	Offset, Address int
}

// PasmRow is a row of PASM labels or Inline PASM.
type PasmRow struct {
	Name string
	// Cog is $xxx, or - for a label that runs from the hub.
	Cog             string
	Offset, Address int
}

// SlotRow is a row of Child slots.
type SlotRow struct {
	Slot      int
	Names     []string
	Image     int
	VarOffset int
}

// VarRow is a row of a VAR table.
type VarRow struct {
	Instance, Type, Name string
	Size                 int
	Offset, Address      int
}

// Detail is the block of OBJECT DETAILS that describes one image.
type Detail struct {
	Image   int
	Source  string
	Methods []MethodRow
	Dat     []DatRow
	Pasm    []PasmRow
	Inline  []PasmRow
	Slots   []SlotRow
	Vars    []VarRow
}

// AddressRow is a row of ADDRESS INDEX.
type AddressRow struct {
	Address     int
	Type, Owner string
	Name        string
}

// SymbolRow is a row of SYMBOL INDEX.
type SymbolRow struct {
	Symbol, Type, Owner string
	Address             int
}

// Clone returns a copy of m that shares no rows with it, so that a test can
// alter one row of the copy.
func (m Map) Clone() Map {
	c := m
	c.Tree = append([]TreeRow(nil), m.Tree...)
	c.Images = append([]ImageRow(nil), m.Images...)
	c.VarBlocks = append([]VarBlockRow(nil), m.VarBlocks...)
	c.Details = make([]Detail, len(m.Details))
	for i, d := range m.Details {
		d.Methods = append([]MethodRow(nil), d.Methods...)
		d.Dat = append([]DatRow(nil), d.Dat...)
		d.Pasm = append([]PasmRow(nil), d.Pasm...)
		d.Inline = append([]PasmRow(nil), d.Inline...)
		d.Slots = append([]SlotRow(nil), d.Slots...)
		d.Vars = append([]VarRow(nil), d.Vars...)
		c.Details[i] = d
	}
	c.AddressIndex = append([]AddressRow(nil), m.AddressIndex...)
	c.SymbolIndex = append([]SymbolRow(nil), m.SymbolIndex...)
	return c
}

// ExpandList expands the NAME[a..b] runs of a list cell to one item each. A -
// is an empty list.
func ExpandList(cell string) []string {
	if cell == "-" {
		return nil
	}
	var out []string
	for item := range strings.SplitSeq(cell, ",") {
		m := runItem.FindStringSubmatch(item)
		if m == nil {
			out = append(out, item)
			continue
		}
		first, _ := strconv.Atoi(m[2])
		last, _ := strconv.Atoi(m[3])
		for i := first; i <= last; i++ {
			out = append(out, fmt.Sprintf("%s[%d]", m[1], i))
		}
	}
	return out
}

var (
	runItem   = regexp.MustCompile(`^(.*)\[(\d+)\.\.(\d+)\]$`)
	topLine   = regexp.MustCompile(`^PNut-Fusion Memory Map: (.*)$`)
	versLine  = regexp.MustCompile(`^Spin2_v(\d+)$`)
	slotTitle = regexp.MustCompile(`^--- #\d+ `)
	headLine  = regexp.MustCompile(`^--- #(\d+) (.*) ---$`)
	totalLine = map[string]*regexp.Regexp{
		"code": regexp.MustCompile(`^Code/DAT bytes\s+(\d+)$`),
		"var":  regexp.MustCompile(`^VAR bytes\s+(\d+)$`),
		"all":  regexp.MustCompile(`^Total bytes\s+(\d+)$`),
		"hub":  regexp.MustCompile(`^Hub base\s+(\$[0-9A-F]+)$`),
	}
)

// cells splits a line on runs of white space.
func cells(line string) []string { return strings.Fields(line) }

func addressToken(s string) (int, error) {
	if !strings.HasPrefix(s, "$") {
		return 0, fmt.Errorf("mapcheck: expected address token, got %q", s)
	}
	n, err := strconv.ParseInt(s[1:], 16, 64)
	return int(n), err
}

func offsetToken(s string) (int, error) {
	if !strings.HasPrefix(s, "+$") {
		return 0, fmt.Errorf("mapcheck: expected offset token, got %q", s)
	}
	n, err := strconv.ParseInt(s[2:], 16, 64)
	return int(n), err
}

func imageToken(s string) (int, error) {
	if !strings.HasPrefix(s, "#") {
		return 0, fmt.Errorf("mapcheck: expected image token, got %q", s)
	}
	return strconv.Atoi(s[1:])
}

func rangeToken(s string) (start, end int, err error) {
	a, b, _ := strings.Cut(s, "-")
	if start, err = addressToken(a); err != nil {
		return 0, 0, err
	}
	end, err = addressToken(b)
	return start, end, err
}

// reader walks a parse, keeping the first error.
type reader struct{ err error }

func (r *reader) address(s string) int {
	n, err := addressToken(s)
	r.keep(err)
	return n
}

func (r *reader) offset(s string) int {
	n, err := offsetToken(s)
	r.keep(err)
	return n
}

func (r *reader) image(s string) int {
	n, err := imageToken(s)
	r.keep(err)
	return n
}

func (r *reader) number(s string) int {
	n, err := strconv.Atoi(s)
	r.keep(err)
	return n
}

func (r *reader) span(s string) (int, int) {
	a, b, err := rangeToken(s)
	r.keep(err)
	return a, b
}

func (r *reader) keep(err error) {
	if r.err == nil {
		r.err = err
	}
}

// section returns the lines of the named section, up to the next one.
func section(lines []string, name string) ([]string, error) {
	at := -1
	for i, l := range lines {
		if l == "=== "+name+" ===" {
			at = i
			break
		}
	}
	if at < 0 {
		return nil, fmt.Errorf("mapcheck: section %q not found", name)
	}
	rest := lines[at+1:]
	for i, l := range rest {
		if strings.HasPrefix(l, "=== ") {
			return rest[:i], nil
		}
	}
	return rest, nil
}

// table reads a table from its lines: blank lines first are skipped, then
// comes the header, the rule, and rows up to a blank line or the end.
func table(lines []string) [][]string {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	var rows [][]string
	for j := i + 2; j < len(lines); j++ {
		if strings.TrimSpace(lines[j]) == "" {
			break
		}
		rows = append(rows, cells(lines[j]))
	}
	return rows
}

// ParseMap reads the text of a .map file.
func ParseMap(text string) (*Map, error) {
	lines := strings.Split(text, "\n")
	var r reader
	m := &Map{}

	if len(lines) < 5 {
		return nil, fmt.Errorf("mapcheck: header lines not recognized")
	}
	top := topLine.FindStringSubmatch(lines[1])
	ver := versLine.FindStringSubmatch(lines[2])
	if top == nil || ver == nil {
		return nil, fmt.Errorf("mapcheck: header lines not recognized")
	}
	m.Header = Header{TopSource: top[1], LanguageVersion: r.number(ver[1])}

	summary, err := section(lines, "SUMMARY")
	if err != nil {
		return nil, err
	}
	for _, l := range summary {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		if m.SummarySentence == "" {
			m.SummarySentence = t
		}
		if g := totalLine["code"].FindStringSubmatch(t); g != nil {
			m.Totals.CodeData = r.number(g[1])
		}
		if g := totalLine["var"].FindStringSubmatch(t); g != nil {
			m.Totals.Var = r.number(g[1])
		}
		if g := totalLine["all"].FindStringSubmatch(t); g != nil {
			m.Totals.Total = r.number(g[1])
		}
		if g := totalLine["hub"].FindStringSubmatch(t); g != nil {
			m.Totals.HubBase = r.address(g[1])
		}
	}

	if err := m.parseTree(&r, lines); err != nil {
		return nil, err
	}
	if err := m.parseLayout(&r, lines); err != nil {
		return nil, err
	}
	if err := m.parseDetails(&r, lines); err != nil {
		return nil, err
	}

	addr, err := section(lines, "ADDRESS INDEX")
	if err != nil {
		return nil, err
	}
	for _, row := range table(addr) {
		if len(row) < 4 {
			continue
		}
		m.AddressIndex = append(m.AddressIndex, AddressRow{Address: r.address(row[0]), Type: row[1], Owner: row[2], Name: row[3]})
	}
	syms, err := section(lines, "SYMBOL INDEX")
	if err != nil {
		return nil, err
	}
	for _, row := range table(syms) {
		if len(row) < 4 {
			continue
		}
		m.SymbolIndex = append(m.SymbolIndex, SymbolRow{Symbol: row[0], Type: row[1], Owner: row[2], Address: r.address(row[3])})
	}
	return m, r.err
}

func (m *Map) parseTree(r *reader, lines []string) error {
	tree, err := section(lines, "OBJECT TREE")
	if err != nil {
		return err
	}
	for _, l := range tree {
		if strings.TrimSpace(l) == "(none)" {
			return nil
		}
	}
	start := 0
	for start < len(tree) && strings.TrimSpace(tree[start]) == "" {
		start++
	}
	for i := start + 2; i < len(tree); i++ {
		l := tree[i]
		if strings.TrimSpace(l) == "" {
			break
		}
		row := cells(l)
		if len(row) < 4 {
			return fmt.Errorf("mapcheck: short OBJECT TREE row %q", l)
		}
		// The base indent, for (top), is 2 spaces; each depth adds 2 more.
		leading := len(l) - len(strings.TrimLeft(l, " "))
		m.Tree = append(m.Tree, TreeRow{
			Depth: max(0, (leading-2)/2), Path: row[0], Image: r.image(row[1]), Source: row[2], Overrides: row[3],
		})
	}
	return nil
}

func (m *Map) parseLayout(r *reader, lines []string) error {
	mem, err := section(lines, "MEMORY LAYOUT")
	if err != nil {
		return err
	}
	imagesAt, varAt := -1, -1
	for i, l := range mem {
		switch strings.TrimSpace(l) {
		case "Images":
			imagesAt = i
		case "VAR blocks":
			varAt = i
		}
	}
	if imagesAt >= 0 {
		end := len(mem)
		if varAt >= 0 {
			end = varAt
		}
		for _, row := range table(mem[imagesAt+1 : end]) {
			if len(row) < 5 {
				continue
			}
			a, b := r.span(row[0])
			m.Images = append(m.Images, ImageRow{
				Start: a, End: b, Size: r.number(row[1]), Image: r.image(row[2]), Source: row[3], Instances: ExpandList(row[4]),
			})
		}
	}
	if varAt >= 0 {
		for _, row := range table(mem[varAt+1:]) {
			if len(row) < 4 {
				continue
			}
			a, b := r.span(row[0])
			m.VarBlocks = append(m.VarBlocks, VarBlockRow{Start: a, End: b, Size: r.number(row[1]), Image: r.image(row[2]), Instance: row[3]})
		}
	}
	return nil
}

func (m *Map) parseDetails(r *reader, lines []string) error {
	details, err := section(lines, "OBJECT DETAILS")
	if err != nil {
		return err
	}
	var starts []int
	for i, l := range details {
		if slotTitle.MatchString(l) {
			starts = append(starts, i)
		}
	}
	for b, start := range starts {
		end := len(details)
		if b+1 < len(starts) {
			end = starts[b+1]
		}
		block := details[start:end]
		head := headLine.FindStringSubmatch(block[0])
		if head == nil {
			return fmt.Errorf("mapcheck: bad OBJECT DETAILS heading: %s", block[0])
		}
		d := Detail{Image: r.number(head[1]), Source: head[2]}
		// Sub-tables are separated by blank lines and titled by their own name.
		for i := 1; i < len(block); {
			title := strings.TrimSpace(block[i])
			if title == "" {
				i++
				continue
			}
			j := i + 1
			for j < len(block) && strings.TrimSpace(block[j]) != "" {
				j++
			}
			rows := table(block[i+1 : j])
			if err := d.add(r, title, rows); err != nil {
				return err
			}
			i = j
		}
		m.Details = append(m.Details, d)
	}
	return nil
}

// add reads the rows of the sub-table with the given title.
func (d *Detail) add(r *reader, title string, rows [][]string) error {
	need := map[string]int{"Methods": 3, "DAT": 4, "PASM labels": 4, "Inline PASM": 4, "Child slots": 4, "VAR": 6}
	n, ok := need[title]
	if !ok {
		return fmt.Errorf("mapcheck: unrecognized OBJECT DETAILS sub-table %q", title)
	}
	for _, row := range rows {
		if len(row) != n {
			return fmt.Errorf("mapcheck: %s row has %d cells, want %d: %v", title, len(row), n, row)
		}
		switch title {
		case "Methods":
			d.Methods = append(d.Methods, MethodRow{Name: row[0], Offset: r.offset(row[1]), Address: r.address(row[2])})
		case "DAT":
			d.Dat = append(d.Dat, DatRow{Type: row[0], Name: row[1], Offset: r.offset(row[2]), Address: r.address(row[3])})
		case "PASM labels":
			d.Pasm = append(d.Pasm, PasmRow{Name: row[0], Cog: row[1], Offset: r.offset(row[2]), Address: r.address(row[3])})
		case "Inline PASM":
			d.Inline = append(d.Inline, PasmRow{Name: row[0], Cog: row[1], Offset: r.offset(row[2]), Address: r.address(row[3])})
		case "Child slots":
			d.Slots = append(d.Slots, SlotRow{Slot: r.number(row[0]), Names: ExpandList(row[1]), Image: r.image(row[2]), VarOffset: r.offset(row[3])})
		case "VAR":
			d.Vars = append(d.Vars, VarRow{
				Instance: row[0], Type: row[1], Name: row[2], Size: r.number(row[3]), Offset: r.offset(row[4]), Address: r.address(row[5]),
			})
		}
	}
	return nil
}
