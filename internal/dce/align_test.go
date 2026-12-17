package dce_test

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// slot is a variable of a layout under test: its size, whether code names it,
// and the limit below which its accesses are shorter at a multiple of four (0
// for none).
type slot struct {
	name  string
	bytes int
	used  bool
	limit int
}

// layoutProgram declares each slot as a variable of a VAR statement of its own,
// in order, among the alignments (an int is a mask) the layout gives, and a main
// that names the slots that are used. It returns the program, and the variable
// nodes by name.
func layoutProgram(items ...any) (*program, map[string]dce.Node) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	nodes := make(map[string]dce.Node)
	var layout []dce.LayoutItem
	ordinal := 0
	for _, it := range items {
		switch it := it.(type) {
		case slot:
			_, v := p.vars(top, ordinal, it.name)
			ordinal++
			nodes[it.name] = v[0]
			layout = append(layout, dce.LayoutItem{Name: it.name, Bytes: it.bytes})
			if it.used {
				p.edge(dce.VariableUse, main, v[0], "")
			}
			if it.limit > 0 {
				p.g.DeclareAlignedAccess(top, it.name, it.limit)
			}
		case int:
			layout = append(layout, dce.LayoutItem{Mask: it})
		}
	}
	p.g.DeclareLayout(top, 4, layout...)
	return p, nodes
}

// wantVariables checks the variables the result keeps of the top object.
func wantVariables(t *testing.T, res *dce.Result, want ...string) {
	t.Helper()
	if got := res.Used(top).Variables; !slices.Equal(got, want) {
		t.Errorf("Used(top).Variables = %q, want %q", got, want)
	}
}

// misaligns is the cause of a variable kept for the one declared on line.
func misaligns(line int) dce.Cause {
	return dce.Cause{Reason: dce.Misaligned, At: dce.Pos{File: file(top), Line: line}}
}

// Removing a variable that moves a later long off a multiple of four is not
// done: the variable is kept, with its VAR statement, and says why.
func TestKeepsWhatWouldMisalign(t *testing.T) {
	p, n := layoutProgram(
		slot{"A", 1, true, 64},
		slot{"S", 7, false, 0},
		slot{"R", 4, true, 64},
	)
	res := p.mark(t)
	wantVariables(t, res, "A", "R", "S")
	wantRemoved(t, res, nil)
	cause := misaligns(p.line(n["R"]))
	wantCautious(t, res, []dce.KeptItem{
		p.kept(dce.VarStatementNode(top, 1), cause),
		p.kept(n["S"], cause),
	})
}

// A run of removed variables whose sizes sum to a multiple of four moves
// nothing, and is removed whole.
func TestRemovesARunThatPreservesAlignment(t *testing.T) {
	p, n := layoutProgram(
		slot{"A", 4, true, 64},
		slot{"B", 3, false, 0},
		slot{"C", 1, false, 0},
		slot{"R", 4, true, 64},
	)
	res := p.mark(t)
	wantVariables(t, res, "A", "R")
	wantRemoved(t, res, p.items(dce.VarStatementNode(top, 1), n["B"], dce.VarStatementNode(top, 2), n["C"]))
	wantCautious(t, res, nil)
}

// Of the removed variables before a long it moves, the nearest whose size is
// not a multiple of four is kept; the one that is, is removed.
func TestKeepsTheNearestThatMoves(t *testing.T) {
	p, n := layoutProgram(
		slot{"X", 1, true, 0},
		slot{"A", 3, false, 0},
		slot{"B", 4, false, 0},
		slot{"R", 4, true, 64},
	)
	res := p.mark(t)
	wantVariables(t, res, "A", "R", "X")
	wantRemoved(t, res, p.items(dce.VarStatementNode(top, 2), n["B"]))
}

// Keeping one variable can leave another long misplaced, and the next is kept
// too.
func TestKeepsUntilNothingIsMisplaced(t *testing.T) {
	p, n := layoutProgram(
		slot{"X", 1, true, 0},
		slot{"A", 1, false, 0},
		slot{"B", 2, false, 0},
		slot{"R", 4, true, 64},
	)
	res := p.mark(t)
	// R is at 8 with everything laid out, and at 5 with neither A nor B: B takes it to 7
	// and A to 8.
	wantVariables(t, res, "A", "B", "R", "X")
	wantRemoved(t, res, nil)
	cause := misaligns(p.line(n["R"]))
	wantCautious(t, res, []dce.KeptItem{
		p.kept(dce.VarStatementNode(top, 1), cause),
		p.kept(n["A"], cause),
		p.kept(dce.VarStatementNode(top, 2), cause),
		p.kept(n["B"], cause),
	})
}

