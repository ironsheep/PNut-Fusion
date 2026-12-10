package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/cache"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// --cache-verify compiles the program twice, once with no cache and once with
// it, and compares what they wrote. It must pass on a healthy cache without
// disturbing the build, and it must compare something.

func TestCacheVerify(t *testing.T) {
	run := func(tree *testkit.CacheTree, flags ...string) testkit.Result {
		return tree.Run(append(flags, "sgl_app_top.spin2")...)
	}

	t.Run("passes on a cold cache and again on a warm one", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		cold := run(tree, "--cache-verify", "-m")
		if cold.Code != 0 || !strings.Contains(cold.Stdout, "Object cache verified") {
			t.Errorf("cold: exit %d\n%s%s", cold.Code, cold.Stdout, cold.Stderr)
		}
		warm := run(tree, "--cache-verify", "-m")
		if warm.Code != 0 || !strings.Contains(warm.Stdout, "Object cache verified") {
			t.Errorf("warm: exit %d\n%s%s", warm.Code, warm.Stdout, warm.Stderr)
		}
		// The warm run must really have used the cache, or it verified nothing.
		if !regexp.MustCompile(`Object cache: [1-9]\d* hit`).MatchString(warm.Stdout) {
			t.Errorf("the warm run used no hit: %s", warm.Stdout)
		}
	})

	t.Run("leaves the same binary a plain cached build would", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		run(tree, "--cache-verify", "-m")
		verified := tree.Read("sgl_app_top.bin")
		_ = os.Remove(filepath.Join(tree.Dir, "sgl_app_top.bin"))
		run(tree, "--cache", "-m")
		if plain := tree.Read("sgl_app_top.bin"); verified == nil || !bytes.Equal(verified, plain) {
			t.Error("the binaries differ")
		}
	})

	// An edit must show in what is compared: a verification that reads the
	// previous build's files would compare the reference with itself.
	t.Run("compares files that reflect the edit the moment the run ends", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		run(tree, "--cache-verify", "-m")
		before := tree.Read("sgl_app_top.bin")
		tree.Mutate("sgl_tick_leaf.spin2", "TICK_STEP = 1", "TICK_STEP = 9")
		if r := run(tree, "--cache-verify", "-m"); r.Code != 0 {
			t.Fatalf("exit %d\n%s%s", r.Code, r.Stdout, r.Stderr)
		}
		if after := tree.Read("sgl_app_top.bin"); bytes.Equal(before, after) {
			t.Error("the binary did not change with the source")
		}
	})

	// The negative leg of the three above: a reference build that fails is no
	// verification, and the run says so.
	t.Run("a reference build that fails verifies nothing", func(t *testing.T) {
		tree := testkit.StageCache(t, sglFiles...)
		tree.Mutate("sgl_app_top.spin2", "PUB", "PUB oops(")
		r := run(tree, "-q", "--cache-verify")
		if r.Code != 1 {
			t.Errorf("exit %d", r.Code)
		}
		if !strings.HasPrefix(r.Stderr, "pnut-fusion: ERROR- --cache-verify: the uncached reference compile failed, so nothing could be verified.\n") {
			t.Errorf("stderr %q", r.Stderr)
		}
		if strings.Contains(r.Stdout, "verified") {
			t.Errorf("stdout %q", r.Stdout)
		}
		if tree.Read("sgl_app_top.bin") != nil {
			t.Error("a binary was left")
		}
	})
}

// The cached --map build's Overrides column carries the constants each OBJ line
// set, below a cached object as well as at the top level.

// objectTree is the rows of the map's OBJECT TREE, one for each instance.
func objectTree(t *testing.T, mapText []byte) []string {
	t.Helper()
	lines := strings.Split(strings.ReplaceAll(string(mapText), "\r\n", "\n"), "\n")
	start := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "=== OBJECT TREE ===") })
	if start < 0 {
		t.Fatal("no OBJECT TREE")
	}
	var rows []string
	for _, l := range lines[start+1:] {
		if strings.HasPrefix(l, "=== ") {
			break
		}
		if regexp.MustCompile(`^\s+\S`).MatchString(l) && !regexp.MustCompile(`^\s+-+(\s+-+)*$`).MatchString(l) && !regexp.MustCompile(`^\s+Instance\s`).MatchString(l) {
			rows = append(rows, l)
		}
	}
	return rows
}

func rowOf(rows []string, name string) string {
	for _, r := range rows {
		if regexp.MustCompile(`\b` + name + `\b`).MatchString(r) {
			return r
		}
	}
	return ""
}

