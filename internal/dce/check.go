package dce

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// check returns the first wrong record of g, in a fixed order: a node
// declared twice, the declarations, the root, then the edges, the pins, the
// joins and the keep comments, each in order.
func (g *Graph) check() error {
	if len(g.redeclared.list) > 0 {
		return internal(ErrRedeclared, "%s", slices.MinFunc(g.redeclared.list, Compare))
	}
	if err := g.checkDecls(); err != nil {
		return err
	}
	if len(g.roots.list) != 1 {
		return internal(ErrRoot, "%d roots", len(g.roots.list))
	}
	root := g.roots.list[0]
	if _, ok := g.decls[root]; !ok {
		return internal(ErrUnknownNode, "root %s", root)
	}
	if root.Kind != Method {
		return internal(ErrMismatch, "root %s is not a method", root)
	}
	for _, e := range slices.SortedFunc(slices.Values(g.edges.list), compareEdge) {
		if err := g.checkEdge(e); err != nil {
			return err
		}
	}
	for _, p := range slices.SortedFunc(slices.Values(g.pins.list), comparePin) {
		if err := g.checkPin(p); err != nil {
			return err
		}
	}
	for _, j := range slices.SortedFunc(slices.Values(g.joins.list), compareJoin) {
		if err := g.checkJoin(j); err != nil {
			return err
		}
	}
	for _, k := range slices.SortedFunc(slices.Values(g.keeps.list), compareKeep) {
		if err := checkKeep(k); err != nil {
			return err
		}
	}
	return g.checkLayouts()
}

// checkLayouts reports a layout that names a variable never declared, or an
// alignment that is not a mask, and an aligned access to a variable that is not
// in its object's layout.
func (g *Graph) checkLayouts() error {
	for _, key := range slices.Sorted(maps.Keys(g.layouts)) {
		for _, it := range g.layouts[key].items {
			if it.Name == "" {
				if it.Mask < 1 || it.Mask&(it.Mask+1) != 0 {
					return internal(ErrMismatch, "%s: layout alignment %d is not a mask", key, it.Mask)
				}
				continue
			}
			if _, ok := g.decls[VariableNode(key, it.Name)]; !ok || it.Bytes < 0 {
				return internal(ErrUnknownNode, "%s: layout variable %s of %d bytes", key, it.Name, it.Bytes)
			}
		}
	}
	for _, n := range slices.SortedFunc(maps.Keys(g.aligned), Compare) {
		if !slices.ContainsFunc(g.layouts[n.Key].items, func(it LayoutItem) bool { return it.Name == n.Name }) {
			return internal(ErrUnknownNode, "%s: aligned access to a variable of no layout", n)
		}
	}
	return nil
}

// sequence is the nodes of one kind of one object that are numbered from 0:
// VAR statements and DAT regions by ordinal, variables by place.
type sequence struct {
	key  Key
	kind Kind
}

// checkDecls reports a declaration that does not fit its kind: an instance
// of no object or of fewer than one, a variable of a VAR statement never
// declared, or an object whose VAR statements, DAT regions or variable
// places are not numbered from 0 without a gap or a repeat.
func (g *Graph) checkDecls() error {
	numbers := make(map[sequence][]int)
	for _, n := range sortedNodes(g.decls) {
		d := g.decls[n]
		switch n.Kind {
		case Instance:
			if d.child == "" || d.count < 1 {
				return internal(ErrMismatch, "%s declares %d of object %q", n, d.count, d.child)
			}
		case Variable:
			if _, ok := g.decls[VarStatementNode(n.Key, d.statement)]; !ok {
				return internal(ErrUnknownNode, "%s: no VAR statement %d", n, d.statement)
			}
			numbers[sequence{n.Key, Variable}] = append(numbers[sequence{n.Key, Variable}], d.place)
		case VarStatement, DatRegion:
			numbers[sequence{n.Key, n.Kind}] = append(numbers[sequence{n.Key, n.Kind}], n.Ordinal)
		}
	}
	seqs := slices.SortedFunc(maps.Keys(numbers), func(a, b sequence) int {
		return cmp.Or(strings.Compare(string(a.key), string(b.key)), cmp.Compare(a.kind, b.kind))
	})
	for _, s := range seqs {
		got := numbers[s]
		slices.Sort(got)
		for i, v := range got {
			if v != i {
				what := "ordinals"
				if s.kind == Variable {
					what = "places"
				}
				return internal(ErrMismatch, "%s: %s %s %v are not 0 to %d", s.key, s.kind, what, got, len(got)-1)
			}
		}
	}
	return nil
}

