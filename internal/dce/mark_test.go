package dce_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// program builds a graph, giving each declaration the next line of its
// object's file, and each variable the next place in its object's layout.
type program struct {
	g      dce.Graph
	lines  map[dce.Key]int
	places map[dce.Key]int
	spans  map[dce.Node]dce.Span
}

func newProgram() *program {
	return &program{lines: make(map[dce.Key]int), places: make(map[dce.Key]int), spans: make(map[dce.Node]dce.Span)}
}

func file(key dce.Key) string { return string(key) + ".spin2" }

func (p *program) span(key dce.Key) dce.Span { return p.take(key, 1) }

// take is the next n lines of the file of key.
func (p *program) take(key dce.Key, n int) dce.Span {
	first := p.lines[key] + 1
	p.lines[key] += n
	return dce.Span{File: file(key), Line: first, End: p.lines[key]}
}

// skip passes n lines of the top file that declare nothing.
func (p *program) skip(n int) { p.lines[top] += n }

// line is the first line of n's declaration.
func (p *program) line(n dce.Node) int { return p.spans[n].Line }

func (p *program) method(key dce.Key, name string) dce.Node {
	n, at := dce.MethodNode(key, name), p.span(key)
	p.g.DeclareMethod(key, name, at)
	p.spans[n] = at
	return n
}

func (p *program) instance(key dce.Key, name string, child dce.Key) dce.Node {
	return p.array(key, name, child, 1)
}

func (p *program) array(key dce.Key, name string, child dce.Key, count int) dce.Node {
	n, at := dce.InstanceNode(key, name), p.span(key)
	p.g.DeclareInstance(key, name, child, count, at)
	p.spans[n] = at
	return n
}

// vars declares VAR statement ordinal of key on the next line, with the
// variables names declared on that line at the next places.
func (p *program) vars(key dce.Key, ordinal int, names ...string) (dce.Node, []dce.Node) {
	s, at := dce.VarStatementNode(key, ordinal), p.span(key)
	p.g.DeclareVarStatement(key, ordinal, at)
	p.spans[s] = at
	vs := make([]dce.Node, len(names))
	for i, name := range names {
		vs[i] = dce.VariableNode(key, name)
		p.g.DeclareVariable(key, name, ordinal, p.places[key], at)
		p.places[key]++
		p.spans[vs[i]] = at
	}
	return s, vs
}

// region declares DAT region ordinal of key over the next n lines.
func (p *program) region(key dce.Key, ordinal, n int) dce.Node {
	r, at := dce.DatRegionNode(key, ordinal), p.take(key, n)
	p.g.DeclareDatRegion(key, ordinal, at)
	p.spans[r] = at
	return r
}

func (p *program) edge(kind dce.EdgeKind, from, to dce.Node, via string) {
	p.g.AddEdge(dce.Edge{Kind: kind, From: from, To: to, Via: via})
}

func (p *program) call(from, to dce.Node) { p.edge(dce.Call, from, to, "") }

// pin records a pin from from to to at line of from's file.
func (p *program) pin(from, to dce.Node, reason dce.Reason, class dce.Class, line int) dce.Pin {
	pin := dce.Pin{From: from, To: to, Reason: reason, Class: class, At: dce.Pos{File: file(from.Key), Line: line}}
	p.g.AddPin(pin)
	return pin
}

// join records a join of a and b at line of a's file.
func (p *program) join(a, b dce.Node, reason dce.Reason, line int) dce.Cause {
	at := dce.Pos{File: file(a.Key), Line: line}
	p.g.AddJoin(dce.Join{A: a, B: b, Reason: reason, At: at})
	return dce.Cause{Reason: reason, At: at}
}

// keep records a keep comment of key at line, between the lines prev and
// next, and returns it as the cause of what it marks.
func (p *program) keep(key dce.Key, kind dce.KeepKind, line, prev, next int) dce.Cause {
	at := dce.Pos{File: file(key), Line: line}
	p.g.AddKeeps(key, dce.KeepComment{Kind: kind, At: at, Prev: prev, Next: next})
	return dce.Cause{Reason: dce.Marked, At: at}
}

func (p *program) item(n dce.Node) dce.Item { return dce.Item{Node: n, At: p.spans[n]} }

func (p *program) items(ns ...dce.Node) []dce.Item {
	out := make([]dce.Item, len(ns))
	for i, n := range ns {
		out[i] = p.item(n)
	}
	return out
}

