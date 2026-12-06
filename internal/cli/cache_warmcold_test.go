package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The object cache is indistinguishable from a cold build: for every fixture,
// the binary, listing, memory map and object file a warm build writes are the
// bytes an uncached build writes, and so are those of the cold build that
// filled the cache. Each program is built with and without -d, so a child
// holding DEBUG has its break sites patched on the hit.
//
// The clock is fixed, so even the map's Generated line is the same, and every
// output is compared whole.

// allCacheFixtures names every file of the cache fixtures folder.
func allCacheFixtures(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(testkit.Corpus(t, "p2/CACHE-fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// sameOutputs reports each output of got that differs from want, naming the
// kind of build, and the first byte at which they part.
func sameOutputs(t *testing.T, what string, got, want *testkit.Build) {
	t.Helper()
	if got.Code != 0 || want.Code != 0 {
		t.Errorf("%s: exit %d against %d\n%s%s", what, got.Code, want.Code, got.Stderr, want.Stderr)
		return
	}
	for _, out := range []struct {
		name      string
		got, want []byte
	}{
		{".bin", got.Bin, want.Bin}, {".lst", got.Lst, want.Lst}, {".map", got.Map, want.Map}, {".obj", got.Obj, want.Obj},
	} {
		switch {
		case out.want == nil || out.got == nil:
			t.Errorf("%s: %s is missing (got %v, want %v)", what, out.name, out.got != nil, out.want != nil)
		case !bytes.Equal(out.got, out.want):
			t.Errorf("%s: %s differs (%d bytes against %d), first at byte %d", what, out.name, len(out.got), len(out.want),
				firstDiff(out.got, out.want))
		}
	}
}

func firstDiff(a, b []byte) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

// warmColdCase is one program and the options it is built with.
type warmColdCase struct {
	top   string
	flags []string
}

// warmColdTops are the programs of the cache fixtures, each the top of a tree
// of objects. A tree gives the cache what it exists for: a child that is hit,
// a grandchild that is skipped with it, siblings that share one, and the like.
var warmColdTops = []string{
	"dbg_cache_parentA", "dbg_cache_parentB",
	"expdef_parentX", "expdef_parentY", "expdef_subtree_parent",
	"inc_grand_top", "inc_nest_top",
	"optblock_rewind_parent",
	"ordfz_deep_primer", "ordfz_deep_target", "ordfz_dup_primer", "ordfz_dup_target",
	"ordfz_exp_direct", "ordfz_exp_indirect",
	"ovr_deep_top",
	"sgl_app_top",
	"sibrec_primer", "sibrec_target", "sibrec_shifted",
	"spin_dbg_cache_parent",
	"undef_top",
}

func warmColdCases() []warmColdCase {
	var cases []warmColdCase
	for _, top := range warmColdTops {
		cases = append(cases, warmColdCase{top, nil}, warmColdCase{top, []string{"-d"}})
	}
	return append(cases,
		// A -D and a -U change what the objects of the tree compile to.
		warmColdCase{"undef_top", []string{"-U", "UNDEF_SYM"}},
		warmColdCase{"undef_top", []string{"-d", "-U", "UNDEF_SYM"}},
		warmColdCase{"sgl_app_top", []string{"-U", "SGL_TRACE"}},
		warmColdCase{"expdef_parentX", []string{"-D", "SYM_Y"}},
	)
}

func TestWarmCacheEqualsUncachedOnEveryFixture(t *testing.T) {
	cases := warmColdCases()
	for _, c := range cases {
		name := c.top
		if len(c.flags) > 0 {
			name += " " + joinFlags(c.flags)
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tree := testkit.StageCache(t, allCacheFixtures(t)...)
			entry := c.top + ".spin2"
			uncached := tree.Build(testkit.Uncached, entry, c.flags...)
			cold := tree.Build(testkit.Cold, entry, c.flags...)
			warm := tree.Build(testkit.Warm, entry, c.flags...)
			sameOutputs(t, "cold against uncached", cold, uncached)
			sameOutputs(t, "warm against uncached", warm, uncached)
			if warm.Hits < 1 || warm.Misses != 0 {
				t.Errorf("the warm build was to serve the whole tree from the cache: %d hit(s), %d miss(es)", warm.Hits, warm.Misses)
			}
		})
	}
	t.Logf("%d builds compared, each uncached, cold and warm, on %d programs", len(cases), len(warmColdTops))
}

// The programs of the fixtures share one cache folder, so that most of the
// entries a build is served were stored by another program, which put other
// objects before them: their DEBUG records enter the table at other numbers, and
// their break sites are patched to match. Every program is built, in order and
// then in reverse, and each build writes what an uncached build of it writes.
func TestWarmCacheFilledByOtherProgramsEqualsUncachedOnEveryFixture(t *testing.T) {
	for _, flags := range [][]string{nil, {"-d"}} {
		t.Run(joinFlags(flags), func(t *testing.T) {
			tree := testkit.StageCache(t, allCacheFixtures(t)...)
			reference := make(map[string]*testkit.Build)
			for _, top := range warmColdTops {
				reference[top] = built(t, tree.Build(testkit.Uncached, top+".spin2", flags...))
			}
			// The first build of the cache is cold, and every later one finds what the
			// earlier programs left.
			if r := tree.Run("-q", "--cache-clear", "--cache-dir", tree.CacheDir); r.Code != 0 {
				t.Fatal(r.Stderr)
			}
			served := 0
			check := func(pass string, top string) {
				b := tree.Build(testkit.Warm, top+".spin2", flags...)
				sameOutputs(t, pass+" "+top, b, reference[top])
				served += max(b.Hits, 0)
			}
			for _, top := range warmColdTops {
				check("forward", top)
			}
			for _, top := range slices.Backward(warmColdTops) {
				check("backward", top)
			}
			if served == 0 {
				t.Error("no build was served by the cache")
			}
		})
	}
}

// The fixtures of the object corpus that are not in the cache fixtures folder.
var warmColdCorpus = []struct {
	rel, top string
	files    []string
}{
	{"OBJ-tests", "spin_test14", []string{"spin_test14.spin2", "spin_test14_child1.spin2", "spin_test14_child2.spin2"}},
	{"OBJ-tests", "spin_test23", []string{"spin_test23.spin2", "spin_test23_shared.spin2", "spin_test23_unique1.spin2", "spin_test23_unique2.spin2"}},
	{"OBJ-tests", "spin_test22", []string{"spin_test22.spin2", "spin_test22_level1.spin2", "spin_test22_level2.spin2", "spin_test22_level3.spin2"}},
	{"MAP-tests/test4-override", "override_top", []string{"override_top.spin2", "param_child.spin2"}},
}

func TestWarmCacheEqualsUncachedOnCorpusTrees(t *testing.T) {
	for _, c := range warmColdCorpus {
		for _, flags := range [][]string{nil, {"-d"}} {
			t.Run(c.top+" "+joinFlags(flags), func(t *testing.T) {
				t.Parallel()
				tree := testkit.StageCache(t, testkit.FromCorpus(t, c.rel, c.files...)...)
				entry := c.top + ".spin2"
				uncached := tree.Build(testkit.Uncached, entry, flags...)
				cold := tree.Build(testkit.Cold, entry, flags...)
				warm := tree.Build(testkit.Warm, entry, flags...)
				sameOutputs(t, "cold against uncached", cold, uncached)
				sameOutputs(t, "warm against uncached", warm, uncached)
				if warm.Hits < 1 || warm.Misses != 0 {
					t.Errorf("%d hit(s), %d miss(es)", warm.Hits, warm.Misses)
				}
			})
		}
	}
}

// Outside DAT, $ is the location counter as the last assembler pass left it,
// which may be a child's: here the parent's VAR array is sized from the end of
// its child's DAT ($428, so 4_268 bytes of VAR, as pnut-ts gives uncached). A
// warm build skips the child's compile, so the hit must leave the counter where
// the child's compile would have. pnut-ts 1.55.13 does not, and its warm build
// gives 12 bytes of VAR.
func TestWarmCacheRestoresTheLocationCounterAChildLeft(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"dollar_parent.spin2": "OBJ\n  c : \"dollar_child\"\n\nVAR\n  long x[$+1]\n\nPUB go()\n  x[0] := 1\n  c.start()\n",
		"dollar_child.spin2":  "PUB start()\n\nDAT\n  long 0[10]\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree := testkit.NewCacheTree(t, dir)
	uncached := built(t, tree.Build(testkit.Uncached, "dollar_parent.spin2"))
	if !bytes.Contains(uncached.Lst, []byte("VAR bytes:       4_268")) {
		t.Fatalf("the uncached listing was to give the child's counter as the VAR size:\n%s", uncached.Lst)
	}
	cold := tree.Build(testkit.Cold, "dollar_parent.spin2")
	warm := tree.Build(testkit.Warm, "dollar_parent.spin2")
	sameOutputs(t, "cold against uncached", cold, uncached)
	sameOutputs(t, "warm against uncached", warm, uncached)
	if warm.Hits != 1 || warm.Misses != 0 {
		t.Errorf("the warm build was to serve the child from the cache: %d hit(s), %d miss(es)", warm.Hits, warm.Misses)
	}
}

// An entry that is stored while one of the objects below it is a cache hit
// holds that object's break sites, and each names the DEBUG record it points
// at by the number the record had in the build that made the hit's entry. The
// entry is later served to a program whose DEBUG table is numbered differently,
// and every site must be patched to the record it stands for. Here sibrec_utils
// is stored by sibrec_target, hit under wrap by top2, and wrap is stored there;
// top3 enters sibrec_leaf's records first and then hits wrap. pnut-ts 1.55.13
// writes 9649 bytes for top3 from this cache and 9617 uncached.
func TestAnEntryStoredAboveACacheHitServesTheBytesAnUncachedBuildWrites(t *testing.T) {
	tree := testkit.StageCache(t, "sibrec_leaf.spin2", "sibrec_mid.spin2", "sibrec_utils.spin2", "sibrec_filler.spin2", "sibrec_target.spin2")
	for name, text := range map[string]string{
		"wrap.spin2": "OBJ\n  filler : \"sibrec_filler\"\n  utils  : \"sibrec_utils\"\nPUB go()\n  filler.churn()\n  utils.work(1)\n",
		"top2.spin2": "CON\n  _clkfreq = 200_000_000\nOBJ\n  w : \"wrap\"\nPUB main()\n  w.go()\n",
		"top3.spin2": "CON\n  _clkfreq = 200_000_000\nOBJ\n  leaf : \"sibrec_leaf\"\n  w : \"wrap\"\nPUB main()\n  leaf.probe(3)\n  w.go()\n",
	} {
		if err := os.WriteFile(filepath.Join(tree.Dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	uncached := built(t, tree.Build(testkit.Uncached, "top3.spin2", "-d"))
	built(t, tree.Build(testkit.Cold, "sibrec_target.spin2", "-d"))
	top2 := built(t, tree.Build(testkit.Warm, "top2.spin2", "-d"))
	if top2.Hits != 1 || top2.Misses != 2 {
		t.Fatalf("top2 was to hit sibrec_utils and store wrap and sibrec_filler: %d hit(s), %d miss(es)", top2.Hits, top2.Misses)
	}
	warm := built(t, tree.Build(testkit.Warm, "top3.spin2", "-d"))
	if warm.Hits != 2 || warm.Misses != 0 {
		t.Errorf("top3 was to be served by the cache: %d hit(s), %d miss(es)", warm.Hits, warm.Misses)
	}
	sameOutputs(t, "top3 from the cache against uncached", warm, uncached)
}

func joinFlags(flags []string) string { return strings.Join(flags, " ") }
