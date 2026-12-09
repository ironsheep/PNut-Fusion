// Package diag holds the messages the compiler writes about a line of a
// source file, whichever stage found them.
package diag

import "strconv"

// Severity says whether a diagnostic stops the build.
type Severity uint8

// Severities.
const (
	Error Severity = iota
	Warning
)

func (s Severity) String() string {
	if s == Warning {
		return "warning"
	}
	return "error"
}

// Diagnostic is a message about a line of a file.
type Diagnostic struct {
	File     string // the file as the build reached it
	Line     int    // from 1
	Column   int    // from 1; 0 when the stage that found it gives none
	Severity Severity
	Msg      string
	// Context is what the stage says about the place beyond its position;
	// nil when it says nothing more.
	Context *Context
}

// Context is what a P1 diagnostic tells besides its position: the text of
// the line and the item at fault, or that the fault is at the end of the
// file, which has neither.
type Context struct {
	EndOfFile bool   // the fault is at the end of the file
	Source    string // the text of the line; "" when there is none to show
	Item      string // the item at fault; "" when there is none to show
}

// String is the diagnostic's first line as the compiler prints it:
// file:line:error:msg, or warning in place of error.
func (d Diagnostic) String() string {
	return d.File + ":" + strconv.Itoa(d.Line) + ":" + d.Severity.String() + ":" + d.Msg
}

// factIndent starts each line of a diagnostic after its first.
const factIndent = "    "

// Lines is the diagnostic as the compiler prints it, one entry per line: the
// first line (String), then, each indented, the column when it is known and
// what Context tells:
//
//	top.spin:12:error:Expected "," or ")"
//	    Column: 13
//	    Line: x := foo(1 2
//	    Offending Item: 2
//
// A fault at the end of the file shows "Line: End Of File" and no item. A
// diagnostic with no column and no context is its first line alone, so the
// first line reads the same whatever follows it.
func (d Diagnostic) Lines() []string {
	lines := []string{d.String()}
	if d.Column > 0 {
		lines = append(lines, factIndent+"Column: "+strconv.Itoa(d.Column))
	}
	switch c := d.Context; {
	case c == nil:
	case c.EndOfFile:
		lines = append(lines, factIndent+"Line: End Of File")
	default:
		if c.Source != "" {
			lines = append(lines, factIndent+"Line: "+c.Source)
		}
		if c.Item != "" {
			lines = append(lines, factIndent+"Offending Item: "+c.Item)
		}
	}
	return lines
}
