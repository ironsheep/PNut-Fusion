// Package objtree walks the tree of objects a program is made of, and leaves
// the compiling of each object to its target.
//
// An object declares child objects, each of which may declare more. The walk
// compiles them depth first, in the order they are declared, each by a state
// of its own, so that a parent has every child's result before it finishes.
// The walk loads each child through the target, enforces the limit on how
// deep objects nest, and totals the bytes the distillers removed over the
// objects below each one. Everything that depends on the language is the
// target's.
package objtree

import "github.com/ironsheep/PNut-Fusion/internal/errlist"

// Target compiles the objects of one language. S is a loaded source file, D
// a child declaration as the language writes it, and R what an object
// compiles to, which is what its parent takes of it.
//
// A target is the state of one compile of a program: its methods are called
// from one goroutine, in the order Compile describes.
type Target[S, D, R any] interface {
	// Load finds and loads the file a declaration names. The target is
	// where the loaded files are registered, so a file is loaded once.
	Load(d D) (S, error)
	// TooDeep is the error for the declaration d, found where the objects
	// nest no more.
	TooDeep(d D) error
	// Begin starts the compile of the object in src, at depth objects below
	// the top, and does what the object needs before its children are
	// compiled: its first pass, which finds the declarations. d is the
	// declaration that named it, and is the zero D for the top object.
	Begin(src S, d D, depth int) (Unit[D, R], error)
}

// Unit is one object under compile.
type Unit[D, R any] interface {
	// Children returns the declarations the object's first pass found, in the
	// order they were declared.
	Children() []D
	// Adopt takes the results of the compiled children, in the order of
	// Children, and makes whatever the object needs of them before it is
	// finished.
	Adopt(children []R) error
	// Finish completes the object and returns what it compiled to, and the
	// bytes its own distilling removed from the program it linked.
	Finish() (R, int, error)
}

// Resumer is a Unit whose target keeps state the compile of a child changes:
// the walk calls Resume when a child of the object failed and the walk goes
// on with the object's next child (Limits.Errors), so that the target can put
// back what the failed compile left, and compile the next child as it would
// after a child that compiled.
type Resumer interface {
	Resume()
}

// Limits are how deep a walk lets objects nest, and when it checks, and how
// many errors it reports.
type Limits struct {
	// Levels is the most objects a program may nest, the top object's among
	// them.
	Levels int
	// DepthBeforeLoad checks a declaration's depth before its file is
	// loaded, as OpenSpin does; otherwise the file is loaded first, as PNut
	// does, so a file that cannot be loaded is reported before the depth.
	DepthBeforeLoad bool
	// Errors is where the walk reports the error of a child object that
	// failed, and is told whether to go on. Nil ends the walk at the first
	// error.
	Errors *errlist.Collector
}

// Compile compiles the object src and, first, the objects it declares, down
// to the objects that declare none. A declaration that would nest beyond
// limits.Levels fails with the target's TooDeep, before its object is
// compiled, and before or after its file is loaded as limits say.
//
// It returns what the top object compiled to and the bytes the distillers
// removed from it and from every object compiled for it.
//
// With no limits.Errors, the first error ends the compile, and is returned as
// the target gave it. Otherwise the error of a child that fails, in its file,
// its first pass or its second, is reported to limits.Errors, and the walk
// goes on with the child's next sibling while the collector lets it, first
// telling the parent, if it is a Resumer. An object a child of which failed
// is not finished, since it lacks that child's result: it fails in turn with
// errlist.ErrRecorded, adding nothing to the list, and its own parent goes on
// with the next sibling the same way. So
// every object a failed object is not below is compiled, and none above it is
// finished. A declaration too deep fails its parent at once, since every
// declaration after it is as deep.
//
// A target that goes on past the errors inside an object, recording them to
// the same collector, finishes the object and returns what it made of it as if
// it had compiled. The walk does not see those errors, and the target's
// compile ends with errlist.ErrRecorded when the walk is done, since the
// program the objects make is not the one the source says.
func Compile[S, D, R any](t Target[S, D, R], src S, limits Limits) (R, int, error) {
	var none D
	w := walk[S, D, R]{target: t, limits: limits}
	return w.object(src, none, 0)
}

type walk[S, D, R any] struct {
	target Target[S, D, R]
	limits Limits
}

// object compiles one object, and the objects below it first. The bytes it
// returns are those removed over the whole subtree.
func (w *walk[S, D, R]) object(src S, d D, depth int) (R, int, error) {
	var zero R
	u, err := w.target.Begin(src, d, depth)
	if err != nil {
		return zero, 0, err
	}
	decls := u.Children()
	children := make([]R, len(decls))
	removed := 0
	failed := false
	tooDeep := depth+1 >= w.limits.Levels
	for i, decl := range decls {
		r, n, err := w.child(decl, depth, tooDeep)
		if err != nil {
			if end := w.limits.Errors.Add(err); end != nil {
				return zero, 0, end
			}
			failed = true
			if tooDeep {
				break
			}
			if r, ok := u.(Resumer); ok {
				r.Resume()
			}
			continue
		}
		children[i] = r
		removed += n
	}
	if failed {
		return zero, 0, errlist.ErrRecorded
	}
	if err := u.Adopt(children); err != nil {
		return zero, 0, err
	}
	r, own, err := u.Finish()
	if err != nil {
		return zero, 0, err
	}
	return r, removed + own, nil
}

// child loads and compiles the object the declaration decl names, in an
// object depth levels below the top; tooDeep says decl is past the levels
// objects nest to.
func (w *walk[S, D, R]) child(decl D, depth int, tooDeep bool) (R, int, error) {
	var zero R
	if tooDeep && w.limits.DepthBeforeLoad {
		return zero, 0, w.target.TooDeep(decl)
	}
	src, err := w.target.Load(decl)
	if err != nil {
		return zero, 0, err
	}
	if tooDeep {
		return zero, 0, w.target.TooDeep(decl)
	}
	return w.object(src, decl, depth+1)
}
