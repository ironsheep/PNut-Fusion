package source

import "errors"

// ErrTooManyFiles is an open past the most files a run may open.
var ErrTooManyFiles = errors.New("too many files")

// MaxOpens is the most files an OpenSpin compile opens (OpenSpin d1991aa
// SpinSource/openspin.cpp:20, MAX_FILES).
const MaxOpens = 2048

// OpenLog is the files a run opens, in the order it opens them, kept against
// the most it may open. Every open counts, whether or not the file is there,
// and a file opened again counts again: OpenSpin counts its opens so, and
// stops the run at the first open past its limit of 2048.
type OpenLog struct {
	// Max is the most opens the run may make; 0 means no limit.
	Max int
	// Before is how many opens an earlier run made, which count against Max
	// but are not in Opened.
	Before int
	opened []string
}

// Record notes an open of path. An open past Max is not noted, and is
// ErrTooManyFiles.
func (l *OpenLog) Record(path string) error {
	if l.Max > 0 && l.Before+len(l.opened) >= l.Max {
		return ErrTooManyFiles
	}
	l.opened = append(l.opened, path)
	return nil
}

// Opened returns the paths noted, in the order they were opened.
func (l *OpenLog) Opened() []string { return l.opened }
