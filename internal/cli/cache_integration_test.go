package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CACHE-tests/objectCache.test.ts, the cases that
// run the command: the object cache stores what a build compiles, serves it to
// a build that finds it unchanged, and the build that is served writes what a
// build that compiled everything writes.

var (
	obj14    = []string{"spin_test14.spin2", "spin_test14_child1.spin2", "spin_test14_child2.spin2"}
	obj22    = []string{"spin_test22.spin2", "spin_test22_level1.spin2", "spin_test22_level2.spin2", "spin_test22_level3.spin2"}
	obj23    = []string{"spin_test23.spin2", "spin_test23_shared.spin2", "spin_test23_unique1.spin2", "spin_test23_unique2.spin2"}
	override = []string{"override_top.spin2", "param_child.spin2"}
)

// stageObj stages files of the object corpus.
func stageObj(t *testing.T, files []string) *testkit.CacheTree {
	t.Helper()
	return testkit.StageCache(t, testkit.FromCorpus(t, "OBJ-tests", files...)...)
}

// golden reads a golden file of the object corpus, which no test writes.
func golden(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testkit.Corpus(t, "p2/OBJ-tests"), name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// built fails the test unless the build succeeded.
func built(t *testing.T, b *testkit.Build) *testkit.Build {
	t.Helper()
	if b.Code != 0 {
		t.Fatalf("build failed (exit %d)\nstdout: %s\nstderr: %s", b.Code, b.Stdout, b.Stderr)
	}
	return b
}

func TestFirstBuildStoresToTheCacheAndTheSecondUsesIt(t *testing.T) {
	tree := stageObj(t, obj14)
	first := built(t, tree.Build(testkit.Cold, "spin_test14.spin2"))
	if len(tree.Entries("", ".bin")) == 0 {
		t.Fatal("the first build stored nothing")
	}
	second := built(t, tree.Build(testkit.Warm, "spin_test14.spin2"))
	if second.Hits == 0 || second.Misses != 0 {
		t.Errorf("the second build: %d hit(s), %d miss(es)", second.Hits, second.Misses)
	}
	sameOutputs(t, "second against first", second, first)
}

func TestCachedOutputEqualsUncachedAndTheGolden(t *testing.T) {
	for _, c := range []struct {
		name  string
		files []string
	}{{"spin_test14", obj14}, {"spin_test23", obj23}} {
		t.Run(c.name, func(t *testing.T) {
			tree := stageObj(t, c.files)
			entry := c.name + ".spin2"
			uncached := built(t, tree.Build(testkit.Uncached, entry))
			cold := built(t, tree.Build(testkit.Cold, entry))
			warm := built(t, tree.Build(testkit.Warm, entry))
			sameOutputs(t, "cold", cold, uncached)
			sameOutputs(t, "warm", warm, uncached)
			if !bytes.Equal(warm.Obj, golden(t, c.name+".obj.GOLD")) {
				t.Error("the warm .obj is not the golden")
			}
		})
	}
}

func TestSharedChildrenAreServedFromTheCache(t *testing.T) {
	tree := stageObj(t, obj23)
	cold := built(t, tree.Build(testkit.Cold, "spin_test23.spin2"))
	warm := built(t, tree.Build(testkit.Warm, "spin_test23.spin2"))
	sameOutputs(t, "warm", warm, cold)
	if !bytes.Equal(warm.Obj, golden(t, "spin_test23.obj.GOLD")) {
		t.Error("the warm .obj is not the golden")
	}
}

func TestEachOverrideSetHasAnEntryOfItsOwn(t *testing.T) {
	tree := testkit.StageCache(t, testkit.FromCorpus(t, "MAP-tests/test4-override", override...)...)
	cold := built(t, tree.Build(testkit.Cold, "override_top.spin2"))
	if n := len(tree.Entries("", ".bin")); n < 3 {
		t.Errorf("%d entries, want at least one for each of the three instances' overrides", n)
	}
	warm := built(t, tree.Build(testkit.Warm, "override_top.spin2"))
	sameOutputs(t, "warm", warm, cold)
}

func TestCacheClearRemovesEveryEntryAndRebuilds(t *testing.T) {
	tree := stageObj(t, obj14)
	built(t, tree.Build(testkit.Cold, "spin_test14.spin2"))
	before := len(tree.Entries("", ""))
	if before == 0 {
		t.Fatal("no entries")
	}
	again := built(t, tree.Build(testkit.Cold, "spin_test14.spin2"))
	if after := len(tree.Entries("", "")); after != before {
		t.Errorf("%d files after a clear and a rebuild, %d before", after, before)
	}
	if !bytes.Equal(again.Obj, golden(t, "spin_test14.obj.GOLD")) {
		t.Error("the rebuilt .obj is not the golden")
	}
}

func TestDeepNestingIsServedFromTheCache(t *testing.T) {
	// top -> level1 -> level2 -> level3
	tree := stageObj(t, obj22)
	uncached := built(t, tree.Build(testkit.Uncached, "spin_test22.spin2"))
	cold := built(t, tree.Build(testkit.Cold, "spin_test22.spin2"))
	warm := built(t, tree.Build(testkit.Warm, "spin_test22.spin2"))
	sameOutputs(t, "cold", cold, uncached)
	sameOutputs(t, "warm", warm, uncached)
	if warm.Hits < 1 || warm.Misses != 0 {
		t.Errorf("%d hit(s), %d miss(es)", warm.Hits, warm.Misses)
	}
	if !bytes.Equal(warm.Obj, golden(t, "spin_test22.obj.GOLD")) {
		t.Error("the warm .obj is not the golden")
	}
}

func TestCacheDirPlacesTheCacheWhereItIsAskedAndNowhereElse(t *testing.T) {
	tree := stageObj(t, obj14)
	built(t, tree.Build(testkit.Warm, "spin_test14.spin2"))
	if len(tree.Entries("", ".bin")) == 0 {
		t.Error("nothing at the folder asked for")
	}
	if _, err := os.Stat(filepath.Join(tree.Dir, ".pnut-fusion-cache")); err == nil {
		t.Error("the default folder was made as well")
	}
}

func TestBuildWithNoCacheMakesNoCacheFolder(t *testing.T) {
	tree := stageObj(t, obj14)
	built(t, tree.Build(testkit.Uncached, "spin_test14.spin2"))
	for _, name := range []string{".pnut-fusion-cache", ".stage-cache"} {
		if _, err := os.Stat(filepath.Join(tree.Dir, name)); err == nil {
			t.Errorf("%s was made by a build that asked for no cache", name)
		}
	}
}

func TestDefaultCacheFolderIsOursAndInTheWorkingDirectory(t *testing.T) {
	tree := stageObj(t, obj14)
	r := tree.Run("-q", "-O", "--cache", "spin_test14.spin2")
	if r.Code != 0 {
		t.Fatalf("%s%s", r.Stdout, r.Stderr)
	}
	if entries, _ := filepath.Glob(filepath.Join(tree.Dir, ".pnut-fusion-cache", "*.bin")); len(entries) == 0 {
		t.Error("no entry in .pnut-fusion-cache")
	}
	if _, err := os.Stat(filepath.Join(tree.Dir, ".pnut-cache")); err == nil {
		t.Error("the reference compiler's folder name was used")
	}
}

func TestCacheDirOutputEqualsUncached(t *testing.T) {
	tree := stageObj(t, obj14)
	uncached := built(t, tree.Build(testkit.Uncached, "spin_test14.spin2"))
	cold := built(t, tree.Build(testkit.Warm, "spin_test14.spin2")) // the folder is empty: it fills
	warm := built(t, tree.Build(testkit.Warm, "spin_test14.spin2"))
	sameOutputs(t, "cold", cold, uncached)
	sameOutputs(t, "warm", warm, uncached)
}

// The folder of the top file is part of an object's identity, so identical
// sources in two folders do not share entries, but one cache folder serves both.
func TestOneCacheFolderSharedByTwoSourceFoldersKeepsEachRootSeparate(t *testing.T) {
	a, b := stageObj(t, obj14), stageObj(t, obj14)
	shared := filepath.Join(t.TempDir(), "shared")
	run := func(tree *testkit.CacheTree) *testkit.Build {
		t.Helper()
		return built(t, tree.Build(testkit.Uncached, "spin_test14.spin2", "--cache", "--cache-dir", shared))
	}
	bins := func() int { return len(a.Entries(shared, ".bin")) }
	coldA := run(a)
	perRoot := bins()
	if perRoot == 0 {
		t.Fatal("nothing stored")
	}
	coldB := run(b)
	if got := bins(); got != 2*perRoot {
		t.Errorf("%d entries after the second root, want %d: none of the first's are reused", got, 2*perRoot)
	}
	warmA, warmB := run(a), run(b)
	if got := bins(); got != 2*perRoot {
		t.Errorf("%d entries after the warm builds, want %d", got, 2*perRoot)
	}
	sameOutputs(t, "A", warmA, coldA)
	sameOutputs(t, "B", warmB, coldB)
}

func TestCacheClearWithCacheDirClearsTheCustomFolder(t *testing.T) {
	tree := stageObj(t, obj14)
	built(t, tree.Build(testkit.Warm, "spin_test14.spin2"))
	before := len(tree.Entries("", ".bin"))
	if before == 0 {
		t.Fatal("nothing stored")
	}
	rebuilt := built(t, tree.Build(testkit.Cold, "spin_test14.spin2"))
	if after := len(tree.Entries("", ".bin")); after != before {
		t.Errorf("%d entries after the clear and the rebuild, %d before", after, before)
	}
	if !bytes.Equal(rebuilt.Obj, golden(t, "spin_test14.obj.GOLD")) {
		t.Error("the rebuilt .obj is not the golden")
	}
}

// DEBUG is part of the key: a cache filled by a build without it is not served
// to a build with it.
func TestDebugToggleDoesNotReturnTheNonDebugBinary(t *testing.T) {
	tree := stageObj(t, obj14)
	built(t, tree.Build(testkit.Cold, "spin_test14.spin2"))
	plain := len(tree.Entries("", ".bin"))
	reference := built(t, tree.Build(testkit.Uncached, "spin_test14.spin2", "-d"))
	cached := built(t, tree.Build(testkit.Warm, "spin_test14.spin2", "-d"))
	sameOutputs(t, "cached -d", cached, reference)
	if got := len(tree.Entries("", ".bin")); got <= plain {
		t.Errorf("%d entries after the -d build, %d before: the debug variants were not stored under keys of their own", got, plain)
	}
}

// Whether the files are preprocessed is part of the key: an object with no
// directive reads the same either way, but the object it declares may not.
func TestNoPreprocessIsNotServedAPreprocessedObject(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":  "OBJ\n  m : \"mid\"\nPUB main()\n  m.go()\n",
		"mid.spin2":  "OBJ\n  l : \"leaf\"\nPUB go()\n  l.go()\n",
		"leaf.spin2": "#define PIN 5\nPUB go()\n  pinlow(PIN)\n",
	})
	if r := testkit.Run(dir, "-q", "-C", "top.spin2"); r.Code != 0 {
		t.Fatalf("with the preprocessor: exit %d, stderr %q", r.Code, r.Stderr)
	}
	r := testkit.Run(dir, "-q", "-C", "--no-preprocess", "top.spin2")
	if r.Code != 1 || !strings.HasPrefix(r.Stderr, "leaf.spin2:1:error:") {
		t.Errorf("--no-preprocess from a warm cache: exit %d, stderr %q; want the error of leaf.spin2", r.Code, r.Stderr)
	}
}

