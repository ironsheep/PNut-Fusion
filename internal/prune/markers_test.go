package prune_test

import (
	"cmp"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
)

// placed is a compile error of a line of a file.
type placed struct {
	file string
	line int
}

func (e placed) Error() string { return e.file + ":" + strconv.Itoa(e.line) + ": compile error" }

func (e placed) Place() (string, int, int) { return e.file, e.line, 1 }

// collecting is a program whose analysis compile reports the errors errs, with
// a collector of the policy, and records what record does; the last of errs is
// one nothing can be found past when barrier is set. Its facts are facts, with
// the collector.
type collecting struct {
	policy  *errlist.Policy
	errs    []error
	barrier bool
	facts   prune.Facts
	record  func(g *dce.Graph)

	emitted, plained int
}

func (p *collecting) Analyze(g *dce.Graph) (prune.Facts, error) {
	if p.record != nil {
		p.record(g)
	}
	c := errlist.New(p.policy)
	f := p.facts
	f.Errors = c
	var end error
	for i, err := range p.errs {
		if p.barrier && i == len(p.errs)-1 {
			end = c.Stop(err)
			break
		}
		if end = c.Add(err); end != nil {
			break
		}
	}
	if end == nil && c.Held() {
		end = errlist.ErrRecorded
	}
	return f, c.Err(end)
}

func (p *collecting) Emit(*dce.Result) (string, error) { p.emitted++; return "emit", nil }

func (p *collecting) Plain() (string, error) { p.plained++; return "plain", nil }

func (p *collecting) Deferred(error) bool { return false }

// keepError is a keep marker error the mark reports, with its object.
type keepError struct {
	key  dce.Key
	err  *dce.MarkerError
	kind dce.KeepKind
	next int
}

// marked records a program of one object, K, rooted at MAIN, with the keep
// comments keeps.
func marked(keeps ...keepError) func(g *dce.Graph) {
	return func(g *dce.Graph) {
		rooted(g)
		for _, k := range keeps {
			g.AddKeeps(k.key, dce.KeepComment{Kind: k.kind, At: k.err.At, Prev: k.err.At.Line - 1, Next: k.next})
		}
	}
}

// keepAt is the keep comment of kind at line of file of K, whose error is msg,
// and the line of the token after it next.
func keepAt(file string, line int, kind dce.KeepKind, msg string, next int) keepError {
	return keepError{key: "K", err: &dce.MarkerError{At: dce.Pos{File: file, Line: line}, Msg: msg}, kind: kind, next: next}
}

const (
	noBegin = "Spin2_Keep_End has no Spin2_Keep_Begin; add one above what it keeps, or remove it"
	noEnd   = "Spin2_Keep_Begin has no Spin2_Keep_End; add one below what it keeps"
	nothing = "Spin2_Keep has nothing to keep; put it at the end of a PUB or PRI line, or above the variable, object or data it keeps"
)

// pairing is two pairing errors, in two files of K, in the order of the walk.
func pairing() []keepError {
	ks := []keepError{keepAt("top", 9, dce.KeepEnd, noBegin, 10), keepAt("inc", 4, dce.KeepBegin, noEnd, 5)}
	slices.SortFunc(ks, func(a, b keepError) int {
		return cmp.Or(strings.Compare(a.err.At.File, b.err.At.File), cmp.Compare(a.err.At.Line, b.err.At.Line))
	})
	return ks
}

// texts are the messages of errs.
func texts(errs ...error) []string {
	out := make([]string, len(errs))
	for i, err := range errs {
		out[i] = err.Error()
	}
	return out
}

// runList runs p and returns the list it fails with.
func runList(t *testing.T, p *collecting) *errlist.List {
	t.Helper()
	out, err := prune.Run(p)
	l, ok := errors.AsType[*errlist.List](err)
	if !ok {
		t.Fatalf("error %v, want a list", err)
	}
	if out.Result != "" || p.emitted != 0 || p.plained != 0 {
		t.Errorf("result %q, emitted %d, plained %d after errors", out.Result, p.emitted, p.plained)
	}
	return l
}

var (
	e1, e2, e3 = placed{"top", 2}, placed{"top", 3}, placed{"inc", 7}
	unlimited  = &errlist.Policy{}
)