// checkEdge reports whether e names declared nodes that fit its kind: From
// and To of the kinds the edge joins, To in From's own object or, through an
// instance of From's object, in the object the instance declares.
func (g *Graph) checkEdge(e Edge) error {
	if _, ok := g.decls[e.From]; !ok {
		return internal(ErrUnknownNode, "%s: no From", e)
	}
	if _, ok := g.decls[e.To]; !ok {
		return internal(ErrUnknownNode, "%s: no To", e)
	}
	if !edgeFits(e.Kind, e.From.Kind, e.To.Kind) {
		return internal(ErrMismatch, "%s: this kind of edge does not go from a %s to a %s", e, e.From.Kind, e.To.Kind)
	}
	object := e.From.Key
	switch {
	case e.Via != "":
		if e.Kind != ChildCall && e.Kind != IndexedChildCall && e.Kind != MethodAddress {
			return internal(ErrMismatch, "%s: a %s through an instance", e, e.Kind)
		}
		inst, ok := g.decls[InstanceNode(e.From.Key, e.Via)]
		if !ok {
			return internal(ErrUnknownNode, "%s: no instance", e)
		}
		object = inst.child
	case e.Kind == ChildCall || e.Kind == IndexedChildCall:
		return internal(ErrMismatch, "%s: a child call through no instance", e)
	}
	if e.To.Key != object {
		return internal(ErrMismatch, "%s: not a node of %s", e, object)
	}
	return nil
}

// edgeFits reports whether an edge of kind k goes from a node of kind from to
// a node of kind to.
func edgeFits(k EdgeKind, from, to Kind) bool {
	switch k {
	case Call, ChildCall, IndexedChildCall, MethodAddress:
		return from == Method && to == Method
	case VariableUse:
		return from == Method && to == Variable
	case LabelUse:
		return from == Method && to == DatRegion
	case OperandUse, CogLaunch:
		return (from == Method || from == DatRegion) && to == DatRegion
	case ConstantUse:
		return to == Instance
	}
	return false
}

// checkPin reports whether p has a position and names declared nodes that fit
// a pin: from a method or a region to a variable or a region of its own
// object, with a pin's reason and a class.
func (g *Graph) checkPin(p Pin) error {
	if !p.At.IsValid() {
		return internal(ErrNoPosition, "%s", p.describe())
	}
	if _, ok := g.decls[p.From]; !ok {
		return internal(ErrUnknownNode, "%s: no From", p.describe())
	}
	if _, ok := g.decls[p.To]; !ok {
		return internal(ErrUnknownNode, "%s: no To", p.describe())
	}
	switch {
	case p.From.Kind != Method && p.From.Kind != DatRegion,
		p.To.Kind != Variable && p.To.Kind != DatRegion:
		return internal(ErrMismatch, "%s: not from a method or region to a variable or region", p.describe())
	case p.To.Key != p.From.Key:
		return internal(ErrMismatch, "%s: not a node of its own object", p.describe())
	case p.Reason < AddressTaken || p.Reason > Unclassed:
		return internal(ErrMismatch, "%s: not a reason of a pin", p.describe())
	case p.Class < Inside || p.Class > RunTime:
		return internal(ErrMismatch, "%s: no class", p.describe())
	}
	return nil
}

