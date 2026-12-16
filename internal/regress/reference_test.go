package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// referenceStamp names the PNut-TS release the corpus was imported at: one
// line, "pnut-ts <major>.<minor>.<patch>". The goldens are that release's
// output, so it is the release an external compiler must be to prove the
// harness.
var referenceStamp = filepath.Join(corpusRoot, "REFERENCE")

var stampLine = regexp.MustCompile(`^pnut-ts (\d+\.\d+\.\d+)\r?\n?$`)

// readReference returns the level the stamp at path names, such as
// "1.55.13".
func readReference(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	m := stampLine.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("%s: want one line %q, got %q", path, "pnut-ts <major>.<minor>.<patch>", data)
	}
	return string(m[1]), nil
}

// checkReferenceLevel requires versionOutput, what a compiler printed for
// -V, to be pnut-ts reporting level.
func checkReferenceLevel(level string, versionOutput []byte) error {
	want := "PNut-TS: v" + level
	if got := strings.TrimSpace(string(versionOutput)); got != want {
		return fmt.Errorf("-V reports %q; the corpus stamp needs %q", got, want)
	}
	return nil
}

// requireReferenceLevel fails t unless runner reports the level the corpus
// stamp names.
func requireReferenceLevel(t *testing.T, runner External) {
	t.Helper()
	level, err := readReference(referenceStamp)
	if err != nil {
		t.Fatal(err)
	}
	r := runner.Run("", []string{"-V"})
	if r.ExitCode != 0 {
		t.Errorf("%s -V: exit %d\n%s", runner.Path, r.ExitCode, r.Stderr)
		return
	}
	if err := checkReferenceLevel(level, r.Stdout); err != nil {
		t.Errorf("%s: %v", runner.Path, err)
	}
}

// ownVersionEnv carries the version the build stamped into the binary under
// test (make's VERSION, handed to the harness by the make invocation that
// built it). It is never a fresh git describe.
const ownVersionEnv = "PNUT_FUSION_STAMPED_VERSION"

// checkOwnVersion requires versionOutput, what a binary printed for -V, to
// report stamped, the version it was built with.
func checkOwnVersion(stamped string, versionOutput []byte) error {
	got := strings.TrimSpace(string(versionOutput))
	for _, program := range ownPrograms {
		want := program + stamped
		if got == want || strings.HasPrefix(got, want+" ") {
			return nil
		}
	}
	return fmt.Errorf("-V reports %q; the build stamped version %q, so -V must begin %q",
		got, stamped, ownPrograms[0]+stamped)
}

// checkOwnBinary asks runner for -V and holds the answer to the stamped
// version.
func checkOwnBinary(runner Runner, stamped string) error {
	if stamped == "" {
		return fmt.Errorf("%s is not set: it names the version the build stamped into the binary under test (make regress sets it)", ownVersionEnv)
	}
	r := runner.Run("", []string{"-V"})
	if r.ExitCode != 0 {
		return fmt.Errorf("-V: exit %d\n%s", r.ExitCode, r.Stderr)
	}
	return checkOwnVersion(stamped, r.Stdout)
}

// requireOwnVersion stops t, before any case, unless the binary runner drives
// reports the version the build stamped into it. The message names the
// binary and both strings.
func requireOwnVersion(t testing.TB, runner Runner) {
	t.Helper()
	if err := checkOwnBinary(runner, os.Getenv(ownVersionEnv)); err != nil {
		t.Fatalf("%s: %v", runner.Name(), err)
	}
}

// The P1 level check is shared with the golden capture (package p1run).
const p1ReferenceProgram = p1run.LevelProgram

var readP1Reference = p1run.ReadReference

func checkP1ReferenceLevel(level string, r Result) error {
	return p1run.CheckLevel(level, r.ExitCode, r.Stdout, r.Stderr)
}

// requireP1ReferenceLevel stops t unless runner reports the level the P1
// stamp at stamp names.
func requireP1ReferenceLevel(t *testing.T, runner Runner, stamp string) {
	t.Helper()
	level, err := readP1Reference(stamp)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "reference.spin"), []byte(p1ReferenceProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkP1ReferenceLevel(level, runner.Run(dir, []string{"reference.spin"})); err != nil {
		t.Fatalf("%s: %v", runner.Name(), err)
	}
	t.Logf("%s reports the corpus REFERENCE level, openspin %s", runner.Name(), level)
}

func TestP1ReferenceStamp(t *testing.T) {
	level, err := readP1Reference(filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), "REFERENCE"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("P1 corpus reference: openspin %s", level)
}

