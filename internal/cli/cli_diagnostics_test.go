package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-diagnostics.test.ts:
// the command-line diagnostics that have no source line.

// diagnosticsSource is the program these cases write.
const diagnosticsSource = "PUB main()\n  repeat\n"

func TestTwoFilesAfterAListOptionAreRefused(t *testing.T) {
	// -D takes several values, so both file names land among its values,
	// where the search for the source finds two.
	dir := testkit.Dir(t, testkit.Files{"first.spin2": diagnosticsSource, "second.spin2": diagnosticsSource})
	r := testkit.Run(dir, "-q", "-D", "X", filepath.Join(dir, "first.spin2"), filepath.Join(dir, "second.spin2"))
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

func TestOptionNeedingAFileGivenNone(t *testing.T) {
	r := testkit.Run(t.TempDir(), "-q", "-d")
	if r.Code != 1 || !strings.Contains(output(r), "Missing filename argument") {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
}

func TestMissingSpin2FileIsReportedByName(t *testing.T) {
	r := testkit.Run(t.TempDir(), "-q", "nothere.spin2")
	if want := "File [nothere.spin2] does not exist or is not a .spin2 file!"; r.Code != 1 || !strings.Contains(output(r), want) {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
}

func TestExistingNonSpin2FileIsReportedTheSameWay(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"notes.txt": diagnosticsSource})
	r := testkit.Run(dir, "-q", "notes.txt")
	if want := "File [notes.txt] does not exist or is not a .spin2 file!"; r.Code != 1 || !strings.Contains(output(r), want) {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
}
