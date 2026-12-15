package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The pointers are built from pieces so that this file, which the scan leaves
// out, is also not a hit for the repository sweeps that look for them.
const (
	planningPath = "plan" + "ning/plans/PLAN.md"
	claudePath   = ".cla" + "ude/skills.md"
)

func TestCheckPointersFlagsEachShape(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		want       int // pointer findings
		quote      string
	}{
		{"planning path", "See " + planningPath + " for why.", 1, "plan" + "ning/"},
		{"claude path", "Read " + claudePath + ".", 1, ".cla" + "ude/"},
		{"agent file", "The rules are in CLAUDE" + ".md.", 1, "CLAUDE" + ".md"},
		{"studies path", "from studies/dead-code.md", 1, "studies/"},
		{"working record", "see openspin-R" + "4-compile-passes.md", 1, "openspin-R4"},
		{"punch list file", "a PUNCH-" + "LIST item", 1, "PUNCH-" + "LIST"},
		{"quirk id", "OpenSpin's acceptance is quirk Q" + "2, kept", 1, "quirk Q2"},
		{"unknown id", "provisional on U" + "1", 1, "provisional on U1"},
		{"unknown ids in parentheses", "settled by the Propeller Tool (U" + "1, U8)", 1, "(U1, U8)"},
		{"research id", "the pin (R8 D" + "6)", 1, "(R8 D6)"},
		{"task id", "task «" + "#42", 1, "«#42"},
		{"sprint name", "the P1-CORP" + "US sprint", 1, "P1-CORPUS"},
		{"punch list", "an item on the punch " + "list", 1, "punch list"},
		{"inputs folder with no source", "put it in ref-" + "inputs/x", 1, "ref-inputs"},
		{"the maintainer's folder", "put it in REF-NO-" + "COMMIT/x", 1, "REF-NO-COMMIT"},
		{"the maintainer's folder beside a URL", "https://example.org/x\nput it in REF-NO-" + "COMMIT/x", 1, "REF-NO-COMMIT"},
		// What spells like a pointer and is not one.
		{"inputs folder beside a URL", "https://example.org/x\nput it in ref-" + "inputs/x", 0, ""},
		{"inputs folder beside BUILD-RUN", "see BUILD-RUN.md\nref-" + "inputs/x", 0, ""},
		{"a longer name", "the pref-" + "inputs list", 0, ""},
		{"a Spin identifier", "  U1 = GO000a\n  R64 = o64.K\n  R2 = o64.GO000", 0, ""},
		{"a file named like an id", "the corpus file U1.spin", 0, ""},
		{"an author", "Jeff Ledger", 0, ""},
		{"a tracked document", "see ERRATA.md and testdata/p1/OPENSPIN-" + "DEFECTS.md", 0, ""},
		{"a build output", "dist/p1-spinc/p1-spinc-disagreements.txt", 0, ""},
		{"a longer folder name", "the replan" + "ning/ folder is not it", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := checkPointers("x.md", tc.text)
			if len(got) != tc.want {
				t.Fatalf("%d findings, want %d: %+v", len(got), tc.want, got)
			}
			if tc.want != 1 {
				return
			}
			before, _, found := strings.Cut(tc.text, tc.quote)
			if !found {
				t.Fatalf("the case's quote %q is not in its text", tc.quote)
			}
			if got[0].Class != classPointer || got[0].Quote != tc.quote || got[0].Line != strings.Count(before, "\n")+1 {
				t.Errorf("finding %+v, want class %s, quote %q on its line", got[0], classPointer, tc.quote)
			}
		})
	}
}

func TestRefInputsSourceHasALimitedReach(t *testing.T) {
	far := "https://example.org/x\n" + strings.Repeat("filler\n", refSourceReach) + "ref-" + "inputs/x"
	if got := checkPointers("x.md", far); len(got) != 1 {
		t.Errorf("a URL %d lines away excused the mention: %+v", refSourceReach+1, got)
	}
	near := "https://example.org/x\n" + strings.Repeat("filler\n", refSourceReach-1) + "ref-" + "inputs/x"
	if got := checkPointers("x.md", near); len(got) != 0 {
		t.Errorf("a URL %d lines away did not excuse the mention: %+v", refSourceReach, got)
	}
}

