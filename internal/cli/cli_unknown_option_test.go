package cli_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// These cases follow PNut-TS's CLI-tests/pnut-ts-cli-unknown-option.test.ts:
// an unknown option aborts the run and writes nothing, while --help and
// --version still exit 0. The source is named by its absolute path.

// unknownOptionSource is the program these cases write.
const unknownOptionSource = "PUB main()\n  repeat\n"

// runWithSource writes basename.spin2, runs flags followed by its path, and
// returns the result and the path of the binary a build would write.
func runWithSource(t *testing.T, basename string, flags ...string) (testkit.Result, string) {
	t.Helper()
	dir := testkit.Dir(t, testkit.Files{basename + ".spin2": unknownOptionSource})
	args := append(slices.Clone(flags), filepath.Join(dir, basename+".spin2"))
	return testkit.Run(dir, args...), filepath.Join(dir, basename+".bin")
}

func TestUnknownLongOptionAborts(t *testing.T) {
	r, bin := runWithSource(t, "app-long", "--bogus-option")
	if r.Code == 0 {
		t.Error("exit code 0, want non-zero")
	}
	for _, want := range []string{"unknown option '--bogus-option'", "(See --help for available options)"} {
		if !strings.Contains(output(r), want) {
			t.Errorf("output lacks %q:\n%s", want, output(r))
		}
	}
	if _, err := os.Stat(bin); err == nil {
		t.Error("the binary was written")
	}
}

func TestUnknownShortOptionAborts(t *testing.T) {
	r, bin := runWithSource(t, "app-short", "-44")
	if r.Code == 0 || !strings.Contains(output(r), "unknown option") {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(bin); err == nil {
		t.Error("the binary was written")
	}
}

func TestHelpStillExitsZero(t *testing.T) {
	r, bin := runWithSource(t, "app-help", "--help")
	if r.Code != 0 {
		t.Errorf("exit code %d, want 0", r.Code)
	}
	if _, err := os.Stat(bin); err == nil {
		t.Error("the binary was written")
	}
}

// TestRunReadsOnlyItsArguments checks that a run parses the arguments it
// is given and nothing from the process's own command line, which under
// go test holds flags such as -test.v that are no options of this command.
func TestRunReadsOnlyItsArguments(t *testing.T) {
	saved := os.Args
	os.Args = append(slices.Clone(saved), "--coverage", "--verbose")
	t.Cleanup(func() { os.Args = saved })

	r, bin := runWithSource(t, "app-coverage-shape")
	if strings.Contains(output(r), "unknown option") || strings.Contains(r.Stdout, "Verbose") {
		t.Errorf("the process's own arguments were parsed:\n%s", output(r))
	}
	if r.Code != 0 {
		t.Errorf("exit code %d, want 0", r.Code)
	}
	if _, err := os.Stat(bin); err != nil {
		t.Errorf("the binary was not written: %v", err)
	}
}

func TestNormalCompileWritesTheBinary(t *testing.T) {
	r, bin := runWithSource(t, "app-normal")
	if r.Code != 0 {
		t.Errorf("exit %d, output:\n%s", r.Code, output(r))
	}
	if _, err := os.Stat(bin); err != nil {
		t.Errorf("the binary was not written: %v", err)
	}
}

func TestVersionStillExitsZero(t *testing.T) {
	for _, flag := range []string{"-V", "--version"} {
		basename := "app-version-" + strings.Trim(flag, "-")
		r, bin := runWithSource(t, basename, flag)
		if r.Code != 0 {
			t.Errorf("%s: exit code %d, want 0", flag, r.Code)
		}
		if _, err := os.Stat(bin); err == nil {
			t.Errorf("%s: the binary was written", flag)
		}
	}
}
