package dce_test

import (
	"errors"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// wantInternal marks p and wants an *InternalError of kind, and no result.
func wantInternal(t *testing.T, p *program, kind error) {
	t.Helper()
	res, err := p.g.Mark()
	var ie *dce.InternalError
	if !errors.Is(err, kind) || !errors.As(err, &ie) {
		t.Fatalf("Mark error = %v, want an *InternalError of %v", err, kind)
	}
	t.Log(err)
	if res != nil {
		t.Errorf("Mark returned a result with its error")
	}
}

// A pin, a join or a keep comment with no source position is an internal
// error.
func TestNoPosition(t *testing.T) {
	cases := []struct {
		name   string
		record func(p *program, main dce.Node)
	}{
		{"pin", func(p *program, main dce.Node) {
			_, v := p.vars(top, 0, "A")
			p.g.AddPin(dce.Pin{From: main, To: v[0], Reason: dce.AddressTaken, Class: dce.RunTime})
		}},
		{"pin with no line", func(p *program, main dce.Node) {
			_, v := p.vars(top, 0, "A")
			p.g.AddPin(dce.Pin{From: main, To: v[0], Reason: dce.AddressTaken, Class: dce.RunTime, At: dce.Pos{File: file(top)}})
		}},
		{"join", func(p *program, _ dce.Node) {
			p.g.AddJoin(dce.Join{A: p.region(top, 0, 1), B: p.region(top, 1, 1), Reason: dce.RunOn})
		}},
		{"keep comment", func(p *program, _ dce.Node) {
			p.g.AddKeeps(top, dce.KeepComment{Kind: dce.Keep, Prev: 1, Next: 2})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProgram()
			main := p.method(top, "MAIN")
			p.g.SetRoot(main)
			tc.record(p, main)
			wantInternal(t, p, dce.ErrNoPosition)
		})
	}
}

// One node declared twice, differently, is an internal error; declared twice
// alike, it is one node.
func TestRedeclared(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.g.DeclareMethod(top, "MAIN", p.spans[main])
	p.g.SetRoot(main)
	p.mark(t)
	p.g.DeclareInstance(top, "O", lib, 1, p.span(top))
	p.g.DeclareInstance(top, "O", lib, 2, p.span(top))
	wantInternal(t, p, dce.ErrRedeclared)
}

// A graph has one root.
func TestRoot(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		p := newProgram()
		p.method(top, "MAIN")
		wantInternal(t, p, dce.ErrRoot)
	})
	t.Run("two", func(t *testing.T) {
		p := newProgram()
		p.g.SetRoot(p.method(top, "MAIN"))
		p.g.SetRoot(p.method(top, "OTHER"))
		wantInternal(t, p, dce.ErrRoot)
	})
}

