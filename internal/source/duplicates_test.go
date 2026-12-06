package source_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/source"
)

func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTheSamePathNotedTwiceIsOrdinaryReuse(t *testing.T) {
	file := write(t, t.TempDir(), "a.spin2", "PUB go()\n")
	var w source.DuplicateWatch
	if got := w.Note(file); got != "" {
		t.Errorf("first: %q", got)
	}
	if got := w.Note(file); got != "" {
		t.Errorf("second: %q", got)
	}
}

func TestIdenticalContentAtTwoPathsIsReportedOnceNamingBoth(t *testing.T) {
	dir := t.TempDir()
	first, second := write(t, dir, "a.spin2", "PUB go()\n"), write(t, dir, "b.spin2", "PUB go()\n")
	var w source.DuplicateWatch
	if got := w.Note(first); got != "" {
		t.Errorf("first: %q", got)
	}
	warning := w.Note(second)
	for _, want := range []string{"Duplicate source", first, second} {
		if !strings.Contains(warning, want) {
			t.Errorf("%q does not contain %q", warning, want)
		}
	}
	if want := "Duplicate source: [" + second + "] is byte-identical to [" + first + "]. Both were compiled as separate objects. " +
		"Consider referencing one copy, via -I, so edits cannot drift between them."; warning != want {
		t.Errorf("%q, want %q", warning, want)
	}
	// A pair is worth saying once.
	if got := w.Note(second); got != "" {
		t.Errorf("again: %q", got)
	}
}

func TestContentDecidesAndNotNameOrTimestamp(t *testing.T) {
	dir := t.TempDir()
	first, second := write(t, dir, "a.spin2", "PUB go()\n"), write(t, dir, "b.spin2", "PUB go()\n")
	later := time.Now().Add(10 * time.Second)
	if err := os.Chtimes(second, later, later); err != nil {
		t.Fatal(err)
	}
	var w source.DuplicateWatch
	w.Note(first)
	if !strings.Contains(w.Note(second), "Duplicate source") {
		t.Error("a file with the same bytes and another time is not a duplicate")
	}
	other := write(t, dir, "c.spin2", "PUB stop()\n")
	if got := w.Note(other); got != "" {
		t.Errorf("a file with other bytes: %q", got)
	}
}

// A file is known by the path it resolves to, as the compile's documents know
// it: an object reached through a link is the same file, not a copy.
func TestASymbolicLinkToAFileNotedEarlierIsThatFile(t *testing.T) {
	dir := t.TempDir()
	file := write(t, dir, "a.spin2", "PUB go()\n")
	link := filepath.Join(dir, "link.spin2")
	if err := os.Symlink("a.spin2", link); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	var w source.DuplicateWatch
	if got := w.Note(file); got != "" {
		t.Errorf("file: %q", got)
	}
	if got := w.Note(link); got != "" {
		t.Errorf("link: %q", got)
	}
}

func TestAnUnreadablePathIsIgnoredRatherThanReported(t *testing.T) {
	var w source.DuplicateWatch
	if got := w.Note(filepath.Join(t.TempDir(), "does-not-exist.spin2")); got != "" {
		t.Errorf("%q", got)
	}
}
