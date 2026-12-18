package dce

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// Mark marks g from its root and returns what the program keeps. A record
// the back end made wrongly is an *InternalError, and a keep marker the
// program places wrongly a *MarkerError, the first in the walk of the markers;
// either returns no result.
func (g *Graph) Mark() (*Result, error) { return g.MarkReporting(nil) }

// MarkReporting marks g as Mark does, but reports each keep marker the program
// places wrongly to errs, until errs ends the walk of the markers or one with
// nothing to keep ends it. It returns no result once errs holds an error: the
// error errs ended the walk with, or errlist.ErrRecorded. With no collector it
// is Mark. A record the back end made wrongly is an *InternalError, returned
// as it is.
func (g *Graph) MarkReporting(errs *errlist.Collector) (*Result, error) {
	if err := g.check(); err != nil {
		return nil, err
	}
	ix := newIndex(g)
	if err := walkKeeps(g.keeps.list, ix, errs); err != nil {
		return nil, err
	}
	if errs.Held() {
		return nil, errlist.ErrRecorded
	}
	marked := ix.closure(true)
	plain := ix.closure(false)
	ix.keepAligned(marked)
	return newResult(ix, marked, plain), nil
}

// index is a checked graph arranged for the mark: each node's records by the
// node they start from, and the layout of each object.
type index struct {
	decls map[Node]decl
	root  Node
	// nodes is each object's nodes, in order.
	nodes map[Key][]Node
	out   map[Node][]Edge
	pins  map[Node][]Pin
	// allPins is every pin, in order.
	allPins []Pin
	// members is each VAR statement's variables, in order.
	members map[Node][]Node
	// layout is each object's variables, by place.
	layout map[Key][]Node
	// joins is the joins of each node to the one after it, by the node.
	joins map[Node][]Join
	// markers is each object's attached keep markers.
	markers map[Key][]Marker
	// layouts and aligned are the graph's.
	layouts map[Key]layout
	aligned map[Node]int
	// misaligned is each variable keepAligned kept, with the cause of it.
	misaligned map[Node]Cause
}

func newIndex(g *Graph) *index {
	ix := &index{
		decls:      g.decls,
		root:       g.roots.list[0],
		nodes:      make(map[Key][]Node),
		out:        make(map[Node][]Edge),
		pins:       make(map[Node][]Pin),
		members:    make(map[Node][]Node),
		layout:     make(map[Key][]Node),
		joins:      make(map[Node][]Join),
		markers:    make(map[Key][]Marker),
		layouts:    g.layouts,
		aligned:    g.aligned,
		misaligned: make(map[Node]Cause),
	}
	for _, n := range sortedNodes(g.decls) {
		ix.nodes[n.Key] = append(ix.nodes[n.Key], n)
		if n.Kind == Variable {
			d := g.decls[n]
			s := VarStatementNode(n.Key, d.statement)
			ix.members[s] = append(ix.members[s], n)
		}
	}
	for key, nodes := range ix.nodes {
		var vars []Node
		for _, n := range nodes {
			if n.Kind == Variable {
				vars = append(vars, n)
			}
		}
		slices.SortFunc(vars, func(a, b Node) int { return g.decls[a].place - g.decls[b].place })
		ix.layout[key] = vars
	}
	for _, e := range slices.SortedFunc(slices.Values(g.edges.list), compareEdge) {
		ix.out[e.From] = append(ix.out[e.From], e)
	}
	ix.allPins = slices.SortedFunc(slices.Values(g.pins.list), comparePin)
	for _, p := range ix.allPins {
		ix.pins[p.From] = append(ix.pins[p.From], p)
	}
	for _, j := range slices.SortedFunc(slices.Values(g.joins.list), compareJoin) {
		ix.joins[j.A] = append(ix.joins[j.A], j)
	}
	return ix
}

// unit is the VAR statements or DAT regions joined to n, n among them, in
// order: the run of neighbours the joins merge.
func (ix *index) unit(n Node) []Node {
	lo, hi := n, n
	for {
		prev := lo
		prev.Ordinal--
		if len(ix.joins[prev]) == 0 {
			break
		}
		lo = prev
	}
	for len(ix.joins[hi]) > 0 {
		hi.Ordinal++
	}
	out := make([]Node, 0, hi.Ordinal-lo.Ordinal+1)
	for o := lo.Ordinal; o <= hi.Ordinal; o++ {
		u := n
		u.Ordinal = o
		out = append(out, u)
	}
	return out
}

// joinCauses is the joins between two members a and b of one unit.
func (ix *index) joinCauses(a, b Node) []Cause {
	lo, hi := min(a.Ordinal, b.Ordinal), max(a.Ordinal, b.Ordinal)
	var by []Cause
	for o := lo; o < hi; o++ {
		n := a
		n.Ordinal = o
		for _, j := range ix.joins[n] {
			by = append(by, Cause{Reason: j.Reason, At: j.At})
		}
	}
	return by
}