func TestMapOverridesColumn(t *testing.T) {
	t.Run("each instance shows the overrides it was declared with", func(t *testing.T) {
		tree := testkit.StageCache(t, testkit.FromCorpus(t, "MAP-tests/test4-override", override...)...)
		b := built(t, tree.Build(testkit.Uncached, "override_top.spin2"))
		rows := objectTree(t, b.Map)
		if r := rowOf(rows, "CHILD2"); !strings.Contains(r, "DEFAULT_VALUE=20") {
			t.Errorf("CHILD2: %q", r)
		}
		r3 := rowOf(rows, "CHILD3")
		if !strings.Contains(r3, "DEFAULT_VALUE=30") || !strings.Contains(r3, "MULTIPLIER=5") {
			t.Errorf("CHILD3: %q", r3)
		}
		// CHILD1 takes the defaults, so its Overrides cell is -.
		if r := rowOf(rows, "CHILD1"); !strings.HasSuffix(strings.TrimRight(r, " "), "-") {
			t.Errorf("CHILD1: %q", r)
		}
	})

	deep := []string{"ovr_deep_top.spin2", "ovr_deep_mid.spin2", "ovr_deep_leaf.spin2"}
	t.Run("an override below a cached object survives a cache hit, so the warm map matches the cold one", func(t *testing.T) {
		tree := testkit.StageCache(t, deep...)
		cold := objectTree(t, built(t, tree.Build(testkit.Cold, "ovr_deep_top.spin2")).Map)
		if r := rowOf(cold, `M\.KID`); !strings.Contains(r, "LSEED=77") {
			t.Errorf("cold KID: %q", r)
		}
		warm := objectTree(t, built(t, tree.Build(testkit.Warm, "ovr_deep_top.spin2")).Map)
		if r := rowOf(warm, `M\.KID`); !strings.Contains(r, "LSEED=77") {
			t.Errorf("warm KID: %q", r)
		}
		if !slices.Equal(warm, cold) {
			t.Errorf("warm\n%s\ncold\n%s", strings.Join(warm, "\n"), strings.Join(cold, "\n"))
		}
	})
	t.Run("an override below a cached object matches an uncached build exactly", func(t *testing.T) {
		tree := testkit.StageCache(t, deep...)
		uncached := objectTree(t, built(t, tree.Build(testkit.Uncached, "ovr_deep_top.spin2")).Map)
		built(t, tree.Build(testkit.Cold, "ovr_deep_top.spin2"))
		warm := objectTree(t, built(t, tree.Build(testkit.Warm, "ovr_deep_top.spin2")).Map)
		if !slices.Equal(warm, uncached) {
			t.Errorf("warm\n%s\nuncached\n%s", strings.Join(warm, "\n"), strings.Join(uncached, "\n"))
		}
	})
}

// The object cache serves -t as it serves -m: the tree a cold build, a warm
// build and an uncached build print is the OBJECT TREE section of the map the
// same build writes, whose overrides below a cached object are the declared
// ones.
func TestTreeFromTheCache(t *testing.T) {
	deep := []string{"ovr_deep_top.spin2", "ovr_deep_mid.spin2", "ovr_deep_leaf.spin2"}
	section := func(mapText []byte) string {
		text := string(mapText)
		start := strings.Index(text, "=== OBJECT TREE ===")
		end := strings.Index(text, "=== MEMORY LAYOUT ===")
		if start < 0 || end < start {
			t.Fatalf("no OBJECT TREE section in\n%s", text)
		}
		return text[start:end]
	}
	tree := testkit.StageCache(t, deep...)
	var printed []string
	for _, kind := range []testkit.Kind{testkit.Uncached, testkit.Cold, testkit.Warm} {
		b := built(t, tree.Build(kind, "ovr_deep_top.spin2", "-t"))
		want := section(b.Map)
		if !strings.Contains(b.Stdout, want) {
			t.Errorf("build %d: stdout lacks the map's tree\n%s\nstdout:\n%s", kind, want, b.Stdout)
		}
		printed = append(printed, want)
	}
	if !strings.Contains(printed[2], "LSEED=77") {
		t.Errorf("the warm tree lacks the override below a cached object:\n%s", printed[2])
	}
	if printed[0] != printed[1] || printed[0] != printed[2] {
		t.Errorf("the trees differ between uncached, cold and warm builds:\n%s\n%s\n%s", printed[0], printed[1], printed[2])
	}
}

