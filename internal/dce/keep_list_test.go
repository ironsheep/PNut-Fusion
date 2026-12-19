package dce_test

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

const (
	nothingMsg   = "Spin2_Keep has nothing to keep; put it at the end of a PUB or PRI line, or above the variable, object or data it keeps"
	noBeginMsg   = "Spin2_Keep_End has no Spin2_Keep_Begin; add one above what it keeps, or remove it"
	noEndMsg     = "Spin2_Keep_Begin has no Spin2_Keep_End; add one below what it keeps"
	nestedMsg    = "Spin2_Keep_Begin is not allowed inside another keep pair; put a Spin2_Keep_End before it"
	noBetweenMsg = "Spin2_Keep_Begin and Spin2_Keep_End have nothing to keep between them; put the variables or data to keep there"
)

// markerAt is a marker error, as the walk reports it, with the object it is of.
type markerAt struct {
	key dce.Key
	at  dce.Pos
	msg string
}

// add records a keep comment of kind of key at line of file, between the lines
// prev and next, and returns the error the walk is to report there, of msg.
func add(g *dce.Graph, key dce.Key, file string, kind dce.KeepKind, line, prev, next int, msg string) markerAt {
	at := dce.Pos{File: file, Line: line}
	g.AddKeeps(key, dce.KeepComment{Kind: kind, At: at, Prev: prev, Next: next})
	return markerAt{key: key, at: at, msg: msg}
}

// walkOrder is the errors in the order of the walk of the markers: by object,
// then by file and line.
func walkOrder(errs ...markerAt) []markerAt {
	return slices.SortedFunc(slices.Values(errs), func(a, b markerAt) int {
		return cmp.Or(strings.Compare(string(a.key), string(b.key)), strings.Compare(a.at.File, b.at.File), cmp.Compare(a.at.Line, b.at.Line))
	})
}

// listOf is the list a collector made of the error err it ended with.
func listOf(t *testing.T, c *errlist.Collector, err error) *errlist.List {
	t.Helper()
	l, ok := errors.AsType[*errlist.List](c.Err(err))
	if !ok {
		t.Fatalf("error %v, want a list", c.Err(err))
	}
	return l
}

// wantMarkers checks that the list holds the marker errors want, in order.
func wantMarkers(t *testing.T, l *errlist.List, want []markerAt) {
	t.Helper()
	got := make([]string, len(l.Errs))
	for i, err := range l.Errs {
		me, ok := errors.AsType[*dce.MarkerError](err)
		if !ok {
			t.Fatalf("error %d, %v, is not a *MarkerError", i, err)
		}
		got[i] = me.Error()
	}
	wantText := make([]string, len(want))
	for i, w := range want {
		wantText[i] = (&dce.MarkerError{At: w.at, Msg: w.msg}).Error()
	}
	if !slices.Equal(got, wantText) {
		t.Errorf("markers reported\n  %q\nwant\n  %q", got, wantText)
	}
}

// rootedProgram is a program of two objects, top and lib, top's MAIN its root,
// and a variable of each.
func rootedProgram() *program {
	p := newProgram()
	main := p.method(top, "MAIN")
	p.vars(top, 0, "A")
	p.instance(top, "O", lib)
	p.method(lib, "F")
	p.vars(lib, 0, "B")
	p.g.SetRoot(main)
	return p
}

// threeGroups records a pairing error in each of three groups: two files of
// top, and lib's file; it returns the errors in the walk's order.
func threeGroups(p *program) []markerAt {
	return walkOrder(
		add(&p.g, top, "inc.spin2", dce.KeepBegin, 2, 1, 3, noEndMsg),
		add(&p.g, top, file(top), dce.KeepEnd, 9, 8, 10, noBeginMsg),
		add(&p.g, lib, file(lib), dce.KeepEnd, 7, 6, 8, noBeginMsg),
	)
}

// Every pairing error is reported, one for each group, in the walk's order,
// which is computed from the objects' keys; the mark has no result. With the
// limit 1, and with Mark, the error is the first of them.
func TestMarkReportingReportsEveryGroup(t *testing.T) {
	p := rootedProgram()
	want := threeGroups(p)
	c := errlist.New(&errlist.Policy{})
	res, err := p.g.MarkReporting(c)
	if res != nil || !errors.Is(err, errlist.ErrRecorded) {
		t.Fatalf("result %v, error %v; want none and ErrRecorded", res, err)
	}
	l := listOf(t, c, err)
	wantMarkers(t, l, want)
	if l.More || l.Stopped {
		t.Errorf("more %t, stopped %t; want a walk to its end", l.More, l.Stopped)
	}
	for name, mark := range map[string]func() (*dce.Result, error){
		"Mark":                  p.g.Mark,
		"MarkReporting limit 1": func() (*dce.Result, error) { return p.g.MarkReporting(errlist.New(&errlist.Policy{Max: 1})) },
	} {
		res, err := mark()
		me, ok := errors.AsType[*dce.MarkerError](err)
		if res != nil || !ok || me.At != want[0].at || me.Msg != want[0].msg {
			t.Errorf("%s: result %v, error %v; want the first, %s: %s", name, res, err, want[0].at, want[0].msg)
		}
	}
}

// The limit ends the walk at the error past it, which is left out.
func TestMarkReportingStopsAtTheLimit(t *testing.T) {
	p := rootedProgram()
	want := threeGroups(p)
	c := errlist.New(&errlist.Policy{Max: 2})
	_, err := p.g.MarkReporting(c)
	l := listOf(t, c, err)
	wantMarkers(t, l, want[:2])
	if !l.More {
		t.Error("the list does not say there are more")
	}
}

