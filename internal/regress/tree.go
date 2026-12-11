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
// to its map, or found a run declared to have no layout to be one, and how long
// the checks took.
type treeCount struct {
	held, noLayout int
	spent          time.Duration
}

func (c *treeCount) add(o treeCount) {
	c.held += o.held
	c.noLayout += o.noLayout
	c.spent += o.spent
}

// noLayout are the P1 cases whose compile writes an image that no layout can be
// read from, by case name, and why. OpenSpin cuts the offsets in the tables of
// an image of 64 KiB or more to 16 bits (testdata/p1/OPENSPIN-DEFECTS.md, entry
// 8), so the tables point outside the image. The compiler reads the layout from
// them: it writes no map, prints no tree, and says so. A run of one of these
// cases is held to that, and any other run to its map.
var noLayout = map[string]string{
	"dis_u16_wrap":          "an image of 64 KiB or more, distilled",
	"obj_gt64k_wrap":        "an image of 64 KiB or more",
	"big_eeprom_no_distill": "an image of 64 KiB or more, too large to distill",
}

// noLayoutProblems returns what is wrong with the stdout of a run of a case
// declared to have no layout, and the map file it wrote, when it wrote one: the
// run must have said, for the map and for the tree, that it made none, and have
// made neither.
func noLayoutProblems(stdout []byte, mapWritten bool) []string {
	var problems []string
	if mapWritten {
		problems = append(problems, "the case is declared to have no layout, but the run wrote a map")
	}
	for _, say := range []string{"WARNING: memory map not written: ", "WARNING: object tree not printed: "} {
		if !bytes.Contains(stdout, []byte(say)) {
			problems = append(problems, fmt.Sprintf("the case is declared to have no layout, but the run does not say %q", say))
		}
	}
	if _, ok := treeInOutput(stdout); ok {
		problems = append(problems, "the case is declared to have no layout, but the run printed a tree")
	}
	return problems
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
// object tree in the stdout of the unified run lacks.
func treeFilesProblems(openSpin, unified []byte) []string {
	section, ok := treeInOutput(unified)
	if !ok {
		return []string{"the unified run printed no object tree"}
	}
	sources, err := treeSources(section)
	if err != nil {
		return []string{err.Error()}
	}
	have := map[string]bool{}
	for _, name := range sources {
		have[name] = true
	}
	var problems []string
	for _, name := range openSpinTreeFiles(openSpin) {
		if !have[name] {
			problems = append(problems, fmt.Sprintf("OpenSpin's tree has the file %q, which --tree does not", name))
		}
	}
	return problems
}
