package dce_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// A Keep in a method's doc comments keeps the method and what it calls, out
// of caution, by the marker.
func TestKeepOnMethod(t *testing.T) {
	p := newProgram()
	main, dead, helper := p.method(top, "MAIN"), p.method(top, "DEAD"), p.method(top, "HELPER")
	p.skip(2)
	p.g.SetRoot(main)
	p.call(dead, helper)
	mk := p.keep(top, dce.Keep, 4, p.line(dead), 5)
	res := p.mark(t)
	wantMethods(t, res, top, "DEAD", "HELPER", "MAIN")
	wantRemoved(t, res, nil)
	wantCautious(t, res, []dce.KeptItem{p.kept(dead, mk), p.kept(helper, mk)})
}

// A marker on a node a plain mark keeps changes nothing, and the report
// does not list the node as kept by the marker.
func TestKeepOnReachedMethod(t *testing.T) {
	p := newProgram()
	main, a := p.method(top, "MAIN"), p.method(top, "A")
	p.method(top, "B")
	p.g.SetRoot(main)
	p.call(main, a)
	p.keep(top, dce.Keep, 4, p.line(a), 5)
	res := p.mark(t)
	wantMethods(t, res, top, "A", "MAIN")
	wantCautious(t, res, nil)
}

// A Keep before an OBJ line keeps the object unreduced: every method, VAR
// statement, variable and region of it. Its own OBJ lines are still decided
// by edges.
func TestKeepOnInstance(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.skip(2)
	o := p.instance(top, "O", lib)
	f, g := p.method(lib, "F"), p.method(lib, "G")
	s, x := p.vars(lib, 0, "X")
	r := p.region(lib, 0, 2)
	inner := p.instance(lib, "P", base)
	p.method(base, "H")
	p.g.SetRoot(main)
	mk := p.keep(top, dce.Keep, 3, 2, p.line(o))
	res := p.mark(t)
	want := dce.Used{Methods: []string{"F", "G"}, Variables: []string{"X"}, DatRegions: []int{0}}
	if got := res.Used(lib); !reflect.DeepEqual(got, want) {
		t.Errorf("Used(lib) = %+v, want %+v", got, want)
	}
	if got := res.Used(base); !reflect.DeepEqual(got, dce.Used{}) {
		t.Errorf("Used(base) = %+v, want empty", got)
	}
	wantDropped(t, res, inner)
	wantRemoved(t, res, p.items(inner))
	wantCautious(t, res, []dce.KeptItem{
		p.kept(f, mk), p.kept(g, mk), p.kept(s, mk), p.kept(x[0], mk), p.kept(r, mk), p.kept(o, mk),
	})
}

// A marker of an object no kept code reaches does nothing.
func TestKeepInObjectNotLive(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	o := p.instance(top, "O", lib)
	f := p.method(lib, "F")
	p.g.SetRoot(main)
	p.keep(lib, dce.Keep, 2, p.line(f), 3)
	res := p.mark(t)
	wantKept(t, res, f, false)
	wantDropped(t, res, o)
	wantRemoved(t, res, p.items(o))
}

// A Keep before a VAR line keeps every variable declared on that line, and
// no other.
func TestKeepOnVarLine(t *testing.T) {
	p := newProgram()
	p.skip(2)
	s0, v0 := p.vars(top, 0, "A", "B")
	s1, v1 := p.vars(top, 1, "C")
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	mk := p.keep(top, dce.Keep, 2, 1, p.line(s0))
	res := p.mark(t)
	wantRemoved(t, res, p.items(s1, v1[0]))
	wantCautious(t, res, []dce.KeptItem{p.kept(s0, mk), p.kept(v0[0], mk), p.kept(v0[1], mk)})
}

// Begin and End keep every variable declared, and every region holding a
// line, from the token after Begin to the token before End; not a method.
func TestKeepBeginEnd(t *testing.T) {
	p := newProgram()
	p.skip(2)
	begin := p.keep(top, dce.KeepBegin, 2, 1, 3)
	s0, a := p.vars(top, 0, "A")
	s1, b := p.vars(top, 1, "B")
	p.keep(top, dce.KeepEnd, 4, 4, 5)
	s2, c := p.vars(top, 2, "C")
	r0 := p.region(top, 0, 2)
	second := p.keep(top, dce.KeepBegin, 7, 7, 8)
	r1 := p.region(top, 1, 2)
	m := p.method(top, "M")
	r2 := p.region(top, 2, 2)
	p.keep(top, dce.KeepEnd, 13, 12, 14)
	p.skip(1)
	r3 := p.region(top, 3, 2)
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	res := p.mark(t)
	wantRemoved(t, res, p.items(s2, c[0], r0, m, r3))
	wantCautious(t, res, []dce.KeptItem{
		p.kept(s0, begin), p.kept(a[0], begin), p.kept(s1, begin), p.kept(b[0], begin),
		p.kept(r1, second), p.kept(r2, second),
	})
}

