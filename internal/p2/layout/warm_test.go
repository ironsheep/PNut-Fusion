package layout_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/layout"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
	"github.com/ironsheep/PNut-Fusion/internal/testkit/mapcheck"
)

// A program built with the object cache has the layout of one built without:
// the objects a hit skips come back from the entry with their symbols, their
// variable sizes and their overrides, and the tree of declarations under them.

// withCache compiles top twice with the object cache in a folder of its own,
// the first filling it and the second served from it, and returns both.
func withCache(t testing.TB, dir, top string, debug bool) (fill, warm *testkit.Compiled) {
	t.Helper()
	cacheDir := filepath.Join(t.TempDir(), "cache")
	fill = testkit.CompileCached(t, dir, top, debug, cacheDir)
	warm = testkit.CompileCached(t, dir, top, debug, cacheDir)
	return fill, warm
}

// sameLayout fails the test unless a program compiled with the cache has the
// layout, and the record the layout is read from, of the same program
// compiled without it.
func sameLayout(t testing.TB, what string, want run, got *testkit.Compiled) {
	t.Helper()
	l, err := got.Result.Layout()
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	if !reflect.DeepEqual(l, want.layout) {
		t.Errorf("%s: the layout differs from the uncached one", what)
	}
	if !reflect.DeepEqual(normalized(got.Result.Record), normalized(want.input)) {
		t.Errorf("%s: the record of the compile differs from the uncached one", what)
	}
}

// normalized is the record with no variable sizes held as an empty map and not
// a nil one, which are the same record.
func normalized(in layout.Input) layout.Input {
	var walk func(n *layout.Node) *layout.Node
	walk = func(n *layout.Node) *layout.Node {
		c := *n
		if len(c.Variant.VarSizes) == 0 {
			c.Variant.VarSizes = nil
		}
		c.Children = nil
		for _, kid := range n.Children {
			c.Children = append(c.Children, walk(kid))
		}
		return &c
	}
	in.Top = walk(in.Top)
	return in
}

func TestWarmCacheLayoutEqualsUncachedOnEveryShape(t *testing.T) {
	type program struct {
		name, top string
		dir       func(testing.TB) string
	}
	var programs []program
	for _, s := range loadShapes(t) {
		if s.CompileError == nil {
			programs = append(programs, program{s.Name, s.Top, func(t testing.TB) string { return testkit.StageFiles(t, shapesRel, s.Files...) }})
		}
	}
	programs = append(programs, program{"spec-example", "map_demo.spin2", func(t testing.TB) string { return testkit.StageFiles(t, specRel, specFiles...) }})
	for _, p := range programs {
		for _, debug := range []bool{false, true} {
			name := p.name
			if debug {
				name += " -d"
			}
			t.Run(name, func(t *testing.T) {
				dir := p.dir(t)
				reference := compileIn(t, dir, p.top, debug)
				fill, warm := withCache(t, dir, p.top, debug)
				sameLayout(t, "fill", reference, fill)
				sameLayout(t, "warm", reference, warm)
				if reference.layout.Pasm {
					return
				}
				// What the warm build lays out is what the decoder reads of its image.
				w, err := warm.Result.Layout()
				if err != nil {
					t.Fatal(err)
				}
				raw, err := mapcheck.ParseListingImage(warm.Listing())
				if err != nil {
					t.Fatal(err)
				}
				if problems := compare(w, mapcheck.Decode(raw)); len(problems) > 0 {
					t.Error(strings.Join(problems, "\n"))
				}
			})
		}
	}
}