// A build that reaches byte-identical source at two paths is correct, so this
// stays a warning and never fails a build, and it stays quiet about ordinary
// reuse: one object declared several times is the commonest shape in Spin2.

func TestDuplicateSourceWarning(t *testing.T) {
	t.Run("warns when two -I folders hold the same object, and still builds", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{
			"libA/helper.spin2":  "PUB value() : r\n  r := 42\n",
			"libB/helper2.spin2": "PUB value() : r\n  r := 42\n",
			"top.spin2":          "CON\n  _clkfreq = 200_000_000\nOBJ\n  a : \"helper\"\n  b : \"helper2\"\nPUB main() : r\n  r := a.value() + b.value()\n",
		})
		r := testkit.Run(dir, "-I", filepath.Join(dir, "libA"), "-I", filepath.Join(dir, "libB"), "top.spin2")
		warning := "pnut-fusion: WARNING: Duplicate source: [" + filepath.Join(dir, "libB", "helper2.spin2") + "] is byte-identical to [" +
			filepath.Join(dir, "libA", "helper.spin2") + "]. Both were compiled as separate objects. " +
			"Consider referencing one copy, via -I, so edits cannot drift between them.\r\n"
		if !strings.Contains(r.Stdout, warning) {
			t.Errorf("no warning in\n%s", r.Stdout)
		}
		if r.Code != 0 {
			t.Errorf("exit %d: a warning failed the build", r.Code)
		}
		if _, err := os.Stat(filepath.Join(dir, "top.bin")); err != nil {
			t.Error("no binary")
		}
	})

	t.Run("is not hidden by -q", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{
			"libA/helper.spin2":  "PUB value() : r\n  r := 42\n",
			"libB/helper2.spin2": "PUB value() : r\n  r := 42\n",
			"top.spin2":          "OBJ\n  a : \"helper\"\n  b : \"helper2\"\nPUB main() : r\n  r := a.value() + b.value()\n",
		})
		r := testkit.Run(dir, "-q", "-I", filepath.Join(dir, "libA"), "-I", filepath.Join(dir, "libB"), "top.spin2")
		if !strings.Contains(r.Stdout, "WARNING: Duplicate source") {
			t.Errorf("stdout %q", r.Stdout)
		}
	})

	t.Run("stays silent when an object is also reached through a symbolic link to it", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{
			"helper.spin2": "PUB value() : r\n  r := 42\n",
			"top.spin2":    "OBJ\n  a : \"helper\"\n  b : \"alias\"\nPUB main() : r\n  r := a.value() + b.value()\n",
		})
		if err := os.Symlink("helper.spin2", filepath.Join(dir, "alias.spin2")); err != nil {
			t.Skipf("no symbolic links here: %v", err)
		}
		r := testkit.Run(dir, "top.spin2")
		if strings.Contains(r.Stdout, "Duplicate source") {
			t.Errorf("warned: %s", r.Stdout)
		}
		if _, err := os.Stat(filepath.Join(dir, "top.bin")); err != nil {
			t.Errorf("no binary: %s%s", r.Stdout, r.Stderr)
		}
	})

	t.Run("stays silent when one object is declared several times", func(t *testing.T) {
		// sgl_app_top declares sgl_svc_logger twice. That is ordinary Spin2 and
		// must never warn, or the warning becomes noise people filter out.
		tree := testkit.StageCache(t, sglFiles...)
		r := tree.Run("sgl_app_top.spin2")
		if strings.Contains(r.Stdout, "Duplicate source") {
			t.Errorf("warned: %s", r.Stdout)
		}
		if tree.Read("sgl_app_top.bin") == nil {
			t.Error("no binary")
		}
	})
}

// The listing, the preprocessor's output and the regression reports are
// complete when the run ends, and a folder that cannot be written to is an
// ordinary compile error, not a crash.

