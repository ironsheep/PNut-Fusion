// Package prune compiles a program under dead-code removal, for either chip:
// an analysis compile of the whole program that records what its code names,
// the mark of what the program keeps (package dce), and an emit compile of
// what the mark keeps, which makes every output. Each chip's compile layer
// supplies the two compiles as a Program, over sources it has loaded once; the
// package knows neither chip.
//
// The analysis compile is the program's default compile, but that it defers
// the limits removal can cure, so an error there is the program's, reported as
// the default compile reports it, and the errors it reports are those of the
// default compile at the same limit. The emit compile compiles a program the
// analysis compiled: an error there is the compiler's, an *InternalError, but
// for a deferred limit the program still passes with what it keeps, which is
// the program's own.
package prune

import (
	"errors"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// Program is one program, its sources loaded, compiled the ways removal
// needs. R is the chip's compile result.
type Program[R any] interface {
	// Analyze compiles the whole program, recording into g what its code
	// names. Its error is the program's. With an error, the facts are what
	// the compile found before it ended, but for Bytes: the root, the guards
	// and the collector.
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
	// A program with one is compiled as without removal. A compile that went on
	// past an error counts every such $ of the lines it passed over, which the
	// program, once repaired, may read.
	Guards []dce.Pos
	// Bytes are the sizes of the program the analysis compiled, which is the
	// program without removal.
	Bytes Bytes
	// Errors is the collector the analysis compile reported its errors to, to
	// which the keep markers placed wrongly are reported after them; nil for
	// a compile that ends at its first error.
	Errors *errlist.Collector
}

// applies reports whether removal applies to the program: it has a root, and
// no guard.
func (f *Facts) applies() bool { return f.Root && len(f.Guards) == 0 }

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
//
// An analysis compile that reports more than its first error (Facts.Errors)
// reports the keep markers placed wrongly after its errors, through its
// collector, and the error is then the collector's *errlist.List. When it
// found no error the mark reports them all, until one that depends on what the
// program declares, which ends them. When it found errors, and went on to its
// end past every one, the markers that do not pair up are reported, where
// removal would apply to the program it read (markersAfter).
func Run[R any](p Program[R]) (Outcome[R], error) {
	var none Outcome[R]
	g := &dce.Graph{}
	facts, err := p.Analyze(g)
	if err != nil {
		return none, markersAfter(g, &facts, err)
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
	used, err := g.MarkReporting(facts.Errors)
	if err != nil {
		err = facts.Errors.Err(err)
		if _, ok := errors.AsType[*errlist.List](err); ok {
			return none, err
		}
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

// markersAfter is the error of an analysis compile that failed with err, with
// the keep markers of g that do not pair up reported after the compile's
// errors, through its collector, when the compile went on to the end of the
// program past every error it recorded: not cut off at its limit, and not
// stopped at an error past which nothing more can be found. It reports them
// only where removal would apply to the program the compile read: the facts
// it found say so, a $ read in any line it passed over counted among the
// guards. Whether a marker has anything to keep is not checked: what the
// compile declared of the program is not the program written.
func markersAfter(g *dce.Graph, facts *Facts, err error) error {
	list, ok := errors.AsType[*errlist.List](err)
	if !ok || list.Stopped || facts.Errors == nil || !facts.applies() {
		return err
	}
	return facts.Errors.Err(g.CheckMarkerPairs(facts.Errors))
}
