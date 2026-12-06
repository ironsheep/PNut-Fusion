package mapcheck

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// The checks of this file judge a .map against the image decoder and, where a
// shape's construction record exists, against that. The record gives names,
// sizes and markers, never addresses: every address comes from the map, and is
// checked against the decode.
//
// VAR symbol and VAR block addresses are checked against the decoder's VAR
// base, not the map's own VAR blocks table, so that a defect confined to one
// table cannot hide behind another that reads the same wrong number back.

func label(name string) string {
	if name == "" {
		return "(TOP)"
	}
	return strings.ToUpper(name)
}

// sortedImages returns the map's images by start address.
func sortedImages(m *Map) []ImageRow {
	images := slices.Clone(m.Images)
	slices.SortFunc(images, func(a, b ImageRow) int { return a.Start - b.Start })
	return images
}

// CheckStructure needs no expectations: OBJECT TREE and the VAR blocks are both
// depth-first in slot order, as the decoder walks the image, so row i of each
// names the same instance as decoded instance i. Image numbers, ranges, sizes,
// slot counts and method addresses are checked against the decoded tables.
func CheckStructure(m *Map, p *Program) []string {
	var problems []string
	if len(m.Tree) != len(p.Instances) {
		problems = append(problems, fmt.Sprintf("OBJECT TREE rows: %d, decoded instances: %d", len(m.Tree), len(p.Instances)))
	}
	if len(m.VarBlocks) != 0 && len(m.VarBlocks) != len(p.Instances) {
		problems = append(problems, fmt.Sprintf("VAR blocks rows: %d, decoded instances: %d", len(m.VarBlocks), len(p.Instances)))
	}
	images := sortedImages(m)
	if len(images) != len(p.Images) {
		problems = append(problems, fmt.Sprintf("image count: map %d, decoded %d", len(images), len(p.Images)))
	}
	decodedByNumber := make(map[int]*ObjectImage)
	for i := 0; i < min(len(images), len(p.Images)); i++ {
		decodedByNumber[images[i].Image] = &p.Images[i]
		if images[i].Start != p.Images[i].Base {
			problems = append(problems, fmt.Sprintf("image #%d base: map %s, decoded %s", images[i].Image, hex(images[i].Start), hex(p.Images[i].Base)))
		}
		if images[i].Size != p.Images[i].Size {
			problems = append(problems, fmt.Sprintf("image #%d size: map %d, decoded %d", images[i].Image, images[i].Size, p.Images[i].Size))
		}
	}
	for i := 0; i < min(len(m.Tree), len(p.Instances)); i++ {
		row, in := m.Tree[i], p.Instances[i]
		switch d := decodedByNumber[row.Image]; {
		case d == nil:
			problems = append(problems, fmt.Sprintf("tree row %d (%s): image #%d has no decoded counterpart", i, row.Path, row.Image))
		case d.Base != in.CodeBase:
			problems = append(problems, fmt.Sprintf("tree row %d (%s): image #%d base %s != decoded instance code base %s",
				i, row.Path, row.Image, hex(d.Base), hex(in.CodeBase)))
		}
		if i < len(m.VarBlocks) {
			v := m.VarBlocks[i]
			if v.Start != in.VarBase {
				problems = append(problems, fmt.Sprintf("VAR block row %d (%s): start %s, decoded VAR base %s", i, row.Path, hex(v.Start), hex(in.VarBase)))
			}
			if in.OwnVar >= 0 && v.Size != in.OwnVar {
				problems = append(problems, fmt.Sprintf("VAR block row %d (%s): size %d, decoded own VAR size %d", i, row.Path, v.Size, in.OwnVar))
			}
		}
	}
	problems = append(problems, CheckVarPacking(m, p)...)

	for _, block := range m.Details {
		d := decodedByNumber[block.Image]
		if d == nil {
			continue
		}
		if len(block.Slots) > 0 && len(block.Slots) != len(d.Slots) {
			problems = append(problems, fmt.Sprintf("image #%d: Child slots rows %d, decoded slots %d", block.Image, len(block.Slots), len(d.Slots)))
		}
		// Instances that share an image may know one method by different names,
		// so the table can hold several rows at one address; the image has one
		// entry there.
		var mapEntries, decodedEntries []int
		for _, r := range block.Methods {
			if !slices.Contains(mapEntries, r.Address) {
				mapEntries = append(mapEntries, r.Address)
			}
		}
		for _, r := range d.Methods {
			decodedEntries = append(decodedEntries, r.Entry)
		}
		sort.Ints(mapEntries)
		sort.Ints(decodedEntries)
		if !slices.Equal(mapEntries, decodedEntries) {
			problems = append(problems, fmt.Sprintf("image #%d: method addresses [%s], decoded [%s]", block.Image, hexList(mapEntries), hexList(decodedEntries)))
		}
	}
	return problems
}

