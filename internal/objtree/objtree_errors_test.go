package objtree_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/objtree"
)

// placed is an error at a line of an object's file.
type placed struct {
	file string
	line int
}

func (e *placed) Error() string             { return "error" }
func (e *placed) Place() (string, int, int) { return e.file, e.line, 1 }
func failure(file string, line int) error   { return &placed{file, line} }

// deepFake is a fake whose TooDeep is an error at a place, as a compiler's is.
type deepFake struct{ fake }

func (f *deepFake) TooDeep(d *tree) error {
	f.log = append(f.log, "TooDeep "+d.name)
	return failure("deep", 1)
}

// places are the places of the errors a collector ended with.
func places(t *testing.T, err error) []string {
	t.Helper()
	l, ok := errors.AsType[*errlist.List](err)
	if !ok {
		t.Fatalf("error %v (%T), want a *errlist.List", err, err)
	}
	var out []string
	for _, e := range l.Errs {
		p, _ := errors.AsType[errlist.Placed](e)
		file, _, _ := p.Place()
		out = append(out, file)
	}
	return out
}

// With a collector, a child that fails is reported and the walk goes on with
// its next sibling, at every level. The parent of a failed child is neither
// adopted nor finished, nor is any object above it; every other object is
// compiled, in the order a walk with no failure takes.
func TestTheWalkGoesOnPastAFailedChild(t *testing.T) {
	a := &tree{name: "a", subs: []*tree{{name: "a1"}, {name: "a2"}}}
	top := &tree{name: "top", subs: []*tree{a, {name: "b"}, {name: "c"}}}
	f := &fake{fails: map[string]error{"Finish a1": failure("a1", 3), "Begin b": failure("b", 2)}}
	c := errlist.New(&errlist.Policy{Max: 0})
	_, removed, err := objtree.Compile[*tree, *tree, string](f, top, objtree.Limits{Levels: 16, Errors: c})
	if !errors.Is(err, errlist.ErrRecorded) || removed != 0 {
		t.Fatalf("error %v, removed %d; want ErrRecorded and none", err, removed)
	}
	want := []string{
		"Begin top",
		"Load a", "Begin a",
		"Load a1", "Begin a1", "Adopt a1", "Finish a1",
		"Load a2", "Begin a2", "Adopt a2", "Finish a2",
		"Load b", "Begin b",
		"Load c", "Begin c", "Adopt c", "Finish c",
	}
	if !slices.Equal(f.log, want) {
		t.Errorf("steps\n got %q\nwant %q", f.log, want)
	}
	if got, want := places(t, c.Err(err)), []string{"a1", "b"}; !slices.Equal(got, want) {
		t.Errorf("errors in %q, want %q", got, want)
	}
}

// The walk ends where the collector refuses an error, the one past its limit,
// and returns that error as the target gave it.
func TestTheWalkEndsWhereTheCollectorRefuses(t *testing.T) {
	top := &tree{name: "top", subs: []*tree{{name: "a"}, {name: "b"}, {name: "c"}, {name: "d"}}}
	third := failure("c", 1)
	f := &fake{fails: map[string]error{"Begin a": failure("a", 1), "Begin b": failure("b", 1), "Begin c": third}}
	c := errlist.New(&errlist.Policy{Max: 2})
	_, _, err := objtree.Compile[*tree, *tree, string](f, top, objtree.Limits{Levels: 16, Errors: c})
	if !errors.Is(err, third) {
		t.Fatalf("error %v, want the third, which the collector refused", err)
	}
	if got := f.log[len(f.log)-1]; got != "Begin c" {
		t.Errorf("the walk went on to %q after the refusal", got)
	}
	l, _ := errors.AsType[*errlist.List](c.Err(err))
	if got, want := places(t, l), []string{"a", "b"}; !slices.Equal(got, want) || !l.More {
		t.Errorf("errors in %q, More %v; want %q and more", got, l.More, want)
	}
}