// After an analysis with errors that went on to its end, the markers that do
// not pair up are reported after the compile's errors, in the walk's order; a
// marker with nothing to keep is not checked.
func TestRunReportsPairingErrorsAfterTheCompiles(t *testing.T) {
	ks := pairing()
	p := &collecting{policy: unlimited, errs: []error{e1, e2}, facts: prune.Facts{Root: true},
		record: marked(append([]keepError{keepAt("top", 5, dce.Keep, nothing, 6)}, ks...)...)}
	l := runList(t, p)
	want := texts(e1, e2, ks[0].err, ks[1].err)
	if got := texts(l.Errs...); !slices.Equal(got, want) {
		t.Errorf("errors\n  %q\nwant\n  %q", got, want)
	}
	if l.More || l.Stopped {
		t.Errorf("more %t, stopped %t; want neither", l.More, l.Stopped)
	}
}

// When the compile's errors fill the limit, the first pairing error is the one
// past it: the list says there are more.
func TestRunPairingErrorPastTheLimit(t *testing.T) {
	p := &collecting{policy: &errlist.Policy{Max: 2}, errs: []error{e1, e2}, facts: prune.Facts{Root: true}, record: marked(pairing()...)}
	l := runList(t, p)
	if got, want := texts(l.Errs...), texts(e1, e2); !slices.Equal(got, want) || !l.More {
		t.Errorf("errors %q, more %t; want %q and more", got, l.More, want)
	}
}

// No marker error is reported after the compile's errors where removal would
// not apply, nor when the compile was cut off at its limit or stopped at an
// error nothing can be found past.
func TestRunNoPairingErrorsAfterTheCompiles(t *testing.T) {
	guard := []dce.Pos{{File: "top", Line: 6}}
	cases := []struct {
		name    string
		p       *collecting
		want    []error
		more    bool
		stopped bool
	}{
		{"no root", &collecting{policy: unlimited, errs: []error{e1}}, []error{e1}, false, false},
		{"a guard", &collecting{policy: unlimited, errs: []error{e1}, facts: prune.Facts{Root: true, Guards: guard}}, []error{e1}, false, false},
		{"cut at the limit", &collecting{policy: &errlist.Policy{Max: 2}, errs: []error{e1, e2, e3}, facts: prune.Facts{Root: true}},
			[]error{e1, e2}, true, true},
		{"a barrier", &collecting{policy: unlimited, errs: []error{e1, e3}, barrier: true, facts: prune.Facts{Root: true}},
			[]error{e1, e3}, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.p.record = marked(pairing()...)
			l := runList(t, tc.p)
			if got, want := texts(l.Errs...), texts(tc.want...); !slices.Equal(got, want) || l.More != tc.more || l.Stopped != tc.stopped {
				t.Errorf("errors %q, more %t, stopped %t; want %q, %t, %t", got, l.More, l.Stopped, want, tc.more, tc.stopped)
			}
		})
	}
}

// An analysis with no error, with a collector, has every marker error the mark
// finds reported, until one with nothing to keep, which ends them; nothing is
// emitted.
func TestRunReportsMarkerErrorsOfAProgramWithoutErrors(t *testing.T) {
	ks := pairing()
	p := &collecting{policy: unlimited, facts: prune.Facts{Root: true}, record: marked(ks...)}
	l := runList(t, p)
	if got, want := texts(l.Errs...), texts(ks[0].err, ks[1].err); !slices.Equal(got, want) || l.More || l.Stopped {
		t.Errorf("errors %q, more %t, stopped %t; want %q", got, l.More, l.Stopped, want)
	}

	// A Keep with nothing to keep in a file walked first ends the walk.
	stop := keepAt("a", 1, dce.Keep, nothing, 2)
	p = &collecting{policy: unlimited, facts: prune.Facts{Root: true}, record: marked(append(ks, stop)...)}
	l = runList(t, p)
	if got, want := texts(l.Errs...), texts(stop.err); !slices.Equal(got, want) || !l.Stopped {
		t.Errorf("errors %q, stopped %t; want %q and stopped", got, l.Stopped, want)
	}
}
