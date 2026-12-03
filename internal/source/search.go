package source

import "github.com/ironsheep/PNut-Fusion/internal/jsstr"

// Kind says what a name is searched for.
type Kind int

const (
	// Include is the file of an #include: only a .spin2 file.
	Include Kind = iota
	// Object is the file of an OBJ: only a .spin2 file.
	Object
	// Data is the file of a DAT FILE statement: any file.
	Data
)

// Roots are the folders a search draws on.
type Roots struct {
	// Folder is where the search begins. For an #include it is the folder of
	// the file holding the #include, which is tried last; for an object or a
	// data file it is the folder of the file being compiled, which is tried
	// first, and which is what a relative include folder is relative to.
	Folder string
	// Library is the folder tried after Folder for an object or a data file.
	Library string
	// Includes are the -I folders, in the order given.
	Includes []string
}

// Place is one folder a search looks in.
type Place struct {
	Dir string
	// MustExist says the folder is looked in only if it exists; a place
	// that need not exist is looked in by the name it gives alone.
	MustExist bool
}

// Places returns the folders a search of the given kind looks in, in the
// order it looks.
//
//   - An #include looks in each -I folder, then in the folder of the file
//     that holds it.
//   - An object or a data file looks in the folder of the compile's file,
//     then in the library folder, then in each -I folder; a -I folder that
//     is not absolute is taken relative to the compile's folder.
func (r Roots) Places(kind Kind) []Place {
	if kind == Include {
		places := make([]Place, 0, len(r.Includes)+1)
		for _, dir := range r.Includes {
			places = append(places, Place{Dir: dir, MustExist: true})
		}
		if r.Folder != "" {
			places = append(places, Place{Dir: r.Folder, MustExist: true})
		}
		return places
	}
	places := []Place{{Dir: r.Folder}, {Dir: r.Library}}
	for _, dir := range r.Includes {
		if !jsstr.IsAbs(dir) {
			dir = jsstr.Join(r.Folder, dir)
		}
		places = append(places, Place{Dir: dir, MustExist: true})
	}
	return places
}

// accepts reports whether a search of this kind can find name at all: a
// .spin2 file is the only thing an #include or an OBJ names.
func (k Kind) accepts(name string) bool {
	if k == Data {
		return true
	}
	return len(name) >= len(".spin2") && jsstr.LowerASCII(name[len(name)-len(".spin2"):]) == ".spin2"
}

// Locate returns the first file, under the places of roots for kind, that
// exists with the given name, as the folder joined to the name. exists
// tells whether a file or a folder is there.
func Locate(kind Kind, roots Roots, name string, exists func(path string) bool) (string, bool) {
	if !kind.accepts(name) {
		return "", false
	}
	for _, place := range roots.Places(kind) {
		if place.MustExist && !exists(place.Dir) {
			continue
		}
		if spec := jsstr.Join(place.Dir, name); exists(spec) {
			return spec, true
		}
	}
	return "", false
}
