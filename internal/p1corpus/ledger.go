package p1corpus

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// LedgerName is the name of the defect ledger, the table of OpenSpin's
// defects that a no-golden marker points into. It is committed beside the
// area directories, as testdata/p1/OPENSPIN-DEFECTS.md.
const LedgerName = "OPENSPIN-DEFECTS.md"

// Ledger is the defect table of the ledger file: which entries it holds and
// which of them name at least one case in their "Legs with no golden" column.
// The ledger is the one place that set is written down; no code carries it.
type Ledger struct {
	Name    string       // the file it was read from, for messages
	entries map[int]bool // entry number -> its column names a case
}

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
	l := &Ledger{Name: name, entries: map[int]bool{}}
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
			l.entries[n] = reLedgerCase.MatchString(cells[ledgerColumns-1])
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
func (l *Ledger) NamesCase(n int) bool { return l.entries[n] }

// Check requires every no-golden marker of m to name an entry the ledger holds,
// and that entry's column to name at least one case. It reports every marker
// that does not, each prefixed with the manifest's name and the marker's line.
func (m *Manifest) Check(l *Ledger) error {
	var errs []error
	for _, c := range m.Cases {
		for _, r := range c.Runs {
			switch {
			case r.NoGolden == 0:
			case !l.Has(r.NoGolden):
				errs = append(errs, fmt.Errorf("%s:%d: case %s: run no-golden=%d: entry %d is not in %s",
					m.Name, r.Line, c.Name, r.NoGolden, r.NoGolden, filepath.Base(l.Name)))
			case !l.NamesCase(r.NoGolden):
				errs = append(errs, fmt.Errorf("%s:%d: case %s: run no-golden=%d: entry %d of %s names no case with no golden",
					m.Name, r.Line, c.Name, r.NoGolden, r.NoGolden, filepath.Base(l.Name)))
			}
		}
	}
	return errors.Join(errs...)
}

// hasNoGolden reports whether any run of m carries a no-golden marker.
func (m *Manifest) hasNoGolden() bool {
	for _, c := range m.Cases {
		for _, r := range c.Runs {
			if r.NoGolden != 0 {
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
