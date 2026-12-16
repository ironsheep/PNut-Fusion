package compile_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// capture is a graph that keeps every edge, pin and join recorded into it,
// for the tests to read, and records them into the graph it wraps.
type capture struct {
	*dce.Graph
	edges []dce.Edge
	pins  []dce.Pin
	joins []dce.Join
}

func (c *capture) AddEdge(e dce.Edge) { c.edges = append(c.edges, e); c.Graph.AddEdge(e) }
func (c *capture) AddPin(p dce.Pin)   { c.pins = append(c.pins, p); c.Graph.AddPin(p) }
func (c *capture) AddJoin(j dce.Join) { c.joins = append(c.joins, j); c.Graph.AddJoin(j) }

// analyze compiles the tree whose top is top.spin2 with an Analysis
// recording into a capture, and marks the graph, which must hold no wrong
// record.
func analyze(t *testing.T, fs files) (*capture, *compile.Analysis, *dce.Result) {
	t.Helper()
	g := &capture{Graph: &dce.Graph{}}
	a := &compile.Analysis{Graph: g}
	mustCompile(t, fs, "top.spin2", func(o *compile.Options) { o.Analysis = a })
	res, err := g.Mark()
	if err != nil {
		t.Fatalf("mark: %v", err)
	}
	return g, a, res
}

// hasEdge reports whether an edge of kind from the method from to the node
// named to, through via, was recorded.
func (c *capture) hasEdge(kind dce.EdgeKind, from, to, via string) bool {
	return slices.ContainsFunc(c.edges, func(e dce.Edge) bool {
		return e.Kind == kind && e.From.Name == from && e.To.Name == to && e.Via == via
	})
}

// keyOf is the key of the object of the method from, which made an edge.
func (c *capture) keyOf(from string) dce.Key {
	for _, e := range c.edges {
		if e.From.Name == from {
			return e.From.Key
		}
	}
	return ""
}

// pinsFrom are the pins the method from made.
func (c *capture) pinsFrom(from string) []dce.Pin {
	var out []dce.Pin
	for _, p := range c.pins {
		if p.From.Name == from {
			out = append(out, p)
		}
	}
	return out
}

// joinsAt are the VAR statement pairs joined at line.
func (c *capture) joinsAt(line int) [][2]int {
	var out [][2]int
	for _, j := range c.joins {
		if j.At.Line == line {
			out = append(out, [2]int{j.A.Ordinal, j.B.Ordinal})
		}
	}
	return out
}

const methodsTop = `{Spin2_v55}
CON
  K = 3
VAR
  long stack[32]
OBJ
  c : "child"
  arr[2] : "child"
PUB main() | x
  helper()
  x := @another
  c.go()
  arr[1].go()
  x := @c.go
  x := c.K
  cogspin(NEWCOG, spinner(), @stack)
  send := @out
  send("A")
  recv := @in
  x := recv()
PRI helper()
PRI another()
PRI spinner()
  repeat
PRI out(ch)
PRI in() : r
PRI unused()
`

const methodsChild = `CON
  K = 5
PUB go()
PUB unused()
`

