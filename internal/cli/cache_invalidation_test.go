package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CACHE-tests/objectCacheInvalidation.test.ts: does
// the cache notice when an input changes? Every case compiles, changes exactly
// one input, and compiles again with the cache, and asks that the result be the
// one an uncached build of the changed tree gives.
//
// The binary is the first net: a warm map can be identical to the uncached one
// while the binary carries stale embedded content. The map is asserted as
// corroboration, never as the gate.

var sglFiles = []string{
	"sgl_app_top.spin2", "sgl_shared_state.spin2", "sgl_svc_logger.spin2", "sgl_svc_config.spin2",
	"sgl_fmt_util.spin2", "sgl_tick_leaf.spin2", "sgl_cfg_defaults.dat",
}

const sglEntry = "sgl_app_top.spin2"

// objectCount is how many distinct object images the map shows, from the
// "--- #n <source> ---" headings of OBJECT DETAILS.
func objectCount(t *testing.T, mapText []byte) int {
	t.Helper()
	n := len(regexp.MustCompile(`(?m)^--- #\d+ `).FindAll(mapText, -1))
	if n == 0 {
		t.Fatal("no image headings in the map")
	}
	return n
}

// datAddresses are the addresses a DAT symbol has in the map's SYMBOL INDEX,
// one for each address: instances that share an image share its addresses.
func datAddresses(mapText []byte, symbol string) []string {
	text := string(mapText)
	start := strings.Index(text, "=== SYMBOL INDEX ===")
	if start < 0 {
		return nil
	}
	var found []string
	for _, line := range strings.Split(text[start:], "\n") {
		cells := strings.Fields(line)
		if len(cells) == 4 && cells[0] == symbol && cells[1] == "DAT" && regexp.MustCompile(`^\$[0-9A-Fa-f]+$`).MatchString(cells[3]) {
			found = append(found, cells[3])
		}
	}
	return found
}

// stateLock is the address of the DAT symbol STATE_LOCK, which three objects of
// the tree share one region of. It fails the test unless there is exactly one.
func stateLock(t *testing.T, mapText []byte) string {
	t.Helper()
	got := datAddresses(mapText, "STATE_LOCK")
	if len(got) != 1 {
		t.Fatalf("DAT symbol STATE_LOCK is at %d addresses %v: the singleton forked into independent regions", len(got), got)
	}
	return got[0]
}

// corroborates checks the map signals of a warm build against the uncached
// build of the same tree.
func corroborates(t *testing.T, warm, truth *testkit.Build) {
	t.Helper()
	if w, u := objectCount(t, warm.Map), objectCount(t, truth.Map); w != u {
		t.Errorf("%d images in the warm map, %d in the uncached one", w, u)
	}
	if w, u := stateLock(t, warm.Map), stateLock(t, truth.Map); w != u {
		t.Errorf("STATE_LOCK at %s in the warm map, %s in the uncached one", w, u)
	}
}

// mutateRecompile compiles cold, applies one change, compiles warm, and compiles
// the changed tree with no cache: the answer a user would get with none.
func mutateRecompile(t *testing.T, tree *testkit.CacheTree, change func(), flags ...string) (cold, warm, truth *testkit.Build) {
	t.Helper()
	cold = built(t, tree.Build(testkit.Cold, sglEntry, flags...))
	change()
	warm = built(t, tree.Build(testkit.Warm, sglEntry, flags...))
	truth = built(t, tree.Build(testkit.Uncached, sglEntry, flags...))
	return cold, warm, truth
}