func TestOutputsAreCompleteWhenTheRunEnds(t *testing.T) {
	t.Run("-l and -i", func(t *testing.T) {
		dir := testkit.StageFiles(t, "p2/OBJ-tests", "spin_test20.spin2", "spin_test20_child.spin2")
		if r := testkit.Run(dir, "-l", "-i", "-q", "spin_test20.spin2"); r.Code != 0 {
			t.Fatalf("%s%s", r.Stdout, r.Stderr)
		}
		lst, err := os.ReadFile(filepath.Join(dir, "spin_test20.lst"))
		if err != nil {
			t.Fatal(err)
		}
		pre, err := os.ReadFile(filepath.Join(dir, "spin_test20__pre.spin2"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(lst), "Spin2_v") || !regexp.MustCompile(`OBJ bytes:`).Match(lst) {
			t.Error("the listing is incomplete")
		}
		if len(pre) == 0 || !bytes.HasSuffix(pre, []byte("\n")) {
			t.Error("the preprocessed source is incomplete")
		}
		original, _ := os.ReadFile(filepath.Join(dir, "spin_test20.spin2"))
		if got, want := bytes.Count(pre, []byte("\n")), bytes.Count(original, []byte("\n")); got < want-1 {
			t.Errorf("%d lines of %d", got, want)
		}
	})

	t.Run("--regression resolver and preproc", func(t *testing.T) {
		dir := testkit.StageFiles(t, "p2/OBJ-tests", "spin_test20.spin2", "spin_test20_child.spin2")
		pre := testkit.StageFiles(t, "p2/PREPROC-tests", "condCode.spin2")
		for _, r := range []testkit.Result{
			testkit.Run(dir, "--regression", "resolver", "-q", "spin_test20.spin2"),
			testkit.Run(pre, "--regression", "preproc", "-q", "condCode.spin2"),
		} {
			if r.Code != 0 {
				t.Fatalf("%s%s", r.Stdout, r.Stderr)
			}
		}
		resolv, err := os.ReadFile(filepath.Join(dir, "spin_test20.resolv"))
		if err != nil {
			t.Fatal(err)
		}
		preText, err := os.ReadFile(filepath.Join(pre, "condCode.pre"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(resolv), "' Report for resolver testing") || !strings.HasSuffix(strings.TrimSpace(string(resolv)), "' ---------------------------------------") {
			t.Error("the resolver report is incomplete")
		}
		if !strings.Contains(string(preText), "' Report for regression testing") || !strings.HasSuffix(strings.TrimSpace(string(preText)), "' ---------------------------------------") {
			t.Error("the preprocessor report is incomplete")
		}
	})

	t.Run("an unwritable output folder is reported cleanly", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("running as root: a folder with no write permission can still be written to")
		}
		dir := testkit.StageFiles(t, "p2/OBJ-tests", "spin_test20.spin2", "spin_test20_child.spin2")
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		r := testkit.Run(dir, "-l", "-q", "spin_test20.spin2")
		if r.Code == 0 {
			t.Fatal("the build succeeded")
		}
		if !regexp.MustCompile(`spin_test20\.spin2:\d+:error:`).MatchString(r.Stderr) || !strings.Contains(r.Stderr, "spin_test20.lst") {
			t.Errorf("stderr %q", r.Stderr)
		}
		if regexp.MustCompile(`Wrote .*spin_test20\.lst`).MatchString(r.Stdout + r.Stderr) {
			t.Error("success was announced for the file that failed to write")
		}
	})
}

func TestObjectFileAloneIsTheGolden(t *testing.T) {
	tree := stageObj(t, obj14)
	if r := tree.Run("-q", "-O", "spin_test14.spin2"); r.Code != 0 {
		t.Fatalf("%s%s", r.Stdout, r.Stderr)
	}
	if !bytes.Equal(tree.Read("spin_test14.obj"), golden(t, "spin_test14.obj.GOLD")) {
		t.Error("the .obj is not the golden")
	}
	if tree.Read("spin_test14.lst") != nil {
		t.Error("a listing was written without -l")
	}
}

