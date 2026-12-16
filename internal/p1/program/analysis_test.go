package program

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
)

// captured is a dce.Graph that keeps what was recorded, for the tests to
// read: the declarations of variables, the instances, the roots, and every
// edge, pin and join.
type captured struct {
	*dce.Graph
	vars      map[string][2]int // a variable's statement and place
	instances map[string]capturedInstance
	methods   map[dce.Node]dce.Span
	regions   map[int]dce.Span
	stmts     int
	roots     []dce.Node
	edges     []dce.Edge
	pins      []dce.Pin
	joins     []dce.Join
}

type capturedInstance struct {
	child dce.Key
	count int
}

func newCaptured() *captured {
	return &captured{
		Graph:     &dce.Graph{},
		vars:      make(map[string][2]int),
		instances: make(map[string]capturedInstance),
		methods:   make(map[dce.Node]dce.Span),
		regions:   make(map[int]dce.Span),
	}
}

func (c *captured) DeclareMethod(key dce.Key, name string, at dce.Span) {
	c.methods[dce.MethodNode(key, name)] = at
	c.Graph.DeclareMethod(key, name, at)
}

func (c *captured) DeclareInstance(key dce.Key, name string, child dce.Key, count int, at dce.Span) {
	c.instances[name] = capturedInstance{child: child, count: count}
	c.Graph.DeclareInstance(key, name, child, count, at)
}

func (c *captured) DeclareVarStatement(key dce.Key, ordinal int, at dce.Span) {
	c.stmts = max(c.stmts, ordinal+1)
	c.Graph.DeclareVarStatement(key, ordinal, at)
}

func (c *captured) DeclareVariable(key dce.Key, name string, statement, place int, at dce.Span) {
	c.vars[name] = [2]int{statement, place}
	c.Graph.DeclareVariable(key, name, statement, place, at)
}

func (c *captured) DeclareDatRegion(key dce.Key, ordinal int, at dce.Span) {
	c.regions[ordinal] = at
	c.Graph.DeclareDatRegion(key, ordinal, at)
}

func (c *captured) SetRoot(n dce.Node) { c.roots = append(c.roots, n); c.Graph.SetRoot(n) }
func (c *captured) AddEdge(e dce.Edge) { c.edges = append(c.edges, e); c.Graph.AddEdge(e) }
func (c *captured) AddPin(p dce.Pin)   { c.pins = append(c.pins, p); c.Graph.AddPin(p) }
func (c *captured) AddJoin(j dce.Join) { c.joins = append(c.joins, j); c.Graph.AddJoin(j) }

// label names a node for a test: a method, instance or variable by its name,
// a VAR statement as "stmt N" and a DAT region as "region N".
func label(n dce.Node) string {
	switch n.Kind {
	case dce.VarStatement:
		return fmt.Sprintf("stmt %d", n.Ordinal)
	case dce.DatRegion:
		return fmt.Sprintf("region %d", n.Ordinal)
	}
	return n.Name
}

