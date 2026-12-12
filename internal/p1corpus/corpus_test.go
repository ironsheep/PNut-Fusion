package p1corpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// corpusRoot is the P1 corpus, relative to this package's folder.
const corpusRoot = "../../testdata/p1"

// areaDirs returns the area directories of the corpus: every directory that
// holds a manifest, the focused areas and the programs alike. A corpus
// without one fails the test, so the checks below never pass over nothing.
func areaDirs(t *testing.T) []string {
	t.Helper()
	manifests, err := filepath.Glob(filepath.Join(corpusRoot, "*", ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifests) == 0 {
		t.Fatalf("no area directory under %s", corpusRoot)
	}
	dirs := make([]string, len(manifests))
	for i, m := range manifests {
		dirs[i] = filepath.Dir(m)
	}
	return dirs
}

// TestAreaManifests holds every area directory of the corpus to its
// manifest: the manifest parses, every case folder has an entry and every
// entry a folder, every named input is present, nothing unnamed is, and every
// no-golden marker names an entry of the committed ledger whose column names a
// case.
func TestAreaManifests(t *testing.T) {
	for _, dir := range areaDirs(t) {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			m, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			noGolden := 0
			for _, c := range m.Cases {
				for _, r := range c.Runs {
					if r.NoGolden != 0 {
						noGolden++
					}
				}
			}
			t.Logf("%s: %d cases, %d runs, %d no-golden legs", filepath.Base(dir), len(m.Cases), m.RunCount(), noGolden)
		})
	}
}

// stageArea copies the committed area directory name into a fresh temporary
// folder of the same name, with the committed ledger beside it, and returns
// the copy.
func stageArea(t *testing.T, name string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), name)
	if err := os.CopyFS(dst, os.DirFS(filepath.Join(corpusRoot, name))); err != nil {
		t.Fatal(err)
	}
	ledger, err := os.ReadFile(filepath.Join(corpusRoot, LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dst), LedgerName), ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	return dst
}

// TestCommittedAreaMutations runs the manifest check over scratch copies of a
// committed area, each with one defect, and requires it to name the defect.
func TestCommittedAreaMutations(t *testing.T) {
	const area = "UNUSED-tests"
	if _, err := Load(stageArea(t, area)); err != nil {
		t.Fatalf("the unchanged copy fails: %v", err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(t *testing.T, dir string)
		want   string
	}{
		{"case folder without an entry", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"stray_case/top.spin": "PUB main\n"})
		}, "UNUSED-tests/stray_case: folder has no manifest entry"},
		{"raw run with a host path", func(t *testing.T, dir string) {
			appendManifest(t, dir, "\trun raw: -q -o/tmp/claude-1000/s/585839125915/scratchpad/fc-out.bin top.spin\n")
		}, "a host path"},
		{"stray output left in a case", func(t *testing.T, dir string) {
			writeTree(t, dir, map[string]string{"um_name_lead/top.binary": "\x00"})
		}, "UNUSED-tests/um_name_lead/top.binary: file is not named by the manifest"},
		{"named input missing", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(dir, "cognew_order_fail", "jobj.spin"))
		}, "UNUSED-tests/cognew_order_fail/jobj.spin: named file is missing"},
		{"ledger entry whose column names no case: exempt entry", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "no-golden=6 ", "no-golden=41 ")
		}, "entry 41 of OPENSPIN-DEFECTS.md names no case with no golden"},
		{"ledger entry whose column names no case: no corpus case", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "no-golden=6 ", "no-golden=37 ")
		}, "entry 37 of OPENSPIN-DEFECTS.md names no case with no golden"},
		{"ledger entry the ledger lacks", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "no-golden=6 ", "no-golden=999 ")
		}, "entry 999 is not in OPENSPIN-DEFECTS.md"},
		{"a correction of an ORIGINAL entry", func(t *testing.T, dir string) {
			rewriteManifest(t, dir, "no-golden=6 corrects=6 ", "corrects=42 ")
		}, "entry 42 of OPENSPIN-DEFECTS.md is of class \"ORIGINAL\", which keeps its goldens"},
		{"ledger removed", func(t *testing.T, dir string) {
			removeAll(t, filepath.Join(filepath.Dir(dir), LedgerName))
		}, LedgerName},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := stageArea(t, area)
			tc.mutate(t, dir)
			_, err := Load(dir)
			if err == nil {
				t.Fatal("Load accepted the mutated copy")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not hold %q", err, tc.want)
			}
		})
	}
}

// appendManifest adds text at the end of dir's manifest, inside its last entry.
func appendManifest(t *testing.T, dir, text string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(dir, ManifestName), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
