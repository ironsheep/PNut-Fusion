package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// referenceStamp names the PNut-TS release the corpus was imported at: one
// line, "pnut-ts <major>.<minor>.<patch>". The goldens are that release's
// output, so it is the release an external compiler must be to prove the
// harness.
const referenceStamp = corpusRoot + "/REFERENCE"

var stampLine = regexp.MustCompile(`^pnut-ts (\d+\.\d+\.\d+)\r?\n?$`)

// readReference returns the level the stamp at path names, such as
// "1.55.12".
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
