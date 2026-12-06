package source

import (
	"crypto/sha256"
	"os"
	"path/filepath"
)

// DuplicateWatch notices when one build compiles the same source from two
// different paths.
//
// A build that reaches byte-identical source at two paths is still correct:
// each copy becomes an object of its own, and when they compile to the same
// image the distiller merges them anyway. So this is a warning and never an
// error. It is worth saying out loud all the same. Duplicated source is a
// structural smell that only the compiler is placed to see, since it holds
// every path of the build in one place, and it is the shape that makes caching
// subtle: one logical name reaching different content from different roots.
type DuplicateWatch struct {
	// first is the path that first presented each content, by the SHA-256 of
	// the content.
	first map[[sha256.Size]byte]string
	// reported are the pairs said already, so that a file used five times is
	// named once for each partner.
	reported map[[2]string]bool
}

// Note records the source file at path, which is a name as the operating
// system resolves it. It returns the warning to give when the file duplicates
// one noted before, or "" when it is new, is a file noted already, or cannot be
// read: that is for whatever else reads it to say.
//
// The content decides, and not the size or the time, since a fresh checkout, a
// container mount or a copy all rewrite times without changing a byte. A file
// is known by the path it resolves to, links followed, so an object reached
// through a link is the same file, as the compile's documents know it.
func (w *DuplicateWatch) Note(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	here := realPath(path)
	sum := sha256.Sum256(data)
	previous, seen := w.first[sum]
	switch {
	case !seen:
		if w.first == nil {
			w.first = make(map[[sha256.Size]byte]string)
		}
		w.first[sum] = here
		return ""
	case previous == here:
		return ""
	}
	pair := [2]string{previous, here}
	if w.reported[pair] {
		return ""
	}
	if w.reported == nil {
		w.reported = make(map[[2]string]bool)
	}
	w.reported[pair] = true
	return "Duplicate source: [" + here + "] is byte-identical to [" + previous + "]. " +
		"Both were compiled as separate objects. Consider referencing one copy, " +
		"via -I, so edits cannot drift between them."
}

// realPath is the absolute path of the file, with links followed, or the
// absolute path alone when they cannot be.
func realPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	if target, err := filepath.EvalSymlinks(abs); err == nil {
		return target
	}
	return abs
}
