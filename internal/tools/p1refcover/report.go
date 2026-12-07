package main

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// The files of a report, in the -out folder.
const (
	linesName   = "lines.tsv"
	summaryName = "summary.txt"
	stampName   = "run.stamp"
	// statsName is covercheck's record of a clean check of the report, which a
	// new report makes stale.
	statsName = "stats.txt"
)

// linesHeader is the first line of lines.tsv, naming its columns.
const linesHeader = "file\tline\tfunction\tcount\tstate\ttext"

// row is one line of the report.
type row struct {
	id    lineID
	fn    string
	count int64
	state string
	text  string
}

// buildRows keys every merged line, in file and line order. Two lines with
// one key are an error: a key must name one line.
func buildRows(m *merged, src *sources) ([]row, error) {
	ids := make([]lineID, 0, len(m.lines))
	for id := range m.lines {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b lineID) int {
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return a.line - b.line
	})
	rows := make([]row, 0, len(ids))
	seen := map[[3]string]lineID{}
	for _, id := range ids {
		lc := m.lines[id]
		fn, text, err := src.key(id, lc)
		if err != nil {
			return nil, err
		}
		k := [3]string{id.file, fn, text}
		if other, dup := seen[k]; dup {
			return nil, fmt.Errorf("%s:%d and line %d have one key (%s, %q)", id.file, id.line, other.line, fn, text)
		}
		seen[k] = id
		rows = append(rows, row{id: id, fn: fn, count: lc.count, state: lc.state(), text: text})
	}
	return rows, nil
}

// linesText is lines.tsv.
func linesText(rows []row) string {
	var b strings.Builder
	b.WriteString(linesHeader + "\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "%s\t%d\t%s\t%d\t%s\t%s\n", r.id.file, r.id.line, r.fn, r.count, r.state, r.text)
	}
	return b.String()
}

// fileTotal is one file's line counts.
type fileTotal struct {
	file                     string
	lines, executed, partial int
	spellings                int
}

// totals counts the rows by file, in file order; executed includes partial.
func totals(rows []row, m *merged) []fileTotal {
	var out []fileTotal
	for _, r := range rows {
		if len(out) == 0 || out[len(out)-1].file != r.id.file {
			out = append(out, fileTotal{file: r.id.file, spellings: len(m.spellings[r.id.file])})
		}
		t := &out[len(out)-1]
		t.lines++
		switch r.state {
		case stateExecuted:
			t.executed++
		case statePartial:
			t.executed++
			t.partial++
		}
	}
	return out
}

// result is everything a report says.
type result struct {
	rows     []row
	merged   *merged
	runs     tally
	focused  int      // focused cases run, 0 when none was
	gainless []string // focused cases that add no line
}

// summaryText is summary.txt: the totals as a whole and by file, then what
// ran.
func summaryText(res result) string {
	var b strings.Builder
	files := totals(res.rows, res.merged)
	var all fileTotal
	for _, t := range files {
		all.lines += t.lines
		all.executed += t.executed
		all.partial += t.partial
	}
	for _, t := range files {
		spelt := ""
		if t.spellings > 1 {
			spelt = fmt.Sprintf(" (%d spellings)", t.spellings)
		}
		fmt.Fprintf(&b, "%6d unexecuted %4d partial of %6d  %s%s\n", t.lines-t.executed, t.partial, t.lines, t.file, spelt)
	}
	percent := 0.0
	if all.lines > 0 {
		percent = 100 * float64(all.executed) / float64(all.lines)
	}
	fmt.Fprintf(&b, "TOTAL executed %d of %d = %.1f%%; unexecuted %d; partial %d; %d files\n",
		all.executed, all.lines, percent, all.lines-all.executed, all.partial, len(files))
	outside := 0
	for _, n := range res.merged.outside {
		outside += n
	}
	fmt.Fprintf(&b, "left out: %d lines of %d %s outside %s/\n", outside, len(res.merged.outside), plural(len(res.merged.outside), "file", "files"), strings.Join(coveredDirs, "/ and "))
	for _, f := range slices.Sorted(maps.Keys(res.merged.outside)) {
		fmt.Fprintf(&b, "  %s: %d lines\n", f, res.merged.outside[f])
	}
	fmt.Fprintf(&b, "runs: %d manifest runs, %d derived eeprom compiles\n", res.runs.runs, res.runs.derived)
	signaled := slices.Sorted(slices.Values(res.runs.signaled))
	fmt.Fprintf(&b, "runs a signal ended: %d\n", len(signaled))
	for _, s := range signaled {
		fmt.Fprintf(&b, "  %s\n", s)
	}
	if res.focused > 0 {
		fmt.Fprintf(&b, "focused cases that execute no line the rest of the corpus misses: %d of %d\n", len(res.gainless), res.focused)
		for _, c := range res.gainless {
			fmt.Fprintf(&b, "  %s\n", c)
		}
	}
	return b.String()
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// stampText records the command line, each argument quoted when it would not
// read back as one word.
func stampText(args []string) string {
	words := []string{"p1refcover"}
	for _, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\n\"'\\") {
			a = strconv.Quote(a)
		}
		words = append(words, a)
	}
	return "cmd: " + strings.Join(words, " ") + "\n"
}

// removeStale removes the files of an earlier report, so a measurement that
// fails never leaves one that looks like its own.
func removeStale(dir string) error {
	for _, name := range []string{linesName, summaryName, stampName, statsName} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// writeReport writes the report's files into dir, the stamp last, so a report
// without its stamp is one whose writing did not finish.
func writeReport(dir string, args []string, res result) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range []struct{ name, text string }{
		{linesName, linesText(res.rows)},
		{summaryName, summaryText(res)},
		{stampName, stampText(args)},
	} {
		if err := os.WriteFile(filepath.Join(dir, f.name), []byte(f.text), 0o644); err != nil {
			return err
		}
	}
	return nil
}