// A variable whose accesses have no shorter form at an aligned offset, or that
// is at an offset the form does not reach, or that code does not keep, moves
// without consequence.
func TestMovesWhatDoesNotCare(t *testing.T) {
	cases := []struct {
		name string
		r    slot
	}{
		{"no aligned access", slot{"R", 4, true, 0}},
		{"past the limit", slot{"R", 4, true, 8}},
		{"removed itself", slot{"R", 4, false, 64}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, n := layoutProgram(
				slot{"A", 1, true, 64},
				slot{"S", 7, false, 0},
				tc.r,
			)
			res := p.mark(t)
			want := []dce.Node{dce.VarStatementNode(top, 1), n["S"]}
			if !tc.r.used {
				want = append(want, dce.VarStatementNode(top, 2), n["R"])
			}
			wantRemoved(t, res, p.items(want...))
			wantCautious(t, res, nil)
		})
	}
}

// A variable that is already off a multiple of four, or comes to be on one,
// needs nothing kept.
func TestNeedsNothingKeptForTheUnaligned(t *testing.T) {
	// R is at 11 with everything laid out, and removing S moves it to 8.
	p, n := layoutProgram(
		slot{"A", 4, true, 64},
		slot{"S", 3, false, 0},
		slot{"R", 4, true, 64},
	)
	res := p.mark(t)
	wantRemoved(t, res, p.items(dce.VarStatementNode(top, 1), n["S"]))
	wantCautious(t, res, nil)

	// R is at 6 and removing S moves it to 5: off a multiple of four either way.
	p, n = layoutProgram(
		slot{"A", 1, true, 64},
		slot{"S", 1, false, 0},
		slot{"R", 4, true, 64},
	)
	res = p.mark(t)
	wantRemoved(t, res, p.items(dce.VarStatementNode(top, 1), n["S"]))
	wantCautious(t, res, nil)
}

// An alignment in the layout is laid out as the source says: a long aligned
// after the removed variable is where it was.
func TestAlignmentAbsorbsTheRemoval(t *testing.T) {
	p, n := layoutProgram(
		slot{"A", 1, true, 0},
		slot{"S", 3, false, 0},
		0b11,
		slot{"R", 4, true, 64},
	)
	res := p.mark(t)
	wantRemoved(t, res, p.items(dce.VarStatementNode(top, 1), n["S"]))
	wantCautious(t, res, nil)

	// A word alignment does not.
	p, n = layoutProgram(
		slot{"A", 1, true, 0},
		slot{"S", 3, false, 0},
		0b01,
		slot{"R", 4, true, 64},
	)
	res = p.mark(t)
	wantVariables(t, res, "A", "R", "S")
	wantCautious(t, res, []dce.KeptItem{
		p.kept(dce.VarStatementNode(top, 1), misaligns(p.line(n["R"]))),
		p.kept(n["S"], misaligns(p.line(n["R"]))),
	})
}

// A graph that declares no layout keeps what it kept before: a chip that lays
// its variables out by size has none.
func TestNoLayoutNoAlignment(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	_, a := p.vars(top, 0, "A")
	_, s := p.vars(top, 1, "S")
	p.edge(dce.VariableUse, main, a[0], "")
	res := p.mark(t)
	wantRemoved(t, res, p.items(dce.VarStatementNode(top, 1), s[0]))
}

// A layout or an aligned access that names what was never declared, or an
// alignment that is not a mask, is the back end's error.
func TestLayoutRecordsAreChecked(t *testing.T) {
	cases := []struct {
		name   string
		record func(p *program)
		kind   error
	}{
		{"layout variable", func(p *program) {
			p.g.DeclareLayout(top, 4, dce.LayoutItem{Name: "GONE", Bytes: 4})
		}, dce.ErrUnknownNode},
		{"alignment", func(p *program) {
			p.g.DeclareLayout(top, 4, dce.LayoutItem{Mask: 2})
		}, dce.ErrMismatch},
		{"aligned access", func(p *program) {
			_, v := p.vars(top, 0, "A")
			p.g.DeclareAlignedAccess(top, v[0].Name, 64)
		}, dce.ErrUnknownNode},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProgram()
			p.g.SetRoot(p.method(top, "MAIN"))
			tc.record(p)
			wantInternal(t, p, tc.kind)
		})
	}
}
