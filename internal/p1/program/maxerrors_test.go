package program

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/prune"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// listFiles are the files of the errors of err, which must be an
// *errlist.List, in its order.
func listFiles(t *testing.T, err error) []string {
	t.Helper()
	l, ok := errors.AsType[*errlist.List](err)
	if !ok {
		t.Fatalf("error %v (%T), want an *errlist.List", err, err)
	}
	var files []string
	for _, e := range l.Errs {
		p, ok := errors.AsType[errlist.Placed](e)
		if !ok {
			t.Fatalf("%v (%T) is not placed", e, e)
		}
		file, _, _ := p.Place()
		files = append(files, file)
	}
	return files
}

// threeErrors is a program whose top declares three children, each with an
// error: a's and c's in a method, found as each finishes, b's in a CON block,
// found in its first pass.
var threeErrors = map[string]string{
	"top.spin": "OBJ\n  a : \"a\"\n  b : \"b\"\n  c : \"c\"\nPUB main\n  a.go\n  b.go\n  c.go\n",
	"a.spin":   "PUB go | x\n  x := missing_a\n",
	"b.spin":   "CON\n  K = 5 *\nPUB go\n",
	"c.spin":   "PUB go | y\n  y := missing_c\n",
}

// With Config.Errors the compile goes on past a failed child to its siblings,
// and returns every error, in the order found, as a list; without it, the
// first error ends the compile, and is returned as it is. The compile of a
// removal reports the same list: its analysis compile is the one that collects.
func TestCompileCollectsTheErrorsOfEveryChild(t *testing.T) {
	dir := writeFiles(t, threeErrors)
	want := []string{"a.spin", "b.spin", "c.spin"}
	res, err := compileIn(dir, "top.spin", Config{Errors: &errlist.Policy{}})
	if got := listFiles(t, err); !slices.Equal(got, want) {
		t.Errorf("errors in %q, want %q", got, want)
	}
	// An error is placed where it is printed, to the column of the item it
	// blames.
	l, _ := errors.AsType[*errlist.List](err)
	first, _ := errors.AsType[errlist.Placed](l.Errs[0])
	if file, line, column := first.Place(); file != "a.spin" || line != 2 || column != 8 {
		t.Errorf("a's error placed at %s:%d:%d, want a.spin:2:8", file, line, column)
	}
	if res == nil || len(res.Opened) != 4 {
		t.Errorf("the result of the failed compile does not hold the four files it opened: %+v", res)
	}
	_, err = compileIn(dir, "top.spin", Config{})
	if e, ok := errors.AsType[*Error](err); !ok || e.File != "a.spin" {
		t.Errorf("no policy: error %v (%T), want a's *Error", err, err)
	}
	_, err = prune.Run(NewProgram(Config{Top: "top.spin", Files: source.Tree{Root: dir}, EepromSize: DefaultEepromSize, Errors: &errlist.Policy{}}))
	if got := listFiles(t, err); !slices.Equal(got, want) {
		t.Errorf("under removal: errors in %q, want %q", got, want)
	}
}

// A child that fails leaves the walk where a child that compiled would: the
// next sibling is reached at its own level, not at the level of the deepest
// object the failed child began, and is preprocessed without the defines of
// the objects below the failed child, which a parent that finishes undoes. So
// the sibling's #ifdef of a grandchild's define is not taken, and reports
// nothing. Under removal the analysis compile walks the same way.
func TestAFailedChildLeavesTheWalkWhereItStood(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "' top\nOBJ\n  a : \"a\"\n  b : \"b\"\nPUB main\n  a.go\n  b.go\n",
		"a.spin":   "' a\nOBJ\n  a1 : \"a1\"\nPUB go\n  a1.go\n",
		"a1.spin":  "' a1\n#define LEAK 1\nCON\n  K = 5 *\nPUB go\n",
		"b.spin":   "' b\n#ifdef LEAK\nCON\n  K = 5 *\n#endif\nPUB go\n",
	})
	for _, reload := range []bool{false, true} {
		cfg := Config{Preprocess: preproc.Unified(), ReloadParents: reload, Errors: &errlist.Policy{}}
		_, reached, err := compileWatched(dir, "top.spin", cfg)
		if want := []reach{{1, "a.spin"}, {2, "a1.spin"}, {1, "b.spin"}}; !slices.Equal(reached, want) {
			t.Errorf("ReloadParents %v: reached %v, want %v", reload, reached, want)
		}
		if got := listFiles(t, err); !slices.Equal(got, []string{"a1.spin"}) {
			t.Errorf("ReloadParents %v: errors in %q, want a1's alone", reload, got)
		}
		cfg.Top, cfg.Files, cfg.EepromSize = "top.spin", source.Tree{Root: dir}, DefaultEepromSize
		_, err = prune.Run(NewProgram(cfg))
		if got := listFiles(t, err); !slices.Equal(got, []string{"a1.spin"}) {
			t.Errorf("ReloadParents %v, under removal: errors in %q, want a1's alone", reload, got)
		}
	}
}