// TestAnalysisMethodEdges: each method index site records its edge, with the
// method being compiled as From.
func TestAnalysisMethodEdges(t *testing.T) {
	g, _, res := analyze(t, files{"top.spin2": methodsTop, "child.spin2": methodsChild})
	for _, want := range []struct {
		kind          dce.EdgeKind
		from, to, via string
	}{
		{dce.Call, "MAIN", "HELPER", ""},
		{dce.MethodAddress, "MAIN", "ANOTHER", ""},
		{dce.ChildCall, "MAIN", "GO", "C"},
		{dce.IndexedChildCall, "MAIN", "GO", "ARR"},
		{dce.MethodAddress, "MAIN", "GO", "C"},
		{dce.ConstantUse, "MAIN", "C", ""},
		{dce.MethodAddress, "MAIN", "SPINNER", ""},
		{dce.MethodAddress, "MAIN", "OUT", ""},
		{dce.MethodAddress, "MAIN", "IN", ""},
	} {
		if !g.hasEdge(want.kind, want.from, want.to, want.via) {
			t.Errorf("no %s edge from %s to %s via %q", want.kind, want.from, want.to, want.via)
		}
	}
	for _, e := range g.edges {
		if e.Kind == dce.Call && (e.To.Name == "SPINNER" || e.To.Name == "OUT" || e.To.Name == "IN") {
			t.Errorf("%s: a method reached through a pointer is called", e)
		}
	}
	top := res.Used(g.keyOf("MAIN"))
	for _, m := range []string{"MAIN", "HELPER", "ANOTHER", "SPINNER", "OUT", "IN"} {
		if !slices.Contains(top.Methods, m) {
			t.Errorf("method %s is not kept: %v", m, top.Methods)
		}
	}
	if slices.Contains(top.Methods, "UNUSED") {
		t.Errorf("method UNUSED is kept")
	}
}

// TestAnalysisCogspinTargetOnly: a method named only as COGSPIN's target is
// an address taken, and is kept.
func TestAnalysisCogspinTargetOnly(t *testing.T) {
	src := `PUB main()
  cogspin(NEWCOG, worker(), @stack)
PRI worker()
  repeat
VAR
  long stack[16]
`
	g, _, res := analyze(t, files{"top.spin2": src})
	if !g.hasEdge(dce.MethodAddress, "MAIN", "WORKER", "") {
		t.Fatalf("no method address edge to WORKER: %v", g.edges)
	}
	if kept, ok := res.Kept(dce.MethodNode(g.keyOf("MAIN"), "WORKER")); !ok || !kept {
		t.Errorf("WORKER kept %v, declared %v", kept, ok)
	}
	// The VAR block after WORKER is no code of WORKER's.
	for _, e := range g.edges {
		if e.From.Name == "WORKER" {
			t.Errorf("%s: WORKER names nothing", e)
		}
	}
}

// TestAnalysisSendRecvThroughPointer: SEND and RECV call through a method
// pointer, which names no method; the methods they point to are reached by
// the address taken to set them.
func TestAnalysisSendRecvThroughPointer(t *testing.T) {
	src := `OBJ
  ser : "child"
PUB main() | x
  send := @out
  recv := @ser.rx
  send("A", x)
  x := recv()
PRI out(ch)
`
	child := `PUB rx() : c
PUB tx(c)
`
	g, _, res := analyze(t, files{"top.spin2": src, "child.spin2": child})
	if !g.hasEdge(dce.MethodAddress, "MAIN", "OUT", "") || !g.hasEdge(dce.MethodAddress, "MAIN", "RX", "SER") {
		t.Fatalf("missing method address edges: %v", g.edges)
	}
	childKey := g.edges[slices.IndexFunc(g.edges, func(e dce.Edge) bool { return e.To.Name == "RX" })].To.Key
	used := res.Used(childKey)
	if !slices.Contains(used.Methods, "RX") || slices.Contains(used.Methods, "TX") {
		t.Errorf("child keeps %v, want RX and not TX", used.Methods)
	}
}

