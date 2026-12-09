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

// Format is a way of writing a diagnostic.
type Format uint8

// Formats.
const (
	// PNut is the compiler's own form, pnut-ts's on P2: the first line is
	// file:line:error:msg, and the column, when it is known, is the first
	// of the indented facts below it.
	PNut Format = iota
	// GCC is the form gcc and clang write, which editors and build tools
	// read with the column: file:line:column: error: msg, the column left
	// out when it is not known. The other facts follow as in PNut.
	GCC
)

// String is the diagnostic's first line in the PNut format:
// file:line:error:msg, or warning in place of error.
func (d Diagnostic) String() string {
	return d.File + ":" + strconv.Itoa(d.Line) + ":" + d.Severity.String() + ":" + d.Msg
}

// gccString is the diagnostic's first line in the GCC format:
// file:line:column: error: msg, or file:line: error: msg with no column.
func (d Diagnostic) gccString() string {
	place := d.File + ":" + strconv.Itoa(d.Line)
	if d.Column > 0 {
		place += ":" + strconv.Itoa(d.Column)
	}
	return place + ": " + d.Severity.String() + ": " + d.Msg
}

// factIndent starts each line of a diagnostic after its first.
const factIndent = "    "

// Lines is the diagnostic as the compiler prints it in format f, one entry
// per line. In the PNut format that is the first line (String), then, each
// indented, the column when it is known and what Context tells:
//
//	top.spin:12:error:Expected "," or ")"
//	    Column: 13
//	    Line: x := foo(1 2
//	    Offending Item: 2
//
// In the GCC format the column moves into the first line:
//
//	top.spin:12:13: error: Expected "," or ")"
//	    Line: x := foo(1 2
//	    Offending Item: 2
//
// A fault at the end of the file shows "Line: End Of File" and no item. A
// diagnostic with no column and no context is its first line alone, so the
// first line reads the same whatever follows it.
func (d Diagnostic) Lines(f Format) []string {
	var lines []string
	switch {
	case f == GCC:
		lines = []string{d.gccString()}
	case d.Column > 0:
		lines = []string{d.String(), factIndent + "Column: " + strconv.Itoa(d.Column)}
	default:
		lines = []string{d.String()}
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
