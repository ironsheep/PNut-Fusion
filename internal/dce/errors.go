package dce

import (
	"errors"
	"fmt"
)

// The kinds of internal error, for errors.Is. Each is a record the back end
// made wrongly, never a fault of the program compiled.
var (
	// ErrUnknownNode is a record naming a node that was never declared.
	ErrUnknownNode = errors.New("dce: undeclared node")
	// ErrRedeclared is one node declared twice, differently.
	ErrRedeclared = errors.New("dce: node declared twice, differently")
	// ErrRoot is a graph with no root, or with two.
	ErrRoot = errors.New("dce: not one root")
	// ErrMismatch is a record whose nodes do not fit its kind, its object or
	// its neighbour.
	ErrMismatch = errors.New("dce: record does not fit its nodes")
	// ErrNoPosition is a pin, a join or a keep comment with no source
	// position.
	ErrNoPosition = errors.New("dce: record without a source position")
)

// InternalError is a record the back end made wrongly: Err is its kind, one
// of the sentinels above, and Detail names the record.
type InternalError struct {
	Err    error
	Detail string
}

func (e *InternalError) Error() string { return e.Err.Error() + ": " + e.Detail }

// Unwrap is the kind of the error.
func (e *InternalError) Unwrap() error { return e.Err }

// internal is an *InternalError of kind err, its detail formatted.
func internal(err error, format string, args ...any) *InternalError {
	return &InternalError{Err: err, Detail: fmt.Sprintf(format, args...)}
}

// MarkerError is a keep marker the program places wrongly: one with nothing
// to attach to, an End with no Begin, a Begin with no End, or a pair inside a
// pair.
type MarkerError struct {
	At  Pos
	Msg string
}

func (e *MarkerError) Error() string { return e.At.String() + ": " + e.Msg }

// Place is the file and line the marker is at, for a collector of errors
// (errlist.Placed); a marker's error has no column.
func (e *MarkerError) Place() (file string, line, column int) { return e.At.File, e.At.Line, 0 }