// pinUnit is the unit a pin to n keeps whole: the VAR statements of a
// variable's unit, or the regions of a region's.
func (ix *index) pinUnit(n Node) []Node {
	if n.Kind == Variable {
		n = VarStatementNode(n.Key, ix.decls[n].statement)
	}
	return ix.unit(n)
}

// steps calls visit for each node the marked node n keeps, with the pins,
// joins and markers the keep goes through; with none for a plain use, which
// is a use an edge or a pin names, or a variable's keeping its statement.
//
// The root makes the top object live, and an instance the object it declares;
// an object made live keeps what its markers mark. A variable keeps its VAR
// statement, and a region every region joined to it. An edge keeps its To and
// the instance it goes through; a pin keeps its To and every variable of
// To's unit.
func (ix *index) steps(n Node, visit func(to Node, by []Cause)) {
	if n == ix.root {
		ix.liveSteps(n.Key, visit)
	}
	switch n.Kind {
	case Instance:
		ix.liveSteps(ix.decls[n].child, visit)
	case Variable:
		visit(VarStatementNode(n.Key, ix.decls[n].statement), nil)
	case DatRegion:
		for _, r := range ix.unit(n) {
			if r != n {
				visit(r, ix.joinCauses(n, r))
			}
		}
	}
	for _, e := range ix.out[n] {
		if e.Kind == ConstantUse {
			continue
		}
		if e.Via != "" {
			visit(InstanceNode(n.Key, e.Via), nil)
		}
		visit(e.To, nil)
	}
	for _, p := range ix.pins[n] {
		visit(p.To, nil)
		if p.To.Kind != Variable {
			continue
		}
		pin := Cause{Reason: p.Reason, At: p.At}
		own := VarStatementNode(p.To.Key, ix.decls[p.To].statement)
		for _, s := range ix.unit(own) {
			by := append([]Cause{pin}, ix.joinCauses(own, s)...)
			if s != own {
				visit(s, by)
			}
			for _, v := range ix.members[s] {
				if v != p.To {
					visit(v, by)
				}
			}
		}
	}
}

// liveSteps calls visit for what the markers of the object key keep: the
// node each marks, and for a marked instance every method, VAR statement,
// variable and region of the object it declares.
func (ix *index) liveSteps(key Key, visit func(to Node, by []Cause)) {
	for _, mk := range ix.markers[key] {
		by := []Cause{{Reason: Marked, At: mk.At}}
		visit(mk.Node, by)
		if mk.Node.Kind != Instance {
			continue
		}
		for _, c := range ix.nodes[ix.decls[mk.Node].child] {
			if c.Kind != Instance {
				visit(c, by)
			}
		}
	}
}

// closure is the nodes marked from the root: over every step if all, else
// over the plain uses alone. A worklist visits each node once, so the
// closure is exact on cycles.
func (ix *index) closure(all bool) map[Node]bool {
	marked := map[Node]bool{ix.root: true}
	work := []Node{ix.root}
	for len(work) > 0 {
		n := work[len(work)-1]
		work = work[:len(work)-1]
		ix.steps(n, func(to Node, by []Cause) {
			if (all || len(by) == 0) && !marked[to] {
				marked[to] = true
				work = append(work, to)
			}
		})
	}
	return marked
}

// causes is, for each node marked but not by a plain use from the root, the
// pins, joins and markers whose keep reaches it: those of every step into it
// from a marked node, and the causes of that node when it too is kept out of
// caution. A variable kept for alignment is its own cause, and its VAR
// statement takes it.
func (ix *index) causes(marked, plain map[Node]bool) map[Node]map[Cause]bool {
	caution := func(n Node) bool { return marked[n] && !plain[n] }
	causes := make(map[Node]map[Cause]bool)
	for n, c := range ix.misaligned {
		causes[n] = map[Cause]bool{c: true}
	}
	var work []Node
	queued := make(map[Node]bool)
	for _, n := range sortedNodes(ix.decls) {
		if marked[n] {
			work = append(work, n)
			queued[n] = true
		}
	}
	for len(work) > 0 {
		n := work[0]
		work = work[1:]
		queued[n] = false
		ix.steps(n, func(to Node, by []Cause) {
			if !caution(to) {
				return
			}
			set := causes[to]
			if set == nil {
				set = make(map[Cause]bool)
				causes[to] = set
			}
			grew := false
			add := func(c Cause) {
				if !set[c] {
					set[c] = true
					grew = true
				}
			}
			for _, c := range by {
				add(c)
			}
			if caution(n) {
				for _, c := range sortedCauses(causes[n]) {
					add(c)
				}
			}
			if grew && !queued[to] {
				queued[to] = true
				work = append(work, to)
			}
		})
	}
	return causes
}

// sortedCauses is the causes of set, in order.
func sortedCauses(set map[Cause]bool) []Cause {
	out := make([]Cause, 0, len(set))
	for c := range set {
		out = append(out, c)
	}
	slices.SortFunc(out, compareCause)
	return out
}