func hexList(v []int) string {
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = hex(n)
	}
	return strings.Join(parts, ",")
}

// CheckVarPacking checks the VAR rows of OBJECT DETAILS two ways, with no
// expectations: by the packing rule, which starts offsets at +$00004 and puts
// each variable right after the size of the one before, and by address, which
// must be the decoder's VAR base for the instance plus the row's offset.
func CheckVarPacking(m *Map, p *Program) []string {
	var problems []string
	base := make(map[string]int)
	for i := 0; i < min(len(m.Tree), len(p.Instances)); i++ {
		base[strings.ToUpper(m.Tree[i].Path)] = p.Instances[i].VarBase
	}
	for _, block := range m.Details {
		var order []string
		groups := make(map[string][]VarRow)
		for _, row := range block.Vars {
			if _, ok := groups[row.Instance]; !ok {
				order = append(order, row.Instance)
			}
			groups[row.Instance] = append(groups[row.Instance], row)
		}
		for _, inst := range order {
			expected := 4
			for _, row := range groups[inst] {
				if row.Offset != expected {
					problems = append(problems, fmt.Sprintf("VAR %s.%s (#%d): offset %s, packing rule expects %s", inst, row.Name, block.Image, hex(row.Offset), hex(expected)))
				}
				if b, ok := base[strings.ToUpper(inst)]; ok && row.Address != b+row.Offset {
					problems = append(problems, fmt.Sprintf("VAR %s.%s (#%d): address %s, expected decoded VAR base + offset = %s",
						inst, row.Name, block.Image, hex(row.Address), hex(b+row.Offset)))
				}
				expected += row.Size
			}
		}
	}
	return problems
}

// CheckVarBlocks compares the VAR blocks table with the decoder's VAR bases and
// with the shape's own sizes, by instance path.
func CheckVarBlocks(s *Shape, m *Map, p *Program) []string {
	if s.Tree == nil {
		return nil
	}
	var problems []string
	expected := s.Instances()
	for i := 0; i < min(len(expected), len(m.Tree), len(p.Instances)); i++ {
		want := label(expected[i].Name)
		if !strings.EqualFold(m.Tree[i].Path, want) {
			problems = append(problems, fmt.Sprintf("tree row %d: path %q, expected %q", i, m.Tree[i].Path, want))
			continue
		}
		var row *VarBlockRow
		for j := range m.VarBlocks {
			if strings.EqualFold(m.VarBlocks[j].Instance, want) {
				row = &m.VarBlocks[j]
				break
			}
		}
		if row == nil {
			problems = append(problems, want+": no VAR block row")
			continue
		}
		if row.Start != p.Instances[i].VarBase {
			problems = append(problems, fmt.Sprintf("%s: VAR block start %s, decoded VAR base %s", want, hex(row.Start), hex(p.Instances[i].VarBase)))
		}
		if row.Size != expected[i].Node.VarOwnSize {
			problems = append(problems, fmt.Sprintf("%s: VAR block size %d, expected %d", want, row.Size, expected[i].Node.VarOwnSize))
		}
	}
	return problems
}

func treeRowFor(m *Map, want string) *TreeRow {
	for i := range m.Tree {
		if strings.EqualFold(m.Tree[i].Path, want) {
			return &m.Tree[i]
		}
	}
	return nil
}

func detailFor(m *Map, image int) *Detail {
	for i := range m.Details {
		if m.Details[i].Image == image {
			return &m.Details[i]
		}
	}
	return nil
}

