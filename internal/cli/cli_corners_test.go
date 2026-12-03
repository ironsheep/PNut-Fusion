package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-corners.test.ts: the
// command-line behaviour a corpus fixture cannot select. Each runs in its
// own temporary directory, which is the working directory.

// minimalSource is the corner cases' smallest program.
const minimalSource = "PUB main()\n  return\n"

// output is what a run wrote, stdout followed by stderr.
func output(r testkit.Result) string { return r.Stdout + r.Stderr }

func TestCornersPassConBlockNamesThePass(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"passed.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "passed.spin2", "--pass", "con-block")
	if !strings.Contains(output(r), " ConBlocks") {
		t.Errorf("output lacks %q:\n%s", " ConBlocks", output(r))
	}
}

func TestCornersPassElementizeNamesThePass(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"passed.spin2": minimalSource})
	r := testkit.Run(dir, "-v", "passed.spin2", "--pass", "elementize")
	if !strings.Contains(output(r), " Elementizer") {
		t.Errorf("output lacks %q:\n%s", " Elementizer", output(r))
	}
}

func TestCornersTwoSourceFilenamesAreRefused(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"first.spin2": minimalSource, "second.spin2": minimalSource})
	r := testkit.Run(dir, "-q", "first.spin2", "second.spin2")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if want := "Compiling more than one .spin2 files at a time, not supported!"; !strings.Contains(output(r), want) {
		t.Errorf("output lacks %q:\n%s", want, output(r))
	}
	for _, name := range []string{"first.bin", "second.bin"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s was written", name)
		}
	}
}

func TestCornersJSONFileIsNotASource(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"settings.json": "{}\n"})
	r := testkit.Run(dir, "-q", "settings.json")
	if r.Code != 1 || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
}

func TestCornersNoFilenameHasNoArgumentDump(t *testing.T) {
	r := testkit.Run(t.TempDir())
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if strings.Contains(output(r), "combArguments:") || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("output:\n%s", output(r))
	}
}

func TestCornersNoFilenameWithVerboseDumpsArguments(t *testing.T) {
	r := testkit.Run(t.TempDir(), "-v")
	if r.Code != 1 {
		t.Errorf("exit code %d, want 1", r.Code)
	}
	if !strings.Contains(output(r), "combArguments:") || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("output:\n%s", output(r))
	}
}
