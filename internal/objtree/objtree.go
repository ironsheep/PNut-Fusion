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

// Limits are how deep a walk lets objects nest, and when it checks.
type Limits struct {
	// Levels is the most objects a program may nest, the top object's among
	// them.
	Levels int
	// DepthBeforeLoad checks a declaration's depth before its file is
	// loaded, as OpenSpin does; otherwise the file is loaded first, as PNut
	// does, so a file that cannot be loaded is reported before the depth.
	DepthBeforeLoad bool
}

// Compile compiles the object src and, first, the objects it declares, down
// to the objects that declare none. A declaration that would nest beyond
// limits.Levels ends the compile with the target's TooDeep, before its object
// is compiled, and before or after its file is loaded as limits say.
//
// It returns what the top object compiled to and the bytes the distillers
// removed from it and from every object compiled for it.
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
	tooDeep := depth+1 >= w.limits.Levels
	for i, decl := range decls {
		if tooDeep && w.limits.DepthBeforeLoad {
			return zero, 0, w.target.TooDeep(decl)
		}
		child, err := w.target.Load(decl)
		if err != nil {
			return zero, 0, err
		}
		if tooDeep {
			return zero, 0, w.target.TooDeep(decl)
		}
		r, n, err := w.object(child, decl, depth+1)
		if err != nil {
			return zero, 0, err
		}
		children[i] = r
		removed += n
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