func wantRemoved(t *testing.T, res *dce.Result, want []dce.Item) {
	t.Helper()
	if got := res.Report().Removed; !slices.Equal(got, want) {
		t.Errorf("Removed =\n  %v\nwant\n  %v", got, want)
	}
}

func wantCautious(t *testing.T, res *dce.Result, want []dce.KeptItem) {
	t.Helper()
	got := res.Report().Kept
	if !slices.EqualFunc(got, want, func(a, b dce.KeptItem) bool {
		return a.Item == b.Item && slices.Equal(a.By, b.By)
	}) {
		t.Errorf("Report().Kept =\n  %v\nwant\n  %v", got, want)
	}
}

func (p *program) kept(n dce.Node, by ...dce.Cause) dce.KeptItem {
	return dce.KeptItem{Item: p.item(n), By: by}
}

func (p *program) mark(t *testing.T) *dce.Result {
	t.Helper()
	res, err := p.g.Mark()
	if err != nil {
		t.Fatalf("Mark: %v", err)
	}
	return res
}

const (
	top   dce.Key = "top"
	lib   dce.Key = "lib"
	left  dce.Key = "left"
	right dce.Key = "right"
	base  dce.Key = "base"
)

func wantMethods(t *testing.T, res *dce.Result, key dce.Key, want ...string) {
	t.Helper()
	if got := res.Used(key).Methods; !slices.Equal(got, want) {
		t.Errorf("Used(%s).Methods = %q, want %q", key, got, want)
	}
}

func wantKept(t *testing.T, res *dce.Result, n dce.Node, want bool) {
	t.Helper()
	kept, ok := res.Kept(n)
	if !ok {
		t.Fatalf("Kept(%s): undeclared", n)
	}
	if kept != want {
		t.Errorf("Kept(%s) = %v, want %v", n, kept, want)
	}
}

func wantDropped(t *testing.T, res *dce.Result, want ...dce.Node) {
	t.Helper()
	if got := res.Dropped(); !slices.Equal(got, want) {
		t.Errorf("Dropped() = %v, want %v", got, want)
	}
}

// A cycle reached from the root is marked whole, and the mark ends.
func TestCycleFromRoot(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	a, b, c := p.method(top, "A"), p.method(top, "B"), p.method(top, "C")
	p.g.SetRoot(main)
	p.call(main, a)
	p.call(a, b)
	p.call(b, a)
	p.call(b, c)
	p.call(c, main)
	p.call(c, c)
	res := p.mark(t)
	wantMethods(t, res, top, "A", "B", "C", "MAIN")
	if got := res.Report().Removed; len(got) != 0 {
		t.Errorf("Removed = %v, want none", got)
	}
}

// A cycle no path from the root reaches is removed, though each of its
// methods is named; the removed items are listed in order of position,
// whatever the order of declarations and records.
func TestUnreachableCycleRemoved(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	const n = 12
	cycle := make([]dce.Node, n)
	for i := range cycle {
		cycle[i] = p.method(top, fmt.Sprintf("D%02d", n-i))
	}
	for i := n - 1; i >= 0; i-- {
		p.call(cycle[i], cycle[(i+1)%n])
	}
	p.call(cycle[0], main)
	res := p.mark(t)
	wantMethods(t, res, top, "MAIN")
	for _, m := range cycle {
		wantKept(t, res, m, false)
	}
	removed := res.Report().Removed
	if len(removed) != n {
		t.Fatalf("Removed has %d items, want %d", len(removed), n)
	}
	for i, item := range removed {
		if item.Node != cycle[i] || item.At.Line != i+2 {
			t.Errorf("Removed[%d] = %v at line %d, want %v at line %d", i, item.Node, item.At.Line, cycle[i], i+2)
		}
	}
}

// An object reached along two paths keeps what each path names.
func TestDiamond(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.instance(top, "A", left)
	p.instance(top, "B", right)
	l := p.method(left, "L")
	c := p.instance(left, "C", base)
	r := p.method(right, "R")
	d := p.instance(right, "D", base)
	x, y := p.method(base, "X"), p.method(base, "Y")
	p.method(base, "Z")
	p.g.SetRoot(main)
	p.edge(dce.ChildCall, main, l, "A")
	p.edge(dce.ChildCall, main, r, "B")
	p.edge(dce.ChildCall, l, x, "C")
	p.edge(dce.ChildCall, r, y, "D")
	res := p.mark(t)
	wantMethods(t, res, base, "X", "Y")
	wantKept(t, res, c, true)
	wantKept(t, res, d, true)
	wantDropped(t, res)
}