func TestAChangedInputMustNotBeServedStale(t *testing.T) {
	mutations := []struct {
		name string
		edit func(*testkit.CacheTree)
	}{
		{"depth-1 child change invalidates", func(tree *testkit.CacheTree) {
			tree.Mutate("sgl_svc_config.spin2", "PUB reading() : value", "PUB reading() : value | unused")
		}},
		{"depth-2 grandchild change invalidates", func(tree *testkit.CacheTree) {
			tree.Mutate("sgl_fmt_util.spin2", "digits := 1", "digits := 2")
		}},
		// sgl_tick_leaf is reached only through sgl_shared_state, so nothing above
		// names it and no parent's own source changes when it does.
		{"depth-3 leaf change invalidates the whole chain above it", func(tree *testkit.CacheTree) {
			tree.Mutate("sgl_tick_leaf.spin2", "TICK_STEP = 1", "TICK_STEP = 7")
		}},
		// Editing the diamond node makes the direct reference compile afresh
		// while the transitive references stay stale inside cached parents.
		{"diamond-node change invalidates every path that reaches it", func(tree *testkit.CacheTree) {
			tree.Mutate("sgl_shared_state.spin2", "state_counter LONG  0", "state_counter LONG  99")
		}},
		{"DAT FILE blob change invalidates, with no source edit at all", func(tree *testkit.CacheTree) {
			tree.Rewrite("sgl_cfg_defaults.dat", []byte("SGLCFGv2\x09\x0a\x0b\x0c\x0d\x0e\x0f\x10"))
		}},
	}
	for _, m := range mutations {
		t.Run(m.name, func(t *testing.T) {
			tree := testkit.StageCache(t, sglFiles...)
			cold, warm, truth := mutateRecompile(t, tree, func() { m.edit(tree) })
			sameOutputs(t, "warm", warm, truth)
			if bytes.Equal(cold.Bin, truth.Bin) {
				t.Error("the change did not change the binary, so nothing was proved")
			}
			corroborates(t, warm, truth)
		})
	}

	// Three objects declare sgl_shared_state; however the cache behaves they
	// reach one DAT region: two would be independent state with separate locks.
	t.Run("the DAT singleton stays single across a warm rebuild", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		_, warm, truth := mutateRecompile(t, tree, func() {
			tree.Mutate("sgl_shared_state.spin2", "state_counter LONG  0", "state_counter LONG  99")
		})
		if w, u := stateLock(t, warm.Map), stateLock(t, truth.Map); w != u {
			t.Errorf("STATE_LOCK at %s, uncached at %s", w, u)
		}
		if w, u := objectCount(t, warm.Map), objectCount(t, truth.Map); w != u {
			t.Errorf("%d images, uncached %d", w, u)
		}
	})

	// The reason the manifest hashes content and not the modification time: a
	// fresh checkout rewrites times without changing a byte, and costing every
	// user a rebuild for that would trade a correctness bug for a speed one.
	t.Run("touching a file without changing it still hits the cache", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		cold := built(t, tree.Build(testkit.Cold, sglEntry))
		tree.Touch("sgl_tick_leaf.spin2")
		warm := built(t, tree.Build(testkit.Warm, sglEntry))
		sameOutputs(t, "warm", warm, cold)
		if warm.Misses != 0 || strings.Contains(strings.ToLower(warm.Stdout), "error") {
			t.Errorf("%d miss(es), stdout %q", warm.Misses, warm.Stdout)
		}
	})

	t.Run("an unmodified tree recompiles warm to the identical binary", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		cold := built(t, tree.Build(testkit.Cold, sglEntry))
		warm := built(t, tree.Build(testkit.Warm, sglEntry))
		sameOutputs(t, "warm", warm, cold)
	})

	// A cached entry names files that were there when it was stored. When one is
	// gone the entry cannot be validated, so the object compiles again, and the
	// compile says what is missing: never a stale hit, never a crash.
	t.Run("a deleted blob is reported, not served stale", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		built(t, tree.Build(testkit.Cold, sglEntry))
		if err := os.Remove(filepath.Join(tree.Dir, "sgl_cfg_defaults.dat")); err != nil {
			t.Fatal(err)
		}
		warm := tree.Build(testkit.Warm, sglEntry)
		if warm.Code == 0 {
			if bytes.Contains(warm.Bin, []byte("SGLCFGv1")) {
				t.Error("the old blob was embedded")
			}
			return
		}
		if msg := warm.Stdout + warm.Stderr; !regexp.MustCompile(`(?i)not found|DAT file`).MatchString(msg) || strings.Contains(msg, "goroutine") {
			t.Errorf("no diagnostic: %q", msg)
		}
	})
}

