package cli

import "io"

// p1Unavailable ends a compile for P1 once its command line has been read
// and checked: this build has no P1 compiler. It writes one line to w,
// ending with newline, and returns the exit code 1.
func p1Unavailable(w io.Writer, newline string) int {
	_, _ = io.WriteString(w, programName+": ERROR- P1 (Spin/PASM) compilation is not in this build yet"+newline)
	return 1
}