// A method whose address a kept method takes is kept, with what it calls,
// in the object itself and through an instance.
func TestMethodAddressInLiveMethod(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	m, n := p.method(top, "M"), p.method(top, "N")
	o := p.instance(top, "O", lib)
	f := p.method(lib, "F")
	p.method(lib, "G")
	p.g.SetRoot(main)
	p.edge(dce.MethodAddress, main, m, "")
	p.call(m, n)
	p.edge(dce.MethodAddress, main, f, "O")
	res := p.mark(t)
	wantMethods(t, res, top, "M", "MAIN", "N")
	wantMethods(t, res, lib, "F")
	wantKept(t, res, o, true)
	wantDropped(t, res)
}

// A method whose address only a removed method takes is removed, and so is
// an instance only that method names.
func TestMethodAddressInDeadMethod(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	dead, m := p.method(top, "DEAD"), p.method(top, "M")
	o := p.instance(top, "O", lib)
	f := p.method(lib, "F")
	p.g.SetRoot(main)
	p.edge(dce.MethodAddress, dead, m, "")
	p.edge(dce.MethodAddress, dead, f, "O")
	res := p.mark(t)
	wantMethods(t, res, top, "MAIN")
	wantKept(t, res, m, false)
	wantKept(t, res, f, false)
	wantMethods(t, res, lib)
	wantDropped(t, res, o)
}

// A program of its root alone keeps its root.
func TestEmptyProgram(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	res := p.mark(t)
	wantMethods(t, res, top, "MAIN")
	wantDropped(t, res)
	if got := res.Report().Removed; len(got) != 0 {
		t.Errorf("Removed = %v, want none", got)
	}
}

// Two instances of one key keep the union of what each is used for, and an
// instance of that key kept code does not use is dropped on its own.
func TestUnionOfTwoUsesOfOneKey(t *testing.T) {
	p := newProgram()
	main, dead := p.method(top, "MAIN"), p.method(top, "DEAD")
	a, b, c := p.instance(top, "A", lib), p.instance(top, "B", lib), p.instance(top, "C", lib)
	f, g, h := p.method(lib, "F"), p.method(lib, "G"), p.method(lib, "H")
	p.g.SetRoot(main)
	p.edge(dce.ChildCall, main, f, "A")
	p.edge(dce.ChildCall, main, g, "B")
	p.edge(dce.ChildCall, dead, h, "C")
	res := p.mark(t)
	wantMethods(t, res, lib, "F", "G")
	wantKept(t, res, a, true)
	wantKept(t, res, b, true)
	wantKept(t, res, h, false)
	wantDropped(t, res, c)
}

// A record naming a node never declared is an internal error, and Mark
// returns no result.
func TestUnknownNode(t *testing.T) {
	cases := []struct {
		name   string
		record func(p *program, main dce.Node)
	}{
		{"edge to", func(p *program, main dce.Node) {
			p.call(main, dce.MethodNode(top, "GONE"))
		}},
		{"edge from", func(p *program, main dce.Node) {
			p.call(dce.MethodNode(top, "GONE"), main)
		}},
		{"edge via", func(p *program, main dce.Node) {
			p.edge(dce.ChildCall, main, p.method(lib, "F"), "GONE")
		}},
		{"root", func(p *program, _ dce.Node) {
			p.g.SetRoot(dce.MethodNode(top, "GONE"))
		}},
		{"pin to", func(p *program, main dce.Node) {
			p.pin(main, dce.VariableNode(top, "GONE"), dce.AddressTaken, dce.RunTime, 9)
		}},
		{"pin from", func(p *program, _ dce.Node) {
			_, v := p.vars(top, 0, "A")
			p.pin(dce.MethodNode(top, "GONE"), v[0], dce.AddressTaken, dce.RunTime, 9)
		}},
		{"join", func(p *program, _ dce.Node) {
			p.join(p.region(top, 0, 1), dce.DatRegionNode(top, 1), dce.RunOn, 9)
		}},
		{"variable's statement", func(p *program, _ dce.Node) {
			p.g.DeclareVariable(top, "A", 0, 0, p.span(top))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProgram()
			main := p.method(top, "MAIN")
			tc.record(p, main)
			if tc.name != "root" {
				p.g.SetRoot(main)
			}
			wantInternal(t, p, dce.ErrUnknownNode)
		})
	}
}