// The resolution root is part of an object's identity. "OBJ k : "kid"" and
// "DAT ... FILE "blob.dat"" are logical names: which file each reaches is
// decided by the top file's folder and the -I list, not by the object's own
// source. So one library object compiles to different bytes under two apps.

const rootTop = "root_app_top.spin2"

// stageTwoApps writes a project root with a library folder holding one object
// and two apps with the same source and different blobs under one name.
func stageTwoApps(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	fix := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(testkit.Corpus(t, "p2/CACHE-fixtures"), name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	write := func(rel string, data []byte) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("lib/root_lib_blobholder.spin2", fix("root_lib_blobholder.spin2"))
	for app, blob := range map[string]string{"appA": "root_app_alpha.dat", "appB": "root_app_beta.dat"} {
		write(filepath.Join(app, rootTop), fix(rootTop))
		write(filepath.Join(app, "blob.dat"), fix(blob))
	}
	return root
}

// buildApp compiles app/root_app_top.spin2 from the project root and returns
// its binary.
func buildApp(t *testing.T, root, app string, cacheFlags ...string) []byte {
	t.Helper()
	bin := filepath.Join(root, app, "root_app_top.bin")
	_ = os.Remove(bin)
	args := append([]string{"-q", "-I", filepath.Join(root, "lib")}, cacheFlags...)
	if r := testkit.Run(root, append(args, "--", filepath.Join(app, rootTop))...); r.Code != 0 {
		t.Fatalf("%s: exit %d\n%s%s", app, r.Code, r.Stdout, r.Stderr)
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestTheResolutionRootIsPartOfAnObjectIdentity(t *testing.T) {
	t.Run("two apps sharing a library object each get their own FILE blob, in the default folder", func(t *testing.T) {
		root := stageTwoApps(t)
		truthA, truthB := buildApp(t, root, "appA"), buildApp(t, root, "appB")
		// Were the two uncached builds the same, every later assertion would
		// pass while proving nothing.
		if bytes.Equal(truthA, truthB) {
			t.Fatal("the two apps compile to one binary")
		}
		// No --cache-dir: both apps use the default folder under the project root.
		cachedA, cachedB := buildApp(t, root, "appA", "--cache"), buildApp(t, root, "appB", "--cache")
		if !bytes.Equal(cachedA, truthA) || !bytes.Equal(cachedB, truthB) {
			t.Error("a cached build differs from the uncached one")
		}
	})

	t.Run("order does not matter: appB first, then appA", func(t *testing.T) {
		root := stageTwoApps(t)
		truthA, truthB := buildApp(t, root, "appA"), buildApp(t, root, "appB")
		cachedB, cachedA := buildApp(t, root, "appB", "--cache"), buildApp(t, root, "appA", "--cache")
		if !bytes.Equal(cachedA, truthA) || !bytes.Equal(cachedB, truthB) {
			t.Error("a cached build differs from the uncached one")
		}
	})

	t.Run("two projects sharing one explicit cache folder stay independent", func(t *testing.T) {
		root := stageTwoApps(t)
		shared := t.TempDir()
		truthA, truthB := buildApp(t, root, "appA"), buildApp(t, root, "appB")
		cachedA := buildApp(t, root, "appA", "--cache", "--cache-dir", shared)
		cachedB := buildApp(t, root, "appB", "--cache", "--cache-dir", shared)
		if !bytes.Equal(cachedA, truthA) || !bytes.Equal(cachedB, truthB) {
			t.Error("a cached build differs from the uncached one")
		}
	})

	t.Run("rebuilding one app repeatedly still matches its uncached binary", func(t *testing.T) {
		root := stageTwoApps(t)
		truthA := buildApp(t, root, "appA")
		buildApp(t, root, "appA", "--cache") // cold, populates
		if warm := buildApp(t, root, "appA", "--cache"); !bytes.Equal(warm, truthA) {
			t.Error("the warm build differs from the uncached one")
		}
	})
}

// The mutation sweep changes every input of a tree, one at a time: for each
// file, editing it and building warm gives what an uncached build of the edited
// tree gives, binary and map. It is insurance against the next change to the
// cache, not proof of the current one: it can only edit inputs of fixtures that
// exist, and the defect that has bitten five times is an input nobody knew was
// one.

type sweepTree struct {
	label, entry string
	files        []string
	flags        []string
}

var sweepTrees = []sweepTree{
	{"singleton diamond, depth 3 + DAT FILE", sglEntry, sglFiles, nil},
	{"singleton diamond with debug", sglEntry, sglFiles, []string{"-d"}},
	{"exportdef subtree", "expdef_subtree_parent.spin2",
		[]string{"expdef_subtree_parent.spin2", "expdef_subtree_sd_child.spin2", "expdef_subtree_utils_child.spin2", "expdef_subtree_grandchild.spin2"}, nil},
	{"exportdef key isolation", "expdef_parentX.spin2",
		[]string{"expdef_parentX.spin2", "expdef_shared_child.spin2", "expdef_grandchild.spin2"}, nil},
	{"override below a cached object", "ovr_deep_top.spin2",
		[]string{"ovr_deep_top.spin2", "ovr_deep_mid.spin2", "ovr_deep_leaf.spin2"}, nil},
	{"optimizer rewind with debug", "optblock_rewind_parent.spin2",
		[]string{"optblock_rewind_parent.spin2", "optblock_rewind_child.spin2"}, []string{"-d"}},
}

// bumpLiteral changes the first number a line of code holds, or reports that it
// holds none. A number is a run of digits that is not part of a longer name or
// of a $ or % literal.
func bumpLiteral(code string) (string, string, bool) {
	isWord := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' || i > 0 && (isWord(code[i-1]) || code[i-1] == '$' || code[i-1] == '%') {
			continue
		}
		j := i
		for j < len(code) && code[j] >= '0' && code[j] <= '9' {
			j++
		}
		if j < len(code) && isWord(code[j]) {
			i = j
			continue
		}
		n, _ := strconv.Atoi(code[i:j])
		return code[:i] + strconv.Itoa(n+7) + code[j:], code[i:j], true
	}
	return "", "", false
}

// mutate applies a semantic edit to one staged input. Bumping a number is the
// smallest edit that changes emitted code, but plenty of files have none, and
// skipping those would shrink the sweep to whatever was easy, so the fallback
// appends a method, which always changes the object's size and header table.
func mutate(t *testing.T, tree *testkit.CacheTree, name string) {
	t.Helper()
	data := tree.Read(name)
	if data == nil {
		t.Fatalf("no staged file %s", name)
	}
	if strings.HasSuffix(name, ".dat") {
		data[0]++
		tree.Rewrite(name, data)
		return
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for i, line := range lines {
		code, _, _ := strings.Cut(line, "'")
		if strings.TrimSpace(code) == "" || strings.HasPrefix(strings.TrimLeft(code, " \t"), "#") {
			continue
		}
		if bumped, _, ok := bumpLiteral(code); ok {
			lines[i] = bumped + line[len(code):]
			tree.Rewrite(name, []byte(strings.Join(lines, "\n")))
			return
		}
	}
	tree.Rewrite(name, append(data, "\n\nPUB sweep_probe() : r\n  r := 1\n"...))
}

func TestEditingAnyInputIsReflectedInTheWarmBuild(t *testing.T) {
	runs := 0
	for _, tr := range sweepTrees {
		for _, target := range tr.files {
			runs++
			t.Run(tr.label+"/"+target, func(t *testing.T) {
				t.Parallel()
				tree := testkit.StageCache(t, tr.files...)
				// Populate the cache from the pristine tree, as a first build would.
				built(t, tree.Build(testkit.Cold, tr.entry, tr.flags...))
				mutate(t, tree, target)
				// Build warm, then build the same edited tree with no cache at all.
				warm := built(t, tree.Build(testkit.Warm, tr.entry, tr.flags...))
				truth := built(t, tree.Build(testkit.Uncached, tr.entry, tr.flags...))
				if len(warm.Bin) != len(truth.Bin) {
					t.Errorf("binary of %d bytes, uncached %d", len(warm.Bin), len(truth.Bin))
				}
				sameOutputs(t, "warm", warm, truth)
			})
		}
	}
	if runs != 26 {
		t.Errorf("the sweep has %d runs, the reference's has 26", runs)
	}
}