func TestWarmMapEqualsUncachedMap(t *testing.T) {
	tree := stageObj(t, obj14)
	uncached := built(t, tree.Build(testkit.Uncached, "spin_test14.spin2"))
	cold := built(t, tree.Build(testkit.Cold, "spin_test14.spin2"))
	if len(tree.Entries("", ".sym")) == 0 {
		t.Error("no .sym sidecar was written for the cached children")
	}
	warm := built(t, tree.Build(testkit.Warm, "spin_test14.spin2"))
	if !bytes.Equal(cold.Map, uncached.Map) || !bytes.Equal(warm.Map, uncached.Map) {
		t.Error("a map made with the cache differs from the uncached one")
	}
}

func TestWarmDebugBuildEqualsUncachedDebugBuild(t *testing.T) {
	tree := testkit.StageCache(t, "spin_dbg_cache_parent.spin2", "spin_dbg_cache_child.spin2")
	uncached := built(t, tree.Build(testkit.Uncached, "spin_dbg_cache_parent.spin2", "-d"))
	cold := built(t, tree.Build(testkit.Cold, "spin_dbg_cache_parent.spin2", "-d"))
	if len(tree.Entries("", ".dbg")) == 0 {
		t.Error("no .dbg sidecar was written")
	}
	warm := built(t, tree.Build(testkit.Warm, "spin_dbg_cache_parent.spin2", "-d"))
	sameOutputs(t, "cold", cold, uncached)
	sameOutputs(t, "warm", warm, uncached)
}

