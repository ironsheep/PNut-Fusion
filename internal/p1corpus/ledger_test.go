package p1corpus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

func TestLedgerCorrectableClasses(t *testing.T) {
	l, err := ReadLedger(writeLedger(t, goodLedger+
		"| 5 | five | DEFECT, UB (formal) | | |\n| 6 | six | DEFECT (implementation-defined) | | |\n"+
		"| 7 | seven | ORIGINAL | | |\n| 8 | eight | exempt: out-of-bounds, goldens kept | | |\n| 9 | nine | NEW | | |\n"))
	if err != nil {
		t.Fatal(err)
	}
	for n, want := range map[int]bool{1: true, 2: true, 3: true, 4: false, 5: true, 6: true, 7: false, 8: false, 9: true, 10: false} {
		if got := l.Correctable(n); got != want {
			t.Errorf("entry %d Correctable = %v, want %v", n, got, want)
		}
	}
}

func TestManifestCheckCorrects(t *testing.T) {
	l, err := ReadLedger(writeLedger(t, goodLedger))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		attrs string
		want  string // "" is a pass
	}{
		{"corrects=1", ""},
		{"corrects=2,3", ""},
		{"no-golden=3 corrects=3", ""},
		{"no-golden=3 corrects=1,3", ""},
		{"corrects=4", `run corrects=4: entry 4 of OPENSPIN-DEFECTS.md is of class "exempt", which keeps its goldens`},
		{"corrects=9", "run corrects=9: entry 9 is not in OPENSPIN-DEFECTS.md"},
		{"no-golden=3 corrects=1", "run no-golden=3 carries corrects= without entry 3"},
	} {
		text := "case a\n\tfile top.spin\n\trun " + tc.attrs + " top.spin\n"
		m, err := Parse("AREA-tests/MANIFEST", strings.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		err = m.Check(l)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", tc.attrs, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: error %v does not hold %q", tc.attrs, err, tc.want)
		case tc.want != "" && !strings.Contains(err.Error(), "AREA-tests/MANIFEST:3: case a:"):
			t.Errorf("%s: error %v does not name the manifest line", tc.attrs, err)
		}
	}
}

// TestManifestCheckAcceptsReferenceOnlyLegs holds that a run that only a
// reference compiler is sent, an OpenSpin -u run, is checked against the ledger
// as any other: its no-golden marker and its corrects= list are accepted when
// the entries are the ledger's.
func TestManifestCheckAcceptsReferenceOnlyLegs(t *testing.T) {
	l, err := ReadLedger(writeLedger(t, goodLedger))
	if err != nil {
		t.Fatal(err)
	}
	for _, attrs := range []string{"corrects=1", "no-golden=3 corrects=3", "no-golden=1 corrects=1,3"} {
		m, err := Parse("AREA-tests/MANIFEST", strings.NewReader("case a\n\tfile top.spin\n\trun "+attrs+" top.spin quiet unused\n"))
		if err != nil {
			t.Fatal(err)
		}
		if !m.Cases[0].Runs[0].Has(Unused) {
			t.Fatalf("%s: the run is not a -u run", attrs)
		}
		if err := m.Check(l); err != nil {
			t.Errorf("%s: a -u run is refused: %v", attrs, err)
		}
	}
}

// dcrCaseLine is how an entry's section names the cases of the DCR corpus that
// cover its program: the words "DCR case:" and then each case in backquotes,
// to the end of the line.
var dcrCaseLine = regexp.MustCompile("(?m)DCR case: ([^\n]*)$")

// dcrCasesNamed returns the DCR cases the section's "DCR case:" line names, and
// whether it has such a line.
func dcrCasesNamed(section string) (names []string, ok bool) {
	m := dcrCaseLine.FindStringSubmatch(section)
	if m == nil {
		return nil, false
	}
	for _, c := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(m[1], -1) {
		names = append(names, c[1])
	}
	return names, true
}

// dcrCaseProblems says what is wrong with the DCR cases a section names: it names
// none, or one that cases lacks.
func dcrCaseProblems(section string, cases map[string]bool) []string {
	names, ok := dcrCasesNamed(section)
	if !ok || len(names) == 0 {
		return []string{"names no DCR case"}
	}
	var problems []string
	for _, name := range names {
		if !cases[name] {
			problems = append(problems, fmt.Sprintf("names the DCR case %s, which the corpus lacks", name))
		}
	}
	return problems
}

// TestLedgerNamesDCRCases: an entry that names a DCR case the corpus lacks, or
// none, is refused.
func TestLedgerNamesDCRCases(t *testing.T) {
	cases := map[string]bool{"one": true, "two": true}
	for _, tc := range []struct {
		name, section, want string
	}{
		{"a case there", "x. DCR case: `one`.\n", ""},
		{"two cases there", "x. DCR case: `one`, `two`.\n", ""},
		{"a case missing", "x. DCR case: `one`, `three`.\n", "which the corpus lacks"},
		{"a placeholder", "x. DCR case: (named with the DCR corpus).\n", "names no DCR case"},
		{"no line", "no case here\n", "names no DCR case"},
	} {
		problems := dcrCaseProblems(tc.section, cases)
		switch {
		case tc.want == "" && len(problems) != 0:
			t.Errorf("%s: %q", tc.name, problems)
		case tc.want != "" && (len(problems) != 1 || !strings.Contains(problems[0], tc.want)):
			t.Errorf("%s: %q, want one with %q", tc.name, problems, tc.want)
		}
	}
}

// TestCommittedLedgerSaysThatUnusedIsNotOpenSpins holds the entries of OpenSpin's
// defects in its -u to say that PNut-Fusion's -u is no longer its algorithm, and
// to name the DCR cases of the corpus that cover the same program.
func TestCommittedLedgerSaysThatUnusedIsNotOpenSpins(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(corpusRoot, LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	dcr, err := ReadFile(filepath.Join(corpusRoot, "..", "dcr", "p1", ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{}
	for _, c := range dcr.Cases {
		cases[c.Name] = true
	}
	for _, n := range []int{1, 3, 4, 5, 6, 7, 38, 44} {
		start := strings.Index(text, fmt.Sprintf("\n## %d. ", n))
		if start < 0 {
			t.Errorf("entry %d has no section", n)
			continue
		}
		section := text[start+1:]
		if end := strings.Index(section, "\n## "); end >= 0 {
			section = section[:end]
		}
		if !strings.Contains(section, "-u` is no longer OpenSpin's algorithm") {
			t.Errorf("entry %d does not say that PNut-Fusion's -u is no longer OpenSpin's algorithm", n)
		}
		for _, problem := range dcrCaseProblems(section, cases) {
			t.Errorf("entry %d %s", n, problem)
		}
	}
}

// TestCommittedLedger holds the committed ledger to what the markers rely on:
// every entry 1-55 is a row, entries 48-55 (the differences from Parallax's
// compiler) may be corrected, the entries that say none name no case, and the
// entries the corpus's markers use (the 29 and 39 of the preprocessor and
// encoding legs among them) each name one.
func TestCommittedLedger(t *testing.T) {
	l, err := ReadLedger(filepath.Join(corpusRoot, LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	const last = 55
	for n := 1; n <= last; n++ {
		if !l.Has(n) {
			t.Errorf("entry %d is not in the committed ledger", n)
		}
	}
	if l.Has(last + 1) {
		t.Errorf("the committed ledger holds an entry %d", last+1)
	}
	for n := 48; n <= last; n++ {
		if !l.Correctable(n) {
			t.Errorf("entry %d is of a class no run may correct", n)
		}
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
