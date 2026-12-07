package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// The files of a make p1-refcover report that the check reads, in its folder.
const (
	gcovLinesName = "lines.tsv"
	gcovStampName = "run.stamp"
	// gcovLinesHeader is the first line of lines.tsv, naming its columns.
	gcovLinesHeader = "file\tline\tfunction\tcount\tstate\ttext"
)

// The states the report gives a line. A partial line was executed, but every
// object that counted it reports a block on it that never ran; the check
// holds it to the review as it does an unexecuted line.
const (
	lineExecuted   = "executed"
	linePartial    = "partial"
	lineUnexecuted = "unexecuted"
)

// gcovLine is one line of OpenSpin that holds code, as the report gives it.
// Its key is {file, function, text}: text is the line's normalized source
// text, made unique within its function.
type gcovLine struct {
	file  string
	line  int
	fn    string
	count int64
	state string
	text  string
}

func (l gcovLine) key() key { return key{File: l.file, Func: l.fn, Text: l.text} }

// gcovRun is a make p1-refcover report: every line of OpenSpin's sources that
// holds code, with what the corpus's runs did to it.
type gcovRun struct {
	lines []gcovLine
}

// selectionFlags are the p1refcover flags that make its report a selection of
// the corpus, or a report of counters it did not make itself.
var selectionFlags = map[string]bool{"area": true, "case": true, "exclude": true, "run": true, "mode": true, "counters": true}

// checkGcovStamp reads the record p1refcover wrote of its command line. A
// report of a selection is not evaluable.
func checkGcovStamp(text string) error {
	cmd, ok := strings.CutPrefix(strings.TrimSpace(text), "cmd: ")
	fields := strings.Fields(cmd)
	if !ok || len(fields) == 0 || fields[0] != "p1refcover" {
		return notEvaluable("the run stamp has no 'cmd: p1refcover' line")
	}
	for _, f := range fields[1:] {
		if name, flag := testFlagName(f); flag && selectionFlags[name] {
			return notEvaluable("the run was filtered (%s); OpenSpin's coverage is judged only over the whole P1 corpus", f)
		}
	}
	return nil
}

// readGcovRun reads the report in in.gcov, and refuses one that is not
// evaluable.
func readGcovRun(in inputs) (*gcovRun, error) {
	stamp, err := os.ReadFile(filepath.Join(in.gcov, gcovStampName))
	if err != nil {
		return nil, notEvaluable("no run stamp: %v (run make p1-refcover first)", err)
	}
	if err := checkGcovStamp(string(stamp)); err != nil {
		return nil, err
	}
	name := filepath.Join(in.gcov, gcovLinesName)
	f, err := os.Open(name)
	if err != nil {
		return nil, notEvaluable("no p1-refcover report: %v", err)
	}
	defer func() { _ = f.Close() }()
	lines, err := readGcovLines(f)
	if err != nil {
		return nil, notEvaluable("%s: %v", name, err)
	}
	return &gcovRun{lines: lines}, nil
}

// readGcovLines parses lines.tsv. Every row must be complete, its state must
// agree with its count, and no two rows may name one line or have one key.
func readGcovLines(r io.Reader) ([]gcovLine, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	type place struct {
		file string
		line int
	}
	lines := map[place]int{}
	keys := map[key]int{}
	var out []gcovLine
	for n := 1; sc.Scan(); n++ {
		text := sc.Text()
		if n == 1 {
			if text != gcovLinesHeader {
				return nil, fmt.Errorf("line 1 is %q, not the header %q", text, gcovLinesHeader)
			}
			continue
		}
		f := strings.Split(text, "\t")
		if len(f) != 6 {
			return nil, fmt.Errorf("line %d has %d columns, not 6", n, len(f))
		}
		l := gcovLine{file: f[0], fn: f[2], state: f[4], text: f[5]}
		var err error
		if l.line, err = strconv.Atoi(f[1]); err != nil || l.line < 1 {
			return nil, fmt.Errorf("line %d: %q is not a line number", n, f[1])
		}
		if l.count, err = strconv.ParseInt(f[3], 10, 64); err != nil || l.count < 0 {
			return nil, fmt.Errorf("line %d: %q is not a count", n, f[3])
		}
		switch {
		case l.file == "" || l.fn == "":
			return nil, fmt.Errorf("line %d names no file or function", n)
		case l.state != lineExecuted && l.state != linePartial && l.state != lineUnexecuted:
			return nil, fmt.Errorf("line %d: state %q is not %s, %s or %s", n, l.state, lineExecuted, linePartial, lineUnexecuted)
		case (l.state == lineUnexecuted) != (l.count == 0):
			return nil, fmt.Errorf("line %d: state %s does not agree with count %d", n, l.state, l.count)
		}
		if other, dup := lines[place{l.file, l.line}]; dup {
			return nil, fmt.Errorf("lines %d and %d both give %s:%d", other, n, l.file, l.line)
		}
		lines[place{l.file, l.line}] = n
		if other, dup := keys[l.key()]; dup {
			return nil, fmt.Errorf("lines %d and %d have one key (%s, %s, %q)", other, n, l.file, l.fn, l.text)
		}
		keys[l.key()] = n
		out = append(out, l)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the report holds no line")
	}
	return out, nil
}

// executed counts the lines some run executed, partial ones included.
func (r *gcovRun) executed() int {
	n := 0
	for _, l := range r.lines {
		if l.count > 0 {
			n++
		}
	}
	return n
}

// coverage is the share of lines executed, partial ones included, as gcov
// counts a line executed.
func (r *gcovRun) coverage() string {
	return fmt.Sprintf("%.1f", 100*float64(r.executed())/float64(len(r.lines)))
}

// regions totals the lines by source folder, sorted by folder.
func (r *gcovRun) regions() []region {
	byDir := map[string]*region{}
	for _, l := range r.lines {
		dir := path.Dir(l.file)
		g := byDir[dir]
		if g == nil {
			g = &region{dir: dir}
			byDir[dir] = g
		}
		g.stmts++
		if l.count > 0 {
			g.covered++
		}
	}
	out := make([]region, 0, len(byDir))
	for _, g := range byDir {
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].dir < out[j].dir })
	return out
}

func (r *gcovRun) wording() wording {
	return wording{
		headline: fmt.Sprintf("OpenSpin coverage %s%% (%d of %d lines executed)", r.coverage(), r.executed(), len(r.lines)),
		gaps:     "unexecuted or partial lines",
		remedy:   "add a case that executes them, or classify them (-emit-unlisted, then -merge-reviewed)",
	}
}

// unexecuted returns the lines that are unexecuted or partial.
func (r *gcovRun) unexecuted() ([]unit, error) {
	var units []unit
	for _, l := range r.lines {
		if l.state != lineExecuted {
			units = append(units, unit{key: l.key(), line: l.line})
		}
	}
	return units, nil
}
