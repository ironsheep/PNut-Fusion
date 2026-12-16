package prune

import (
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// Constant is a constant or structure of an object, which the object's parent
// names as obj.NAME.
type Constant struct {
	// Name is the name in the object, upper case.
	Name string
	// Source writes the CON lines that define the constant as name, each line
	// indented and without its line end. fresh returns an unused name built on a
	// hint, for a definition that needs a name of its own.
	Source func(name string, fresh func(hint string) string) ([]string, error)
}

// Instance is an OBJ declaration as the analysis compile recorded it: where it
// is and what its object supplies.
type Instance struct {
	// Parent is the compile key of the object that declares it, and Name its
	// symbol, upper case.
	Parent dce.Key
	Name   string
	// File and Line are the declaration's place, as the removal's items name
	// files.
	File string
	Line int
	// Constants are the constants and structures of the object's interface.
	Constants []Constant
	// Baud is the DOWNLOAD_BAUD the object's subtree set last, or nil when it
	// set none.
	Baud *uint32
}

// Input is a removal to write out.
type Input struct {
	// Result is the mark of the program.
	Result *dce.Result
	// Instances are every OBJ declaration of the analysis compile, in the order
	// each object declares them.
	Instances []Instance
	// OwnBaud reports whether the object of the key sets DOWNLOAD_BAUD itself.
	OwnBaud func(parent dce.Key) bool
	// Member is the character between an object and its constant: '.' on P2,
	// '#' on P1.
	Member byte
	// Read returns the text of a file, named as the Result's items name it.
	Read func(file string) ([]byte, error)
}

// Output is the written program.
type Output struct {
	// Files are the new text of each file the removal changes, by the name the
	// Result's items give it. A file not listed is unchanged.
	Files map[string][]byte
	// Removed are the removals written: each method, object, variable and DAT
	// region of the Result's report, in its order.
	Removed []dce.Item
}

// UnwritableError is a construct the removal makes that Write has no source
// form for.
type UnwritableError struct {
	// Construct names what could not be written.
	Construct string
	// At is where it is.
	At dce.Pos
}

func (e *UnwritableError) Error() string {
	msg := "cannot write the pruned program: " + e.Construct
	if e.At.IsValid() {
		msg += " at " + e.At.String()
	}
	return msg
}

func unwritable(at dce.Pos, format string, args ...any) *UnwritableError {
	return &UnwritableError{Construct: fmt.Sprintf(format, args...), At: at}
}