func causeOf(p dce.Pin) dce.Cause { return dce.Cause{Reason: p.Reason, At: p.At} }

// A call through an array of instances keeps the array and the PUB it
// names, and no other PUB of the object.
func TestObjectArray(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	arr := p.array(top, "ARR", lib, 4)
	f, g := p.method(lib, "F"), p.method(lib, "G")
	p.g.SetRoot(main)
	p.edge(dce.IndexedChildCall, main, f, "ARR")
	res := p.mark(t)
	wantKept(t, res, arr, true)
	wantMethods(t, res, lib, "F")
	wantDropped(t, res)
	wantRemoved(t, res, p.items(g))
}

// A child named for its constants alone is dropped: its object is not live,
// so nothing of it is kept or listed, and the instance stands for it.
func TestConstantsOnlyChild(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	s, v := p.vars(top, 0, "BUF")
	c := p.instance(top, "C", lib)
	p.method(lib, "F")
	p.vars(lib, 0, "X")
	p.region(lib, 0, 2)
	p.g.SetRoot(main)
	p.edge(dce.ConstantUse, main, c, "")
	p.edge(dce.ConstantUse, s, c, "")
	res := p.mark(t)
	wantKept(t, res, c, false)
	wantDropped(t, res, c)
	if got := res.Used(lib); !reflect.DeepEqual(got, dce.Used{}) {
		t.Errorf("Used(lib) = %+v, want empty", got)
	}
	wantRemoved(t, res, p.items(s, v[0], c))
}

// A pin keeps every variable of its own VAR statement and nothing of the
// statement beside it; the variables it keeps besides its own are kept out
// of caution, by the pin.
func TestPinnedStatementBesideRemoved(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	s0, v0 := p.vars(top, 0, "A", "B")
	s1, v1 := p.vars(top, 1, "C", "D")
	p.g.SetRoot(main)
	pin := p.pin(main, v0[0], dce.AddressTaken, dce.RunTime, 40)
	res := p.mark(t)
	for _, n := range []dce.Node{s0, v0[0], v0[1]} {
		wantKept(t, res, n, true)
	}
	if got := res.Used(top).Variables; !slices.Equal(got, []string{"A", "B"}) {
		t.Errorf("Used(top).Variables = %q, want [A B]", got)
	}
	wantRemoved(t, res, p.items(s1, v1[0], v1[1]))
	wantCautious(t, res, []dce.KeptItem{p.kept(v0[1], causeOf(pin))})
}

// A pin from a removed method keeps nothing, and makes no exposure site.
func TestPinFromDeadMethod(t *testing.T) {
	p := newProgram()
	main, dead := p.method(top, "MAIN"), p.method(top, "DEAD")
	s0, v0 := p.vars(top, 0, "A", "B")
	r0 := p.region(top, 0, 2)
	p.g.SetRoot(main)
	p.pin(dead, v0[0], dce.AddressTaken, dce.RunTime, 40)
	p.pin(dead, r0, dce.AddressTaken, dce.RunTime, 41)
	res := p.mark(t)
	wantRemoved(t, res, p.items(dead, s0, v0[0], v0[1], r0))
	if got := res.Exposures(); len(got) != 0 {
		t.Errorf("Exposures() = %v, want none", got)
	}
}

