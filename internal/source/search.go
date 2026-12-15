package source

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
)

// Kind says what a name is searched for.
type Kind int

const (
	// Include is the file of an #include.
	Include Kind = iota
	// Object is the file of an OBJ.
	Object
	// Data is the file of a DAT FILE statement: any file.
	Data
)

// Order is whose rules a search follows: which folders it looks in, and how
// it joins a folder to a name.
type Order uint8

const (
	// PNut is the search of the P2 compiler, PNut's. Folders are joined to a
	// name as Node's path.join joins them, which resolves "." and "..".
	PNut Order = iota
	// OpenSpin is the search of the P1 compiler, OpenSpin's. A folder is
	// joined to a name with a "/" between them and nothing else done, so the
	// spec of a file found through a folder is that text.
	OpenSpin
)

// Roots are the folders a search draws on.
type Roots struct {
	// Order is whose search this is; the zero Order is PNut's.
	Order Order
	// Folder is where a PNut search begins. For an #include it is the folder
	// of the file holding the #include, which is tried last; for an object or
	// a data file it is the folder of the file being compiled, which is tried
	// first, and which is what a relative include folder is relative to. An
	// OpenSpin search does not use it.
	Folder string
	// Library is the folder a PNut search tries after Folder for an object or
	// a data file. An OpenSpin search does not use it.
	Library string
	// Includes are the -I folders, in the order given. For an OpenSpin search
	// they are its whole list of folders: each -I and -L folder in the order
	// given, and then, when the name of the file being compiled has a folder in
	// it, that folder, written as the text before its last "/".
	Includes []string
	// Beside is the absolute path of the file whose folder Folder is, for the
	// Recorder of the search's Tree to say which file a name was searched beside.
	// It is empty when Folder is the folder of the top source, or there is none.
	Beside string
	// OnDisk is Folder as the file system spells it, when the caller knows it,
	// as it does for the folder of a file that was itself found. Empty, the
	// search finds the spelling.
	OnDisk string
}

// Place is one folder a search looks in.
type Place struct {
	// Dir is the folder as the program wrote it. It makes the Spec of a file
	// found in the place.
	Dir string
	// Disk is the folder as the file system spells it, which makes the Path of
	// a file found in the place, the folder its name is looked for under, and
	// the test of MustExist. Empty, it is found by looking for each element of
	// Dir in the folder above it, as a name is looked for.
	Disk string
	// MustExist says the folder is looked in only if it exists; a place
	// that need not exist is looked in by the name it gives alone.
	MustExist bool
	// AsGiven says the name is taken as it is, relative to the working folder,
	// and Dir is not used. It is where an OpenSpin search looks first.
	AsGiven bool
}

// Places returns the folders a search of the given kind looks in, in the
// order it looks.
//
// A PNut search:
//   - An #include looks in each -I folder, then in the folder of the file
//     that holds it.
//   - An object or a data file looks in the folder of the compile's file,
//     then in the library folder, then in each -I folder; a -I folder that
//     is not absolute is taken relative to the compile's folder.
//
// An OpenSpin search, of whatever kind, takes the name as it is, in the
// working folder, and then looks in each folder of Includes in turn. It never
// looks in the folder of the file that names the file.
func (r Roots) Places(kind Kind) []Place {
	if r.Order == OpenSpin {
		places := make([]Place, 0, len(r.Includes)+1)
		places = append(places, Place{AsGiven: true})
		for _, dir := range r.Includes {
			places = append(places, Place{Dir: dir})
		}
		return places
	}
	if kind == Include {
		places := make([]Place, 0, len(r.Includes)+1)
		for _, dir := range r.Includes {
			places = append(places, Place{Dir: dir, MustExist: true})
		}
		if r.Folder != "" {
			places = append(places, Place{Dir: r.Folder, Disk: r.OnDisk, MustExist: true})
		}
		return places
	}
	places := []Place{{Dir: r.Folder, Disk: r.OnDisk}, {Dir: r.Library}}
	for _, dir := range r.Includes {
		if !jsstr.IsAbs(dir) {
			dir = jsstr.Join(r.Folder, dir)
		}
		places = append(places, Place{Dir: dir, MustExist: true})
	}
	return places
}

// accepts reports whether a search of this kind can find name at all. In a
// PNut search a .spin2 file is the only thing an #include or an OBJ names. In
// an OpenSpin search an OBJ names a file whose name holds ".spin", which the
// compiler adds to a name that has none; an #include names any file.
func (k Kind) accepts(o Order, name string) bool {
	switch {
	case k == Data:
		return true
	case o == OpenSpin:
		return k == Include || strings.Contains(name, ".spin")
	}
	return len(name) >= len(".spin2") && jsstr.LowerASCII(name[len(name)-len(".spin2"):]) == ".spin2"
}

