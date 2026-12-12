package regress

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
)

// The tree legs hold the object tree the compiler prints under -t (--tree) to
// the map the same build writes. The tree is the OBJECT TREE section of the
// map, so the leg compiles each case that compiles a second time, with -m and
// --tree, and requires the section in the map to be in the run's stdout byte
// for byte. For P1 the leg also holds the file names of OpenSpin's -t golden
// to the tree: each is a file name of one of its rows.

const treeHeading = "=== OBJECT TREE ===\n\n"

// treeCount is what a run's tree check found: whether it held the run's tree
// to its map, and how long the checks took.
type treeCount struct {
	held  int
	spent time.Duration
}

func (c *treeCount) add(o treeCount) {
	c.held += o.held
	c.spent += o.spent
}

// treeInOutput returns the OBJECT TREE section of text, which is a map or the
// output of a run: its heading, the blank line after it, its rows and the blank
// line that ends it.
func treeInOutput(text []byte) ([]byte, bool) {
	start := bytes.Index(text, []byte(treeHeading))
	if start < 0 {
		return nil, false
	}
	body := start + len(treeHeading)
	end := bytes.Index(text[body:], []byte("\n\n"))
	if end < 0 {
		return nil, false
	}
	return text[start : body+end+2], true
}

// treeProblems returns what the stdout of a run with -m and --tree lacks of the
// map the run wrote: the map's OBJECT TREE section, once, byte for byte.
func treeProblems(stdout, mapText []byte) []string {
	want, ok := treeInOutput(mapText)
	if !ok {
		return []string{"the map has no OBJECT TREE section"}
	}
	switch n := bytes.Count(stdout, want); {
	case n == 1:
		return nil
	case n > 1:
		return []string{fmt.Sprintf("the tree is printed %d times", n)}
	}
	got, ok := treeInOutput(stdout)
	if !ok {
		return []string{"the run printed no object tree"}
	}
	return []string{fmt.Sprintf("the printed tree is not the map's\n--- printed ---\n%s--- map ---\n%s", got, want)}
}

// treeSources returns the file names in the Source column of an object tree
// section, as the rows have them but decoded: a byte the cell writes as % and
// two hexadecimal digits is that byte. A section with a row that lacks the
// column, or with rows and no header, is an error.
func treeSources(section []byte) ([]string, error) {
	lines := strings.Split(string(section), "\n")
	header := -1
	column := 0
	for i, line := range lines {
		if cells := strings.Fields(line); slices.Contains(cells, "Source") && slices.Contains(cells, "Instance") {
			header, column = i, slices.Index(cells, "Source")
			break
		}
	}
	if header < 0 {
		if strings.Contains(string(section), "(none)") {
			return nil, nil
		}
		return nil, errors.New("the object tree has no header row")
	}
	var names []string
	// The rule follows the header, and the rows follow the rule.
	for _, line := range lines[min(header+2, len(lines)):] {
		if line == "" {
			break
		}
		cells := strings.Fields(line)
		if column >= len(cells) {
			return nil, fmt.Errorf("the object tree row %q has no Source cell", line)
		}
		name, err := url.PathUnescape(cells[column])
		if err != nil {
			name = cells[column]
		}
		names = append(names, name)
	}
	return names, nil
}

// openSpinTreeFiles returns the file names of the tree OpenSpin's -t printed:
// the top file on the first line and the file of each line after it that
// starts, after its indent, with "|-".
func openSpinTreeFiles(stdout []byte) []string {
	var names []string
	for i, line := range strings.Split(strings.TrimRight(string(stdout), "\n"), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if i == 0 {
			names = append(names, line)
			continue
		}
		if rest, ok := strings.CutPrefix(strings.TrimLeft(line, " "), "|-"); ok {
			names = append(names, rest)
		}
	}
	return names
}

// treeFilesProblems returns the file names of OpenSpin's -t output that the
// object tree in the stdout of the unified run lacks. Under removal, the run
// was given -u: OpenSpin's -t writes no image, so its tree is the whole
// program's, while the unified run writes an image with the unused objects
// taken out, and its tree must be a part of OpenSpin's; the names returned are
// then those of the unified tree that OpenSpin's lacks.
func treeFilesProblems(openSpin, unified []byte, removal bool) []string {
	section, ok := treeInOutput(unified)
	if !ok {
		return []string{"the unified run printed no object tree"}
	}
	sources, err := treeSources(section)
	if err != nil {
		return []string{err.Error()}
	}
	openSpinFiles := openSpinTreeFiles(openSpin)
	if removal {
		inOpenSpin := map[string]bool{}
		for _, name := range openSpinFiles {
			inOpenSpin[name] = true
		}
		var problems []string
		for _, name := range sources {
			if !inOpenSpin[name] {
				problems = append(problems, fmt.Sprintf("--tree has the file %q, which OpenSpin's tree does not", name))
			}
		}
		return problems
	}
	have := map[string]bool{}
	for _, name := range sources {
		have[name] = true
	}
	var problems []string
	for _, name := range openSpinFiles {
		if !have[name] {
			problems = append(problems, fmt.Sprintf("OpenSpin's tree has the file %q, which --tree does not", name))
		}
	}
	return problems
}