// --cache-clear needs no source file.
func TestCacheClearWithNoSourceFile(t *testing.T) {
	dir := t.TempDir()
	cacheDir := filepath.Join(dir, "mycache")
	if err := os.Mkdir(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "entry"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := testkit.Run(dir, "--cache-clear", "--cache-dir", cacheDir)
	if r.Code != 0 {
		t.Errorf("exit %d", r.Code)
	}
	if strings.Contains(r.Stdout+r.Stderr, "Missing filename argument") {
		t.Error("a source file was asked for")
	}
	if _, err := os.Stat(filepath.Join(cacheDir, "entry")); err == nil {
		t.Error("the entry is still there")
	}
	if !strings.Contains(r.Stdout, "pnut-fusion: Cleared object cache: "+cacheDir+"\r\n") {
		t.Errorf("stdout %q", r.Stdout)
	}
	// A folder that is not there is nothing to clear, said only in verbose output.
	again := testkit.Run(dir, "-q", "--cache-clear", "--cache-dir", cacheDir)
	if again.Code != 0 || again.Stdout != "" {
		t.Errorf("clearing nothing: exit %d, stdout %q", again.Code, again.Stdout)
	}
	verbose := testkit.Run(dir, "-q", "-v", "--cache-clear", "--cache-dir", cacheDir)
	if want := "pnut-fusion: Verbose- Cache directory not present, nothing to clear: " + cacheDir + "\r\n"; !strings.Contains(verbose.Stdout, want) {
		t.Errorf("verbose stdout %q", verbose.Stdout)
	}
}

// A cache folder that cannot be created, cleared or written is a diagnostic with
// the folder and the system's reason, and never a stack trace or a source line.
func TestAnUnwritableCacheFolder(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a folder with no write permission can still be written to")
	}
	const minimal = "PUB main()\n  repeat\n"
	wantDiagnostic := func(t *testing.T, r testkit.Result, action, dir string) {
		t.Helper()
		want := "pnut-fusion: ERROR- Unable to " + action + " cache directory [" + dir + "]: EACCES\r\n"
		if r.Code != 1 || !strings.Contains(r.Stderr, want) {
			t.Errorf("exit %d, stderr %q, want %q", r.Code, r.Stderr, want)
		}
		if out := r.Stdout + r.Stderr; strings.Contains(out, "goroutine") || regexp.MustCompile(`\.(spin2|go):\d+:error:Unable`).MatchString(out) {
			t.Errorf("not a plain diagnostic: %q", out)
		}
	}
	locked := func(t *testing.T) string {
		dir := filepath.Join(t.TempDir(), "locked")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	lock := func(t *testing.T, dir string) {
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	}

	t.Run("a --cache-dir that cannot be created", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{"t.spin2": minimal})
		ro := locked(t)
		lock(t, ro)
		r := testkit.Run(dir, "-q", "--cache", "--cache-dir", filepath.Join(ro, "cc"), "t.spin2")
		wantDiagnostic(t, r, "create", filepath.Join(ro, "cc"))
		if _, err := os.Stat(filepath.Join(dir, "t.bin")); err == nil {
			t.Error("a binary was written")
		}
	})

	t.Run("a --cache-clear that cannot remove the folder", func(t *testing.T) {
		parent := locked(t)
		cacheDir := filepath.Join(parent, "cache")
		if err := os.MkdirAll(cacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cacheDir, "entry"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		lock(t, parent)
		wantDiagnostic(t, testkit.Run(t.TempDir(), "--cache-clear", "--cache-dir", cacheDir), "clear", cacheDir)
	})

	t.Run("an existing read-only folder, when a child object is stored", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{
			"parent.spin2": "OBJ\n  c : \"child\"\nPUB main()\n  c.go()\n",
			"child.spin2":  "PUB go()\n  repeat\n",
		})
		cacheDir := filepath.Join(dir, "rocache")
		if err := os.Mkdir(cacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
		lock(t, cacheDir)
		wantDiagnostic(t, testkit.Run(dir, "-C", "--cache-dir", cacheDir, "parent.spin2"), "write", cacheDir)
		if _, err := os.Stat(filepath.Join(dir, "parent.bin")); err == nil {
			t.Error("a binary was written")
		}
	})

	t.Run("a --cache-dir under /proc fails at once", func(t *testing.T) {
		if _, err := os.Stat("/proc/self"); err != nil {
			t.Skip("no /proc on this platform")
		}
		dir := testkit.Dir(t, testkit.Files{"ok.spin2": minimal})
		r := testkit.Run(dir, "-C", "--cache-dir", "/proc/pnut-fusion-no-such-dir/cache", "ok.spin2")
		want := "Unable to create cache directory [/proc/pnut-fusion-no-such-dir/cache]: ENOENT"
		if r.Code != 1 || !strings.Contains(r.Stderr, want) {
			t.Errorf("exit %d, stderr %q", r.Code, r.Stderr)
		}
	})

	t.Run("a --cache-dir with several missing parent folders makes them all", func(t *testing.T) {
		dir := testkit.Dir(t, testkit.Files{"ok.spin2": minimal})
		cacheDir := filepath.Join(dir, "one", "two", "cache")
		if r := testkit.Run(dir, "-C", "--cache-dir", cacheDir, "ok.spin2"); r.Code != 0 {
			t.Fatalf("%s%s", r.Stdout, r.Stderr)
		}
		if info, err := os.Stat(cacheDir); err != nil || !info.IsDir() {
			t.Errorf("%v, %v", info, err)
		}
	})
}

