// Package trace is the compiler's log of what it is doing: one line of text
// for each event, in areas the user switches on with --log, written as the
// compile goes.
//
// Tracing only reports. A Tracer never feeds anything back into the compile,
// and an area that is off costs a nil check and a mask test: callers guard
// each call with On, so that no argument is boxed and no text is formatted for
// a line nobody asked for.
package trace

import (
	"fmt"
	"io"
)

// Area is a part of the compiler whose events can be traced.
type Area uint8

// The areas, in the order the command lists them.
const (
	Outline      Area = iota // the tree of objects, and the object cache
	Distiller                // the removal of duplicate objects
	Elementizer              // the reading of source into tokens
	Parser                   // the first reading of each object's blocks
	Compile                  // the code and data each object compiles to
	Resolver                 // the resolving of constants
	PreProcessor             // preprocessing, and the finding of includes
	numAreas
)

// tags are the words a line of each area starts with.
var tags = [numAreas]string{
	Outline:      "outline",
	Distiller:    "distiller",
	Elementizer:  "elementizer",
	Parser:       "parser",
	Compile:      "compile",
	Resolver:     "resolver",
	PreProcessor: "preproc",
}

// String is the tag of the area.
func (a Area) String() string {
	if a < numAreas {
		return tags[a]
	}
	return fmt.Sprintf("area(%d)", a)
}

// Tracer writes the lines of the areas it was made for. The nil Tracer has no
// area on.
type Tracer struct {
	w  io.Writer
	on [numAreas]bool
}

// New returns a Tracer that writes the lines of areas to w.
func New(w io.Writer, areas ...Area) *Tracer {
	t := &Tracer{w: w}
	for _, a := range areas {
		if a < numAreas {
			t.on[a] = true
		}
	}
	return t
}

// On reports whether area a is traced. A call to Printf is guarded by it
// whenever its arguments cost anything to make.
func (t *Tracer) On(a Area) bool {
	return t != nil && a < numAreas && t.on[a]
}

// Printf writes a line of area a, "tag: text", ending with CRLF as the
// command's other lines do, in one write so that lines never interleave. It
// writes nothing when the area is off.
func (t *Tracer) Printf(a Area, format string, args ...any) {
	if !t.On(a) {
		return
	}
	line := fmt.Appendf(make([]byte, 0, 96), "%s: ", tags[a])
	line = fmt.Appendf(line, format, args...)
	line = append(line, '\r', '\n')
	_, _ = t.w.Write(line)
}