// A region code runs on into is kept with the region before it, and a region
// before one that is kept is kept with it; a VAR statement a constant length
// crosses into is kept whole with the pinned statement. A join of two unused
// regions keeps neither.
func TestJoinedUnits(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	r := make([]dce.Node, 7)
	for i := range r {
		r[i] = p.region(top, i, 2)
	}
	s0, v0 := p.vars(top, 0, "A")
	s1, v1 := p.vars(top, 1, "B", "C")
	s2, v2 := p.vars(top, 2, "D")
	p.g.SetRoot(main)
	runOn := p.join(r[0], r[1], dce.RunOn, 50)
	p.join(r[3], r[4], dce.RunOn, 51)
	back := p.join(r[5], r[6], dce.RunOn, 52)
	crossing := p.join(s0, s1, dce.ConstantCrossing, 53)
	p.edge(dce.LabelUse, main, r[0], "")
	p.edge(dce.LabelUse, main, r[6], "")
	pin := p.pin(main, v0[0], dce.ConstantIndex, dce.Crossing, 54)
	res := p.mark(t)
	if got := res.Used(top).DatRegions; !slices.Equal(got, []int{0, 1, 5, 6}) {
		t.Errorf("Used(top).DatRegions = %v, want [0 1 5 6]", got)
	}
	if got := res.Used(top).Variables; !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Errorf("Used(top).Variables = %q, want [A B C]", got)
	}
	wantRemoved(t, res, p.items(r[2], r[3], r[4], s2, v2[0]))
	wantCautious(t, res, []dce.KeptItem{
		p.kept(r[1], runOn),
		p.kept(r[5], back),
		p.kept(s1, crossing, causeOf(pin)),
		p.kept(v1[0], crossing, causeOf(pin)),
		p.kept(v1[1], crossing, causeOf(pin)),
	})
}

// A cog launch is an edge: the region it launches is kept with the code that
// launches it, and removed with it.
func TestCogLaunchFromDeadMethod(t *testing.T) {
	p := newProgram()
	main, dead := p.method(top, "MAIN"), p.method(top, "DEAD")
	r0, r1, r2, r3 := p.region(top, 0, 2), p.region(top, 1, 2), p.region(top, 2, 2), p.region(top, 3, 2)
	p.g.SetRoot(main)
	p.edge(dce.CogLaunch, dead, r0, "")
	p.edge(dce.OperandUse, r0, r2, "")
	p.edge(dce.CogLaunch, main, r1, "")
	p.edge(dce.OperandUse, r1, r3, "")
	res := p.mark(t)
	if got := res.Used(top).DatRegions; !slices.Equal(got, []int{1, 3}) {
		t.Errorf("Used(top).DatRegions = %v, want [1 3]", got)
	}
	wantRemoved(t, res, p.items(dead, r0, r2))
	wantCautious(t, res, nil)
}

// An exposure site is a unit a pin of kept code keeps whole, beside a
// removed variable or region; it lists its pins of kept code in order of
// position, each with its class.
func TestExposureSites(t *testing.T) {
	p := newProgram()
	main, dead := p.method(top, "MAIN"), p.method(top, "DEAD")
	s0, a := p.vars(top, 0, "A")
	p.vars(top, 1, "B")
	_, c := p.vars(top, 2, "C")
	_, d := p.vars(top, 3, "D")
	r0, r1 := p.region(top, 0, 2), p.region(top, 1, 2)
	p.region(top, 2, 2)
	p.g.SetRoot(main)
	late := p.pin(main, a[0], dce.RunTimeIndex, dce.RunTime, 60)
	early := p.pin(main, a[0], dce.AddressTaken, dce.Inside, 55)
	p.edge(dce.VariableUse, main, c[0], "")
	p.pin(main, d[0], dce.SizeOverride, dce.Crossing, 57)
	p.pin(dead, c[0], dce.RunTimeIndex, dce.RunTime, 59)
	p.edge(dce.LabelUse, main, r0, "")
	hub := p.pin(main, r1, dce.HubAddress, dce.RunTime, 58)
	res := p.mark(t)
	want := []dce.Exposure{
		{Unit: s0, At: p.spans[s0], Pins: []dce.Pin{early, late}},
		{Unit: r1, At: p.spans[r1], Pins: []dce.Pin{hub}},
	}
	if got := res.Exposures(); !reflect.DeepEqual(got, want) {
		t.Errorf("Exposures() =\n  %v\nwant\n  %v", got, want)
	}
}

