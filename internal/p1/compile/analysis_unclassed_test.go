package compile

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// pinGraph is a dce.Graph that keeps the pins recorded.
type pinGraph struct {
	*dce.Graph
	pins []dce.Pin
}

func (g *pinGraph) AddPin(p dce.Pin) { g.pins = append(g.pins, p); g.Graph.AddPin(p) }

// unclassed are the nodes pinned as unclassed, run-time, by the method M.
func (g *pinGraph) unclassed() []string {
	var out []string
	for _, p := range g.pins {
		if p.Reason == dce.Unclassed && p.Class == dce.RunTime && p.From == dce.MethodNode("k", "M") {
			out = append(out, p.To.String())
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// unclassedRecorder is the recorder of an object, M its root, with two VAR
// statements, A (long, statement 0) and B (long, statement 1), and two DAT
// regions, L's (0) at image bytes 100 to 108 and N's (1) at 108 to 116, its
// method M being compiled.
func unclassedRecorder(t *testing.T) (*Recorder, *pinGraph) {
	t.Helper()
	g := &pinGraph{Graph: &dce.Graph{}}
	r := (&Analysis{Graph: g}).Object("k", true, func(n int) (string, int) { return "f.spin", n })
	r.declareMethod("M", 1, 1)
	r.root("M")
	r.Children(nil, nil)
	r.varStatement(2, 2)
	r.variable(3)
	r.varStatement(4, 4)
	r.variable(5)
	r.varsPlaced([]VarDecl{
		{Name: "A", Size: symbols.SizeLong, Count: 1, Offset: 0},
		{Name: "B", Size: symbols.SizeLong, Count: 1, Offset: 4},
	}, 8)
	r.datBegin(true)
	r.datStatement(6, 100)
	r.datLabel("L")
	r.datCode()
	r.datLine(7)
	r.datStatement(8, 108)
	r.datLabel("N")
	r.datLine(9)
	r.datEnd(116)
	r.enter("M")
	return r, g
}

var (
	everyStatement = []string{dce.VariableNode("k", "A").String(), dce.VariableNode("k", "B").String()}
	everyRegion    = []string{dce.DatRegionNode("k", 0).String(), dce.DatRegionNode("k", 1).String()}
)

// checkUnclassed requires the unclassed pins of g to be to the nodes want, and
// the records to mark with no internal error.
func checkUnclassed(t *testing.T, g *pinGraph, want []string) {
	t.Helper()
	if got := g.unclassed(); !slices.Equal(got, want) {
		t.Fatalf("unclassed pins to %q, want %q", got, want)
	}
	if _, err := g.Mark(); err != nil {
		var internal *dce.InternalError
		if errors.As(err, &internal) {
			t.Fatalf("internal error: %v", err)
		}
	}
}

// A variable access the layout cannot class pins every VAR statement: one of
// a variable it does not place, one with no reach or reason, one whose reach
// runs outside the object's variables, below or above, and one of a kind it
// does not know.
func TestUnclassedVariableAccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		a    access
	}{
		{"unknown variable", access{kind: accessData, name: "Z", start: 0, length: 4, reason: dce.ConstantIndex, line: 10}},
		{"no reach", access{kind: accessData, name: "A", line: 10}},
		{"no reason", access{kind: accessData, name: "A", start: 4, length: 4, line: 10}},
		{"below the layout", access{kind: accessData, name: "A", start: -4, length: 4, reason: dce.ConstantIndex, line: 10}},
		{"above the layout", access{kind: accessData, name: "B", start: 8, length: 4, reason: dce.ConstantIndex, line: 10}},
		{"address above the layout", access{kind: accessAddress, name: "A", start: 8, length: 4, line: 10}},
		{"base above the layout", access{kind: accessBase, name: "A", start: 8, length: 4, line: 10}},
		{"unknown kind", access{kind: 0, name: "A", line: 10}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, g := unclassedRecorder(t)
			r.varAccess(tc.a)
			checkUnclassed(t, g, everyStatement)
		})
	}
}

// A DAT label access the layout cannot class pins every region: one of a
// label it does not place, one with no reach or reason, one whose reach runs
// outside the DAT blocks, and one of a kind it does not know.
func TestUnclassedLabelAccess(t *testing.T) {
	for _, tc := range []struct {
		name string
		a    access
	}{
		{"unknown label", access{kind: accessData, name: "Z", base: 100, start: 100, length: 4, reason: dce.ConstantIndex, line: 10}},
		{"no reach", access{kind: accessData, name: "L", base: 100, line: 10}},
		{"no reason", access{kind: accessData, name: "L", base: 100, start: 104, length: 4, line: 10}},
		{"below the blocks", access{kind: accessData, name: "L", base: 100, start: 96, length: 4, reason: dce.ConstantIndex, line: 10}},
		{"above the blocks", access{kind: accessData, name: "N", base: 108, start: 116, length: 4, reason: dce.ConstantIndex, line: 10}},
		{"address above the blocks", access{kind: accessAddress, name: "L", base: 100, start: 116, length: 4, line: 10}},
		{"base above the blocks", access{kind: accessBase, name: "L", base: 100, start: 116, length: 4, line: 10}},
		{"unknown kind", access{kind: 0, name: "L", base: 100, line: 10}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, g := unclassedRecorder(t)
			r.labelAccess(tc.a)
			checkUnclassed(t, g, everyRegion)
		})
	}
}

// A label a constant expression reads that the layout does not place pins
// every region, from a method and from a region's PASM alike; @@ pins every
// region always.
func TestUnclassedLabelTermAndObjectOffset(t *testing.T) {
	unknown := token.Token{Entry: symbols.Entry{Name: "Z", Type: symbols.DatLong}, Pos: token.Pos{Line: 10}}
	t.Run("label term in a method", func(t *testing.T) {
		r, g := unclassedRecorder(t)
		r.labelTerm(unknown, true)
		checkUnclassed(t, g, everyRegion)
	})
	t.Run("label term in PASM", func(t *testing.T) {
		r, g := unclassedRecorder(t)
		r.enter("")
		r.datBegin(true)
		r.datStatement(6, 100)
		r.labelTerm(unknown, false)
		r.datEnd(108)
		var from []string
		for _, p := range g.pins {
			if p.Reason == dce.Unclassed {
				from = append(from, p.From.String())
			}
		}
		if len(from) == 0 || from[0] != dce.DatRegionNode("k", 0).String() {
			t.Fatalf("unclassed pins from %q, want from region 0", from)
		}
	})
	t.Run("object offset", func(t *testing.T) {
		r, g := unclassedRecorder(t)
		r.objectOffset(10)
		checkUnclassed(t, g, everyRegion)
	})
}

// A compile thrown away records nothing, and nothing is recorded outside a
// method or the last pass over the DAT blocks.
func TestMutedRecordsNothing(t *testing.T) {
	r, g := unclassedRecorder(t)
	r.mute()
	r.objectOffset(10)
	r.unmute()
	r.enter("")
	r.objectOffset(10)
	r.varAccess(access{kind: accessData, name: "Z", line: 10})
	if len(g.pins) != 0 {
		t.Errorf("pins %v, want none", g.pins)
	}
}