// CheckVarSymbols compares the VAR rows with the shape's variables: offsets,
// sizes and addresses, the addresses anchored to the decoder's VAR base.
func CheckVarSymbols(s *Shape, m *Map, p *Program) []string {
	if s.Tree == nil {
		return nil
	}
	var problems []string
	for i, e := range s.Instances() {
		want := label(e.Name)
		row := treeRowFor(m, want)
		if i >= len(p.Instances) {
			problems = append(problems, want+": no decoded instance to check its VAR symbols against")
			continue
		}
		if row == nil {
			if len(e.Node.Var) > 0 {
				problems = append(problems, want+": instance missing from OBJECT TREE, cannot check its VAR symbols")
			}
			continue
		}
		var rows []VarRow
		if d := detailFor(m, row.Image); d != nil {
			for _, v := range d.Vars {
				if strings.EqualFold(v.Instance, want) {
					rows = append(rows, v)
				}
			}
		}
		if len(rows) != len(e.Node.Var) {
			problems = append(problems, fmt.Sprintf("%s: VAR symbol rows %d, expected %d", want, len(rows), len(e.Node.Var)))
		}
		for _, ev := range e.Node.Var {
			j := slices.IndexFunc(rows, func(v VarRow) bool { return strings.EqualFold(v.Name, ev.Name) })
			if j < 0 {
				problems = append(problems, fmt.Sprintf("%s.%s: VAR symbol missing from OBJECT DETAILS", want, ev.Name))
				continue
			}
			found := rows[j]
			if found.Offset != ev.Offset {
				problems = append(problems, fmt.Sprintf("%s.%s: offset %s, expected %s", want, ev.Name, hex(found.Offset), hex(ev.Offset)))
			}
			if found.Size != ev.Size {
				problems = append(problems, fmt.Sprintf("%s.%s: size %d, expected %d", want, ev.Name, found.Size, ev.Size))
			}
			if wantAddress := p.Instances[i].VarBase + ev.Offset; found.Address != wantAddress {
				problems = append(problems, fmt.Sprintf("%s.%s: address %s, expected decoded VAR base + offset = %s", want, ev.Name, hex(found.Address), hex(wantAddress)))
			}
		}
	}
	return problems
}

// CheckDatMarkers compares each DAT symbol's address with where the byte search
// of the whole image finds the symbol's marker.
func CheckDatMarkers(s *Shape, m *Map, raw RawImage) []string {
	if s.Tree == nil {
		return nil
	}
	var problems []string
	for _, e := range s.Instances() {
		want := label(e.Name)
		row := treeRowFor(m, want)
		if row == nil {
			continue
		}
		block := detailFor(m, row.Image)
		for _, mk := range e.Node.Dat {
			hits := FindLong(raw.Image, mk.Bits())
			var found *DatRow
			if block != nil {
				for i := range block.Dat {
					if strings.EqualFold(block.Dat[i].Name, mk.Name) {
						found = &block.Dat[i]
					}
				}
			}
			if found == nil {
				problems = append(problems, fmt.Sprintf("%s: DAT marker %s missing from OBJECT DETAILS #%d", want, mk.Name, row.Image))
				continue
			}
			if !slices.Contains(hits, found.Address) {
				problems = append(problems, fmt.Sprintf("%s.%s: map address %s not among byte-search hits [%s]", want, mk.Name, hex(found.Address), hexList(hits)))
			}
		}
	}
	return problems
}

