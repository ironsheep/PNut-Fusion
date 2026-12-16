package p1run

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// removalHeader opens the removal block a compile with unused method
// elimination prints when it is not quiet. Only OpenSpin prints it: the block is
// read from a run of a reference compiler and from a capture of one, and
// PNut-Fusion's -u reports in its own words.
const removalHeader = "Unused Method Elimination:"

// removalClose is the line that closes the removal block: 26 dashes. The
// lists form also prints a 15-dash line before its three counts, which is not
// the close.
var removalClose = strings.Repeat("-", 26)

// ErrNoRemovalBlock reports stdout that holds no removal block, as a compile
// that fails, or one without unused method elimination, prints.
var ErrNoRemovalBlock = errors.New("stdout holds no removal block")

// ErrMalformedRemovalBlock reports a removal block that does not follow the
// grammar OpenSpin prints it in (see RemovalBlock).
var ErrMalformedRemovalBlock = errors.New("the removal block is malformed")

// malformedError is an error that is ErrMalformedRemovalBlock and says why.
type malformedError string

func (e malformedError) Error() string { return string(e) }

func (e malformedError) Is(target error) bool { return target == ErrMalformedRemovalBlock }

// RemovalBlock returns the removal block in stdout, line endings kept: the
// line "Unused Method Elimination:" through the first line of 26 dashes
// after it (PropellerCompiler/CompileSpin.cpp:682-719). Between them stand
// either "Nothing removed.", or the counts "N methods removed", "N objects
// removed" and "N bytes saved" (three lines, in that order), which with -v
// follow the removed objects ("Unused Objects:" and a name per line) and
// methods ("Unused Methods:" likewise), if any, and a 15-dash line; then
// the lists hold as many names as the counts say. The banner, "Done." before
// the block, and the "Program size" line and -v listing after it are not part
// of it.
//
// It returns ErrNoRemovalBlock when stdout has no header line, and an error
// when the header has no closing line or the block between them does not
// follow that grammar (ErrMalformedRemovalBlock, naming the line), so a block
// is never returned in part.
func RemovalBlock(stdout []byte) ([]byte, error) {
	var block []byte
	open := false
	for _, line := range bytes.SplitAfter(stdout, []byte("\n")) {
		text := removalLine(line)
		if !open {
			if text != removalHeader {
				continue
			}
			open = true
		}
		block = append(block, line...)
		if text == removalClose {
			if err := checkRemovalBlock(block); err != nil {
				return nil, err
			}
			return block, nil
		}
	}
	if !open {
		return nil, ErrNoRemovalBlock
	}
	return nil, malformedError(fmt.Sprintf("the removal block has no closing line of %d dashes", len(removalClose)))
}

// removalLine is line without its line ending.
func removalLine(line []byte) string {
	return string(bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r")))
}

const (
	removalObjects = "Unused Objects:"
	removalMethods = "Unused Methods:"
)

// removalListEnd is the 15-dash line that ends the lists.
var removalListEnd = strings.Repeat("-", 15)

// removalCount is a count line: its number, in a field of at least five, and
// the unit the line names.
var removalCount = regexp.MustCompile(`^ *(\d+) (methods removed|objects removed|bytes saved)$`)

// checkRemovalBlock holds block, from its header through its closing line, to
// the grammar RemovalBlock states.
func checkRemovalBlock(block []byte) error {
	lines := strings.Split(strings.TrimSuffix(string(block), "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	at := 1 // lines[0] is the header
	bad := func(format string, args ...any) error {
		return malformedError(fmt.Sprintf("%s: line %d of the block (%q): %s", ErrMalformedRemovalBlock, at+1, lines[min(at, len(lines)-1)], fmt.Sprintf(format, args...)))
	}
	if at < len(lines)-1 && lines[at] == "Nothing removed." {
		at++
		if at != len(lines)-1 {
			return bad("only the closing line may follow \"Nothing removed.\"")
		}
		return nil
	}
	// readList reads the names under header, if the line at at is header, up to
	// but not including the line stop; it returns how many it read.
	readList := func(header string, stop ...string) (int, bool, error) {
		if lines[at] != header {
			return 0, false, nil
		}
		at++
		n := 0
		for at < len(lines)-1 && !slices.Contains(stop, lines[at]) {
			if lines[at] == "" || removalCount.MatchString(lines[at]) || lines[at] == removalClose ||
				lines[at] == removalObjects || lines[at] == removalMethods {
				return 0, true, bad("not a name in the %q list", header)
			}
			n++
			at++
		}
		if n == 0 {
			return 0, true, bad("the %q list is empty", header)
		}
		return n, true, nil
	}
	objects, hasObjects, err := readList(removalObjects, removalMethods, removalListEnd)
	if err != nil {
		return err
	}
	methods, hasMethods, err := readList(removalMethods, removalListEnd)
	if err != nil {
		return err
	}
	lists := hasObjects || hasMethods
	if lists {
		if lines[at] != removalListEnd {
			return bad("the lists must end in a line of 15 dashes")
		}
		at++
	}
	want := [3]string{"methods removed", "objects removed", "bytes saved"}
	var counts [3]int
	for i, unit := range want {
		if at >= len(lines)-1 {
			return bad("the %q count line is missing", unit)
		}
		m := removalCount.FindStringSubmatch(lines[at])
		if m == nil || m[2] != unit {
			return bad("want the %q count line", unit)
		}
		counts[i], _ = strconv.Atoi(m[1])
		at++
	}
	if at != len(lines)-1 {
		return bad("only the closing line may follow the counts")
	}
	if lists && (counts[0] != methods || counts[1] != objects) {
		return bad("the counts say %d methods and %d objects removed, the lists hold %d and %d", counts[0], counts[1], methods, objects)
	}
	return nil
}