// join is the place joined to name, as the search's order joins them.
func (p Place) join(o Order, name string) string {
	switch {
	case p.AsGiven:
		return name
	case o == OpenSpin:
		return p.Dir + "/" + name
	}
	return jsstr.Join(p.Dir, name)
}

// onDisk returns the folder of the place as the file system spells it: Disk
// when it is given, else Dir with each of its elements looked for in the folder
// above it, an exact spelling first, as a name is. A folder that does not
// exist is returned as written, for the caller to skip or to look in by name.
// Two or more spellings of an element that differ only in case, and none
// exact, are an *AmbiguousError naming the folder.
func (p Place) onDisk(files Files) (string, error) {
	if p.Disk != "" || p.Dir == "" {
		return cmp.Or(p.Disk, p.Dir), nil
	}
	spelt, err := matchCaseAsWritten("", p.Dir, files)
	switch {
	case errors.Is(err, ErrNotFound):
		return p.Dir, nil
	case err != nil:
		return "", named(err, p.Dir)
	}
	return spelt, nil
}

// FolderOnDisk returns the folder dir as files spells it: each element looked
// for in the folder above it, an exact spelling first, then the one spelling
// that differs only in letter case. A folder that is not there comes back as
// written; two spellings and none exact are an *AmbiguousError.
func FolderOnDisk(dir string, files Files) (string, error) {
	return Place{Dir: dir}.onDisk(files)
}

// base is the folder the elements of a name are looked for under, for
// listing it: the same folder join reaches.
func (p Place) base(o Order) string {
	switch {
	case p.AsGiven:
		return ""
	case o == OpenSpin:
		return p.Dir + "/"
	}
	return p.Dir
}

// Files is the file system a search reads. A path that is not absolute is
// relative to wherever the implementation takes it to be, as Tree takes it to
// be relative to its Root.
type Files interface {
	// Exists reports whether path is a file or a folder.
	Exists(path string) bool
	// Names returns the names of the entries of the folder dir.
	Names(dir string) ([]string, error)
}

// ErrNotFound is a name that no place of a search holds.
var ErrNotFound = errors.New("file not found")

// AmbiguousError is a name that a folder holds in no spelling of its own, but
// in two or more spellings that differ from it only in letter case, so no one
// of them can be chosen.
type AmbiguousError struct {
	Name    string   // the name as the program gave it
	Dir     string   // the folder that holds the spellings
	Matches []string // the spellings, sorted
}

func (e *AmbiguousError) Error() string {
	paths := make([]string, len(e.Matches))
	for i, m := range e.Matches {
		paths[i] = jsstr.Join(e.Dir, m)
	}
	list := paths[0]
	if n := len(paths); n > 1 {
		list = strings.Join(paths[:n-1], ", ") + " and " + paths[n-1]
	}
	return "File [" + e.Name + "] is ambiguous: " + list + " differ from it only in letter case"
}

// Found is a file a search found, by the two names it has.
type Found struct {
	// Spec is the place joined to the name as the program wrote it. It is
	// how the file is named to the user: in messages, listings and reports.
	Spec string
	// Path is the place joined to the name as the folders spell it, which is
	// what is opened. It is Spec when every element of the name was spelt
	// exactly.
	Path string
}

// Located is a file a search found, and the name it was found by.
type Located struct {
	Found
	// Rel is the name below the folder the search found the file in, with each
	// element spelt as the folder spells it. A name every folder spells exactly
	// is Rel as it was written; where a spelling differs, a PNut search leaves
	// out the "." and ".." elements and an OpenSpin search keeps them. Path is
	// the folder joined to Rel.
	Rel string
}

// Locate returns the first file, under the places of roots for kind, that
// has the given name.
//
// Letter case does not decide a match, whatever the host's file system does.
// In each place, in turn, every element of the name is looked for in the
// folder above it: an entry spelt exactly as the element is taken first;
// failing that, the one entry whose name differs from it only in letter case.
// When two or more entries differ from it only in case and none is exact, the
// search ends with an *AmbiguousError naming them, and no later place is
// tried. A folder that cannot be listed is looked in by the exact spelling
// alone. A name no place holds is ErrNotFound.
//
// So the file found on a host whose file system ignores case is the file
// found on one whose file system does not, and it is named the same on both.
func Locate(kind Kind, roots Roots, name string, files Files) (Found, error) {
	l, err := LocateAs(kind, roots, name, files)
	return l.Found, err
}