// Two markers on one line are taken in order of column, whatever their kinds:
// an End then a Begin close one pair and open the next.
func TestKeepOrderedByColumn(t *testing.T) {
	p := newProgram()
	p.skip(1)
	first := p.keep(top, dce.KeepBegin, 1, 0, 2)
	s0, a := p.vars(top, 0, "A")
	p.skip(1)
	// The End is left of the Begin on line 3; they are recorded in the other
	// order.
	at := dce.Pos{File: file(top), Line: 3}
	second := dce.Cause{Reason: dce.Marked, At: at}
	p.g.AddKeeps(top, dce.KeepComment{Kind: dce.KeepBegin, At: at, Col: 6, Prev: 2, Next: 4})
	p.g.AddKeeps(top, dce.KeepComment{Kind: dce.KeepEnd, At: at, Col: 1, Prev: 2, Next: 4})
	s1, b := p.vars(top, 1, "B")
	p.skip(1)
	p.g.AddKeeps(top, dce.KeepComment{Kind: dce.KeepEnd, At: dce.Pos{File: file(top), Line: 5}, Prev: 4, Next: 6})
	s2, c := p.vars(top, 2, "C")
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	res := p.mark(t)
	wantRemoved(t, res, p.items(s2, c[0]))
	wantCautious(t, res, []dce.KeptItem{
		p.kept(s0, first), p.kept(a[0], first), p.kept(s1, second), p.kept(b[0], second),
	})
}

// A marker the program places wrongly is a *MarkerError naming its line,
// whether or not its object is live.
func TestMarkerErrors(t *testing.T) {
	const (
		nothing   = "keep marker has nothing to keep"
		noBegin   = "keep end marker has no keep begin marker"
		noEnd     = "keep begin marker has no keep end marker"
		nested    = "keep begin marker inside a keep begin and end pair"
		noBetween = "keep begin and end markers have nothing to keep between them"
	)
	cases := []struct {
		name  string
		keeps func(p *program)
		at    dce.Pos
		msg   string
	}{
		{"nothing to keep", func(p *program) {
			p.keep(top, dce.Keep, 5, 4, 6)
		}, dce.Pos{File: file(top), Line: 5}, nothing},
		{"nothing to keep, object not live", func(p *program) {
			p.keep(lib, dce.Keep, 5, 4, 6)
		}, dce.Pos{File: file(lib), Line: 5}, nothing},
		{"end without begin", func(p *program) {
			p.keep(top, dce.KeepEnd, 5, 1, 6)
		}, dce.Pos{File: file(top), Line: 5}, noBegin},
		{"begin without end", func(p *program) {
			p.keep(top, dce.KeepBegin, 2, 1, 3)
		}, dce.Pos{File: file(top), Line: 2}, noEnd},
		{"begin inside a pair", func(p *program) {
			p.vars(top, 1, "B")
			p.keep(top, dce.KeepBegin, 2, 1, 3)
			p.keep(top, dce.KeepBegin, 4, 3, 4)
			p.keep(top, dce.KeepEnd, 5, 4, 6)
		}, dce.Pos{File: file(top), Line: 4}, nested},
		{"nothing between", func(p *program) {
			p.keep(top, dce.KeepBegin, 5, 4, 6)
			p.keep(top, dce.KeepEnd, 7, 6, 8)
		}, dce.Pos{File: file(top), Line: 5}, noBetween},
		{"begin and end in two files", func(p *program) {
			p.keep(top, dce.KeepBegin, 2, 1, 3)
			p.g.AddKeeps(top, dce.KeepComment{Kind: dce.KeepEnd, At: dce.Pos{File: "z.spin2", Line: 4}, Prev: 3, Next: 5})
		}, dce.Pos{File: file(top), Line: 2}, noEnd},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProgram()
			main := p.method(top, "MAIN")
			p.vars(top, 0, "A")
			p.instance(top, "O", lib)
			p.method(lib, "F")
			p.g.SetRoot(main)
			tc.keeps(p)
			res, err := p.g.Mark()
			var me *dce.MarkerError
			if !errors.As(err, &me) {
				t.Fatalf("Mark error = %v, want a *MarkerError", err)
			}
			t.Log(me)
			if me.At != tc.at || me.Msg != tc.msg {
				t.Errorf("MarkerError %q at %s, want %q at %s", me.Msg, me.At, tc.msg, tc.at)
			}
			if res != nil {
				t.Errorf("Mark returned a result with its error")
			}
		})
	}
}