func TestPointerScanSkipsWhatItMust(t *testing.T) {
	for _, tc := range []struct {
		path    string
		scanned bool
	}{
		{"README.md", true},
		{"Makefile", true},
		{"internal/regress/p1_test.go", true},
		{"testdata/p1/OPENSPIN-DEFECTS.md", true},
		{"testdata/p1/MANIFEST", true},
		{"testdata/p1/CON-tests/x/top.binary.GOLD", false},
		{"testdata/p1/CON-tests/x/top.spin", false},
		{"testdata/p2/OBJ/x/top.spin2", false},
		{"internal/tools/docaudit/main.go", false},
		{"internal/tools/docaudit/pointer_test.go", false},
		{".gitignore", false},
		{"internal/regress/testdata/p1/UNUSED-tests/top.spin", true}, // a fixture's source is no corpus case source
	} {
		if got := pointerScanned(tc.path); got != tc.scanned {
			t.Errorf("pointerScanned(%q) = %v, want %v", tc.path, got, tc.scanned)
		}
	}
}

func TestPointerScanReadsTextOnly(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"a.md":       "see " + planningPath + "\n",
		"bin.dat":    "\x00\x01 " + planningPath,
		"latin1.txt": "caf\xe9 " + planningPath,
		"clean.go":   "package x\n",
	}
	var listed []string
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		listed = append(listed, name)
	}
	listed = append(listed, "deleted.md")
	got, read, err := scanPointers(root, listed)
	if err != nil {
		t.Fatal(err)
	}
	if read != 2 {
		t.Errorf("read %d text files, want 2", read)
	}
	if len(got) != 1 || got[0].Doc != "a.md" || got[0].Line != 1 {
		t.Errorf("findings %+v, want one in a.md line 1", got)
	}
}

// TestSeededPointerIsReportedAndStrictExitsOne plants a pointer in a tracked
// file: the report names it, an advisory run still exits 0, and -strict exits 1.
// An untouched copy is clean under -strict, so the failure is the pointer's.
func TestSeededPointerIsReportedAndStrictExitsOne(t *testing.T) {
	clean := seeded(t, nil)
	clean.Strict = true
	if code, out, errw := runAudit(clean); code != 0 || len(findingsOf(out, classPointer, "")) != 0 {
		t.Fatalf("the untouched copy is not clean under -strict (exit %d): %s\n%s", code, errw, out)
	}

	cfg := seeded(t, map[string]func(string) string{"README.md": appendTo("The reasons are in " + planningPath + ".")})
	out := mustRun(t, cfg)
	got := findingsOf(out, classPointer, "plan"+"ning/")
	if len(got) != 1 || !strings.Contains(got[0], "README.md:") || !strings.Contains(got[0], "git-ignored working tree") {
		t.Errorf("want one POINTER in README.md naming the path; got %q\n%s", got, out)
	}
	if !strings.Contains(out, "1 POINTER") {
		t.Errorf("the summary does not count the pointer:\n%s", out)
	}

	cfg.Strict = true
	code, _, errw := runAudit(cfg)
	if code != 1 || !strings.Contains(errw, "findings under -strict") {
		t.Errorf("-strict exited %d with %q; want 1 and the findings message", code, errw)
	}
}

// TestRepositoryCarriesNoPointer runs the scan over the real tree.
func TestRepositoryCarriesNoPointer(t *testing.T) {
	out := mustRun(t, realConfig())
	if got := findingsOf(out, classPointer, ""); len(got) != 0 {
		t.Errorf("the repository holds pointers:\n%s", strings.Join(got, "\n"))
	}
	if !strings.Contains(out, "text files scanned for pointers") {
		t.Errorf("the report does not say the scan ran:\n%s", out)
	}
}
