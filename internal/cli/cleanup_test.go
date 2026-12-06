package cli_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLEANUP-tests/pnut-ts-cleanup.test.ts: a
// failed build leaves none of its outputs behind, even ones a previous
// successful build of the same name wrote. Each case compiles twice in the
// same folder.

const (
	goodSource = "PUB main()\n  repeat\n"
	// badPreprocessSource fails in the preprocessor.
	badPreprocessSource = "#endif\nPUB main()\n  repeat\n"
	// badCompileSource preprocesses cleanly and fails in the compiler.
	badCompileSource = "CON\n  X = \nPUB main()\n  repeat\n"
)

// compileApp writes source as name in dir and builds it with flags.
func compileApp(t *testing.T, dir, name, source string, flags ...string) int {
	t.Helper()
	testkit.Write(t, dir, testkit.Files{name: source})
	return testkit.Run(dir, append(flags, "--", filepath.Join(dir, name))...).Code
}

// existing returns which of names exist in dir.
func existing(dir string, names ...string) []string {
	var out []string
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// A rebuild that fails, in the compiler or in the preprocessor, removes
// what the previous successful build wrote, whatever the options named it.
func TestFailedRebuildRemovesTheOutputs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bad     string
		flags   []string
		outputs []string
	}{
		{"compile error", badCompileSource, []string{"-l"}, []string{"app.bin", "app.lst"}},
		{"preprocessor error", badPreprocessSource, []string{"-l"}, []string{"app.bin", "app.lst"}},
		{"-o custom name", badCompileSource, []string{"-o", "custom.bin"}, []string{"custom.bin"}},
		{"-a .binary", badCompileSource, []string{"-a"}, []string{"app.binary"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if code := compileApp(t, dir, "app.spin2", goodSource, tc.flags...); code != 0 {
				t.Fatalf("good build: exit %d", code)
			}
			if got := existing(dir, tc.outputs...); len(got) != len(tc.outputs) {
				t.Fatalf("good build wrote %q, want %q", got, tc.outputs)
			}
			if b, err := os.ReadFile(filepath.Join(dir, tc.outputs[0])); err != nil || len(b) == 0 {
				t.Fatalf("%s: %d bytes, %v", tc.outputs[0], len(b), err)
			}
			if code := compileApp(t, dir, "app.spin2", tc.bad, tc.flags...); code != 1 {
				t.Errorf("bad build: exit %d, want 1", code)
			}
			if got := existing(dir, tc.outputs...); len(got) != 0 {
				t.Errorf("after the failed build %q remain", got)
			}
		})
	}
}

// every is the options that ask for every output a build can write.
var every = []string{"-l", "-m", "-O", "-F"}

// allOutputs are the files every asks for, for a source called app.
var allOutputs = []string{"app.bin", "app.lst", "app.map", "app.obj", "app.flash"}

// A rebuild that fails removes every artifact the options asked for, the
// memory map among them.
func TestFailedRebuildRemovesEveryRequestedArtifact(t *testing.T) {
	dir := t.TempDir()
	if code := compileApp(t, dir, "app.spin2", goodSource, every...); code != 0 {
		t.Fatalf("good build: exit %d", code)
	}
	if got := existing(dir, allOutputs...); !slices.Equal(got, allOutputs) {
		t.Fatalf("good build wrote %q, want %q", got, allOutputs)
	}
	if code := compileApp(t, dir, "app.spin2", badCompileSource, every...); code != 1 {
		t.Errorf("bad build: exit %d, want 1", code)
	}
	if got := existing(dir, allOutputs...); len(got) != 0 {
		t.Errorf("after the failed build %q remain", got)
	}
}

// A build that fails with no earlier build to leave anything behind exits 1
// and creates nothing.
func TestFailingBuildWithNoPriorArtifactsCreatesNothing(t *testing.T) {
	dir := t.TempDir()
	if code := compileApp(t, dir, "app.spin2", badCompileSource, every...); code != 1 {
		t.Errorf("bad build: exit %d, want 1", code)
	}
	if got := existing(dir, allOutputs...); len(got) != 0 {
		t.Errorf("the failed build created %q", got)
	}
}

// A failed build leaves the -i preprocessor dump: it is no build product,
// and is most useful when the build has just failed.
func TestFailedBuildKeepsThePreprocessorDump(t *testing.T) {
	dir := t.TempDir()
	if code := compileApp(t, dir, "app.spin2", goodSource, "-l", "-i"); code != 0 {
		t.Fatalf("good build: exit %d", code)
	}
	if got := existing(dir, "app.bin", "app.lst", "app__pre.spin2"); len(got) != 3 {
		t.Fatalf("good build wrote %q", got)
	}
	if code := compileApp(t, dir, "app.spin2", badCompileSource, "-l", "-i"); code != 1 {
		t.Errorf("bad build: exit %d, want 1", code)
	}
	if got := existing(dir, "app.bin", "app.lst"); len(got) != 0 {
		t.Errorf("after the failed build %q remain", got)
	}
	if got := existing(dir, "app__pre.spin2"); len(got) != 1 {
		t.Error("the preprocessor dump was removed")
	}
}

// A source that does not exist leaves the outputs of an earlier build of
// the same name alone: nothing was compiled, so nothing is the run's to
// remove.
func TestMissingSourceLeavesEarlierOutputs(t *testing.T) {
	dir := t.TempDir()
	if code := compileApp(t, dir, "keep.spin2", goodSource, "-l"); code != 0 {
		t.Fatalf("good build: exit %d", code)
	}
	if err := os.Remove(filepath.Join(dir, "keep.spin2")); err != nil {
		t.Fatal(err)
	}
	if r := testkit.Run(dir, "-l", "--", filepath.Join(dir, "keep.spin2")); r.Code != 1 {
		t.Errorf("missing source: exit %d, want 1", r.Code)
	}
	if got := existing(dir, "keep.bin", "keep.lst"); len(got) != 2 {
		t.Errorf("only %q remain", got)
	}
}