// A declaration too deep fails its parent at once, whichever order the depth
// is checked in: the declarations after it are as deep, so none of them is
// loaded or reported.
func TestADeclarationTooDeepEndsItsParentsChildren(t *testing.T) {
	for _, before := range []bool{false, true} {
		x := &tree{name: "x", subs: []*tree{{name: "deep1"}, {name: "deep2"}}}
		top := &tree{name: "top", subs: []*tree{x, {name: "b"}}}
		f := &deepFake{}
		c := errlist.New(&errlist.Policy{Max: 0})
		_, _, err := objtree.Compile[*tree, *tree, string](f, top, objtree.Limits{Levels: 2, DepthBeforeLoad: before, Errors: c})
		for _, s := range f.log {
			if s == "Load deep2" || s == "TooDeep deep2" {
				t.Errorf("depth before load %v: the walk went on to %q", before, s)
			}
		}
		if !slices.Contains(f.log, "Finish b") {
			t.Errorf("depth before load %v: the sibling of the failed parent was not compiled: %q", before, f.log)
		}
		if got := places(t, c.Err(err)); !slices.Equal(got, []string{"deep"}) {
			t.Errorf("depth before load %v: errors in %q, want the one", before, got)
		}
	}
}

// resumeFake is a deepFake whose units are Resumers, which log each Resume.
type resumeFake struct{ deepFake }

type resumeUnit struct{ *unit }

func (u resumeUnit) Resume() { u.f.log = append(u.f.log, "Resume "+u.t.name) }

func (f *resumeFake) Begin(src, d *tree, depth int) (objtree.Unit[*tree, string], error) {
	u, err := f.fake.Begin(src, d, depth)
	return resumeUnit{u.(*unit)}, err
}

// The walk tells a parent that is a Resumer of each failed child it goes on
// past, before it loads the next one, whether the child failed in its load,
// its first pass or below it; checking the depth before the load, as a P1
// compile does. A declaration too deep has no next child, since every one
// after it is as deep, so its parent is not told. With no collector the first
// error ends the walk, and no parent is told.
func TestTheWalkTellsTheParentOfAFailedChild(t *testing.T) {
	// a1 fails in its first pass, b in its load, and d1's child is past the
	// three levels.
	program := func() *tree {
		a := &tree{name: "a", subs: []*tree{{name: "a1"}, {name: "a2"}}}
		d := &tree{name: "d", subs: []*tree{{name: "d1", subs: []*tree{{name: "d11"}}}, {name: "d2"}}}
		return &tree{name: "top", subs: []*tree{a, {name: "b"}, d, {name: "c"}}}
	}
	fails := map[string]error{"Begin a1": failure("a1", 1), "Load b": failure("b", 1)}
	f := &resumeFake{deepFake{fake{fails: fails}}}
	limits := objtree.Limits{Levels: 3, DepthBeforeLoad: true, Errors: errlist.New(&errlist.Policy{})}
	_, _, err := objtree.Compile[*tree, *tree, string](f, program(), limits)
	if !errors.Is(err, errlist.ErrRecorded) {
		t.Fatalf("error %v, want ErrRecorded", err)
	}
	want := []string{
		"Begin top",
		"Load a", "Begin a",
		"Load a1", "Begin a1", "Resume a",
		"Load a2", "Begin a2", "Adopt a2", "Finish a2",
		"Resume top",
		"Load b", "Resume top",
		"Load d", "Begin d",
		"Load d1", "Begin d1", "TooDeep d11",
		"Resume d",
		"Load d2", "Begin d2", "Adopt d2", "Finish d2",
		"Resume top",
		"Load c", "Begin c", "Adopt c", "Finish c",
	}
	if !slices.Equal(f.log, want) {
		t.Errorf("steps\n got %q\nwant %q", f.log, want)
	}

	f = &resumeFake{deepFake{fake{fails: fails}}}
	limits.Errors = nil
	if _, _, err := objtree.Compile[*tree, *tree, string](f, program(), limits); !errors.Is(err, fails["Begin a1"]) {
		t.Errorf("no collector: error %v, want a1's", err)
	}
	if got := f.log[len(f.log)-1]; got != "Begin a1" {
		t.Errorf("no collector: the walk went on to %q", got)
	}
}

// An error with no place ends the walk where it is met, even with room in
// the collector, and is returned as the target gave it.
func TestAnErrorWithNoPlaceEndsTheWalk(t *testing.T) {
	boom := errors.New("boom")
	top := &tree{name: "top", subs: []*tree{{name: "a"}, {name: "b"}}}
	f := &fake{failAt: "Load a", err: boom}
	_, _, err := objtree.Compile[*tree, *tree, string](f, top, objtree.Limits{Levels: 16, Errors: errlist.New(&errlist.Policy{})})
	if !errors.Is(err, boom) {
		t.Errorf("error %v, want the target's", err)
	}
	if got := f.log[len(f.log)-1]; got != "Load a" {
		t.Errorf("the walk went on to %q", got)
	}
}
