package compile_test

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// capture is a graph that keeps every edge, pin, join and DAT region
// recorded into it, for the tests to read, and records them into the graph it
// wraps.
type capture struct {
	*dce.Graph
	edges   []dce.Edge
	pins    []dce.Pin
	joins   []dce.Join
	regions map[dce.Node]dce.Span
}

func (c *capture) AddEdge(e dce.Edge) { c.edges = append(c.edges, e); c.Graph.AddEdge(e) }
func (c *capture) AddPin(p dce.Pin)   { c.pins = append(c.pins, p); c.Graph.AddPin(p) }
func (c *capture) AddJoin(j dce.Join) { c.joins = append(c.joins, j); c.Graph.AddJoin(j) }

func (c *capture) DeclareDatRegion(key dce.Key, ordinal int, at dce.Span) {
	if c.regions == nil {
		c.regions = make(map[dce.Node]dce.Span)
	}
	c.regions[dce.DatRegionNode(key, ordinal)] = at
	c.Graph.DeclareDatRegion(key, ordinal, at)
}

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

// topKey is the key of the object of MAIN, the top object's root, which made
// an edge or a pin.
func (c *capture) topKey() dce.Key {
	for _, e := range c.edges {
		if e.From.Name == "MAIN" {
			return e.From.Key
		}
	}
	for _, p := range c.pins {
		if p.From.Name == "MAIN" {
			return p.From.Key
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
	top := res.Used(g.topKey())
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
	if kept, ok := res.Kept(dce.MethodNode(g.topKey(), "WORKER")); !ok || !kept {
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
  fillwithin()
  fillpast()
  fillrun(1)
  moveover()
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
PRI fillwithin()
  longfill(@b, 0, 4)
PRI fillpast()
  longfill(@b, 0, 5)
PRI fillrun(n)
  longfill(@b, 0, n)
PRI moveover()
  longmove(@b, @c, 5)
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
		{method: "FILLWITHIN", uses: "B", pins: []pin{{"B", dce.AddressTaken, dce.Inside}}},
		{method: "FILLPAST", uses: "B", pins: []pin{{"B", dce.AddressTaken, dce.Crossing}}, joins: [][2]int{{0, 1}}},
		{method: "FILLRUN", uses: "B", pins: []pin{{"B", dce.AddressTaken, dce.RunTime}}},
		{method: "MOVEOVER", uses: "B", pins: []pin{{"B", dce.AddressTaken, dce.Crossing}, {"C", dce.AddressTaken, dce.Crossing}},
			joins: [][2]int{{0, 1}, {1, 2}}},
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
	key := g.topKey()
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

// TestAnalysisAlignedLongs: a long variable at a multiple of four below 64 is
// set up with one byte, and anywhere else with more, so the analysis records the
// accesses that depend on it, and marking keeps the variable whose removal would
// move such a long off its alignment. A long that is indexed, or is at an
// offset the short form does not reach, depends on nothing.
func TestAnalysisAlignedLongs(t *testing.T) {
	const uses = "  one := 1\n  b := one + 1\n  b := b + b\n  b := b + b\n  b := b + b\n  b := b + b\n"
	const aligned = "VAR\n  byte one\n  byte pad[7]\n  long b\nPUB main()\n" + uses
	const moved = "VAR\n  byte one\n  long b\nPUB main()\n" + uses
	short, long := len(mustCompile(t, files{"top.spin2": aligned}, "top.spin2").Object()), len(mustCompile(t, files{"top.spin2": moved}, "top.spin2").Object())
	if short >= long {
		t.Errorf("a long at offset 12 makes an object of %d bytes, and one at offset 5 %d: the aligned one is not shorter", short, long)
	}
	for _, c := range []struct {
		name, src string
		keepsPad  bool
	}{
		{"aligned long", aligned, true},
		{"indexed long", "VAR\n  byte one\n  byte pad[7]\n  long b[2]\nPUB main()\n  one := 1\n  b[1] := one\n", false},
		{"long past the limit", "VAR\n  byte one\n  byte pad[7]\n  long big[16]\n  long b\nPUB main()\n  one := 1\n  b := one\n  big[0] := one\n", false},
		{"unused long", "VAR\n  byte one\n  byte pad[7]\n  long b\nPUB main()\n  one := 1\n", false},
		{"long through a byte", "VAR\n  byte one\n  byte pad[7]\n  long b\nPUB main()\n  one := 1\n  b.byte := one\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _, res := analyze(t, files{"top.spin2": c.src})
			if kept, ok := res.Kept(dce.VariableNode(g.topKey(), "PAD")); !ok || kept != c.keepsPad {
				t.Errorf("PAD kept = %v (declared %v), want %v", kept, ok, c.keepsPad)
			}
		})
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
// compile that does not makes, with and without DEBUG.
func TestAnalysisChangesNoByte(t *testing.T) {
	sources := map[string]string{"variables": varTop, "DAT regions": datShapes}
	for _, c := range datPathCases {
		sources[c.name] = "{Spin2_v55}\n" + c.src
	}
	for name, src := range sources {
		for _, debug := range []bool{false, true} {
			t.Run(name+"/debug="+strconv.FormatBool(debug), func(t *testing.T) {
				fs := files{"top.spin2": src}
				set := func(o *compile.Options) { o.Debug = debug }
				plain := mustCompile(t, fs, "top.spin2", set)
				g := &capture{Graph: &dce.Graph{}}
				recorded := mustCompile(t, fs, "top.spin2", set, func(o *compile.Options) {
					o.Analysis = &compile.Analysis{Graph: g}
				})
				if !bytes.Equal(plain.Image, recorded.Image) {
					t.Errorf("the image differs when the compile records")
				}
				if len(g.edges)+len(g.pins) == 0 {
					t.Errorf("nothing recorded")
				}
			})
		}
	}
}

// short names a node as the DAT tests do: a method by its name, a region as
// R and its ordinal.
func short(n dce.Node) string {
	if n.Kind == dce.DatRegion {
		return "R" + strconv.Itoa(n.Ordinal)
	}
	return n.Name
}

func edgeOf(k dce.EdgeKind, from, to string) string { return k.String() + " " + from + "->" + to }

func pinOf(r dce.Reason, c dce.Class, from, to string) string {
	return r.String() + ", " + c.String() + " " + from + "->" + to
}

func joinOf(r dce.Reason, a, b string) string { return r.String() + " " + a + "-" + b }

// datRecords are the records of c that reach a DAT region, each once, in
// order: the edges, the pins and the joins of regions.
func (c *capture) datRecords() (edges, pins, joins []string) {
	for _, e := range c.edges {
		if e.To.Kind == dce.DatRegion {
			edges = append(edges, edgeOf(e.Kind, short(e.From), short(e.To)))
		}
	}
	for _, p := range c.pins {
		if p.To.Kind == dce.DatRegion {
			pins = append(pins, pinOf(p.Reason, p.Class, short(p.From), short(p.To)))
		}
	}
	for _, j := range c.joins {
		if j.A.Kind == dce.DatRegion {
			joins = append(joins, joinOf(j.Reason, short(j.A), short(j.B)))
		}
	}
	return sortedSet(edges), sortedSet(pins), sortedSet(joins)
}

func sortedSet(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}

// sameSet reports whether got and want hold the same records, either being
// nil for none.
func sameSet(got, want []string) bool {
	return len(got) == 0 && len(want) == 0 || slices.Equal(got, sortedSet(slices.Clone(want)))
}

// datShapes has a region of each shape: data only (R0, R4, R6), a chunk
// header REGEXEC loads (R1) with the cog code after it (R2), cog code (R3,
// R7) and hub code (R5). R4 follows cog code without an ORG and R6 hub code,
// and R5 begins with ORGH, so each is joined to the region before it.
const datShapes = `{Spin2_v55}
PUB main() | v
  v := table
  regexec(@chunk)
  coginit(COGEXEC_NEW, @entry, 0)
  coginit(HUBEXEC_NEW, @hubgo, 0)
DAT
table   long    1, 2, 3
DAT
chunk   word    start, finish - start - 1
        org     $100
start   mov     pr0, #1
        ret
finish
DAT
        org
entry   mov     count, #1
        jmp     #entry
count   long    0
DAT
tail    long    7
DAT
        orgh
hubgo   jmp     #hubgo
DAT
after   long    9
DAT
        org
unused  jmp     #unused
`

// TestAnalysisDatRegionShapes: the DAT blocks are partitioned at each DAT
// statement and each ORG and ORGH but the one that opens a statement; a
// region code can run into is joined to the one before it; and the mark keeps
// what the edges and joins reach and removes the rest.
func TestAnalysisDatRegionShapes(t *testing.T) {
	g, _, res := analyze(t, files{"top.spin2": datShapes})
	key := g.topKey()
	// Each region runs from its DAT, or its ORG or ORGH, line to its last.
	wantSpans := [][2]int{{7, 8}, {9, 10}, {11, 14}, {15, 19}, {20, 21}, {22, 24}, {25, 26}, {27, 29}}
	if len(g.regions) != len(wantSpans) {
		t.Fatalf("%d regions declared, want %d", len(g.regions), len(wantSpans))
	}
	for i, w := range wantSpans {
		want := dce.Span{File: "top.spin2", Line: w[0], End: w[1]}
		if got := g.regions[dce.DatRegionNode(key, i)]; got != want {
			t.Errorf("R%d at %v, want %v", i, got, want)
		}
	}
	edges, pins, joins := g.datRecords()
	wantEdges := []string{
		edgeOf(dce.LabelUse, "MAIN", "R0"),
		edgeOf(dce.CogLaunch, "MAIN", "R1"), edgeOf(dce.OperandUse, "R1", "R2"),
		edgeOf(dce.CogLaunch, "MAIN", "R3"), edgeOf(dce.OperandUse, "R3", "R3"),
		edgeOf(dce.CogLaunch, "MAIN", "R5"), edgeOf(dce.OperandUse, "R5", "R5"),
		edgeOf(dce.OperandUse, "R7", "R7"),
	}
	if !sameSet(edges, wantEdges) {
		t.Errorf("edges %q, want %q", edges, sortedSet(wantEdges))
	}
	if len(pins) != 0 {
		t.Errorf("pins %q, want none", pins)
	}
	wantJoins := []string{
		joinOf(dce.RunOn, "R3", "R4"), joinOf(dce.RunOn, "R4", "R5"), joinOf(dce.RunOn, "R5", "R6"),
	}
	if !sameSet(joins, wantJoins) {
		t.Errorf("joins %q, want %q", joins, wantJoins)
	}
	for i := range len(wantSpans) {
		kept, ok := res.Kept(dce.DatRegionNode(key, i))
		if !ok || kept != (i != 7) {
			t.Errorf("R%d kept %v (declared %v)", i, kept, ok)
		}
	}
}

// datPathCase is a program and the records its code makes that reach a DAT
// region, R and the ordinal naming a region.
type datPathCase struct {
	name               string
	src                string
	debug              bool
	edges, pins, joins []string
}

var datPathCases = []datPathCase{
	{name: "Spin name", src: `PUB main() | v
  v := tbl
DAT
tbl     long    1
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")}},
	{name: "Spin @label", src: `PUB main() | v
  v := @tbl
DAT
tbl     long    1
`, pins: []string{pinOf(dce.AddressTaken, dce.RunTime, "MAIN", "R0")}},
	{name: "Spin ^@label", src: `PUB main() | v
  v := ^@tbl
DAT
tbl     long    1
`, pins: []string{pinOf(dce.AddressTaken, dce.RunTime, "MAIN", "R0")}},
	{name: "Spin run-time index", src: `PUB main(i) | v
  v := tbl[i]
DAT
tbl     long    1, 2
`, pins: []string{pinOf(dce.RunTimeIndex, dce.RunTime, "MAIN", "R0")}},
	{name: "Spin constant index inside", src: `PUB main() | v
  v := tbl[1]
DAT
tbl     long    1, 2
DAT
nxt     long    3
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")}},
	{name: "Spin constant index past", src: `PUB main() | v
  v := tbl[2]
DAT
tbl     long    1, 2
DAT
nxt     long    3
`, pins: []string{pinOf(dce.ConstantIndex, dce.Crossing, "MAIN", "R0")},
		joins: []string{joinOf(dce.ConstantCrossing, "R0", "R1")}},
	{name: "Spin constant index outside", src: `PUB main() | v
  v := tbl[5]
DAT
tbl     long    1, 2
`, pins: []string{pinOf(dce.ConstantIndex, dce.RunTime, "MAIN", "R0")}},
	{name: "Spin size override past", src: `PUB main() | v
  v := tbl.long
DAT
tbl     word    1
DAT
nxt     word    2
`, pins: []string{pinOf(dce.SizeOverride, dce.Crossing, "MAIN", "R0")},
		joins: []string{joinOf(dce.ConstantCrossing, "R0", "R1")}},
	{name: "Spin base constant", src: `PUB main() | v
  v := long[@tbl][1]
DAT
tbl     long    1, 2
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")},
		pins: []string{pinOf(dce.AddressTaken, dce.Inside, "MAIN", "R0")}},
	{name: "Spin base run-time", src: `PUB main(i) | v
  v := long[@tbl][i]
DAT
tbl     long    1, 2
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")},
		pins: []string{pinOf(dce.AddressTaken, dce.RunTime, "MAIN", "R0")}},
	{name: "Spin DAT structure", src: `CON
  STRUCT point(x, y)
PUB main(i) | v
  pt.y := 1
  v := @pt
  pt[i].x := 2
DAT
pt      point
        long    0, 0
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")}, pins: []string{
		pinOf(dce.AddressTaken, dce.RunTime, "MAIN", "R0"), pinOf(dce.RunTimeIndex, dce.RunTime, "MAIN", "R0"),
	}},
	{name: "Spin COGINIT", src: `PUB main()
  coginit(COGEXEC_NEW, @entry, 0)
DAT
        org
entry   jmp     #entry
`, edges: []string{edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R0")}},
	{name: "Spin COGINIT entry not alone", src: `PUB main()
  coginit(COGEXEC_NEW, @entry + 4, 0)
DAT
        org
entry   jmp     #entry
`, edges: []string{edgeOf(dce.OperandUse, "R0", "R0")},
		pins: []string{pinOf(dce.AddressTaken, dce.RunTime, "MAIN", "R0")}},
	{name: "Spin REGLOAD and CALL", src: `PUB main()
  regload(@chunk)
  call(#start)
DAT
chunk   word    start, finish - start - 1
        org     $100
start   mov     pr0, #1
        ret
finish
`, edges: []string{
		edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R1"), edgeOf(dce.LabelUse, "MAIN", "R1"),
	}},
	{name: "Spin REGEXEC", src: `PUB main()
  regexec(@chunk)
DAT
chunk   word    start, finish - start - 1
        org     $100
start   ret
finish
`, edges: []string{edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R1")}},
	{name: "Spin REG", src: `PUB main() | v
  v := reg[slot]
DAT
        org
slot    long    0
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")}},
	{name: "PASM cog operands and branches", src: `PUB main()
  coginit(COGEXEC_NEW, @entry, 0)
DAT
        org
entry   mov     x, #5
.loop   djnz    x, #.loop
        jmp     #far
x       long    0
DAT
        org
far     callpa  #1, #near
near    jmp     #far
`, edges: []string{
		edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R0"),
		edgeOf(dce.OperandUse, "R0", "R1"), edgeOf(dce.OperandUse, "R1", "R1"),
	}},
	{name: "PASM hub branches", src: `PUB main()
  coginit(HUBEXEC_NEW, @go, 0)
DAT
        orgh
go      call    #helper
        djnz    pa, #go
        jmp     #\helper
DAT
        orgh
helper  ret
`, edges: []string{
		edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R0"), edgeOf(dce.OperandUse, "R0", "R1"),
	}, joins: []string{joinOf(dce.RunOn, "R0", "R1")}},
	{name: "PASM hub addresses", src: `PUB main()
  coginit(HUBEXEC_NEW, @go, 0)
DAT
        orgh
go      loc     ptra, #tbl
        rdlong  pa, ##tbl2
        jmp     #go
DAT
tbl     long    1
DAT
tbl2    long    2
`, edges: []string{edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R0")},
		pins: []string{
			pinOf(dce.HubAddress, dce.RunTime, "R0", "R1"), pinOf(dce.HubAddress, dce.RunTime, "R0", "R2"),
		}, joins: []string{joinOf(dce.RunOn, "R0", "R1")}},
	{name: "PASM @label", src: `PUB main()
  coginit(COGEXEC_NEW, @entry, 0)
DAT
tbl     long    1
DAT
        org
entry   mov     pa, ##@tbl
        jmp     #entry
`, edges: []string{edgeOf(dce.CogLaunch, "MAIN", "R1"), edgeOf(dce.OperandUse, "R1", "R1")},
		pins: []string{pinOf(dce.HubAddress, dce.RunTime, "R1", "R0")}},
	{name: "PASM COGINIT", src: `PUB main()
  coginit(COGEXEC_NEW, @boot, 0)
DAT
        org
boot    coginit #COGEXEC_NEW, ##@worker
        jmp     #boot
DAT
        org
worker  jmp     #worker
`, edges: []string{
		edgeOf(dce.CogLaunch, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R0"),
		edgeOf(dce.CogLaunch, "R0", "R1"), edgeOf(dce.OperandUse, "R1", "R1"),
	}},
	{name: "data directives", src: `PUB main() | v
  v := ptrs
DAT
ptrs    long    @a, @b, entry
DAT
a       byte    "x", 0
DAT
b       byte    "y", 0
DAT
        org
entry   jmp     #entry
`, edges: []string{
		edgeOf(dce.LabelUse, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R3"), edgeOf(dce.OperandUse, "R3", "R3"),
	}, pins: []string{
		pinOf(dce.HubAddress, dce.RunTime, "R0", "R1"), pinOf(dce.HubAddress, dce.RunTime, "R0", "R2"),
	}},
	{name: "inline block", src: `PUB main() | v
  org
        mov     v, #entry
        mov     v, ##@tbl
  end
DAT
        org
entry   jmp     #entry
DAT
tbl     long    1
`, edges: []string{edgeOf(dce.OperandUse, "MAIN", "R0"), edgeOf(dce.OperandUse, "R0", "R0")},
		pins:  []string{pinOf(dce.HubAddress, dce.RunTime, "MAIN", "R1")},
		joins: []string{joinOf(dce.RunOn, "R0", "R1")}},
	{name: "Spin @@ and a table of offsets", src: `PUB main(i) | v
  v := @@ptrs[i]
DAT
ptrs    word    @tbl
DAT
tbl     long    1
`, pins: []string{
		pinOf(dce.RunTimeIndex, dce.RunTime, "MAIN", "R0"), pinOf(dce.HubAddress, dce.RunTime, "R0", "R1"),
	}},
	{name: "Spin bitfields", src: `PUB main(i) | v
  v := tbl.[3]
  v := tbl2.[i]
DAT
tbl     long    1
DAT
tbl2    long    2
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")},
		pins: []string{pinOf(dce.RunTimeIndex, dce.RunTime, "MAIN", "R1")}},
	{name: "Spin SIZEOF of a DAT structure", src: `CON
  STRUCT point(x, y)
PUB main() | v
  v := sizeof(pt)
DAT
pt      point
        long    0, 0
`, edges: []string{edgeOf(dce.LabelUse, "MAIN", "R0")}},
	{name: "DEBUG", src: datDebug, edges: []string{
		edgeOf(dce.CogLaunch, "MAIN", "R1"), edgeOf(dce.OperandUse, "R1", "R1"),
	}},
	{name: "DEBUG built", src: datDebug, debug: true, edges: datDebugEdges},
}

// datDebug names a label in a method's DEBUG and in a DAT DEBUG. A build
// without DEBUG compiles the method's to nothing, so that names no label.
const datDebug = `PUB main()
  debug(udec(tbl))
  coginit(COGEXEC_NEW, @entry, 0)
DAT
tbl     long    1
DAT
        org
entry   debug(uhex(x))
        jmp     #entry
x       long    0
`

var datDebugEdges = []string{
	edgeOf(dce.LabelUse, "MAIN", "R0"), edgeOf(dce.CogLaunch, "MAIN", "R1"), edgeOf(dce.OperandUse, "R1", "R1"),
}

// TestAnalysisDatPaths: each path by which code reaches a DAT label records
// its edge, or pins the label's region with its reason and class, and a
// constant reach past the region joins it to the regions it reaches. Spin
// reaches a label by name, @, ^@, an index, a size override, a [@label]
// base, a structure path, a cog launch's @entry, #label and REG[label];
// PASM2 by a cog address, a hub address a branch goes to, any other hub
// address, and COGINIT's; data directives by @label and by name; an inline
// block's PASM2 is its method's; and a DEBUG names what it lists when the build
// compiles it.
func TestAnalysisDatPaths(t *testing.T) {
	for _, c := range datPathCases {
		t.Run(c.name, func(t *testing.T) {
			g := &capture{Graph: &dce.Graph{}}
			mustCompile(t, files{"top.spin2": "{Spin2_v55}\n" + c.src}, "top.spin2", func(o *compile.Options) {
				o.Analysis, o.Debug = &compile.Analysis{Graph: g}, c.debug
			})
			if _, err := g.Mark(); err != nil {
				t.Fatalf("mark: %v", err)
			}
			edges, pins, joins := g.datRecords()
			if !sameSet(edges, c.edges) {
				t.Errorf("edges %q, want %q", edges, sortedSet(slices.Clone(c.edges)))
			}
			if !sameSet(pins, c.pins) {
				t.Errorf("pins %q, want %q", pins, sortedSet(slices.Clone(c.pins)))
			}
			if !sameSet(joins, c.joins) {
				t.Errorf("joins %q, want %q", joins, c.joins)
			}
			for _, p := range g.pins {
				if p.At.File != "top.spin2" || p.At.Line < 2 {
					t.Errorf("pin %v at %v", p.Reason, p.At)
				}
			}
		})
	}
}

// TestAnalysisDatLabelInAnotherRegion: a region whose label only another
// region's PASM2 names is kept through that region; a region nothing names is
// removed.
func TestAnalysisDatLabelInAnotherRegion(t *testing.T) {
	src := `{Spin2_v55}
PUB main()
  coginit(COGEXEC_NEW, @entry, 0)
DAT
        org
entry   jmp     #far
DAT
        org
far     jmp     #far
DAT
        org
lone    jmp     #lone
`
	g, _, res := analyze(t, files{"top.spin2": src})
	key := g.topKey()
	for i, want := range []bool{true, true, false} {
		if kept, _ := res.Kept(dce.DatRegionNode(key, i)); kept != want {
			t.Errorf("R%d kept %v, want %v", i, kept, want)
		}
	}
	if !slices.ContainsFunc(g.edges, func(e dce.Edge) bool {
		return e.Kind == dce.OperandUse && e.From == dce.DatRegionNode(key, 0) && e.To == dce.DatRegionNode(key, 1)
	}) {
		t.Errorf("no operand use from R0 to R1: %v", g.edges)
	}
}

// TestAnalysisDatRunOnJoined: a region after cog code that begins without an
// ORG is kept with the code, though nothing names it, and the report lists
// it as kept by the join; a region that begins with ORG is not joined.
func TestAnalysisDatRunOnJoined(t *testing.T) {
	src := `{Spin2_v55}
PUB main()
  coginit(COGEXEC_NEW, @entry, 0)
DAT
        org
entry   jmp     #entry
DAT
spare   long    0
DAT
        org
lone    jmp     #lone
`
	g, _, res := analyze(t, files{"top.spin2": src})
	key := g.topKey()
	for i, want := range []bool{true, true, false} {
		if kept, _ := res.Kept(dce.DatRegionNode(key, i)); kept != want {
			t.Errorf("R%d kept %v, want %v", i, kept, want)
		}
	}
	kept := res.Report().Kept
	i := slices.IndexFunc(kept, func(k dce.KeptItem) bool { return k.Node == dce.DatRegionNode(key, 1) })
	want := []dce.Cause{{Reason: dce.RunOn, At: dce.Pos{File: "top.spin2", Line: lineOf(src, "spare") - 1}}}
	if i < 0 || !slices.Equal(kept[i].By, want) {
		t.Errorf("report keeps %v, want R1 by %v", kept, want)
	}
}

// TestAnalysisDatRunTimeIndexPinned: a DAT table a method walks by a run-time
// index pins the table's region, which is kept; a region nothing names is
// removed.
func TestAnalysisDatRunTimeIndexPinned(t *testing.T) {
	src := `{Spin2_v55}
PUB main(i) : v
  v := table[i]
DAT
table   long    1, 2, 3
DAT
spare   long    4
`
	g, _, res := analyze(t, files{"top.spin2": src})
	key := g.topKey()
	want := dce.Pin{
		From: dce.MethodNode(key, "MAIN"), To: dce.DatRegionNode(key, 0), Reason: dce.RunTimeIndex, Class: dce.RunTime,
		At: dce.Pos{File: "top.spin2", Line: 3},
	}
	if !slices.Contains(g.pins, want) {
		t.Errorf("pins %v, want %v", g.pins, want)
	}
	for i, want := range []bool{true, false} {
		if kept, _ := res.Kept(dce.DatRegionNode(key, i)); kept != want {
			t.Errorf("R%d kept %v, want %v", i, kept, want)
		}
	}
}
