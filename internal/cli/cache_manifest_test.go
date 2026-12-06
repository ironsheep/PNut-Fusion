package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CACHE-tests/cacheManifestIntegrity.test.ts.
// What an entry's manifest must cover, and what it must vouch for:
//
//   - A kept #include is an input of every object above the one that keeps it.
//     Its text is in the includer's own key but in no ancestor's, so it is in
//     the manifest the ancestors carry.
//   - -U is in the key. It blocks an exportdef anywhere in the subtree, which
//     changes what the subtree hands to its siblings.
//   - The manifest declares the entry's own .bin, .sym and .dbg by hash. A file
//     that does not match, damaged, swapped in from another entry, deleted, or
//     present but undeclared, is corruption: the build fails and names
//     --cache-clear. A changed input, or an absent .bin, stays a plain miss.

var (
	incGrandFiles = []string{"inc_grand_top.spin2", "inc_grand_child.spin2", "inc_grand_gc.spin2", "inc_grand_inc.spin2"}
	incNestFiles  = []string{"inc_nest_top.spin2", "inc_nest_child.spin2", "inc_nest_gc.spin2", "inc_nest_outer.spin2", "inc_nest_inner.spin2"}
	undefFiles    = []string{"undef_top.spin2", "undef_mid.spin2", "undef_gc.spin2", "undef_sib.spin2"}
)

// depFile is the manifest of an entry as its .dep holds it.
type depFile struct {
	Version int `json:"cacheFormatVersion"`
	Entries []struct {
		Path string `json:"path"`
		Hash string `json:"hash"`
	} `json:"entries"`
	Sidecars map[string]string `json:"sidecars"`
}

// entryKey is the key of the one entry stored for the source name, found
// through the note beside it.
func entryKey(t *testing.T, tree *testkit.CacheTree, source string) string {
	t.Helper()
	var keys []string
	for _, meta := range tree.Entries("", ".meta") {
		data, err := os.ReadFile(meta)
		if err != nil {
			t.Fatal(err)
		}
		var note struct {
			Source string `json:"source"`
		}
		if err := json.Unmarshal(data, &note); err != nil {
			t.Fatal(err)
		}
		if note.Source == source {
			keys = append(keys, strings.TrimSuffix(filepath.Base(meta), ".meta"))
		}
	}
	if len(keys) != 1 {
		t.Fatalf("%d entries for %s, want one", len(keys), source)
	}
	return keys[0]
}

func entryFile(tree *testkit.CacheTree, key, ext string) string {
	return filepath.Join(tree.CacheDir, key+ext)
}

func readDep(t *testing.T, tree *testkit.CacheTree, key string) depFile {
	t.Helper()
	data, err := os.ReadFile(entryFile(tree, key, ".dep"))
	if err != nil {
		t.Fatal(err)
	}
	var dep depFile
	if err := json.Unmarshal(data, &dep); err != nil {
		t.Fatal(err)
	}
	return dep
}