func TestHitWithAMissingDbgSidecarIsAnError(t *testing.T) {
	tree := testkit.StageCache(t, "spin_dbg_cache_parent.spin2", "spin_dbg_cache_child.spin2")
	built(t, tree.Build(testkit.Cold, "spin_dbg_cache_parent.spin2", "-d"))
	dbg := tree.Entries("", ".dbg")
	if len(dbg) == 0 {
		t.Fatal("no .dbg sidecar")
	}
	for _, f := range dbg {
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
	b := tree.Build(testkit.Warm, "spin_dbg_cache_parent.spin2", "-d")
	if b.Code != 1 || !strings.Contains(b.Stderr, ".dbg sidecar does not match its manifest") {
		t.Errorf("exit %d, stderr %q", b.Code, b.Stderr)
	}
}

// A child whose own source has no #ifdef on the symbols a parent exports gets
// the same preprocessed text under two parents, yet its grandchild compiles
// differently under each: the symbols are part of the key.
func TestWarmCacheDistinguishesParentsThatExportDifferentSymbols(t *testing.T) {
	tree := testkit.StageCache(t, "expdef_parentX.spin2", "expdef_parentY.spin2", "expdef_shared_child.spin2", "expdef_grandchild.spin2")
	referenceY := built(t, tree.Build(testkit.Uncached, "expdef_parentY.spin2"))
	built(t, tree.Build(testkit.Cold, "expdef_parentX.spin2"))
	warmY := built(t, tree.Build(testkit.Warm, "expdef_parentY.spin2"))
	sameOutputs(t, "parentY over a cache parentX filled", warmY, referenceY)
}

// Two parents that put different siblings before a shared child, so its records
// enter the table at different numbers, each get the child's break codes patched
// to the numbers they were given.
func TestWarmDebugCacheIsCorrectAcrossParentsSharingAChild(t *testing.T) {
	tree := testkit.StageCache(t, "dbg_cache_parentA.spin2", "dbg_cache_parentB.spin2", "dbg_cache_extraA.spin2", "dbg_cache_extraB.spin2", "dbg_cache_shared.spin2")
	refA := built(t, tree.Build(testkit.Uncached, "dbg_cache_parentA.spin2", "-d"))
	refB := built(t, tree.Build(testkit.Uncached, "dbg_cache_parentB.spin2", "-d"))
	coldA := built(t, tree.Build(testkit.Cold, "dbg_cache_parentA.spin2", "-d"))
	sameOutputs(t, "A cold", coldA, refA)
	// extraB is a miss, and shared hits the entry A stored.
	warmB := built(t, tree.Build(testkit.Warm, "dbg_cache_parentB.spin2", "-d"))
	if warmB.Hits == 0 || warmB.Misses == 0 {
		t.Errorf("B: %d hit(s), %d miss(es): shared was to hit and extraB to miss", warmB.Hits, warmB.Misses)
	}
	sameOutputs(t, "B warm", warmB, refB)
}

// A sibling that reads the symbol a skipped grandchild exports gets it from the
// entry of the child above it.
func TestWarmCacheReplaysTheExportsOfSkippedGrandchildren(t *testing.T) {
	tree := testkit.StageCache(t, "expdef_subtree_parent.spin2", "expdef_subtree_sd_child.spin2", "expdef_subtree_utils_child.spin2", "expdef_subtree_grandchild.spin2")
	ref := built(t, tree.Build(testkit.Uncached, "expdef_subtree_parent.spin2"))
	cold := built(t, tree.Build(testkit.Cold, "expdef_subtree_parent.spin2"))
	warm := built(t, tree.Build(testkit.Warm, "expdef_subtree_parent.spin2"))
	sameOutputs(t, "cold", cold, ref)
	sameOutputs(t, "warm", warm, ref)
}

// The layout payload of an entry, its .sym file, is replayed on every hit, map
// or no map. A parent stored above a hit in a build without -m would otherwise
// hold an entry missing the hit's whole subtree, and a later -m build that hit
// the parent would write an incomplete map.

var subtreeSources = testkit.Files{
	"leafv.spin2":  "CON LEAF_TAG = $1EAF_0000\nVAR long lv\nDAT ltag LONG LEAF_TAG\nPUB get() : r\n  r := ltag + lv\n",
	"midv.spin2":   "CON MID_TAG = $A1D0_0000\nVAR long mv, mw, mx\nOBJ leaf : \"leafv\" | LEAF_TAG = MID_TAG + $0100_0000\nDAT mtag LONG MID_TAG\nPUB get() : r\n  r := mtag + leaf.get() + mv\n",
	"wrap.spin2":   "VAR long w\nOBJ\n  m : \"midv\"\nPUB get() : r\n  r := m.get() + w\n",
	"direct.spin2": "{Spin2_v55}\nOBJ\n  m : \"midv\"\nPUB main()\n  m.get()\n",
	"target.spin2": "{Spin2_v55}\nOBJ\n  t : \"wrap\"\nPUB main()\n  t.get()\n",
}

func TestACacheFilledWithoutAMapServesTheSameMapAsAnUncachedBuild(t *testing.T) {
	dir := testkit.Dir(t, subtreeSources)
	cacheFlags := []string{"--cache", "--cache-dir", filepath.Join(dir, ".payload-cache")}
	run := func(entry string, flags ...string) {
		t.Helper()
		if r := testkit.Run(dir, append(append([]string{"-q"}, flags...), entry)...); r.Code != 0 {
			t.Fatalf("%s: exit %d\n%s%s", entry, r.Code, r.Stdout, r.Stderr)
		}
	}
	run("target.spin2", "-m")
	reference := readFile(t, dir, "target.map")
	// Fill without -m: midv is cached by one program, then hit under wrap, which
	// misses and stores its own entry above the hit.
	run("direct.spin2", cacheFlags...)
	run("target.spin2", cacheFlags...)
	// Now hit wrap with -m.
	run("target.spin2", append([]string{"-m"}, cacheFlags...)...)
	warm := readFile(t, dir, "target.map")
	if !bytes.Equal(warm, reference) {
		t.Error("the warm map differs from the uncached one")
	}
	if !strings.Contains(string(warm), "T.M.LEAF") {
		t.Error("the map does not name T.M.LEAF, so the hit's subtree is missing")
	}
}

func TestAHitWhoseSymSidecarIsGoneFailsLoudly(t *testing.T) {
	dir := testkit.Dir(t, subtreeSources)
	cacheDir := filepath.Join(dir, ".payload-cache")
	args := []string{"-q", "--cache", "--cache-dir", cacheDir, "direct.spin2"}
	if r := testkit.Run(dir, args...); r.Code != 0 {
		t.Fatalf("%s%s", r.Stdout, r.Stderr)
	}
	syms, _ := filepath.Glob(filepath.Join(cacheDir, "*.sym"))
	if len(syms) == 0 {
		t.Fatal("no .sym sidecar")
	}
	for _, f := range syms {
		if err := os.Remove(f); err != nil {
			t.Fatal(err)
		}
	}
	// The manifest declares the .sym, so its absence is caught there, before the
	// payload is read.
	if r := testkit.Run(dir, args...); r.Code != 1 || !strings.Contains(r.Stderr, ".sym sidecar does not match its manifest") {
		t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
	}
}

// A float override is recorded as a float and an integer one as an integer, each
// as the decimal of the 32 bits stored.
func TestOverridesAreRecordedWithTheirKind(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"kid.spin2": "CON RATE = 1.0\n  OFFSET = 0\nVAR long x\nPUB get() : r\n  r := OFFSET\n",
		"mid.spin2": "VAR long m\nOBJ k : \"kid\" | RATE = 2.5, OFFSET = -1\nPUB get() : r\n  r := k.get() + m\n",
		"top.spin2": "{Spin2_v55}\nOBJ\n  c : \"mid\"\nPUB main()\n  c.get()\n",
	})
	cacheDir := filepath.Join(dir, ".payload-cache")
	if r := testkit.Run(dir, "-q", "--cache", "--cache-dir", cacheDir, "top.spin2"); r.Code != 0 {
		t.Fatalf("%s%s", r.Stdout, r.Stderr)
	}
	type override struct {
		Name    string `json:"name"`
		Value   string `json:"value"`
		IsFloat bool   `json:"isFloat"`
	}
	var got []override
	syms, _ := filepath.Glob(filepath.Join(cacheDir, "*.sym"))
	for _, f := range syms {
		var payload struct {
			Instances []struct {
				Overrides []override `json:"overrides"`
			} `json:"instances"`
		}
		if err := json.Unmarshal(readFile(t, filepath.Dir(f), filepath.Base(f)), &payload); err != nil {
			t.Fatal(err)
		}
		for _, in := range payload.Instances {
			got = append(got, in.Overrides...)
		}
	}
	want := []override{{"RATE", "1075838976", true}, {"OFFSET", "4294967295", false}}
	if !slices.Equal(got, want) {
		t.Errorf("overrides %+v, want %+v", got, want)
	}
}

