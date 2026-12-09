package p1corpus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goodLedger = `# a ledger

| # | Defect (short) | Class | ` + "`-u`" + `-only | Legs with no golden |
|---|---|---|---|---|
| 1 | one | DEFECT | | ` + "`UNUSED/a`, `UNUSED/b`" + ` |
| 2 | two | DEFECT | yes | none: no portable case |
| 3 | three | UB | | ` + "`PROGRAMS/p` (top.spin, `quiet unused`)" + ` |
| 4 | four | exempt | | |

Prose is ignored.

| D | Defect | Reproduced | Control | Corrected |
|---|---|---|---|---|
| D2 | a sub-defect table of one entry | x | y | z |
`

func writeLedger(t *testing.T, text string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), LedgerName)
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestReadLedgerKnowsWhichEntriesNameACase(t *testing.T) {
	l, err := ReadLedger(writeLedger(t, goodLedger))
	if err != nil {
		t.Fatal(err)
	}
	for n, wantCase := range map[int]bool{1: true, 2: false, 3: true, 4: false} {
		if !l.Has(n) {
			t.Errorf("entry %d is missing", n)
		}
		if got := l.NamesCase(n); got != wantCase {
			t.Errorf("entry %d NamesCase = %v, want %v", n, got, wantCase)
		}
	}
	if l.Has(5) || l.NamesCase(5) {
		t.Error("entry 5 is not in the ledger")
	}
}

func TestReadLedgerRejects(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
	}{
		{"entry twice", goodLedger + "| 2 | again | DEFECT | | `X/y` |\n", "entry 2 appears twice"},
		{"short row", goodLedger + "| 7 | seven | DEFECT |\n", "entry 7 has 3 cells, want 5"},
		{"no entry at all", "# only prose\n", "no entry row found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ReadLedger(writeLedger(t, tc.text))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v does not hold %q", err, tc.want)
			}
		})
	}
	t.Run("file missing", func(t *testing.T) {
		_, err := ReadLedger(filepath.Join(t.TempDir(), LedgerName))
		if err == nil || !strings.Contains(err.Error(), LedgerName) {
			t.Errorf("error %v does not name %s", err, LedgerName)
		}
	})
}

func TestManifestCheckAgainstALedger(t *testing.T) {
	l, err := ReadLedger(writeLedger(t, goodLedger))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		entry int
		want  string // "" is a pass
	}{
		{1, ""},
		{3, ""},
		{2, "entry 2 of OPENSPIN-DEFECTS.md names no case with no golden"},
		{4, "entry 4 of OPENSPIN-DEFECTS.md names no case with no golden"},
		{5, "entry 5 is not in OPENSPIN-DEFECTS.md"},
	} {
		text := "case a\n\tfile top.spin\n\trun no-golden=" + string(rune('0'+tc.entry)) + " top.spin\n"
		m, err := Parse("AREA-tests/MANIFEST", strings.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		err = m.Check(l)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("entry %d: %v", tc.entry, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("entry %d: error %v does not hold %q", tc.entry, err, tc.want)
		case tc.want != "" && !strings.Contains(err.Error(), "AREA-tests/MANIFEST:3: case a:"):
			t.Errorf("entry %d: error %v does not name the manifest line", tc.entry, err)
		}
	}
}

// TestCommittedLedger holds the committed ledger to what the markers rely on:
// every entry 1-46 is a row, the entries that say none name no case, and the
// entries the corpus's markers use (the 29 and 39 of the preprocessor and
// encoding legs among them) each name one.
func TestCommittedLedger(t *testing.T) {
	l, err := ReadLedger(filepath.Join(corpusRoot, LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 46; n++ {
		if !l.Has(n) {
			t.Errorf("entry %d is not in the committed ledger", n)
		}
	}
	if l.Has(47) {
		t.Error("the committed ledger holds an entry 47")
	}
	for _, n := range []int{37, 41} {
		if l.NamesCase(n) {
			t.Errorf("entry %d says none, yet its column names a case", n)
		}
	}
	used := map[int]int{}
	for _, dir := range areaDirs(t) {
		m, err := ReadFile(filepath.Join(dir, ManifestName))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Cases {
			for _, r := range c.Runs {
				if r.NoGolden != 0 {
					used[r.NoGolden]++
				}
			}
		}
	}
	for n, count := range used {
		if !l.NamesCase(n) {
			t.Errorf("%d markers name entry %d, whose column names no case", count, n)
		}
	}
	for _, n := range []int{29, 39} {
		if used[n] == 0 {
			t.Errorf("no marker of the corpus names entry %d", n)
		}
	}
}