// One graph recorded in two orders, the second with every record twice,
// gives the same result in every list.
func TestDeterminism(t *testing.T) {
	span := func(key dce.Key, line, end int) dce.Span { return dce.Span{File: file(key), Line: line, End: end} }
	at := func(line int) dce.Pos { return dce.Pos{File: file(top), Line: line} }
	main, dead := dce.MethodNode(top, "MAIN"), dce.MethodNode(top, "DEAD")
	x := dce.VariableNode(top, "X")
	r0, r1 := dce.DatRegionNode(top, 0), dce.DatRegionNode(top, 1)
	records := []func(g *dce.Graph){
		func(g *dce.Graph) { g.DeclareMethod(top, "MAIN", span(top, 1, 1)) },
		func(g *dce.Graph) { g.DeclareMethod(top, "DEAD", span(top, 2, 2)) },
		func(g *dce.Graph) { g.DeclareInstance(top, "A", lib, 1, span(top, 3, 3)) },
		func(g *dce.Graph) { g.DeclareInstance(top, "B", lib, 2, span(top, 4, 4)) },
		func(g *dce.Graph) { g.DeclareInstance(top, "C", base, 1, span(top, 5, 5)) },
		func(g *dce.Graph) { g.DeclareVarStatement(top, 0, span(top, 6, 6)) },
		func(g *dce.Graph) { g.DeclareVariable(top, "X", 0, 0, span(top, 6, 6)) },
		func(g *dce.Graph) { g.DeclareVariable(top, "Y", 0, 1, span(top, 6, 6)) },
		func(g *dce.Graph) { g.DeclareVarStatement(top, 1, span(top, 7, 7)) },
		func(g *dce.Graph) { g.DeclareVariable(top, "Z", 1, 2, span(top, 7, 7)) },
		func(g *dce.Graph) { g.DeclareDatRegion(top, 0, span(top, 8, 9)) },
		func(g *dce.Graph) { g.DeclareDatRegion(top, 1, span(top, 10, 11)) },
		func(g *dce.Graph) { g.DeclareMethod(lib, "F", span(lib, 1, 1)) },
		func(g *dce.Graph) { g.DeclareMethod(lib, "G", span(lib, 2, 2)) },
		func(g *dce.Graph) { g.DeclareMethod(base, "H", span(base, 1, 1)) },
		func(g *dce.Graph) { g.SetRoot(main) },
		func(g *dce.Graph) {
			g.AddEdge(dce.Edge{Kind: dce.ChildCall, From: main, To: dce.MethodNode(lib, "F"), Via: "A"})
		},
		func(g *dce.Graph) {
			g.AddEdge(dce.Edge{Kind: dce.ChildCall, From: dead, To: dce.MethodNode(lib, "G"), Via: "B"})
		},
		func(g *dce.Graph) {
			g.AddEdge(dce.Edge{Kind: dce.ConstantUse, From: main, To: dce.InstanceNode(top, "C")})
		},
		func(g *dce.Graph) { g.AddEdge(dce.Edge{Kind: dce.LabelUse, From: main, To: r0}) },
		func(g *dce.Graph) {
			g.AddPin(dce.Pin{From: main, To: x, Reason: dce.RunTimeIndex, Class: dce.RunTime, At: at(21)})
		},
		func(g *dce.Graph) {
			g.AddPin(dce.Pin{From: main, To: x, Reason: dce.AddressTaken, Class: dce.Inside, At: at(20)})
		},
		func(g *dce.Graph) { g.AddJoin(dce.Join{A: r0, B: r1, Reason: dce.RunOn, At: at(22)}) },
		func(g *dce.Graph) {
			g.AddKeeps(lib, dce.KeepComment{Kind: dce.Keep, At: dce.Pos{File: file(lib), Line: 3}, Prev: 2, Next: 4})
		},
	}
	type outcome struct {
		Used      []dce.Used
		Dropped   []dce.Node
		Report    dce.Report
		Exposures []dce.Exposure
	}
	run := func(order []func(g *dce.Graph), times int) outcome {
		var g dce.Graph
		for _, record := range order {
			for range times {
				record(&g)
			}
		}
		res, err := g.Mark()
		if err != nil {
			t.Fatalf("Mark: %v", err)
		}
		return outcome{
			Used:      []dce.Used{res.Used(top), res.Used(lib), res.Used(base)},
			Dropped:   res.Dropped(),
			Report:    res.Report(),
			Exposures: res.Exposures(),
		}
	}
	forward := run(records, 1)
	reversed := slices.Clone(records)
	slices.Reverse(reversed)
	backward := run(reversed, 2)
	if !reflect.DeepEqual(forward, backward) {
		t.Errorf("recorded in order:\n  %+v\nrecorded in reverse, twice:\n  %+v", forward, backward)
	}
	switch {
	case len(forward.Dropped) == 0, len(forward.Report.Removed) == 0, len(forward.Report.Kept) < 3,
		len(forward.Exposures) != 1, len(forward.Exposures[0].Pins) != 2:
		t.Errorf("the graph does not exercise every list: %+v", forward)
	}
}
