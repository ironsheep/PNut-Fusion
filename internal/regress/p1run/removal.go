package p1run

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// removalHeader opens the removal block a compile with unused method
// elimination prints when it is not quiet.
const removalHeader = "Unused Method Elimination:"

// removalClose is the line that closes the removal block: 26 dashes. The
// lists form also prints a 15-dash line before its three counts, which is not
// the close.
var removalClose = strings.Repeat("-", 26)

// ErrNoRemovalBlock reports stdout that holds no removal block, as a compile
// that fails, or one without unused method elimination, prints.
var ErrNoRemovalBlock = errors.New("stdout holds no removal block")

// RemovalBlock returns the removal block in stdout, line endings kept: the
// line "Unused Method Elimination:" through the first line of 26 dashes
// after it (PropellerCompiler/CompileSpin.cpp:682-719). Between them stand
// either the "Unused Objects:" and "Unused Methods:" lists (with -v), a
// 15-dash line and the three count lines, or "Nothing removed.". The banner,
// "Done." before the block, and the "Program size" line and -v listing after
// it are not part of it. It returns ErrNoRemovalBlock when stdout has no
// header line, and an error when the header has no closing line.
func RemovalBlock(stdout []byte) ([]byte, error) {
	var block []byte
	open := false
	for _, line := range bytes.SplitAfter(stdout, []byte("\n")) {
		text := string(bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r")))
		if !open {
			if text != removalHeader {
				continue
			}
			open = true
		}
		block = append(block, line...)
		if text == removalClose {
			return block, nil
		}
	}
	if !open {
		return nil, ErrNoRemovalBlock
	}
	return nil, fmt.Errorf("the removal block has no closing line of %d dashes", len(removalClose))
}
