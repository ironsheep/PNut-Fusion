package p1corpus

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// LedgerName is the name of the defect ledger, the table of OpenSpin's
// defects that a no-golden marker and a corrects= list point into. It is
// committed beside the area directories, as testdata/p1/OPENSPIN-DEFECTS.md.
const LedgerName = "OPENSPIN-DEFECTS.md"

// Ledger is the defect table of the ledger file: which entries it holds, the
// class of each, and which of them name at least one case in their "Legs
// with no golden" column. The ledger is the one place those are written down;
// no code carries them.
type Ledger struct {
	Name    string            // the file it was read from, for messages
	entries map[int]ledgerRow // entry number -> its row
}

// ledgerRow is what the ledger's table says of one entry.
type ledgerRow struct {
	class     string // the class cell, as written
	namesCase bool   // the "Legs with no golden" cell names a case
}

// correctableClasses are the words of a class cell that make an entry one a
// run may correct: a defect, undefined or implementation-defined behaviour,
// or a defect found after the corpus was closed. ORIGINAL and exempt entries
// keep their goldens.
var correctableClasses = []string{"DEFECT", "UB", "NEW", "implementation-defined"}

// reClassWord splits a class cell into its words.
var reClassWord = regexp.MustCompile(`[A-Za-z][A-Za-z-]*`)

// A case in the column is a code span written AREA/case, such as
// `UNUSED/um_string_call`. A span without a slash (`quiet unused`) is a run,
// and a column without any span (none, or a reason) names no case.
var reLedgerCase = regexp.MustCompile("`[A-Z][A-Z0-9-]*/[^`]+`")

// ledgerColumns is the cell count of a ledger table row: the entry number, the
// defect, its class, whether it is -u only, and the legs with no golden.
const ledgerColumns = 5

// ReadLedger reads the ledger file at name. The entries are the rows of its
// tables whose first cell is a number; a row of any other shape, and a number
// that appears twice, are errors.
func ReadLedger(name string) (*Ledger, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("the defect ledger %s: %w", name, err)
	}
	l := &Ledger{Name: name, entries: map[int]ledgerRow{}}
	var errs []error
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for line := 1; sc.Scan(); line++ {
		cells, ok := tableRow(sc.Text())
		if !ok {
			continue
		}
		n, err := strconv.Atoi(cells[0])
		if err != nil {
			continue // a header, a separator or a table of another kind
		}
		switch {
		case len(cells) != ledgerColumns:
			errs = append(errs, fmt.Errorf("%s:%d: entry %d has %d cells, want %d", name, line, n, len(cells), ledgerColumns))
		case n < 1:
			errs = append(errs, fmt.Errorf("%s:%d: entry %d is not a positive number", name, line, n))
		default:
			if _, dup := l.entries[n]; dup {
				errs = append(errs, fmt.Errorf("%s:%d: entry %d appears twice", name, line, n))
			}
			l.entries[n] = ledgerRow{class: cells[2], namesCase: reLedgerCase.MatchString(cells[ledgerColumns-1])}
		}
	}
	if err := sc.Err(); err != nil {
		errs = append(errs, fmt.Errorf("%s: %w", name, err))
	}
	if len(l.entries) == 0 && len(errs) == 0 {
		errs = append(errs, fmt.Errorf("%s: no entry row found", name))
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return l, nil
}

// tableRow splits a markdown table row into its trimmed cells. It reports
// false for a line that is not a row. A cell holds no pipe.
func tableRow(line string) ([]string, bool) {
	line = strings.TrimSpace(line)
	if len(line) < 2 || line[0] != '|' || line[len(line)-1] != '|' {
		return nil, false
	}
	cells := strings.Split(line[1:len(line)-1], "|")
	for i, c := range cells {
		cells[i] = strings.TrimSpace(c)
	}
	return cells, true
}

// Has reports whether the ledger holds entry n.
func (l *Ledger) Has(n int) bool {
	_, ok := l.entries[n]
	return ok
}

// NamesCase reports whether entry n names at least one case in its "Legs with
// no golden" column.
func (l *Ledger) NamesCase(n int) bool { return l.entries[n].namesCase }

// Correctable reports whether entry n is of a class a run may correct: its
// class cell names DEFECT, UB, NEW or implementation-defined. An ORIGINAL or
// exempt entry is not.
func (l *Ledger) Correctable(n int) bool {
	row, ok := l.entries[n]
	if !ok {
		return false
	}
	for _, word := range reClassWord.FindAllString(row.class, -1) {
		if slices.Contains(correctableClasses, word) {
			return true
		}
	}
	return false
}

// Check requires every no-golden marker of m to name an entry the ledger
// holds, whose column names at least one case, and every entry of a
// corrects= list to be one the ledger holds and a run may correct
// (Correctable). A run that carries both names its no-golden entry among the
// entries it corrects. It reports every marker that does not, each prefixed
// with the manifest's name and the marker's line.
func (m *Manifest) Check(l *Ledger) error {
	var errs []error
	ledger := filepath.Base(l.Name)
	for _, c := range m.Cases {
		for _, r := range c.Runs {
			fail := func(format string, args ...any) {
				errs = append(errs, fmt.Errorf("%s:%d: case %s: %s", m.Name, r.Line, c.Name, fmt.Sprintf(format, args...)))
			}
			switch {
			case r.NoGolden == 0:
			case !l.Has(r.NoGolden):
				fail("run no-golden=%d: entry %d is not in %s", r.NoGolden, r.NoGolden, ledger)
			case !l.NamesCase(r.NoGolden):
				fail("run no-golden=%d: entry %d of %s names no case with no golden", r.NoGolden, r.NoGolden, ledger)
			}
			for _, n := range r.Corrects {
				switch {
				case !l.Has(n):
					fail("run corrects=%d: entry %d is not in %s", n, n, ledger)
				case !l.Correctable(n):
					fail("run corrects=%d: entry %d of %s is of class %q, which keeps its goldens", n, n, ledger, l.entries[n].class)
				}
			}
			if r.NoGolden != 0 && r.Corrected() && !slices.Contains(r.Corrects, r.NoGolden) {
				fail("run no-golden=%d carries corrects= without entry %d", r.NoGolden, r.NoGolden)
			}
		}
	}
	return errors.Join(errs...)
}

// needsLedger reports whether any run of m names an entry of the ledger: a
// no-golden marker or a corrects= list.
func (m *Manifest) needsLedger() bool {
	for _, c := range m.Cases {
		for _, r := range c.Runs {
			if r.NoGolden != 0 || r.Corrected() {
				return true
			}
		}
	}
	return false
}

// FindLedger returns the path of the ledger for the area directory dir: the
// file beside it, or else the repository's testdata/p1 copy, found from the
// nearest enclosing folder that holds go.mod. It returns an error naming the
// file when neither exists.
func FindLedger(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	beside := filepath.Join(filepath.Dir(abs), LedgerName)
	if isFile(beside) {
		return beside, nil
	}
	for d := filepath.Dir(abs); ; d = filepath.Dir(d) {
		if isFile(filepath.Join(d, "go.mod")) {
			if repo := filepath.Join(d, "testdata", "p1", LedgerName); isFile(repo) {
				return repo, nil
			}
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return "", fmt.Errorf("the defect ledger %s is not beside the area directory %s", LedgerName, dir)
}

func isFile(name string) bool {
	st, err := os.Stat(name)
	return err == nil && st.Mode().IsRegular()
}