// edgesOf are the edges of kind, each "from -> to".
func (c *captured) edgesOf(kind dce.EdgeKind) []string {
	var out []string
	for _, e := range c.edges {
		if e.Kind == kind {
			out = append(out, label(e.From)+" -> "+label(e.To))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// reasons and classes name a pin's reason and class for a test.
var (
	reasons = map[dce.Reason]string{
		dce.AddressTaken: "address taken", dce.RunTimeIndex: "run-time index", dce.ConstantIndex: "constant index",
		dce.SizeOverride: "size override", dce.HubAddress: "hub address", dce.Unclassed: "unclassed",
	}
	classes = map[dce.Class]string{dce.Inside: "inside", dce.Crossing: "crossing", dce.RunTime: "run-time"}
)

// pinsAt are the pins recorded at line n of top.spin, each "from -> to:
// reason/class".
func (c *captured) pinsAt(n int) []string {
	var out []string
	for _, p := range c.pins {
		if p.At.File == "top.spin" && p.At.Line == n {
			out = append(out, fmt.Sprintf("%s -> %s: %s/%s", label(p.From), label(p.To), reasons[p.Reason], classes[p.Class]))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// joinsAt are the joins recorded at line n of top.spin, each "a+b: reason".
func (c *captured) joinsAt(n int) []string {
	var out []string
	for _, j := range c.joins {
		if j.At.File == "top.spin" && j.At.Line == n {
			out = append(out, fmt.Sprintf("%s+%s: %s", label(j.A), label(j.B), j.Reason))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// allJoins are every join recorded, each "a+b: reason".
func (c *captured) allJoins() []string {
	var out []string
	for _, j := range c.joins {
		out = append(out, fmt.Sprintf("%s+%s: %s", label(j.A), label(j.B), j.Reason))
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// analyze compiles files, whose top is top.spin, recording into a captured
// graph, checks that the image is the one a compile that records nothing
// makes, and that the records mark with no internal error.
func analyze(t *testing.T, files map[string]string) *captured {
	t.Helper()
	dir := writeFiles(t, files)
	plain, err := compileIn(dir, "top.spin", Config{ReloadParents: true})
	if err != nil {
		t.Fatal(err)
	}
	c := newCaptured()
	res, err := compileIn(dir, "top.spin", Config{ReloadParents: true, Analysis: &compile.Analysis{Graph: c}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Image, plain.Image) {
		t.Fatal("recording changed the image")
	}
	if _, err := c.Mark(); err != nil {
		var internal *dce.InternalError
		if errors.As(err, &internal) {
			t.Fatalf("internal error: %v", err)
		}
		t.Fatalf("mark: %v", err)
	}
	return c
}

// lineOf is the line of text that holds marker, from 1.
func lineOf(t *testing.T, text, marker string) int {
	t.Helper()
	for i, l := range strings.Split(text, "\n") {
		if strings.Contains(l, marker) {
			return i + 1
		}
	}
	t.Fatalf("no line holds %q", marker)
	return 0
}

func equal(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", what, got, want)
	}
}

// Calls of the object's own methods, of a child's PUB, of one of an array of
// children, and a COGNEW of a method are edges; a child call names its OBJ
// symbol, whose instance is declared with the child's key and count. The
// program's root is the top object's first PUB.
func TestAnalysisCalls(t *testing.T) {
	top := `OBJ
  kid     : "kid"
  kids[2] : "kid"
VAR
  long stack[16]
PUB main
  helper
  kid.go
  kids[1].go
  cognew(helper, @stack)
PRI helper
`
	c := analyze(t, map[string]string{"top.spin": top, "kid.spin": "PUB go\n"})
	equal(t, "calls", c.edgesOf(dce.Call), []string{"MAIN -> HELPER"})
	equal(t, "child calls", c.edgesOf(dce.ChildCall), []string{"MAIN -> GO"})
	equal(t, "indexed child calls", c.edgesOf(dce.IndexedChildCall), []string{"MAIN -> GO"})
	equal(t, "method addresses", c.edgesOf(dce.MethodAddress), []string{"MAIN -> HELPER"})
	if len(c.roots) == 0 || c.roots[0].Name != "MAIN" {
		t.Errorf("roots %v, want MAIN", c.roots)
	}
	var kid dce.Key
	for n := range c.methods {
		if n.Name == "GO" {
			kid = n.Key
		}
	}
	for _, e := range c.edges {
		switch e.Kind {
		case dce.ChildCall:
			if e.Via != "KID" || e.To.Key != kid {
				t.Errorf("child call %+v: want via KID to the child's key", e)
			}
		case dce.IndexedChildCall:
			if e.Via != "KIDS" || e.To.Key != kid {
				t.Errorf("indexed child call %+v: want via KIDS to the child's key", e)
			}
		}
	}
	if got, want := c.instances["KID"], (capturedInstance{child: kid, count: 1}); got != want {
		t.Errorf("instance KID %+v, want %+v", got, want)
	}
	if got, want := c.instances["KIDS"], (capturedInstance{child: kid, count: 2}); got != want {
		t.Errorf("instance KIDS %+v, want %+v", got, want)
	}
}

// varTop declares four VAR statements, laid out longs first, then words,
// then bytes: A (stmt 0), C (stmt 1), D (stmt 2), P and Q (stmt 3) at bytes
// 0, 4, 8, 12 and 16, W (stmt 1) at 20 and B (stmt 0) at 22.
const varTop = `VAR
  long a
  byte b
VAR
  word w
  long c
VAR
  long d
VAR
  long p, q
PUB main | i, x
  x := a                ' by name
  x := a[2]             ' constant index crossing
  x := w.byte[2]        ' size override walking from the words into the bytes
  x := d.byte[3]        ' size override inside
  x := p[1]             ' constant index inside the statement
  x := d[10]            ' past the whole layout
  x := a[i]             ' run-time index
  x := @a               ' plain address
  x := @a[2]            ' address at a constant index
  x := long[@a][1]      ' base, constant index
  x := byte[@d]         ' base, no index
  x := long[@a][i]      ' base, run-time index
  bytefill(@d, 0, 4)    ' fill within a statement
  longfill(@a, 0, 3)    ' fill over three statements
  longfill(@a, 0, i)    ' fill, run-time count
  longmove(@p, @a, 1)   ' move within two statements
`

// Each variable is declared with the VAR statement that declares it, at its
// place in P1's layout: the longs, then the words, then the bytes.
func TestAnalysisVariablesTaggedWithStatement(t *testing.T) {
	c := analyze(t, map[string]string{"top.spin": varTop})
	want := map[string][2]int{"A": {0, 0}, "C": {1, 1}, "D": {2, 2}, "P": {3, 3}, "Q": {3, 4}, "W": {1, 5}, "B": {0, 6}}
	for name, w := range want {
		if got := c.vars[name]; got != w {
			t.Errorf("%s: statement and place %v, want %v", name, got, w)
		}
	}
	if c.stmts != 4 {
		t.Errorf("%d statements, want 4", c.stmts)
	}
}

// Every access path to a variable records its use and what it pins.
func TestAnalysisVariableAccess(t *testing.T) {
	c := analyze(t, map[string]string{"top.spin": varTop})
	equal(t, "uses", c.edgesOf(dce.VariableUse),
		[]string{"MAIN -> A", "MAIN -> D", "MAIN -> P", "MAIN -> W"})
	at := func(marker string) int { return lineOf(t, varTop, marker) }
	for _, tc := range []struct {
		marker string
		pins   []string
		joins  []string
	}{
		{"by name", nil, nil},
		{"constant index crossing", []string{"MAIN -> A: constant index/crossing"},
			[]string{"stmt 0+stmt 1: constant length crosses", "stmt 1+stmt 2: constant length crosses"}},
		{"from the words into the bytes", []string{"MAIN -> W: size override/crossing"},
			[]string{"stmt 0+stmt 1: constant length crosses"}},
		{"size override inside", nil, nil},
		{"inside the statement", []string{"MAIN -> P: constant index/inside"}, nil},
		{"past the whole layout", []string{
			"MAIN -> A: unclassed/run-time", "MAIN -> C: unclassed/run-time",
			"MAIN -> D: unclassed/run-time", "MAIN -> P: unclassed/run-time"}, nil},
		{"run-time index", []string{"MAIN -> A: run-time index/run-time"}, nil},
		{"plain address", []string{"MAIN -> A: address taken/run-time"}, nil},
		{"address at a constant index", []string{"MAIN -> A: address taken/run-time"},
			[]string{"stmt 0+stmt 1: constant length crosses", "stmt 1+stmt 2: constant length crosses"}},
		{"base, constant index", []string{"MAIN -> A: address taken/crossing"},
			[]string{"stmt 0+stmt 1: constant length crosses"}},
		{"base, no index", []string{"MAIN -> D: address taken/inside"}, nil},
		{"base, run-time index", []string{"MAIN -> A: address taken/run-time"}, nil},
		{"fill within a statement", []string{"MAIN -> D: address taken/inside"}, nil},
		{"fill over three statements", []string{"MAIN -> A: address taken/crossing"},
			[]string{"stmt 0+stmt 1: constant length crosses", "stmt 1+stmt 2: constant length crosses"}},
		{"fill, run-time count", []string{"MAIN -> A: address taken/run-time"}, nil},
		{"move within two statements", []string{"MAIN -> A: address taken/inside", "MAIN -> P: address taken/inside"}, nil},
	} {
		equal(t, tc.marker+" pins", c.pinsAt(at(tc.marker)), tc.pins)
		equal(t, tc.marker+" joins", c.joinsAt(at(tc.marker)), tc.joins)
	}
}

// A statement whose variables are of two sizes is laid out apart, its long
// with the longs and its byte after them: A (stmt 0), C (stmt 1) and D
// (stmt 2) at bytes 0, 4 and 8, and B (stmt 0) at 12. A reach from A to B
// walks over the longs of the statements after it; a reach from D to B walks
// back to statement 0, and statement 1 between them is joined too.
func TestAnalysisStatementWalkedOverOneSize(t *testing.T) {
	top := `VAR
  long a
  byte b
VAR
  long c
VAR
  long d
PUB main | x
  x := a.byte[12]       ' forward
  x := d.byte[4]        ' back
`
	c := analyze(t, map[string]string{"top.spin": top})
	both := []string{"stmt 0+stmt 1: constant length crosses", "stmt 1+stmt 2: constant length crosses"}
	n := lineOf(t, top, "forward")
	equal(t, "forward pins", c.pinsAt(n), []string{"MAIN -> A: size override/crossing"})
	equal(t, "forward joins", c.joinsAt(n), both)
	n = lineOf(t, top, "back")
	equal(t, "back pins", c.pinsAt(n), []string{"MAIN -> D: size override/crossing"})
	equal(t, "back joins", c.joinsAt(n), both)
}

// datTop has five DAT regions: a DAT statement beginning with ORG (0), an ORG
// line (1), an ORGX line (2), a DAT statement after code (3) and a DAT
// statement after data alone (4). From the first DAT byte, they hold bytes 0
// to 20, 20 to 28, 28 to 32, 32 to 48 and 48 to 52.
const datTop = `PUB main | i, x
  cognew(@entry, 0)     ' launch
  x := tbl              ' label by name
  x := tbl[1]           ' label index inside
  x := tbl[4]           ' label index crossing
  x := last[-5]         ' label index back
  x := tbl[i]           ' label run-time index
  x := @tbl             ' label address
  x := @@i              ' object offset
  x := long[@tbl][1]    ' label base
  x := constant(@more)  ' label constant
DAT
        org
entry   mov     t, #1
        call    #subr
t       long    0
subr    nop
subr_ret ret
        org
second  mov     t2, t     ' operand in another region
t2      long    0
        orgx
lmm     nop
DAT
tbl     long    1, 2
more    long    @tbl      ' data address
        long    t2        ' data cog address
DAT
last    long    6
`

// The DAT blocks are partitioned at each DAT statement and ORG or ORGX line;
// a region code can run into is joined to the one before it, but for one that
// begins with ORG.
func TestAnalysisDatRegions(t *testing.T) {
	c := analyze(t, map[string]string{"top.spin": datTop})
	if len(c.regions) != 5 {
		t.Fatalf("%d regions, want 5: %v", len(c.regions), c.regions)
	}
	equal(t, "joins", c.joinsAt(lineOf(t, datTop, "orgx")), []string{"region 1+region 2: code runs on"})
	var runOn []string
	for _, j := range c.allJoins() {
		if strings.HasSuffix(j, "code runs on") {
			runOn = append(runOn, j)
		}
	}
	equal(t, "run-on joins", runOn, []string{"region 1+region 2: code runs on", "region 2+region 3: code runs on"})
}

// Every access path to a DAT label records its use or what it pins.
func TestAnalysisLabelAccess(t *testing.T) {
	c := analyze(t, map[string]string{"top.spin": datTop})
	at := func(marker string) int { return lineOf(t, datTop, marker) }
	equal(t, "launch", c.edgesOf(dce.CogLaunch), []string{"MAIN -> region 0"})
	equal(t, "label uses", c.edgesOf(dce.LabelUse), []string{"MAIN -> region 3"})
	equal(t, "operand uses", c.edgesOf(dce.OperandUse),
		[]string{"region 0 -> region 0", "region 1 -> region 0", "region 1 -> region 1", "region 3 -> region 1"})
	for _, tc := range []struct {
		marker string
		pins   []string
		joins  []string
	}{
		{"launch", nil, nil},
		{"label by name", nil, nil},
		{"label index inside", nil, nil},
		{"label index crossing", []string{"MAIN -> region 3: constant index/crossing"},
			[]string{"region 3+region 4: constant length crosses"}},
		{"label index back", []string{"MAIN -> region 4: constant index/crossing"},
			[]string{"region 2+region 3: constant length crosses", "region 3+region 4: constant length crosses"}},
		{"label run-time index", []string{"MAIN -> region 3: run-time index/run-time"}, nil},
		{"label address", []string{"MAIN -> region 3: address taken/run-time"}, nil},
		{"label base", []string{"MAIN -> region 3: address taken/inside"}, nil},
		{"label constant", []string{"MAIN -> region 3: address taken/run-time"}, nil},
		{"data address", []string{"region 3 -> region 3: hub address/run-time"}, nil},
		{"object offset", []string{
			"MAIN -> region 0: unclassed/run-time", "MAIN -> region 1: unclassed/run-time",
			"MAIN -> region 2: unclassed/run-time", "MAIN -> region 3: unclassed/run-time",
			"MAIN -> region 4: unclassed/run-time"}, nil},
	} {
		equal(t, tc.marker+" pins", c.pinsAt(at(tc.marker)), tc.pins)
		equal(t, tc.marker+" joins", c.joinsAt(at(tc.marker)), tc.joins)
	}
}

// A label used only by another region's PASM is an operand use of that
// region, and nothing else names it.
func TestAnalysisLabelOnlyInAnotherRegionsPasm(t *testing.T) {
	top := `PUB main
  cognew(@entry, 0)
DAT
        org
entry   jmp     #far
DAT
        org
far     mov     far, #0
`
	c := analyze(t, map[string]string{"top.spin": top})
	equal(t, "operand uses", c.edgesOf(dce.OperandUse), []string{"region 0 -> region 1", "region 1 -> region 1"})
	equal(t, "pins", c.pinsAt(5), nil)
	equal(t, "joins", c.allJoins(), nil)
}