// checkJoin reports whether j has a position and joins two declared
// neighbours of one kind in one object for a reason of a join: RunOn joins
// regions only.
func (g *Graph) checkJoin(j Join) error {
	if !j.At.IsValid() {
		return internal(ErrNoPosition, "%s", j.describe())
	}
	if _, ok := g.decls[j.A]; !ok {
		return internal(ErrUnknownNode, "%s: no A", j.describe())
	}
	if _, ok := g.decls[j.B]; !ok {
		return internal(ErrUnknownNode, "%s: no B", j.describe())
	}
	switch {
	case j.A.Kind != j.B.Kind, j.A.Kind != VarStatement && j.A.Kind != DatRegion:
		return internal(ErrMismatch, "%s: not two VAR statements or two DAT regions", j.describe())
	case j.A.Key != j.B.Key, j.B.Ordinal != j.A.Ordinal+1:
		return internal(ErrMismatch, "%s: B does not follow A", j.describe())
	case j.Reason == RunOn && j.A.Kind != DatRegion:
		return internal(ErrMismatch, "%s: code runs on only between regions", j.describe())
	case j.Reason != RunOn && j.Reason != ConstantCrossing:
		return internal(ErrMismatch, "%s: not a reason of a join", j.describe())
	}
	return nil
}

// checkKeep reports whether k has a position and is a kind of keep comment.
func checkKeep(k keepRecord) error {
	if !k.At.IsValid() {
		return internal(ErrNoPosition, "keep comment of %s at %s", k.key, k.At)
	}
	if k.Kind < Keep || k.Kind > KeepEnd || k.Prev < 0 || k.Next < 0 || k.Col < 0 {
		return internal(ErrMismatch, "keep comment of %s at %s: kind %d, lines %d and %d", k.key, k.At, k.Kind, k.Prev, k.Next)
	}
	return nil
}

func (p Pin) describe() string {
	return "pin (" + p.Reason.String() + ", " + p.Class.String() + ") from " + p.From.String() +
		" to " + p.To.String() + " at " + p.At.String()
}

func (j Join) describe() string {
	return "join (" + j.Reason.String() + ") of " + j.A.String() + " and " + j.B.String() + " at " + j.At.String()
}

// comparePos orders positions by file and line.
func comparePos(a, b Pos) int {
	return cmp.Or(strings.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
}

// compareEdge orders edges by From, To, kind and Via.
func compareEdge(a, b Edge) int {
	return cmp.Or(
		Compare(a.From, b.From),
		Compare(a.To, b.To),
		cmp.Compare(a.Kind, b.Kind),
		strings.Compare(a.Via, b.Via),
	)
}

// comparePin orders pins by position, From, To, reason and class.
func comparePin(a, b Pin) int {
	return cmp.Or(
		comparePos(a.At, b.At),
		Compare(a.From, b.From),
		Compare(a.To, b.To),
		cmp.Compare(a.Reason, b.Reason),
		cmp.Compare(a.Class, b.Class),
	)
}

// compareJoin orders joins by position, A, B and reason.
func compareJoin(a, b Join) int {
	return cmp.Or(
		comparePos(a.At, b.At),
		Compare(a.A, b.A),
		Compare(a.B, b.B),
		cmp.Compare(a.Reason, b.Reason),
	)
}

// compareKeep orders keep comments by object, position, column, the lines
// around them and kind.
func compareKeep(a, b keepRecord) int {
	return cmp.Or(
		strings.Compare(string(a.key), string(b.key)),
		comparePos(a.At, b.At),
		cmp.Compare(a.Col, b.Col),
		cmp.Compare(a.Prev, b.Prev),
		cmp.Compare(a.Next, b.Next),
		cmp.Compare(a.Kind, b.Kind),
	)
}

// compareCause orders causes by position and reason.
func compareCause(a, b Cause) int {
	return cmp.Or(comparePos(a.At, b.At), cmp.Compare(a.Reason, b.Reason))
}

// sortedNodes is the nodes of decls, in order.
func sortedNodes(decls map[Node]decl) []Node {
	return slices.SortedFunc(maps.Keys(decls), Compare)
}