func writeDep(t *testing.T, tree *testkit.CacheTree, key string, dep any) {
	t.Helper()
	data, err := json.Marshal(dep)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entryFile(tree, key, ".dep"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func swapFiles(t *testing.T, a, b string) {
	t.Helper()
	da, err := os.ReadFile(a)
	if err != nil {
		t.Fatal(err)
	}
	db, err := os.ReadFile(b)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a, db, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, da, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAKeptIncludeIsInTheManifestOfEveryObjectAboveIt(t *testing.T) {
	t.Run("editing a grandchild's include gives a warm binary equal to uncached", func(t *testing.T) {
		tree := testkit.StageCache(t, incGrandFiles...)
		cold := built(t, tree.Build(testkit.Cold, "inc_grand_top.spin2"))
		childDep := readDep(t, tree, entryKey(t, tree, "inc_grand_child.spin2"))

		tree.Mutate("inc_grand_inc.spin2", "INC_VALUE = 1", "INC_VALUE = 2")
		warm := built(t, tree.Build(testkit.Warm, "inc_grand_top.spin2"))
		reference := built(t, tree.Build(testkit.Uncached, "inc_grand_top.spin2"))
		sameOutputs(t, "warm", warm, reference)
		// The edit is visible, so the equality above proves something.
		if bytes.Equal(cold.Bin, reference.Bin) {
			t.Error("the edit changed nothing")
		}

		// Nothing edited since: every lookup hits and the output is unchanged.
		again := built(t, tree.Build(testkit.Warm, "inc_grand_top.spin2"))
		if again.Misses != 0 {
			t.Errorf("%d miss(es) with nothing edited", again.Misses)
		}
		sameOutputs(t, "again", again, reference)

		// Why: the child's own text never names the include; its manifest does.
		listed := false
		for _, e := range childDep.Entries {
			listed = listed || strings.HasSuffix(e.Path, string(filepath.Separator)+"inc_grand_inc.spin2")
		}
		if !listed {
			t.Errorf("the child's manifest does not list the include: %+v", childDep.Entries)
		}
	})

	t.Run("editing a doubly nested include gives a warm binary equal to uncached", func(t *testing.T) {
		tree := testkit.StageCache(t, incNestFiles...)
		cold := built(t, tree.Build(testkit.Cold, "inc_nest_top.spin2"))
		childDep := readDep(t, tree, entryKey(t, tree, "inc_nest_child.spin2"))

		tree.Mutate("inc_nest_inner.spin2", "INNER_VALUE = 1", "INNER_VALUE = 2")
		warm := built(t, tree.Build(testkit.Warm, "inc_nest_top.spin2"))
		reference := built(t, tree.Build(testkit.Uncached, "inc_nest_top.spin2"))
		sameOutputs(t, "warm", warm, reference)
		if bytes.Equal(cold.Bin, reference.Bin) {
			t.Error("the edit changed nothing")
		}

		// Why: the inner file reaches the child's manifest through the outer one.
		var listed []string
		for _, e := range childDep.Entries {
			listed = append(listed, filepath.Base(e.Path))
		}
		for _, want := range []string{"inc_nest_outer.spin2", "inc_nest_inner.spin2"} {
			if !slices.Contains(listed, want) {
				t.Errorf("the child's manifest does not list %s: %v", want, listed)
			}
		}
	})
}

// An include reached through a symbolic link is in the manifest as the file
// the link points to.
//
// Measured on pnut-ts 1.55.13: for c.spin2 holding #include "alias", with
// alias.spin2 a link to real.spin2, the .dep of c's entry lists c.spin2 and
// real.spin2, and no alias.spin2.
func TestAnIncludeReachedThroughALinkIsInTheManifestAsItsTarget(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{
		"top.spin2":  "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
		"c.spin2":    "#include \"alias\"\nPUB go()\n  return\n",
		"real.spin2": "CON R = 1\n",
	})
	if err := os.Symlink("real.spin2", filepath.Join(dir, "alias.spin2")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	cacheDir := filepath.Join(dir, "cache")
	if r := testkit.Run(dir, "-q", "--cache", "--cache-dir", cacheDir, "--", "top.spin2"); r.Code != 0 {
		t.Fatalf("exit %d\n%s", r.Code, output(r))
	}
	deps, err := filepath.Glob(filepath.Join(cacheDir, "*.dep"))
	if err != nil || len(deps) != 1 {
		t.Fatalf("%d manifests (%v), want one", len(deps), err)
	}
	data, err := os.ReadFile(deps[0])
	if err != nil {
		t.Fatal(err)
	}
	var dep depFile
	if err := json.Unmarshal(data, &dep); err != nil {
		t.Fatal(err)
	}
	var listed []string
	for _, e := range dep.Entries {
		listed = append(listed, filepath.Base(e.Path))
	}
	if want := []string{"c.spin2", "real.spin2"}; !slices.Equal(listed, want) {
		t.Errorf("the manifest lists %v, want %v", listed, want)
	}
}

func TestUndefineIsPartOfTheCacheKey(t *testing.T) {
	tree := testkit.StageCache(t, undefFiles...)
	cold := built(t, tree.Build(testkit.Cold, "undef_top.spin2"))
	warmU := built(t, tree.Build(testkit.Warm, "undef_top.spin2", "-U", "UNDEF_SYM"))
	referenceU := built(t, tree.Build(testkit.Uncached, "undef_top.spin2", "-U", "UNDEF_SYM"))
	sameOutputs(t, "warm -U", warmU, referenceU)
	// -U changes the output, so the equality above proves something.
	if bytes.Equal(cold.Bin, referenceU.Bin) {
		t.Error("-U changed nothing")
	}

	// Both contexts now have entries of their own, and each hits.
	againU := built(t, tree.Build(testkit.Warm, "undef_top.spin2", "-U", "UNDEF_SYM"))
	if againU.Misses != 0 {
		t.Errorf("-U again: %d miss(es)", againU.Misses)
	}
	sameOutputs(t, "-U again", againU, referenceU)
	againPlain := built(t, tree.Build(testkit.Warm, "undef_top.spin2"))
	if againPlain.Misses != 0 {
		t.Errorf("plain again: %d miss(es)", againPlain.Misses)
	}
	sameOutputs(t, "plain again", againPlain, cold)
}

func TestACompiledEntryDeclaresAllThreeSidecarsAndHits(t *testing.T) {
	for _, flags := range [][]string{nil, {"-d"}} {
		t.Run(joinFlags(flags), func(t *testing.T) {
			tree := testkit.StageCache(t, undefFiles...)
			reference := built(t, tree.Build(testkit.Uncached, "undef_top.spin2", flags...))
			built(t, tree.Build(testkit.Cold, "undef_top.spin2", flags...))
			deps := tree.Entries("", ".dep")
			if len(deps) != 3 {
				t.Fatalf("%d entries, want 3", len(deps))
			}
			for _, dep := range deps {
				key := strings.TrimSuffix(filepath.Base(dep), ".dep")
				declared := readDep(t, tree, key).Sidecars
				for _, ext := range []string{"bin", "sym", "dbg"} {
					data, err := os.ReadFile(entryFile(tree, key, "."+ext))
					if err != nil {
						t.Fatal(err)
					}
					if declared[ext] != cache.HashBytes(data) {
						t.Errorf("%s of %s: declared %s", ext, key[:12], declared[ext])
					}
				}
			}
			warm := built(t, tree.Build(testkit.Warm, "undef_top.spin2", flags...))
			if warm.Hits != 2 || warm.Misses != 0 {
				t.Errorf("%d hit(s), %d miss(es), want 2 and 0", warm.Hits, warm.Misses)
			}
			sameOutputs(t, "warm", warm, reference)
		})
	}
}

// A damaged or spliced entry is refused, and --cache-clear recovers. undef_mid
// and undef_sib are looked up on a warm build; undef_gc is not, because the hit
// on undef_mid skips it, so the damage goes into those two.
func TestADamagedOrSplicedEntryIsRefused(t *testing.T) {
	cases := []struct {
		label, sidecar, victim string
		damage                 func(*testing.T, *testkit.CacheTree)
	}{
		{"a .sym swapped between two entries", ".sym", "undef_mid.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			swapFiles(t, entryFile(tree, entryKey(t, tree, "undef_mid.spin2"), ".sym"), entryFile(tree, entryKey(t, tree, "undef_sib.spin2"), ".sym"))
		}},
		{"one byte flipped in a .dbg", ".dbg", "undef_sib.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			// The last digit of removedBytes, the payload's final field: the file
			// stays valid JSON, so only the declared hash can tell.
			dbg := entryFile(tree, entryKey(t, tree, "undef_sib.spin2"), ".dbg")
			data, err := os.ReadFile(dbg)
			if err != nil {
				t.Fatal(err)
			}
			at := bytes.LastIndexByte(data, '}') - 1
			if data[at] < '0' || data[at] > '9' {
				t.Fatalf("the last field of the .dbg does not end in a digit: %s", data)
			}
			data[at] ^= 0x01
			if !json.Valid(data) {
				t.Fatal("the damaged .dbg is no longer JSON")
			}
			if err := os.WriteFile(dbg, data, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"a declared .sym deleted", ".sym", "undef_mid.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			if err := os.Remove(entryFile(tree, entryKey(t, tree, "undef_mid.spin2"), ".sym")); err != nil {
				t.Fatal(err)
			}
		}},
		{"a declared .dbg deleted", ".dbg", "undef_mid.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			if err := os.Remove(entryFile(tree, entryKey(t, tree, "undef_mid.spin2"), ".dbg")); err != nil {
				t.Fatal(err)
			}
		}},
		{"a stray .dbg beside an entry that declared none", ".dbg", "undef_mid.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			// Store the entry again the way an entry with no .dbg is stored. The
			// compiler's .dbg stays behind, now undeclared.
			key := entryKey(t, tree, "undef_mid.spin2")
			store, err := cache.Open(tree.CacheDir)
			if err != nil {
				t.Fatal(err)
			}
			bin, _ := os.ReadFile(entryFile(tree, key, ".bin"))
			sym, _ := os.ReadFile(entryFile(tree, key, ".sym"))
			dep := readDep(t, tree, key)
			var manifest []cache.File
			for _, e := range dep.Entries {
				manifest = append(manifest, cache.File{Path: e.Path, Hash: e.Hash})
			}
			if err := store.Put(key, cache.Entry{Bin: bin, Sym: sym, Manifest: manifest}); err != nil {
				t.Fatal(err)
			}
			if _, declared := readDep(t, tree, key).Sidecars["dbg"]; declared {
				t.Fatal("the .dbg is still declared")
			}
			if _, err := os.Stat(entryFile(tree, key, ".dbg")); err != nil {
				t.Fatal("the .dbg did not stay behind")
			}
		}},
		{"a .bin swapped between two entries", ".bin", "undef_mid.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			swapFiles(t, entryFile(tree, entryKey(t, tree, "undef_mid.spin2"), ".bin"), entryFile(tree, entryKey(t, tree, "undef_sib.spin2"), ".bin"))
		}},
		{"a .dep whose sidecar declaration was removed", ".dep", "undef_mid.spin2", func(t *testing.T, tree *testkit.CacheTree) {
			key := entryKey(t, tree, "undef_mid.spin2")
			dep := readDep(t, tree, key)
			dep.Sidecars = nil
			writeDep(t, tree, key, map[string]any{"cacheFormatVersion": dep.Version, "entries": dep.Entries})
		}},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			tree := testkit.StageCache(t, undefFiles...)
			reference := built(t, tree.Build(testkit.Uncached, "undef_top.spin2"))
			built(t, tree.Build(testkit.Cold, "undef_top.spin2"))
			c.damage(t, tree)

			warm := tree.Run("-q", "--cache", "--cache-dir", tree.CacheDir, "undef_top.spin2")
			if warm.Code != 1 {
				t.Errorf("exit %d", warm.Code)
			}
			out := warm.Stdout + warm.Stderr
			if want := fmt.Sprintf("Object cache: %s sidecar does not match its manifest for [%s] (key=", c.sidecar, c.victim); !strings.Contains(out, want) {
				t.Errorf("no %q in %q", want, out)
			}
			if !strings.Contains(out, "Run with --cache-clear to rebuild.") {
				t.Errorf("--cache-clear is not named: %q", out)
			}

			rebuilt := built(t, tree.Build(testkit.Cold, "undef_top.spin2"))
			sameOutputs(t, "rebuilt", rebuilt, reference)
		})
	}
}