// The variables of varTop, laid out from 4: statement 0 holds A (4) and B
// (8..24); statement 1, C (24); statement 2, W (28), W2 (30), PT (32..40), PP
// (40) and TAIL (44); statement 3, SPARE (48) and PT2 (52..60).
const varTop = `{Spin2_v55}
CON
  STRUCT point(x, y)
VAR
  long a, b[4]
VAR
  long c
VAR
  word w
  word w2
  point pt
  ^point pp
  long tail
VAR
  long spare
  point pt2
PUB main()
  byname()
  address()
  fieldptr()
  indexin()
  indexpast()
  indexinside()
  indexrun(1)
  overridein()
  overrideinside()
  overridepast()
  member()
  memberpast()
  memberrun(1)
  structaddr()
  throughptr()
  structcopy()
  structfill()
  basein()
  basepast()
  baserun(1)
  bitconst()
  bitrun(1)
  beyond()
PRI byname()
  a := 1
PRI address() : x
  x := @a
PRI fieldptr() : x
  x := ^@c
PRI indexin()
  b[3] := 1
PRI indexpast()
  b[4] := 1
PRI indexinside()
  a[1] := 1
PRI indexrun(i)
  b[i] := 1
PRI overridein()
  a.byte[3] := 1
PRI overrideinside()
  w.long := 1
PRI overridepast()
  c.word[2] := 1
PRI member()
  pt.y := 1
PRI memberpast()
  pt[1].x := 1
PRI memberrun(i)
  pt[i].x := 1
PRI structaddr()
  [pp] := @pt
PRI throughptr()
  pp.x := 5
PRI structcopy()
  pt2 := pt
PRI structfill()
  pt2~
PRI basein()
  long[@a][1] := 1
PRI basepast()
  long[@b][4] := 1
PRI baserun(i)
  byte[@tail][i] := 1
PRI bitconst() : x
  x := a.[3]
PRI bitrun(i) : x
  x := a.[i]
PRI beyond()
  pt2[1].y := 1
`

// lineOf is the line of text's first line holding s, from 1.
func lineOf(text, s string) int {
	for i, l := range strings.Split(text, "\n") {
		if strings.Contains(l, s) {
			return i + 1
		}
	}
	return 0
}

// TestAnalysisVariablePaths: each access path to a variable records its use,
// and pins the variable's statement, of its reason and class, where it is
// not bounded by the variable; a constant reach past the statement joins it
// to the statements it reaches.
func TestAnalysisVariablePaths(t *testing.T) {
	g, _, _ := analyze(t, files{"top.spin2": varTop})
	type pin struct {
		to     string
		reason dce.Reason
		class  dce.Class
	}
	for _, c := range []struct {
		method, uses string
		pins         []pin
		joins        [][2]int
	}{
		{method: "BYNAME", uses: "A"},
		{method: "ADDRESS", uses: "A", pins: []pin{{"A", dce.AddressTaken, dce.RunTime}}},
		{method: "FIELDPTR", uses: "C", pins: []pin{{"C", dce.AddressTaken, dce.RunTime}}},
		{method: "INDEXIN", uses: "B"},
		{method: "INDEXPAST", uses: "B", pins: []pin{{"B", dce.ConstantIndex, dce.Crossing}}, joins: [][2]int{{0, 1}}},
		{method: "INDEXINSIDE", uses: "A", pins: []pin{{"A", dce.ConstantIndex, dce.Inside}}},
		{method: "INDEXRUN", uses: "B", pins: []pin{{"B", dce.RunTimeIndex, dce.RunTime}}},
		{method: "OVERRIDEIN", uses: "A"},
		{method: "OVERRIDEINSIDE", uses: "W", pins: []pin{{"W", dce.SizeOverride, dce.Inside}}},
		{method: "OVERRIDEPAST", uses: "C", pins: []pin{{"C", dce.SizeOverride, dce.Crossing}}, joins: [][2]int{{1, 2}}},
		{method: "MEMBER", uses: "PT"},
		{method: "MEMBERPAST", uses: "PT", pins: []pin{{"PT", dce.ConstantIndex, dce.Inside}}},
		{method: "MEMBERRUN", uses: "PT", pins: []pin{{"PT", dce.RunTimeIndex, dce.RunTime}}},
		{method: "STRUCTADDR", uses: "PP", pins: []pin{{"PT", dce.AddressTaken, dce.RunTime}}},
		{method: "THROUGHPTR", uses: "PP"},
		{method: "STRUCTCOPY", uses: "PT2"},
		{method: "STRUCTFILL", uses: "PT2"},
		{method: "BASEIN", uses: "A", pins: []pin{{"A", dce.AddressTaken, dce.Inside}}},
		{method: "BASEPAST", uses: "B", pins: []pin{{"B", dce.AddressTaken, dce.Crossing}}, joins: [][2]int{{0, 1}}},
		{method: "BASERUN", uses: "TAIL", pins: []pin{{"TAIL", dce.AddressTaken, dce.RunTime}}},
		{method: "BITCONST", uses: "A"},
		{method: "BITRUN", uses: "A", pins: []pin{{"A", dce.RunTimeIndex, dce.RunTime}}},
		{method: "BEYOND", uses: "PT2", pins: []pin{{"PT2", dce.ConstantIndex, dce.RunTime}}},
	} {
		t.Run(c.method, func(t *testing.T) {
			if !g.hasEdge(dce.VariableUse, c.method, c.uses, "") {
				t.Errorf("no use of %s", c.uses)
			}
			var got []pin
			line := 0
			for _, p := range g.pinsFrom(c.method) {
				got = append(got, pin{p.To.Name, p.Reason, p.Class})
				line = p.At.Line
				if p.At.File != "top.spin2" {
					t.Errorf("pin at file %q", p.At.File)
				}
			}
			if !slices.Equal(got, c.pins) {
				t.Errorf("pins %v, want %v", got, c.pins)
			}
			if len(got) > 0 {
				body := lineOf(varTop, "PRI "+strings.ToLower(c.method)+"(") + 1
				if line != body {
					t.Errorf("pin at line %d, want %d", line, body)
				}
				if joins := g.joinsAt(line); !slices.Equal(joins, c.joins) {
					t.Errorf("joins %v, want %v", joins, c.joins)
				}
			}
		})
	}
}