// LocateAs is Locate that also returns the name the file was found by.
func LocateAs(kind Kind, roots Roots, name string, files Files) (Located, error) {
	if !kind.accepts(roots.Order, name) {
		return Located{}, ErrNotFound
	}
	for _, place := range roots.Places(kind) {
		disk := place
		if !place.AsGiven {
			dir, err := place.onDisk(files)
			if err != nil {
				return Located{}, err
			}
			disk.Dir = dir
		}
		if place.MustExist && !files.Exists(disk.Dir) {
			continue
		}
		var spelt string
		var err error
		if roots.Order == OpenSpin {
			spelt, err = matchCaseAsWritten(disk.base(roots.Order), name, files)
		} else {
			spelt, err = matchCase(disk.base(roots.Order), name, files)
		}
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return Located{}, err
		}
		if path := disk.join(roots.Order, spelt); files.Exists(path) {
			found := Located{Found: Found{Spec: place.join(roots.Order, name), Path: path}, Rel: spelt}
			if t, ok := files.(Tree); ok {
				t.found(kind, roots, found)
			}
			return found, nil
		}
	}
	return Located{}, ErrNotFound
}

// matchCase returns name, relative to dir, with each of its elements spelt as
// the folder above it spells it. The name is read as path.join reads it: "."
// is nothing, and ".." takes back the element before it, which is then not
// looked for. A name every folder spells exactly comes back unchanged, so its
// join is what it was before case was ignored.
func matchCase(dir, name string, files Files) (string, error) {
	var elems []string
	for _, e := range strings.FieldsFunc(name, isSeparator) {
		switch {
		case e == ".":
		case e == ".." && len(elems) > 0 && elems[len(elems)-1] != "..":
			elems = elems[:len(elems)-1]
		default:
			elems = append(elems, e)
		}
	}
	lead := ""
	if strings.IndexFunc(name, isSeparator) == 0 {
		lead = "/"
	}
	changed := false
	for i, e := range elems {
		if e == ".." {
			continue
		}
		got, err := matchElement(jsstr.Join(dir, lead+strings.Join(elems[:i], "/")), e, files)
		if err != nil {
			return "", named(err, name)
		}
		if got != e {
			elems[i], changed = got, true
		}
	}
	if !changed {
		return name, nil
	}
	spelt := lead + strings.Join(elems, "/")
	if name != "" && isSeparator(rune(name[len(name)-1])) {
		spelt += "/"
	}
	return spelt, nil
}

// matchCaseAsWritten is matchCase for a name that is opened as it is written,
// with nothing resolved: every element but "." and ".." is looked for, in the
// folder the text before it reaches, and the separators and the "." and ".."
// elements stay where they are.
func matchCaseAsWritten(dir, name string, files Files) (string, error) {
	var spelt strings.Builder
	for start := 0; ; {
		end := len(name)
		if i := strings.IndexFunc(name[start:], isSeparator); i >= 0 {
			end = start + i
		}
		elem := name[start:end]
		if elem != "" && elem != "." && elem != ".." {
			got, err := matchElement(jsstr.Join(dir, spelt.String()), elem, files)
			if err != nil {
				return "", named(err, name)
			}
			elem = got
		}
		spelt.WriteString(elem)
		if end == len(name) {
			return spelt.String(), nil
		}
		spelt.WriteByte(name[end])
		start = end + 1
	}
}

// named gives an *AmbiguousError the whole name the search was for.
func named(err error, name string) error {
	if amb, ok := errors.AsType[*AmbiguousError](err); ok {
		amb.Name = name
	}
	return err
}

// matchElement returns the entry of the folder dir that the element names:
// the entry spelt as it is, or else the one entry that differs from it only in
// letter case. The *AmbiguousError it returns names the element; the caller
// names the whole name.
func matchElement(dir, elem string, files Files) (string, error) {
	names, err := files.Names(dir)
	if err != nil {
		if files.Exists(jsstr.Join(dir, elem)) {
			return elem, nil
		}
		return "", ErrNotFound
	}
	var folded []string
	for _, n := range names {
		if n == elem {
			return elem, nil
		}
		if strings.EqualFold(n, elem) {
			folded = append(folded, n)
		}
	}
	switch len(folded) {
	case 0:
		// What the listing does not show, the file system may still find by
		// the exact spelling, as it would without the listing.
		if files.Exists(jsstr.Join(dir, elem)) {
			return elem, nil
		}
		return "", ErrNotFound
	case 1:
		return folded[0], nil
	}
	slices.Sort(folded)
	return "", &AmbiguousError{Name: elem, Dir: dir, Matches: folded}
}

// isSeparator reports whether r separates the elements of a path on this
// host, as Node's path module takes it to.
func isSeparator(r rune) bool {
	return r == '/' || (r == '\\' && jsstr.Native() == jsstr.Win32)
}
