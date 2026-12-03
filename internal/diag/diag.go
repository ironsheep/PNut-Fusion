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
	Severity Severity
	Msg      string
}

// String is the diagnostic as the compiler prints it: file:line:error:msg,
// or warning in place of error.
func (d Diagnostic) String() string {
	return d.File + ":" + strconv.Itoa(d.Line) + ":" + d.Severity.String() + ":" + d.Msg
}