func TestP1ReferenceStampFormat(t *testing.T) {
	for _, tc := range []struct {
		content string
		level   string // "" means the stamp must be refused
	}{
		{"openspin 1.00.81\n", "1.00.81"},
		{"openspin 1.00.81", "1.00.81"},
		{"openspin 1.00.81\r\n", "1.00.81"},
		{"openspin 1.00\n", ""},
		{"OpenSpin 1.00.81\n", ""},
		{"pnut-ts 1.55.13\n", ""},
		{"openspin 1.00.81\nopenspin 1.00.80\n", ""},
		{"", ""},
	} {
		path := filepath.Join(t.TempDir(), "REFERENCE")
		if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
			t.Fatal(err)
		}
		level, err := readP1Reference(path)
		switch {
		case tc.level == "" && err == nil:
			t.Errorf("%q: accepted as level %s", tc.content, level)
		case tc.level != "" && err != nil:
			t.Errorf("%q: %v", tc.content, err)
		case level != tc.level:
			t.Errorf("%q: level %q, want %q", tc.content, level, tc.level)
		}
	}
}

// reportingRunner stands in for a P1 compiler that answers every compile with
// result, after checking that it was given the level check's program.
type reportingRunner struct{ result Result }

func (reportingRunner) Name() string { return "reporting P1 runner" }

func (r reportingRunner) Run(dir string, args []string) Result {
	data, err := os.ReadFile(filepath.Join(dir, "reference.spin"))
	if err != nil || string(data) != p1ReferenceProgram || len(args) != 1 || args[0] != "reference.spin" {
		return Result{ExitCode: -1, Stderr: []byte("reporting runner: not the level check's compile")}
	}
	return r.result
}

// TestP1ReferenceLevelCheck holds a compile whose banner reports the stamp's
// level against the stamp, and against a copy of the stamp moved to another
// level: only the stamp agrees. A compile without a banner, and one that
// fails, are refused too.
func TestP1ReferenceLevelCheck(t *testing.T) {
	stamp := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), "REFERENCE")
	level, err := readP1Reference(stamp)
	if err != nil {
		t.Fatal(err)
	}
	banner := []byte("Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor.\n" +
		"Version " + level + " Compiled on Dec  7 2026 09:15:42\nCompiling...\nreference.spin\nDone.\nProgram size is 32 bytes\n")
	t.Run("the stamp's own level", func(t *testing.T) {
		requireP1ReferenceLevel(t, reportingRunner{Result{Stdout: banner}}, stamp)
	})

	moved := filepath.Join(t.TempDir(), "REFERENCE")
	if err := os.WriteFile(moved, []byte("openspin "+level+"0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other, err := readP1Reference(moved)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		level string
		r     Result
		want  string
	}{
		{"a stamp at another level", other, Result{Stdout: banner}, "the banner reports version " + level},
		{"no banner", level, Result{Stdout: []byte("Done.\n")}, "printed no banner version"},
		{"a compile that fails", level, Result{ExitCode: 1, Stdout: banner}, "exited 1"},
	} {
		if err := checkP1ReferenceLevel(tc.level, tc.r); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want an error holding %q", tc.name, err, tc.want)
		}
	}
}

func TestReferenceStamp(t *testing.T) {
	level, err := readReference(referenceStamp)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("corpus reference: pnut-ts %s", level)
}

func TestReferenceStampFormat(t *testing.T) {
	for _, tc := range []struct {
		content string
		level   string // "" means the stamp must be refused
	}{
		{"pnut-ts 9.8.7\n", "9.8.7"},
		{"pnut-ts 9.8.7", "9.8.7"},
		{"pnut-ts 9.8.7\r\n", "9.8.7"},
		{"pnut-ts 9.8\n", ""},
		{"pnut-ts v9.8.7\n", ""},
		{"PNut-TS: v9.8.7\n", ""},
		{"pnut-ts 9.8.7\npnut-ts 9.8.8\n", ""},
		{"pnut-ts 9.8.7 \n", ""},
		{"", ""},
	} {
		path := filepath.Join(t.TempDir(), "REFERENCE")
		if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
			t.Fatal(err)
		}
		level, err := readReference(path)
		switch {
		case tc.level == "" && err == nil:
			t.Errorf("%q: accepted as level %s", tc.content, level)
		case tc.level != "" && err != nil:
			t.Errorf("%q: %v", tc.content, err)
		case level != tc.level:
			t.Errorf("%q: level %q, want %q", tc.content, level, tc.level)
		}
	}
}

// TestReferenceLevelCheck holds the reference compiler's -V output, as
// pnut-ts prints it for the stamp's level, against the stamp and against a
// copy of the stamp moved to another level: only the stamp agrees.
func TestReferenceLevelCheck(t *testing.T) {
	level, err := readReference(referenceStamp)
	if err != nil {
		t.Fatal(err)
	}
	versionOutput := []byte("PNut-TS: v" + level + "\n")
	if err := checkReferenceLevel(level, versionOutput); err != nil {
		t.Errorf("the stamp's own level: %v", err)
	}

	moved := filepath.Join(t.TempDir(), "REFERENCE")
	if err := os.WriteFile(moved, []byte("pnut-ts "+level+"0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	other, err := readReference(moved)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkReferenceLevel(other, versionOutput); err == nil {
		t.Errorf("a stamp at %s agreed with -V output %q", other, versionOutput)
	}
}