// A hit that names a break site its entry holds no record for, or whose
// sidecar is not what the manifest declares, is refused.
func TestACacheHitOnADamagedCache(t *testing.T) {
	const (
		parent = "CON\n  _clkfreq = 200_000_000\nOBJ\n  child : \"child\"\nPUB main()\n  child.greet(1)\n"
		child  = "PUB greet(value)\n  debug(\"value=\", uhex_(value))\n"
	)
	fill := func(t *testing.T, redeclare bool) *testkit.CacheTree {
		t.Helper()
		dir := testkit.Dir(t, testkit.Files{"parent.spin2": parent, "child.spin2": child})
		tree := &testkit.CacheTree{Dir: dir, CacheDir: filepath.Join(dir, "cache")}
		if r := tree.Run("-q", "-d", "--cache-clear", "--cache", "--cache-dir", tree.CacheDir, "parent.spin2"); r.Code != 0 {
			t.Fatalf("%s%s", r.Stdout, r.Stderr)
		}
		dbgs, _ := filepath.Glob(filepath.Join(tree.CacheDir, "*.dbg"))
		if len(dbgs) == 0 {
			t.Fatal("no .dbg")
		}
		for _, f := range dbgs {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			// Give the entry a break site that names record 9999.
			edited := regexp.MustCompile(`"brkSites":\[[^\]]*\]`).ReplaceAll(data, []byte(`"brkSites":[{"o":0,"k":0,"i":9999}]`))
			if bytes.Equal(edited, data) {
				t.Fatalf("no break sites in %s", data)
			}
			if err := os.WriteFile(f, edited, 0o644); err != nil {
				t.Fatal(err)
			}
			if redeclare {
				// Declare the edited bytes in the entry's .dep, so the manifest
				// check passes and only the break-site check behind it can refuse.
				depPath := strings.TrimSuffix(f, ".dbg") + ".dep"
				dep, err := os.ReadFile(depPath)
				if err != nil {
					t.Fatal(err)
				}
				old := regexp.MustCompile(`"dbg":"[0-9a-f]+"`)
				hash := `"dbg":"` + cache.HashBytes(edited) + `"`
				if err := os.WriteFile(depPath, old.ReplaceAll(dep, []byte(hash)), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
		return tree
	}
	warmArgs := func(tree *testkit.CacheTree) testkit.Result {
		return tree.Run("-q", "-d", "--cache", "--cache-dir", tree.CacheDir, "parent.spin2")
	}

	t.Run("a .dbg whose break site names a record it does not hold is refused on the hit", func(t *testing.T) {
		warm := warmArgs(fill(t, true))
		if warm.Code != 1 || !strings.Contains(warm.Stderr, "Object cache: brkSite origIndex 9999 not in records map for [") ||
			!strings.Contains(warm.Stderr, "Run with --cache-clear to rebuild.") {
			t.Errorf("exit %d, stderr %q", warm.Code, warm.Stderr)
		}
	})
	t.Run("an edited .dbg that its .dep does not declare is refused on the hit", func(t *testing.T) {
		warm := warmArgs(fill(t, false))
		if warm.Code != 1 || !strings.Contains(warm.Stderr, "Object cache: .dbg sidecar does not match its manifest for [child.spin2] (key=") ||
			!strings.Contains(warm.Stderr, "Run with --cache-clear to rebuild.") {
			t.Errorf("exit %d, stderr %q", warm.Code, warm.Stderr)
		}
	})
}

// Several builds that share one cache folder store and serve the same entries
// at the same time, and each writes what an uncached build writes.
func TestParallelBuildsShareOneCacheFolder(t *testing.T) {
	tree := testkit.StageCache(t, sglFiles...)
	reference := built(t, tree.Build(testkit.Uncached, sglEntry))
	shared := filepath.Join(t.TempDir(), "shared")
	var wg sync.WaitGroup
	for i := range 12 {
		wg.Go(func() {
			// Each build is in a folder of its own, so only the cache is shared.
			own := testkit.StageCache(t, sglFiles...)
			for round := range 4 {
				if r := own.Run("-q", "-m", "--cache", "--cache-dir", shared, sglEntry); r.Code != 0 {
					t.Errorf("build %d.%d: exit %d\n%s%s", i, round, r.Code, r.Stdout, r.Stderr)
					return
				}
			}
		})
	}
	wg.Wait()
	// The folder the builds left is whole: a build over it writes the reference.
	final := built(t, tree.Build(testkit.Uncached, sglEntry, "--cache", "--cache-dir", shared))
	sameOutputs(t, "after the parallel builds", final, reference)
}