func TestWhatStaysAMiss(t *testing.T) {
	t.Run("a .bin deleted with its .dep intact recompiles silently, one more miss", func(t *testing.T) {
		tree := testkit.StageCache(t, undefFiles...)
		reference := built(t, tree.Build(testkit.Uncached, "undef_top.spin2"))
		built(t, tree.Build(testkit.Cold, "undef_top.spin2"))
		before := built(t, tree.Build(testkit.Warm, "undef_top.spin2"))
		if err := os.Remove(entryFile(tree, entryKey(t, tree, "undef_mid.spin2"), ".bin")); err != nil {
			t.Fatal(err)
		}
		warm := built(t, tree.Build(testkit.Warm, "undef_top.spin2"))
		if warm.Misses != before.Misses+1 {
			t.Errorf("%d miss(es), want %d", warm.Misses, before.Misses+1)
		}
		if strings.Contains(warm.Stdout+warm.Stderr, "does not match its manifest") {
			t.Error("a missing .bin was called damage")
		}
		sameOutputs(t, "warm", warm, reference)
	})

	t.Run("an entry written under another format is ignored and rebuilt", func(t *testing.T) {
		tree := testkit.StageCache(t, undefFiles...)
		reference := built(t, tree.Build(testkit.Uncached, "undef_top.spin2"))
		built(t, tree.Build(testkit.Cold, "undef_top.spin2"))
		for _, dep := range tree.Entries("", ".dep") {
			key := strings.TrimSuffix(filepath.Base(dep), ".dep")
			d := readDep(t, tree, key)
			writeDep(t, tree, key, map[string]any{"cacheFormatVersion": cache.FormatVersion + 99, "entries": d.Entries})
		}
		warm := built(t, tree.Build(testkit.Warm, "undef_top.spin2"))
		if warm.Hits != 0 {
			t.Errorf("%d hit(s) on entries of another format", warm.Hits)
		}
		sameOutputs(t, "warm", warm, reference)
		// The rebuild stored entries of this format, which now hit.
		again := built(t, tree.Build(testkit.Warm, "undef_top.spin2"))
		if again.Hits != 2 || again.Misses != 0 {
			t.Errorf("%d hit(s), %d miss(es), want 2 and 0", again.Hits, again.Misses)
		}
	})
}