// TestAnalysisDeclaresTheLayout: each VAR block is a statement, and each
// variable is declared with its statement and its place in source order; the
// top object's first PUB is the root.
func TestAnalysisDeclaresTheLayout(t *testing.T) {
	g, _, res := analyze(t, files{"top.spin2": varTop})
	key := g.keyOf("MAIN")
	for _, n := range []dce.Node{
		dce.VarStatementNode(key, 3), dce.VariableNode(key, "PT2"), dce.MethodNode(key, "MAIN"),
	} {
		if _, ok := res.Kept(n); !ok {
			t.Errorf("%s not declared", n)
		}
	}
	if kept, _ := res.Kept(dce.MethodNode(key, "MAIN")); !kept {
		t.Errorf("the root is not kept")
	}
}

// TestAnalysisDollarOutsideDat: a $ read outside a DAT block, here in a VAR
// block's count, is recorded with its place; one in a DAT block, or in a
// method's inline PASM, is not.
func TestAnalysisDollarOutsideDat(t *testing.T) {
	src := `PUB main() : x
  org
    mov x, #$
  end
VAR
  long buf[$ + 1]
DAT
  long $
`
	_, a, _ := analyze(t, files{"top.spin2": src})
	if len(a.Dollars) != 1 || a.Dollars[0].At != (dce.Pos{File: "top.spin2", Line: 6}) {
		t.Errorf("dollars %v, want one at top.spin2:6", a.Dollars)
	}
}

// TestAnalysisChangesNoByte: a compile that records makes the image a
// compile that does not makes.
func TestAnalysisChangesNoByte(t *testing.T) {
	fs := files{"top.spin2": varTop}
	plain := mustCompile(t, fs, "top.spin2")
	g := &capture{Graph: &dce.Graph{}}
	recorded := mustCompile(t, fs, "top.spin2", func(o *compile.Options) { o.Analysis = &compile.Analysis{Graph: g} })
	if !bytes.Equal(plain.Image, recorded.Image) {
		t.Errorf("the image differs when the compile records")
	}
	if len(g.edges) == 0 {
		t.Errorf("nothing recorded")
	}
}
