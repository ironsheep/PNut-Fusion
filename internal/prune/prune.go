// Package prune compiles a program under dead-code removal, for either chip:
// an analysis compile of the whole program that records what its code names,
// the mark of what the program keeps (package dce), and an emit compile of
// what the mark keeps, which makes every output. Each chip's compile layer
// supplies the two compiles as a Program, over sources it has loaded once; the
// package knows neither chip.
//
// The analysis compile is the program's default compile, but that it defers
// the limits removal can cure, so an error there is the program's, reported as
// the default compile reports it. The emit compile compiles a program the
// analysis compiled: an error there is the compiler's, an *InternalError, but
// for a deferred limit the program still passes with what it keeps, which is
// the program's own.
package prune

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// Program is one program, its sources loaded, compiled the ways removal
// needs. R is the chip's compile result.
type Program[R any] interface {
	// Analyze compiles the whole program, recording into g what its code
	// names. Its error is the program's.
	Analyze(g *dce.Graph) (Facts, error)
	// Emit compiles the program again, keeping what used keeps. It is called
	// once, after Analyze.
	Emit(used *dce.Result) (R, error)
	// Plain compiles the program as a build without removal does, for a
	// program removal does not apply to. It is called once, after Analyze.
	Plain() (R, error)
	// Deferred reports whether err, an error of Emit, is a limit the analysis
	// compile left unchecked because removal may bring the program within it:
	// the program's own error, which the default compile would have given.
	Deferred(err error) bool
}

// Facts are what the analysis found that decides whether removal applies.
type Facts struct {
	// Root is set when the program has a root to mark from: a top object
	// with a PUB.
	Root bool
	// Guards are the places the program reads what removal would move, each
	// once, in the order the compile read them: on P2, a $ outside a DAT block.
	// A program with one is compiled as without removal.
	Guards []dce.Pos
	// Bytes are the sizes of the program the analysis compiled, which is the
	// program without removal.
	Bytes Bytes
}

// Bytes are the sizes of a compiled program: the bytes of its top object's
// program, its children's linked in, and of its variables.
type Bytes struct {
	Program, Variables int
}

// Off is why removal was not applied to a program, or Applied.
type Off uint8

const (
	// Applied is a program marked and compiled with what it keeps.
	Applied Off = iota
	// NoRoot is a program with no root (a top object with no PUB), of which
	// nothing is removed.
	NoRoot
	// Guarded is a program that reads what removal would move, of which
	// nothing is removed.
	Guarded
)

// Outcome is the program as Run compiled it, and what the report of the
// removal is written from.
type Outcome[R any] struct {
	// Result is the emit compile's result, or the plain compile's when Off is
	// not Applied.
	Result R
	Off    Off
	// Used is the mark of the program when Off is Applied, and nil otherwise:
	// what was removed and what was kept out of caution (dce.Result.Report).
	Used *dce.Result
	// Guards are the reads that turned removal off, when Off is Guarded.
	Guards []dce.Pos
	// Bytes are the sizes of the program without removal (Facts.Bytes), to
	// tell what removal freed from Result.
	Bytes Bytes
}

// InternalError is a failure of the removal that the program did not cause:
// an error of the emit compile, or a graph the mark refuses.
type InternalError struct {
	Err error
}

func (e *InternalError) Error() string {
	return "internal error: dead-code removal: " + e.Err.Error()
}

func (e *InternalError) Unwrap() error { return e.Err }

// Run compiles the program p under dead-code removal. An error of the
// analysis compile, of the plain compile, a keep marker the mark refuses
// (*dce.MarkerError), and an error of the emit compile that p defers, are the
// program's, returned as they are; any other error is an *InternalError. With
// an error, the Outcome is the zero Outcome: nothing of a compile is kept.
func Run[R any](p Program[R]) (Outcome[R], error) {
	var none Outcome[R]
	g := &dce.Graph{}
	facts, err := p.Analyze(g)
	if err != nil {
		return none, err
	}
	out := Outcome[R]{Bytes: facts.Bytes}
	switch {
	case !facts.Root:
		out.Off = NoRoot
	case len(facts.Guards) > 0:
		out.Off, out.Guards = Guarded, facts.Guards
	}
	if out.Off != Applied {
		if out.Result, err = p.Plain(); err != nil {
			return none, err
		}
		return out, nil
	}
	used, err := g.Mark()
	if err != nil {
		if _, ok := errors.AsType[*dce.MarkerError](err); ok {
			return none, err
		}
		return none, &InternalError{Err: err}
	}
	res, err := p.Emit(used)
	switch {
	case err != nil && p.Deferred(err):
		return none, err
	case err != nil:
		return none, &InternalError{Err: err}
	}
	out.Used, out.Result = used, res
	return out, nil
}