// A record whose nodes do not fit its kind, its object or its neighbour is an
// internal error, for every kind of record.
func TestMismatch(t *testing.T) {
	cases := []struct {
		name   string
		record func(p *program, main dce.Node)
	}{
		{"declaration: an instance of none", func(p *program, _ dce.Node) {
			p.array(top, "O", lib, 0)
		}},
		{"declaration: a place twice", func(p *program, _ dce.Node) {
			p.vars(top, 0, "A")
			p.g.DeclareVariable(top, "B", 0, 0, p.span(top))
		}},
		{"declaration: a gap in the regions", func(p *program, _ dce.Node) {
			p.region(top, 0, 1)
			p.region(top, 2, 1)
		}},
		{"root: not a method", func(p *program, _ dce.Node) {
			p.g.SetRoot(p.region(top, 0, 1))
		}},
		{"edge: a call into another object", func(p *program, main dce.Node) {
			p.call(main, p.method(lib, "F"))
		}},
		{"edge: a variable use of a method", func(p *program, main dce.Node) {
			p.edge(dce.VariableUse, main, p.method(top, "M"), "")
		}},
		{"edge: a label use through an instance", func(p *program, main dce.Node) {
			p.instance(top, "O", lib)
			p.edge(dce.LabelUse, main, p.region(lib, 0, 1), "O")
		}},
		{"edge: a child call through no instance", func(p *program, main dce.Node) {
			p.edge(dce.ChildCall, main, p.method(lib, "F"), "")
		}},
		{"edge: a constant use of a method", func(p *program, main dce.Node) {
			p.edge(dce.ConstantUse, main, p.method(top, "M"), "")
		}},
		{"edge: no kind", func(p *program, main dce.Node) {
			p.edge(0, main, p.method(top, "M"), "")
		}},
		{"pin: a variable of another object", func(p *program, main dce.Node) {
			_, v := p.vars(lib, 0, "A")
			p.pin(main, v[0], dce.AddressTaken, dce.RunTime, 9)
		}},
		{"pin: from a variable", func(p *program, _ dce.Node) {
			_, v := p.vars(top, 0, "A", "B")
			p.pin(v[0], v[1], dce.AddressTaken, dce.RunTime, 9)
		}},
		{"pin: to a method", func(p *program, main dce.Node) {
			p.pin(main, p.method(top, "M"), dce.AddressTaken, dce.RunTime, 9)
		}},
		{"pin: no class", func(p *program, main dce.Node) {
			_, v := p.vars(top, 0, "A")
			p.pin(main, v[0], dce.AddressTaken, 0, 9)
		}},
		{"pin: a reason of a join", func(p *program, main dce.Node) {
			_, v := p.vars(top, 0, "A")
			p.pin(main, v[0], dce.RunOn, dce.RunTime, 9)
		}},
		{"join: not neighbours", func(p *program, _ dce.Node) {
			r0, _, r2 := p.region(top, 0, 1), p.region(top, 1, 1), p.region(top, 2, 1)
			p.join(r0, r2, dce.RunOn, 9)
		}},
		{"join: B before A", func(p *program, _ dce.Node) {
			r0, r1 := p.region(top, 0, 1), p.region(top, 1, 1)
			p.join(r1, r0, dce.RunOn, 9)
		}},
		{"join: two objects", func(p *program, _ dce.Node) {
			p.region(lib, 0, 1)
			p.join(p.region(top, 0, 1), p.region(lib, 1, 1), dce.RunOn, 9)
		}},
		{"join: two kinds", func(p *program, _ dce.Node) {
			s, _ := p.vars(top, 0, "A")
			p.join(s, p.region(top, 0, 1), dce.ConstantCrossing, 9)
		}},
		{"join: code running on between VAR statements", func(p *program, _ dce.Node) {
			s0, _ := p.vars(top, 0, "A")
			s1, _ := p.vars(top, 1, "B")
			p.join(s0, s1, dce.RunOn, 9)
		}},
		{"join: a reason of a pin", func(p *program, _ dce.Node) {
			p.join(p.region(top, 0, 1), p.region(top, 1, 1), dce.HubAddress, 9)
		}},
		{"keep comment: no kind", func(p *program, _ dce.Node) {
			p.keep(top, 0, 2, 1, 3)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newProgram()
			main := p.method(top, "MAIN")
			tc.record(p, main)
			if tc.name != "root: not a method" {
				p.g.SetRoot(main)
			}
			wantInternal(t, p, dce.ErrMismatch)
		})
	}
}

// The emit pass asking of a node the analysis pass never declared gets no
// answer.
func TestKeptUndeclared(t *testing.T) {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.g.SetRoot(main)
	res := p.mark(t)
	if kept, ok := res.Kept(dce.MethodNode(top, "GONE")); ok || kept {
		t.Errorf("Kept(undeclared) = %v, %v; want false, false", kept, ok)
	}
	if kept, ok := res.Kept(main); !ok || !kept {
		t.Errorf("Kept(root) = %v, %v; want true, true", kept, ok)
	}
}