// CheckTree checks OBJECT TREE's paths, images and overrides against the shape,
// and each image's list of instances against the declarations that share it.
func CheckTree(s *Shape, m *Map) []string {
	if s.Tree == nil {
		return nil
	}
	var problems []string
	expected := s.Instances()
	if len(m.Tree) != len(expected) {
		problems = append(problems, fmt.Sprintf("OBJECT TREE rows: %d, expected %d", len(m.Tree), len(expected)))
	}
	imageOfLabel := make(map[string]int)
	var labels []string
	for i := 0; i < min(len(m.Tree), len(expected)); i++ {
		e := expected[i]
		want := label(e.Name)
		row := m.Tree[i]
		if !strings.EqualFold(row.Path, want) {
			problems = append(problems, fmt.Sprintf("tree row %d: path %q, expected %q", i, row.Path, want))
		}
		if cell := e.Node.Overrides.Format(); row.Overrides != cell {
			problems = append(problems, fmt.Sprintf("%s: overrides %q, expected %q", want, row.Overrides, cell))
		}
		if known, ok := imageOfLabel[e.Node.Image]; !ok {
			imageOfLabel[e.Node.Image] = row.Image
			labels = append(labels, e.Node.Image)
		} else if known != row.Image {
			problems = append(problems, fmt.Sprintf("%s: declared image %q maps to both #%d and #%d", want, e.Node.Image, known, row.Image))
		}
	}
	for _, l := range labels {
		number := imageOfLabel[l]
		idx := slices.IndexFunc(m.Images, func(r ImageRow) bool { return r.Image == number })
		if idx < 0 {
			problems = append(problems, fmt.Sprintf("image %q: map image #%d missing from MEMORY LAYOUT", l, number))
			continue
		}
		var users []string
		for _, e := range expected {
			if e.Node.Image == l {
				users = append(users, label(e.Name))
			}
		}
		var actual []string
		for _, u := range m.Images[idx].Instances {
			actual = append(actual, strings.ToUpper(u))
		}
		sort.Strings(users)
		sort.Strings(actual)
		if !slices.Equal(users, actual) {
			problems = append(problems, fmt.Sprintf("image #%d Instances: [%s], expected [%s]", number, strings.Join(actual, ","), strings.Join(users, ",")))
		}
	}
	return problems
}

var (
	sentenceInstances = regexp.MustCompile(`became (\d+) instance`)
	sentenceImages    = regexp.MustCompile(`built from (\d+) image`)
	sentenceShared    = regexp.MustCompile(`(\d+) images? (?:is|are) shared`)
)

// CheckSummary compares the summary's totals and the counts in its sentence
// with the decode.
func CheckSummary(m *Map, p *Program) []string {
	var problems []string
	t := m.Totals
	if t.CodeData != p.ImageLength {
		problems = append(problems, fmt.Sprintf("Code/DAT bytes: %d, decoded image length %d", t.CodeData, p.ImageLength))
	}
	if p.VarKnown && t.Var != p.VarSize {
		problems = append(problems, fmt.Sprintf("VAR bytes: %d, decoded VAR size %d", t.Var, p.VarSize))
	}
	if t.Total != t.CodeData+t.Var {
		problems = append(problems, fmt.Sprintf("Total bytes: %d, expected Code/DAT + VAR = %d", t.Total, t.CodeData+t.Var))
	}
	count := func(re *regexp.Regexp, want int, what string) {
		if g := re.FindStringSubmatch(m.SummarySentence); g != nil {
			if n, _ := strconv.Atoi(g[1]); n != want {
				problems = append(problems, fmt.Sprintf("sentence %s count %d, decoded %d", what, n, want))
			}
		}
	}
	count(sentenceInstances, len(p.Instances), "instance")
	count(sentenceImages, len(p.Images), "image")
	shared := 0
	for _, obj := range p.Images {
		if len(obj.InstancePaths) > 1 {
			shared++
		}
	}
	if strings.Contains(m.SummarySentence, "no image is shared") {
		if shared != 0 {
			problems = append(problems, fmt.Sprintf("sentence says no image is shared, decoded shared-image count %d", shared))
		}
	} else {
		count(sentenceShared, shared, "shared-image")
	}
	return problems
}

// CheckShape is every check of this file for one shape.
func CheckShape(s *Shape, m *Map, raw RawImage, p *Program) []string {
	var problems []string
	problems = append(problems, CheckStructure(m, p)...)
	problems = append(problems, CheckTree(s, m)...)
	problems = append(problems, CheckVarBlocks(s, m, p)...)
	problems = append(problems, CheckVarSymbols(s, m, p)...)
	problems = append(problems, CheckDatMarkers(s, m, raw)...)
	problems = append(problems, CheckSummary(m, p)...)
	return problems
}
