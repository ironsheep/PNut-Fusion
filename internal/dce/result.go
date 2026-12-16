package dce

import (
	"cmp"
	"slices"
	"strings"
)

// Result is what a program keeps: Mark's answer for every declared node.
type Result struct {
	decls     map[Node]decl
	marked    map[Node]bool
	used      map[Key]*Used
	dropped   []Node
	report    Report
	exposures []Exposure
}

// Used is the used set of one compile key: what every instance of the
// object keeps. Each list is sorted.
type Used struct {
	// Methods are the methods kept, by name.
	Methods []string
	// Instances are the OBJ declarations kept, by symbol.
	Instances []string
	// Variables are the variables kept, by name.
	Variables []string
	// DatRegions are the DAT regions kept, by ordinal.
	DatRegions []int
}

func (u *Used) add(n Node) {
	switch n.Kind {
	case Method:
		u.Methods = append(u.Methods, n.Name)
	case Instance:
		u.Instances = append(u.Instances, n.Name)
	case Variable:
		u.Variables = append(u.Variables, n.Name)
	case DatRegion:
		u.DatRegions = append(u.DatRegions, n.Ordinal)
	}
}

// Report is the report model: what was removed, and what was kept only out
// of caution.
type Report struct {
	// Removed are the removed nodes of every live object, and the dropped
	// instances of every live object, each standing for its subtree, in
	// order of file, line, kind, name and key.
	Removed []Item
	// Kept are the nodes kept only by a pin, a join or a marker, in the same
	// order.
	Kept []KeptItem
}

// Item is a node and the lines that declare it.
type Item struct {
	Node Node
	At   Span
}

// KeptItem is a node kept only out of caution, and the pins, joins and
// markers whose keep reaches it, in order of position and reason.
type KeptItem struct {
	Item
	By []Cause
}

// Cause is a pin, a join or a marker: its reason and its position.
type Cause struct {
	Reason Reason
	At     Pos
}

// Exposure is an exposure site: Unit, the first VAR statement or DAT region
// of a unit kept whole by a pin of kept code, a layout neighbour of which was
// removed, and the pins of kept code at it, in order of position.
type Exposure struct {
	Unit Node
	At   Span
	Pins []Pin
}

// newResult is the result of the mark: marked over every step, plain over
// the plain uses alone.
func newResult(ix *index, marked, plain map[Node]bool) *Result {
	decls := ix.decls
	live := map[Key]bool{ix.root.Key: true}
	for n := range marked {
		if n.Kind == Instance {
			live[decls[n].child] = true
		}
	}
	causes := ix.causes(marked, plain)
	r := &Result{decls: decls, marked: marked, used: make(map[Key]*Used)}
	for _, n := range sortedNodes(decls) {
		if !live[n.Key] {
			continue
		}
		item := Item{Node: n, At: decls[n].at}
		if marked[n] {
			u := r.used[n.Key]
			if u == nil {
				u = new(Used)
				r.used[n.Key] = u
			}
			u.add(n)
			if !plain[n] {
				r.report.Kept = append(r.report.Kept, KeptItem{Item: item, By: sortedCauses(causes[n])})
			}
			continue
		}
		if n.Kind == Instance {
			r.dropped = append(r.dropped, n)
		}
		r.report.Removed = append(r.report.Removed, item)
	}
	slices.SortFunc(r.report.Removed, compareItem)
	slices.SortFunc(r.report.Kept, func(a, b KeptItem) int { return compareItem(a.Item, b.Item) })
	r.exposures = ix.exposures(marked)
	return r
}

// exposures is the exposure sites of the mark: each unit a pin of marked
// code keeps whole, one of whose layout neighbours is unmarked, with the
// pins of marked code at it.
func (ix *index) exposures(marked map[Node]bool) []Exposure {
	var units [][]Node
	pins := make(map[Node][]Pin)
	for _, p := range ix.allPins {
		if !marked[p.From] {
			continue
		}
		unit := ix.pinUnit(p.To)
		if _, ok := pins[unit[0]]; !ok {
			units = append(units, unit)
		}
		pins[unit[0]] = append(pins[unit[0]], p)
	}
	var out []Exposure
	for _, unit := range units {
		if ix.exposed(unit, marked) {
			out = append(out, Exposure{Unit: unit[0], At: ix.decls[unit[0]].at, Pins: pins[unit[0]]})
		}
	}
	slices.SortFunc(out, func(a, b Exposure) int {
		return compareItem(Item{Node: a.Unit, At: a.At}, Item{Node: b.Unit, At: b.At})
	})
	return out
}

// exposed reports whether a layout neighbour of unit is unmarked: a variable
// placed next to one of the unit's, or the region before or after the unit.
func (ix *index) exposed(unit []Node, marked map[Node]bool) bool {
	first, last := unit[0], unit[len(unit)-1]
	if first.Kind == DatRegion {
		before, after := first, last
		before.Ordinal--
		after.Ordinal++
		for _, n := range [...]Node{before, after} {
			if _, ok := ix.decls[n]; ok && !marked[n] {
				return true
			}
		}
		return false
	}
	layout := ix.layout[first.Key]
	for _, s := range unit {
		for _, v := range ix.members[s] {
			place := ix.decls[v].place
			for _, q := range [...]int{place - 1, place + 1} {
				if q >= 0 && q < len(layout) && !marked[layout[q]] {
					return true
				}
			}
		}
	}
	return false
}

// Kept reports whether the program keeps n, and ok false if n was never
// declared: the emit pass asking of a node the analysis pass did not see is
// an internal error, never a keep or a drop.
func (r *Result) Kept(n Node) (kept, ok bool) {
	if _, ok := r.decls[n]; !ok {
		return false, false
	}
	return r.marked[n], true
}

// Used is the used set of the object key; empty for an object that is not
// live.
func (r *Result) Used(key Key) Used {
	u := r.used[key]
	if u == nil {
		return Used{}
	}
	return Used{
		Methods:    slices.Clone(u.Methods),
		Instances:  slices.Clone(u.Instances),
		Variables:  slices.Clone(u.Variables),
		DatRegions: slices.Clone(u.DatRegions),
	}
}

// Dropped is the dropped instances of every live object, in node order.
func (r *Result) Dropped() []Node { return slices.Clone(r.dropped) }

// Report is the report model.
func (r *Result) Report() Report {
	rep := Report{Removed: slices.Clone(r.report.Removed)}
	for _, k := range r.report.Kept {
		rep.Kept = append(rep.Kept, KeptItem{Item: k.Item, By: slices.Clone(k.By)})
	}
	return rep
}

// Exposures is the exposure sites, in order of the unit's position.
func (r *Result) Exposures() []Exposure {
	out := make([]Exposure, len(r.exposures))
	for i, x := range r.exposures {
		out[i] = Exposure{Unit: x.Unit, At: x.At, Pins: slices.Clone(x.Pins)}
	}
	return out
}

// compareItem orders report items by file, line, kind, name, ordinal and
// key.
func compareItem(a, b Item) int {
	return cmp.Or(
		strings.Compare(a.At.File, b.At.File),
		cmp.Compare(a.At.Line, b.At.Line),
		cmp.Compare(a.Node.Kind, b.Node.Kind),
		strings.Compare(a.Node.Name, b.Node.Name),
		cmp.Compare(a.Node.Ordinal, b.Node.Ordinal),
		strings.Compare(string(a.Node.Key), string(b.Node.Key)),
	)
}
