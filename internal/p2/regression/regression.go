// Package regression writes the reports the regression suite compares and
// the intermediate source a user can ask for: text made from the output of a
// compiler stage.
package regression

import (
	"fmt"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// rule frames the lines of a preprocessor report.
const rule = "' ---------------------------------------\n"

// PreReport is the preprocessor report: a header carrying the date of the
// run as MM/DD/YYYY, then each line of the document as its index in three
// digits at least, the number of the line in its file, and its text. The text
// is UTF-8 of the characters the source was decoded to.
func PreReport(lines []source.Line, run time.Time) []byte {
	var b strings.Builder
	b.WriteString("' Report for regression testing\n")
	b.WriteString("' Run: " + run.Format("01/02/2006") + "\n#\n")
	b.WriteString(rule)
	for i, line := range lines {
		fmt.Fprintf(&b, "[%03d] %d: %s\n", i, line.Num, line.Text)
	}
	b.WriteString(rule)
	return []byte(b.String())
}

// PreName is the name of the preprocessor report of the file called base in
// folder dir: the file's name without ".spin2", and ".pre", in the same
// folder. Only a lower-case ".spin2" is removed.
func PreName(dir, base string) string {
	return jsstr.Join(dir, jsstr.Base(base, ".spin2")+".pre")
}

// Intermediate is the preprocessed source as a source file: each line of the
// document and a line feed.
func Intermediate(lines []source.Line) []byte {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line.Text)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// IntermediateName is the name of the intermediate source of the file called
// base in folder dir: the file's name without ".spin2", then "__pre.spin2",
// in the same folder.
func IntermediateName(dir, base string) string {
	return jsstr.Join(dir, jsstr.Base(base, ".spin2")+"__pre.spin2")
}
