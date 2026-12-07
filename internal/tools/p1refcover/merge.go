package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
)

// gcovReport is the part of one gcov -j report this tool reads: the folder the
// object was compiled in, and every source file the object holds code from.
type gcovReport struct {
	CWD   string       `json:"current_working_directory"`
	Files []gcovSource `json:"files"`
}

// gcovSource is one source file of a report, named as the compiler was given
// it: relative to the report's CWD, or absolute.
type gcovSource struct {
	File      string         `json:"file"`
	Lines     []gcovLine     `json:"lines"`
	Functions []gcovFunction `json:"functions"`
}

// gcovLine is one line holding code of one function. A line of several
// functions, such as the variants of a constructor, appears once for each.
type gcovLine struct {
	Number          int    `json:"line_number"`
	Count           int64  `json:"count"`
	UnexecutedBlock bool   `json:"unexecuted_block"`
	Function        string `json:"function_name"` // the function's mangled name
}

type gcovFunction struct {
	Name      string `json:"name"` // mangled
	Demangled string `json:"demangled_name"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

// readReport decodes one gzip-compressed gcov -j report.
func readReport(r io.Reader) (gcovReport, error) {
	zr, err := gzip.NewReader(r)
	if err != nil {
		return gcovReport{}, err
	}
	var rep gcovReport
	if err := json.NewDecoder(zr).Decode(&rep); err != nil {
		return gcovReport{}, err
	}
	if rep.CWD == "" {
		return gcovReport{}, fmt.Errorf("the report names no current_working_directory")
	}
	return rep, zr.Close()
}

// coveredDirs are the folders of the OpenSpin source tree the report covers.
var coveredDirs = []string{"PropellerCompiler", "SpinSource"}

// sourceTree is the OpenSpin source tree a coverage build compiled.
type sourceTree struct {
	root  string   // absolute
	roots []string // root, and root with its symbolic links resolved when that differs
}

func newSourceTree(root string) (sourceTree, error) {
	t := sourceTree{root: root, roots: []string{root}}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return t, err
	}
	if resolved != root {
		t.roots = append(t.roots, resolved)
	}
	return t, nil
}

// name returns the slash path, relative to the tree, of the source file gcov
// calls name in an object compiled in cwd, and whether it lies in one of the
// covered folders. The name is resolved against cwd and cleaned first, so
// "CompileSpin.h" compiled in PropellerCompiler and
// "SpinSource/../PropellerCompiler/CompileSpin.h" compiled at the root are
// one file.
func (t sourceTree) name(cwd, name string) (string, bool) {
	abs := name
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(cwd, abs)
	}
	abs = filepath.Clean(abs)
	for _, root := range t.roots {
		rel, err := filepath.Rel(root, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		rel = filepath.ToSlash(rel)
		for _, d := range coveredDirs {
			if strings.HasPrefix(rel, d+"/") {
				return rel, true
			}
		}
		return rel, false
	}
	return abs, false
}

// lineID is one line of one source file of the tree.
type lineID struct {
	file string // slash path relative to the tree
	line int
}

// function is a function that holds a line.
type function struct {
	name       string // demangled
	start, end int    // its first and last line
}

// lineCount is one line, merged over every report and function that holds it.
type lineCount struct {
	count int64
	// partial holds while every entry that counted the line flags a block on
	// it that never ran; it means nothing until counted.
	partial bool
	counted bool
	funcs   []function
}

// merged is the reports of a set of counters, merged by source line.
type merged struct {
	lines map[lineID]*lineCount
	// spellings are the names gcov gave each covered file.
	spellings map[string]map[string]bool
	// outside counts, by file, the lines of files outside the covered folders,
	// which are left out: the C++ library's headers.
	outside map[string]int
}

func newMerged() *merged {
	return &merged{lines: map[lineID]*lineCount{}, spellings: map[string]map[string]bool{}, outside: map[string]int{}}
}

// add merges one report. A line's counts are summed over every entry for it,
// whichever object or function the entry belongs to.
func (m *merged) add(rep gcovReport, t sourceTree) {
	for _, src := range rep.Files {
		file, covered := t.name(rep.CWD, src.File)
		if !covered {
			m.outside[file] += len(src.Lines)
			continue
		}
		if m.spellings[file] == nil {
			m.spellings[file] = map[string]bool{}
		}
		m.spellings[file][src.File] = true
		byName := make(map[string]gcovFunction, len(src.Functions))
		for _, f := range src.Functions {
			byName[f.Name] = f
		}
		for _, l := range src.Lines {
			id := lineID{file, l.Number}
			lc := m.lines[id]
			if lc == nil {
				lc = &lineCount{}
				m.lines[id] = lc
			}
			lc.count += l.Count
			if l.Count > 0 {
				lc.partial = l.UnexecutedBlock && (lc.partial || !lc.counted)
				lc.counted = true
			}
			for _, f := range functionsOf(l, byName, src.Functions) {
				if !slices.Contains(lc.funcs, f) {
					lc.funcs = append(lc.funcs, f)
				}
			}
		}
	}
}

// functionsOf returns the function a line entry names, or, for an entry that
// names none gcov reports, every function whose lines enclose it.
func functionsOf(l gcovLine, byName map[string]gcovFunction, all []gcovFunction) []function {
	if f, ok := byName[l.Function]; ok && l.Function != "" {
		return []function{{f.Demangled, f.StartLine, f.EndLine}}
	}
	var out []function
	for _, f := range all {
		if f.StartLine <= l.Number && l.Number <= f.EndLine {
			out = append(out, function{f.Demangled, f.StartLine, f.EndLine})
		}
	}
	return out
}

// executed returns the lines some run executed.
func (m *merged) executed() map[lineID]bool {
	out := map[lineID]bool{}
	for id, lc := range m.lines {
		if lc.count > 0 {
			out[id] = true
		}
	}
	return out
}

// The states of a line in the report.
const (
	stateExecuted   = "executed"   // every block on it ran
	statePartial    = "partial"    // it ran, but a block on it never did
	stateUnexecuted = "unexecuted" // it never ran
)

func (lc *lineCount) state() string {
	switch {
	case lc.count == 0:
		return stateUnexecuted
	case lc.partial:
		return statePartial
	}
	return stateExecuted
}

// enclosing is the function a line is keyed under: of the functions that hold
// it, the one with the fewest lines, then the first by name; ok is false for a
// line no function holds.
func (lc *lineCount) enclosing() (f function, ok bool) {
	if len(lc.funcs) == 0 {
		return function{}, false
	}
	best := lc.funcs[0]
	for _, c := range lc.funcs[1:] {
		if c.end-c.start < best.end-best.start || c.end-c.start == best.end-best.start && c.name < best.name {
			best = c
		}
	}
	return best, true
}
