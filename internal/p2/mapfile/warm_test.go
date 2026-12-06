package mapfile_test

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A program built with the object cache has the memory map of one built
// without: the map is written from what the compile recorded, and an object a
// hit skips has to bring its record back from its entry, down to the constants
// each OBJ line set.

// coldThenWarm builds top with the cache emptied first, and again with the
// cache as the first build left it, and returns the two maps without their
// Generated lines.
func coldThenWarm(t testing.TB, dir, top string) (cold, warm string) {
	t.Helper()
	cacheDir := filepath.Join(dir, ".wc-cache")
	build(t, dir, top, "-m", "--cache", "--cache-clear", "--cache-dir", cacheDir)
	cold = stripGenerated(readMap(t, dir, top))
	build(t, dir, top, "-m", "--cache", "--cache-dir", cacheDir)
	warm = stripGenerated(readMap(t, dir, top))
	return cold, warm
}

func TestWarmCacheMapEqualsColdOnEveryShape(t *testing.T) {
	for _, s := range shapesWhere(t, compiles) {
		t.Run(s.Name, func(t *testing.T) {
			cold, warm := coldThenWarm(t, stageShape(t, s), s.Top)
			if warm != cold {
				t.Errorf("the warm map differs from the cold one:\n--- cold\n%s\n--- warm\n%s", cold, warm)
			}
		})
	}
}

func TestWarmCacheMapEqualsColdOnTheSpecExample(t *testing.T) {
	cold, warm := coldThenWarm(t, stageSpec(t), specTop)
	if warm != cold {
		t.Errorf("the warm map differs from the cold one:\n--- cold\n%s\n--- warm\n%s", cold, warm)
	}
}

// The Overrides cell of a warm build is the cold one: the OBJ line that set the
// constants is in a file the hit never reads.
func TestWarmCacheMapKeepsTheOverridesCell(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"child.spin2": floatChild, "top.spin2": floatTop})
	cold, warm := coldThenWarm(t, dir, "top.spin2")
	const want = "RATE=2.5,GAIN=-1,MAXV=-1,TINY=0.000001"
	for name, text := range map[string]string{"cold": cold, "warm": warm} {
		m := parseMap(t, text)
		if len(m.Tree) != 2 || m.Tree[1].Overrides != want {
			t.Errorf("%s: tree %+v, want the Overrides cell %q", name, m.Tree, want)
		}
	}
	if warm != cold {
		t.Errorf("the warm map differs from the cold one:\n--- cold\n%s\n--- warm\n%s", cold, warm)
	}
	if !regexp.MustCompile(`KID`).MatchString(warm) {
		t.Error("the warm map does not name KID")
	}
}
