package cli_test

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// A source whose extension is in capitals names its outputs as any other does,
// by replacing the extension, so no output is the source: the build neither
// overwrites the source nor, when it fails, removes it.

func sha(t testing.TB, path string) [sha256.Size]byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(data)
}

// A successful build of OK2.SPIN2 with every output writes five files, and the
// source is none of them.
func TestUpperCaseSourceWritesFiveOutputsBesideItself(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"OK2.SPIN2": goodSource})
	before := sha(t, filepath.Join(dir, "OK2.SPIN2"))
	r := testkit.Run(dir, "-q", "-l", "-m", "-O", "-F", "OK2.SPIN2")
	if r.Code != 0 {
		t.Fatalf("exit %d\n%s%s", r.Code, r.Stdout, r.Stderr)
	}
	outputs := []string{"OK2.lst", "OK2.map", "OK2.obj", "OK2.flash", "OK2.bin"}
	if got := existing(dir, outputs...); !slices.Equal(got, outputs) {
		t.Errorf("wrote %q, want %q", got, outputs)
	}
	source := filepath.Join(dir, "OK2.SPIN2")
	for _, name := range outputs {
		if os.SameFile(mustStat(t, filepath.Join(dir, name)), mustStat(t, source)) {
			t.Errorf("%s is the source", name)
		}
		if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || bytes.Equal(data, []byte(goodSource)) {
			t.Errorf("%s holds the source's text (%v)", name, err)
		}
	}
	if sha(t, source) != before {
		t.Error("the build changed the source")
	}
}

func mustStat(t testing.TB, path string) os.FileInfo {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// A failed build of an upper-case source leaves the source as it was, byte for
// byte, and removes the outputs an earlier build wrote.
func TestFailedBuildKeepsAnUpperCaseSource(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"Bad.SPIN2": badCompileSource})
	source := filepath.Join(dir, "Bad.SPIN2")
	before := sha(t, source)
	// An earlier build's outputs are in the way.
	stale := []string{"Bad.lst", "Bad.map", "Bad.obj", "Bad.flash", "Bad.bin"}
	for _, name := range stale {
		testkit.Write(t, dir, testkit.Files{name: "from an earlier build"})
	}
	r := testkit.Run(dir, "-q", "-l", "-m", "-O", "-F", "Bad.SPIN2")
	if r.Code != 1 {
		t.Errorf("exit %d, want 1", r.Code)
	}
	if sha(t, source) != before {
		t.Error("the failed build changed the source")
	}
	if got := existing(dir, stale...); len(got) != 0 {
		t.Errorf("after the failed build %q remain", got)
	}
}

// An output name that is a link to the source is the source: the build is
// refused, as pnut-ts refuses it, and the source is left as it was.
func TestOutputThatLinksToTheSourceIsRefused(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"ok.spin2": goodSource})
	source := filepath.Join(dir, "ok.spin2")
	if err := os.Symlink(source, filepath.Join(dir, "ok.bin")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	before := sha(t, source)
	r := testkit.Run(dir, "-q", "ok.spin2")
	if r.Code != 1 {
		t.Errorf("exit %d, want 1\n%s%s", r.Code, r.Stdout, r.Stderr)
	}
	if want := "ERROR- Output file ["; !strings.Contains(r.Stderr, want) || !strings.Contains(r.Stderr, "would overwrite the source") {
		t.Errorf("stderr %q does not refuse the output", r.Stderr)
	}
	if sha(t, source) != before {
		t.Error("the build changed the source")
	}
}

// The check of the source is by hash: a source that changes by one byte is not
// the source that was.
func TestSourceHashSeesAOneByteChange(t *testing.T) {
	dir := testkit.Dir(t, testkit.Files{"Bad.SPIN2": badCompileSource})
	source := filepath.Join(dir, "Bad.SPIN2")
	before := sha(t, source)
	if err := os.WriteFile(source, []byte(badCompileSource+" "), 0o644); err != nil {
		t.Fatal(err)
	}
	if sha(t, source) == before {
		t.Error("the hash did not change with the source")
	}
}