// A cache filled by another program must not change what this one compiles to.
func TestCachePrimedByAnotherProgram(t *testing.T) {
	sibrec := []string{"sibrec_leaf.spin2", "sibrec_mid.spin2", "sibrec_utils.spin2", "sibrec_primer.spin2", "sibrec_target.spin2"}

	t.Run("a depth-2 grandchild keeps its debug records when a sibling entered them first", func(t *testing.T) {
		tree := testkit.StageCache(t, sibrec...)
		ref := built(t, tree.Build(testkit.Uncached, "sibrec_target.spin2", "-d"))
		built(t, tree.Build(testkit.Cold, "sibrec_primer.spin2", "-d"))
		warm := built(t, tree.Build(testkit.Warm, "sibrec_target.spin2", "-d"))
		if warm.Hits < 1 {
			t.Errorf("no hit: %d hit(s), %d miss(es), so the test proves nothing", warm.Hits, warm.Misses)
		}
		sameOutputs(t, "warm", warm, ref)
	})

	t.Run("one key holds one payload, whichever program filled the cache", func(t *testing.T) {
		viaPrimer, viaTarget := testkit.StageCache(t, sibrec...), testkit.StageCache(t, sibrec...)
		built(t, viaPrimer.Build(testkit.Cold, "sibrec_primer.spin2", "-d"))
		built(t, viaTarget.Build(testkit.Cold, "sibrec_target.spin2", "-d"))
		sidecars := func(tree *testkit.CacheTree) map[string][]byte {
			out := map[string][]byte{}
			for _, ext := range []string{".dbg", ".sym", ".dep"} {
				for _, f := range tree.Entries("", ext) {
					data, err := os.ReadFile(f)
					if err != nil {
						t.Fatal(err)
					}
					out[filepath.Base(f)] = data
				}
			}
			return out
		}
		fromPrimer, fromTarget := sidecars(viaPrimer), sidecars(viaTarget)
		shared := 0
		for name, data := range fromTarget {
			if strings.HasSuffix(name, ".dep") {
				continue // the manifest names the folder it was built in
			}
			if other, ok := fromPrimer[name]; ok {
				shared++
				if !bytes.Equal(data, other) {
					t.Errorf("%s differs between the two caches", name)
				}
			}
		}
		if shared == 0 {
			t.Error("the two caches share no entry")
		}
	})

	t.Run("a chain four deep arrives from one entry", func(t *testing.T) {
		tree := testkit.StageCache(t, "ordfz_deep_l4.spin2", "ordfz_deep_l3.spin2", "ordfz_deep_l2.spin2", "ordfz_deep_l1.spin2", "ordfz_deep_primer.spin2", "ordfz_deep_target.spin2")
		ref := built(t, tree.Build(testkit.Uncached, "ordfz_deep_target.spin2", "-d"))
		built(t, tree.Build(testkit.Cold, "ordfz_deep_primer.spin2", "-d"))
		warm := built(t, tree.Build(testkit.Warm, "ordfz_deep_target.spin2", "-d"))
		if warm.Hits < 1 || warm.Misses != 0 {
			t.Errorf("%d hit(s), %d miss(es): the whole chain was to come from one entry", warm.Hits, warm.Misses)
		}
		sameOutputs(t, "warm", warm, ref)
	})

	t.Run("an export that came from a sibling or from the subtree is one export", func(t *testing.T) {
		tree := testkit.StageCache(t, "ordfz_exp_leaf.spin2", "ordfz_exp_mid.spin2", "ordfz_exp_utils.spin2", "ordfz_exp_direct.spin2", "ordfz_exp_indirect.spin2")
		ref := built(t, tree.Build(testkit.Uncached, "ordfz_exp_indirect.spin2", "-d"))
		built(t, tree.Build(testkit.Cold, "ordfz_exp_direct.spin2", "-d"))
		warm := built(t, tree.Build(testkit.Warm, "ordfz_exp_indirect.spin2", "-d"))
		if warm.Hits < 1 {
			t.Errorf("no hit: %d hit(s), %d miss(es)", warm.Hits, warm.Misses)
		}
		sameOutputs(t, "warm", warm, ref)
	})

	t.Run("break sites in an object the distiller eliminated are dropped, the survivor's kept", func(t *testing.T) {
		tree := testkit.StageCache(t, "ordfz_dup_leaf.spin2", "ordfz_dup_holder.spin2", "ordfz_dup_primer.spin2", "ordfz_dup_target.spin2")
		ref := built(t, tree.Build(testkit.Uncached, "ordfz_dup_target.spin2", "-d"))
		built(t, tree.Build(testkit.Cold, "ordfz_dup_primer.spin2", "-d"))
		warm := built(t, tree.Build(testkit.Warm, "ordfz_dup_target.spin2", "-d"))
		if warm.Hits < 1 || warm.Misses != 0 {
			t.Errorf("%d hit(s), %d miss(es)", warm.Hits, warm.Misses)
		}
		sameOutputs(t, "warm", warm, ref)
	})

	// An entry stored above an object that was itself a hit names its break sites
	// by the numbers of its own compile, and a third program that hits it gets
	// them patched to its own. The reference compiler stores the numbers the hit
	// object was first stored with, and the third program's binary differs from
	// its uncached one (measured on pnut-ts v1.55.13: 9649 bytes against 9617).
	t.Run("an entry stored above a hit is served correctly to a third program", func(t *testing.T) {
		tree := testkit.StageCache(t, slices.Concat(sibrec, []string{"sibrec_filler.spin2"})...)
		testkit.Write(t, tree.Dir, testkit.Files{
			"wrap.spin2": "OBJ\n  filler : \"sibrec_filler\"\n  utils  : \"sibrec_utils\"\nPUB go()\n  filler.churn()\n  utils.work(1)\n",
			"top2.spin2": "CON\n  _clkfreq = 200_000_000\nOBJ\n  w : \"wrap\"\nPUB main()\n  w.go()\n",
			"top3.spin2": "CON\n  _clkfreq = 200_000_000\nOBJ\n  leaf : \"sibrec_leaf\"\n  w : \"wrap\"\nPUB main()\n  leaf.probe(3)\n  w.go()\n",
		})
		ref := built(t, tree.Build(testkit.Uncached, "top3.spin2", "-d"))
		built(t, tree.Build(testkit.Cold, "sibrec_target.spin2", "-d")) // utils, with low record numbers
		built(t, tree.Build(testkit.Warm, "top2.spin2", "-d"))          // utils hits; wrap is stored above it
		warm := built(t, tree.Build(testkit.Warm, "top3.spin2", "-d"))  // wrap hits, at other record numbers
		if warm.Hits != 2 || warm.Misses != 0 {
			t.Errorf("%d hit(s), %d miss(es), want 2 and 0", warm.Hits, warm.Misses)
		}
		sameOutputs(t, "warm", warm, ref)
	})

	t.Run("break codes baked into a cached parent's descendants are patched too", func(t *testing.T) {
		tree := testkit.StageCache(t, slices.Concat(sibrec, []string{"sibrec_filler.spin2", "sibrec_shifted.spin2"})...)
		ref := built(t, tree.Build(testkit.Uncached, "sibrec_shifted.spin2", "-d"))
		// utils is stored from a compile whose subtree takes the low record numbers...
		built(t, tree.Build(testkit.Cold, "sibrec_target.spin2", "-d"))
		// ...and hit from one that fills those numbers with filler's records first.
		warm := built(t, tree.Build(testkit.Warm, "sibrec_shifted.spin2", "-d"))
		if warm.Hits < 1 {
			t.Errorf("no hit: %d hit(s), %d miss(es)", warm.Hits, warm.Misses)
		}
		sameOutputs(t, "warm", warm, ref)
	})
}
