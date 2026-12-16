package compile

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
)

// pinGraph is a graph that keeps the edges and pins recorded into it.
type pinGraph struct {
	*dce.Graph
	edges []dce.Edge
	pins  []dce.Pin
}

func (g *pinGraph) AddEdge(e dce.Edge) { g.edges = append(g.edges, e); g.Graph.AddEdge(e) }
func (g *pinGraph) AddPin(p dce.Pin)   { g.pins = append(g.pins, p); g.Graph.AddPin(p) }

// unclassedRecorder is a recorder inside MAIN, the root, of an object whose
// VAR statements hold A (bytes 0 to 4) and A2 (4 to 8), B (8 to 12),
// nothing, and C (12 to 16).
func unclassedRecorder() (*recorder, *pinGraph) {
	g := &pinGraph{Graph: &dce.Graph{}}
	r := newRecorder(&Analysis{Graph: g}, "K", "t.spin2")
	at := func(line int) token.Pos { return token.Pos{Line: line} }
	r.declareMethod("MAIN", at(1), 2)
	r.setRoot("MAIN")
	r.varStatement(at(3), 3)
	r.variable("A", 0, 4, at(3))
	r.variable("A2", 4, 4, at(3))
	r.varStatement(at(4), 4)
	r.variable("B", 8, 4, at(4))
	r.varStatement(at(5), 5)
	r.varStatement(at(6), 6)
	r.variable("C", 12, 4, at(6))
	r.varsEnd(16)
	r.enter("MAIN")
	return r, g
}

// TestUnclassedUseIsAPinOfEveryStatement: on each path an access the
// layout cannot class takes, the recorder pins every VAR statement that has
// a variable, as unclassed and run-time, records no use, and the mark
// removes no variable and lists the pins in its report.
func TestUnclassedUseIsAPinOfEveryStatement(t *testing.T) {
	ghost := uint32(0x40) // past every variable
	for _, c := range []struct {
		path   string
		record func(r *recorder, p token.Pos)
	}{
		{"by name", func(r *recorder, p token.Pos) { r.variableNamed("GHOST", p) }},
		{"@var and ^@var", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessAddress, name: "GHOST", addr: ghost}, p)
		}},
		{"constant index, unresolved", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessData, addr: ghost, start: 0x40, length: 4, reason: dce.ConstantIndex}, p)
		}},
		{"constant index, no reach", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessData, name: "A", reason: dce.ConstantIndex}, p)
		}},
		{"size override, unresolved", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessData, addr: ghost, start: 0x40, length: 2, reason: dce.SizeOverride}, p)
		}},
		{"structure member, no reason", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessData, name: "A", start: 0, length: 4}, p)
		}},
		{"run-time index, unresolved", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessRunTime, addr: ghost}, p)
		}},
		{"[@var] base, unresolved", func(r *recorder, p token.Pos) {
			r.access(varAccess{kind: accessBase, name: "GHOST", addr: ghost, start: 0x40, length: 4}, p)
		}},
		{"unknown access", func(r *recorder, p token.Pos) {
			r.access(varAccess{name: "A"}, p)
		}},
	} {
		t.Run(c.path, func(t *testing.T) {
			r, g := unclassedRecorder()
			c.record(r, token.Pos{Line: 2})
			var to []string
			for _, p := range g.pins {
				if p.Reason != dce.Unclassed || p.Class != dce.RunTime || p.At != (dce.Pos{File: "t.spin2", Line: 2}) {
					t.Errorf("pin %v, want unclassed, run-time, at t.spin2:2", p)
				}
				to = append(to, p.To.Name)
			}
			if !slices.Equal(to, []string{"A", "B", "C"}) {
				t.Errorf("pins of %v", to)
			}
			res, err := g.Mark()
			if err != nil {
				t.Fatalf("mark: %v", err)
			}
			for _, it := range res.Report().Removed {
				if it.Node.Kind == dce.Variable {
					t.Errorf("%s removed", it.Node)
				}
			}
			// A2 is kept by its statement's pin alone: the report lists it,
			// with the unclassed pin as its cause.
			want := []dce.Cause{{Reason: dce.Unclassed, At: dce.Pos{File: "t.spin2", Line: 2}}}
			kept := res.Report().Kept
			if i := slices.IndexFunc(kept, func(k dce.KeptItem) bool { return k.Node.Name == "A2" }); i < 0 || !slices.Equal(kept[i].By, want) {
				t.Errorf("report keeps %v, want A2 by %v", kept, want)
			}
		})
	}
}
