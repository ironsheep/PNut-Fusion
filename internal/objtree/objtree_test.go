package objtree_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/objtree"
)

// tree is a program's objects: a name, the bytes its own distilling removes,
// and its declarations.
type tree struct {
	name    string
	removed int
	subs    []*tree
}

// fake is a target over a tree. Its sources and declarations are the trees,
// and what an object compiles to is its name with its children's results in
// brackets.
type fake struct {
	log    []string
	failAt string // the step that fails: "Load x", "Begin x", "Adopt x" or "Finish x"
	err    error
	// fails are more steps that fail, each with its error.
	fails map[string]error
}

var errTooDeep = errors.New("too deep")

func (f *fake) step(s string) error {
	f.log = append(f.log, s)
	if s == f.failAt {
		return f.err
	}
	return f.fails[s]
}

func (f *fake) Load(d *tree) (*tree, error) { return d, f.step("Load " + d.name) }

func (f *fake) TooDeep(d *tree) error {
	f.log = append(f.log, "TooDeep "+d.name)
	return errTooDeep
}

func (f *fake) Begin(src, _ *tree, _ int) (objtree.Unit[*tree, string], error) {
	return &unit{f: f, t: src}, f.step("Begin " + src.name)
}

type unit struct {
	f        *fake
	t        *tree
	children []string
}

func (u *unit) Children() []*tree { return u.t.subs }

func (u *unit) Adopt(children []string) error {
	u.children = children
	return u.f.step("Adopt " + u.t.name)
}

func (u *unit) Finish() (string, int, error) {
	r := u.t.name
	if len(u.children) > 0 {
		r += "(" + strings.Join(u.children, ",") + ")"
	}
	return r, u.t.removed, u.f.step("Finish " + u.t.name)
}

func compile(f *fake, top *tree, levels int) (string, int, error) {
	return objtree.Compile[*tree, *tree, string](f, top, objtree.Limits{Levels: levels})
}

// chain is n objects, each declaring the next; the last is named "last".
func chain(n int) *tree {
	t := &tree{name: "last"}
	for range n - 1 {
		t = &tree{name: "x", subs: []*tree{t}}
	}
	return t
}

// Objects compile depth first, in declaration order: a parent is begun before
// its children, and finished after them, and what each returns reaches its
// parent in the order the parent declared them.
func TestCompileGoesDepthFirstInDeclarationOrder(t *testing.T) {
	a := &tree{name: "a", subs: []*tree{{name: "a1"}, {name: "a2"}}}
	top := &tree{name: "top", subs: []*tree{a, {name: "b"}}}
	f := &fake{}
	got, _, err := compile(f, top, 16)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"Begin top",
		"Load a", "Begin a",
		"Load a1", "Begin a1", "Adopt a1", "Finish a1",
		"Load a2", "Begin a2", "Adopt a2", "Finish a2",
		"Adopt a", "Finish a",
		"Load b", "Begin b", "Adopt b", "Finish b",
		"Adopt top", "Finish top",
	}
	if !slices.Equal(f.log, want) {
		t.Errorf("steps\n got %q\nwant %q", f.log, want)
	}
	if want := "top(a(a1,a2),b)"; got != want {
		t.Errorf("result %q, want %q", got, want)
	}
}

// The bytes removed are totalled over the whole subtree, not only over the
// children of the top, and not twice.
func TestCompileTotalsTheRemovedBytesOverTheSubtree(t *testing.T) {
	top := &tree{name: "top", removed: 1, subs: []*tree{
		{name: "a", removed: 10, subs: []*tree{{name: "a1", removed: 100}}},
		{name: "b", removed: 1000},
	}}
	_, got, err := compile(&fake{}, top, 16)
	if err != nil {
		t.Fatal(err)
	}
	if got != 1111 {
		t.Errorf("removed %d, want 1111", got)
	}
}

// Objects nest to the number of levels given, the top object's among them.
func TestCompileStopsAtTheLimit(t *testing.T) {
	if _, _, err := compile(&fake{}, chain(4), 4); err != nil {
		t.Errorf("4 levels in a limit of 4: %v", err)
	}
	f := &fake{}
	_, _, err := compile(f, chain(5), 4)
	if !errors.Is(err, errTooDeep) {
		t.Fatalf("5 levels in a limit of 4: error %v, want TooDeep", err)
	}
	// The declaration is loaded and then refused, by name: the fifth object is
	// not begun.
	if got, want := f.log[len(f.log)-2:], []string{"Load last", "TooDeep last"}; !slices.Equal(got, want) || begun(f) != 4 {
		t.Errorf("steps %q: the fifth object must be loaded, refused, and not begun", f.log)
	}
}

// begun counts the objects the walk began.
func begun(f *fake) int {
	n := 0
	for _, s := range f.log {
		if strings.HasPrefix(s, "Begin ") {
			n++
		}
	}
	return n
}

// With DepthBeforeLoad, a declaration past the limit is refused before its
// file is loaded, as OpenSpin refuses it; the depth is still the same.
func TestCompileChecksTheDepthBeforeLoading(t *testing.T) {
	limits := objtree.Limits{Levels: 4, DepthBeforeLoad: true}
	if _, _, err := objtree.Compile[*tree, *tree, string](&fake{}, chain(4), limits); err != nil {
		t.Errorf("4 levels in a limit of 4: %v", err)
	}
	f := &fake{}
	_, _, err := objtree.Compile[*tree, *tree, string](f, chain(5), limits)
	if !errors.Is(err, errTooDeep) {
		t.Fatalf("5 levels in a limit of 4: error %v, want TooDeep", err)
	}
	if got, want := f.log[len(f.log)-2:], []string{"Begin x", "TooDeep last"}; !slices.Equal(got, want) || begun(f) != 4 {
		t.Errorf("steps %q: the fifth object must be refused before it is loaded", f.log)
	}
	// So a file that cannot be loaded, past the limit, is reported as too
	// deep, where the other order reports the load.
	boom := errors.New("boom")
	f = &fake{failAt: "Load last", err: boom}
	if _, _, err := objtree.Compile[*tree, *tree, string](f, chain(5), limits); !errors.Is(err, errTooDeep) {
		t.Errorf("depth first: error %v, want TooDeep", err)
	}
	f = &fake{failAt: "Load last", err: boom}
	if _, _, err := compile(f, chain(5), 4); !errors.Is(err, boom) {
		t.Errorf("load first: error %v, want the load's", err)
	}
}

// A step that fails ends the walk there: nothing after it runs, and the
// target's error is returned as it was.
func TestCompileEndsAtTheFirstFailure(t *testing.T) {
	boom := errors.New("boom")
	for _, step := range []string{"Begin top", "Load a", "Begin a1", "Finish a1", "Adopt a", "Finish b"} {
		top := &tree{name: "top", removed: 5, subs: []*tree{
			{name: "a", removed: 3, subs: []*tree{{name: "a1"}}},
			{name: "b"},
		}}
		f := &fake{failAt: step, err: boom}
		_, removed, err := compile(f, top, 16)
		if !errors.Is(err, boom) || removed != 0 {
			t.Errorf("%s: error %v, removed %d", step, err, removed)
		}
		if got := f.log[len(f.log)-1]; got != step {
			t.Errorf("%s: the walk went on to %q", step, got)
		}
	}
}