// A pairing error ends its group: the walk goes on at the next group, with no
// Begin open.
func TestMarkReportingEndsAGroupAtAPairingError(t *testing.T) {
	cases := []struct {
		name  string
		keeps func(p *program) []markerAt
	}{
		{"a Begin inside a pair, then two Ends", func(p *program) []markerAt {
			add(&p.g, top, file(top), dce.KeepBegin, 1, 0, 2, "")
			nested := add(&p.g, top, file(top), dce.KeepBegin, 3, 2, 4, nestedMsg)
			add(&p.g, top, file(top), dce.KeepEnd, 5, 4, 6, "")
			add(&p.g, top, file(top), dce.KeepEnd, 7, 6, 8, "")
			return []markerAt{nested}
		}},
		{"an End with no Begin, then a Begin with no End", func(p *program) []markerAt {
			first := add(&p.g, top, file(top), dce.KeepEnd, 1, 0, 2, noBeginMsg)
			add(&p.g, top, file(top), dce.KeepBegin, 3, 2, 4, "")
			return []markerAt{first}
		}},
		{"a Begin with no End at a change of file, then a good pair", func(p *program) []markerAt {
			// inc.spin2 is walked before top.spin2, whose pair keeps A.
			unclosed := add(&p.g, top, "inc.spin2", dce.KeepBegin, 2, 1, 3, noEndMsg)
			add(&p.g, top, file(top), dce.KeepBegin, 1, 0, p.line(dce.VariableNode(top, "A")), "")
			add(&p.g, top, file(top), dce.KeepEnd, 3, p.line(dce.VariableNode(top, "A")), 4, "")
			return []markerAt{unclosed}
		}},
		{"a Begin and an End of two objects", func(p *program) []markerAt {
			return walkOrder(
				add(&p.g, lib, file(lib), dce.KeepBegin, 5, 4, 6, noEndMsg),
				add(&p.g, top, file(top), dce.KeepEnd, 9, 8, 10, noBeginMsg),
			)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := rootedProgram()
			want := tc.keeps(p)
			c := errlist.New(&errlist.Policy{})
			_, err := p.g.MarkReporting(c)
			wantMarkers(t, listOf(t, c, err), want)
		})
	}
}

// A marker with nothing to keep, and a pair with nothing between, end the walk:
// they are reported, and nothing after them, as with the limit 1.
func TestMarkReportingEndsAtAMarkerWithNothingToKeep(t *testing.T) {
	for name, keeps := range map[string]func(p *program) markerAt{
		"nothing to keep": func(p *program) markerAt {
			return add(&p.g, top, file(top), dce.Keep, 5, 4, 6, nothingMsg)
		},
		"nothing between": func(p *program) markerAt {
			first := add(&p.g, top, file(top), dce.KeepBegin, 5, 4, 6, noBetweenMsg)
			add(&p.g, top, file(top), dce.KeepEnd, 7, 6, 8, "")
			return first
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := rootedProgram()
			first := keeps(p)
			after := []markerAt{
				add(&p.g, top, file(top), dce.KeepEnd, 9, 8, 10, noBeginMsg),
				add(&p.g, top, "z.spin2", dce.KeepEnd, 2, 1, 3, noBeginMsg),
			}
			if got := walkOrder(append(after, first)...); got[0] != first {
				t.Fatalf("the marker is not walked first: %v", got)
			}
			c := errlist.New(&errlist.Policy{})
			_, err := p.g.MarkReporting(c)
			l := listOf(t, c, err)
			wantMarkers(t, l, []markerAt{first})
			if !l.Stopped {
				t.Error("the walk did not end at the marker")
			}
			_, alone := p.g.Mark()
			if me, ok := errors.AsType[*dce.MarkerError](alone); !ok || me.At != first.at || me.Msg != first.msg {
				t.Errorf("Mark: %v, want %s: %s", alone, first.at, first.msg)
			}
		})
	}
}

// CheckMarkerPairs reports the pairing errors alone, of a graph whose records
// the mark would refuse: a marker with nothing to keep, and a pair with nothing
// between, are not errors to it. With no collector it returns the first.
func TestCheckMarkerPairs(t *testing.T) {
	var g dce.Graph
	add(&g, top, file(top), dce.Keep, 2, 1, 3, "")
	add(&g, top, file(top), dce.KeepBegin, 4, 3, 5, "")
	add(&g, top, file(top), dce.KeepEnd, 6, 5, 7, "")
	add(&g, top, "inc.spin2", dce.KeepBegin, 3, 2, 4, "")
	want := walkOrder(
		add(&g, top, file(top), dce.KeepEnd, 8, 7, 9, noBeginMsg),
		add(&g, lib, file(lib), dce.KeepBegin, 3, 2, 4, noEndMsg),
		add(&g, top, "inc.spin2", dce.KeepBegin, 5, 4, 6, nestedMsg),
	)
	c := errlist.New(&errlist.Policy{})
	if err := g.CheckMarkerPairs(c); err != nil {
		t.Fatalf("error %v, want a walk to its end", err)
	}
	wantMarkers(t, listOf(t, c, nil), want)

	err := g.CheckMarkerPairs(nil)
	if me, ok := errors.AsType[*dce.MarkerError](err); !ok || me.At != want[0].at || me.Msg != want[0].msg {
		t.Errorf("no collector: %v, want %s: %s", err, want[0].at, want[0].msg)
	}
}
