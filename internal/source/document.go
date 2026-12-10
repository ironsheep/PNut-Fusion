package source

import "github.com/ironsheep/PNut-Fusion/internal/jsstr"

// Line is one line of preprocessed text and where it came from.
type Line struct {
	Text string
	Num  int // line number in the file the line came from, from 1
	File int // ID of the document of that file
}

// Document is a source file after preprocessing.
type Document struct {
	// ID tells the document from the others of one compile. Every line of
	// the document that came from its own file carries it as Line.File.
	ID int
	// Dir and Base are the folder and the name of the file as it was
	// reached (the folder as typed, or as the search that found it wrote
	// it). Diagnostics name the file Spec.
	Dir, Base string
	// Path is the absolute path of the file, the document's identity.
	Path string
	// Lines is the text that goes on to the lexer. Lines of files the
	// document included are among them, each carrying its own file.
	Lines []Line
	// Written is the file as it was read, before preprocessing: the line
	// numbered n is Written[n-1]. It is empty for a document that was not
	// read from a file.
	Written []string
	// Includes are the absolute paths, with links followed, of the files the
	// document kept with #include, nested ones included, in the order they
	// were reached. A file
	// reached more than once is listed each time.
	Includes []string
	// Version is the Spin2 language version the file selects, or the lowest
	// version when it selects none.
	Version int
}

// Spec is the file's name as diagnostics show it.
func (d *Document) Spec() string { return jsstr.Join(d.Dir, d.Base) }

// LineCount is the number of lines the document holds after preprocessing.
func (d *Document) LineCount() int { return len(d.Lines) }

// LineAt returns the line at index i of the preprocessed text, or a line
// with no text, file and number -1 when i is out of range. (PNut-TS
// rawLineAt.)
func (d *Document) LineAt(i int) Line {
	if i < 0 || i >= len(d.Lines) {
		return Line{Num: -1, File: -1}
	}
	return d.Lines[i]
}

// LastLineNumber is the line number of the document's last line, which is
// the number in whichever file that line came from. It is 0 for a document
// with no lines.
func (d *Document) LastLineNumber() int {
	if len(d.Lines) == 0 {
		return 0
	}
	return d.Lines[len(d.Lines)-1].Num
}

// SourceLineAt (PNut-TS sourceLineAt) returns the text of line i+1 of the file
// with the given ID, for the text of a DEBUG statement. Preprocessing can leave several lines
// with one number in a file, because a line that was changed also leaves
// the original behind as a comment; the last of them is the one returned.
// Lines of other files, whose numbers are their own, are never taken, and an
// out-of-range i, or a number no line of that file has, gives a line with no
// text, file and number -1.
func (d *Document) SourceLineAt(i, file int) Line {
	found := Line{Num: -1, File: -1}
	if i < 0 || i >= d.LastLineNumber() {
		return found
	}
	for _, line := range d.Lines {
		if line.Num == i+1 && line.File == file {
			found = line
		}
	}
	return found
}

// Registry holds the documents of one compile and numbers them. A document
// is found again only by the absolute path of its file, so a/x.spin2 and
// b/x.spin2 are two documents, and an object named "x" is the file of that
// name only when it is that file.
//
// The text of an #include is kept apart, as one document for each place the
// file is included: it is text in its includer, never an object, so it is
// not found by path and an OBJ never takes it for its own file.
type Registry struct {
	docs     []*Document
	includes []*Document
	byPath   map[string]*Document
	next     int
}

// NewID returns the next document ID. The first is 0.
func (r *Registry) NewID() int {
	id := r.next
	r.next++
	return id
}

// Lookup returns the document registered for the file at path.
func (r *Registry) Lookup(path string) (*Document, bool) {
	d, ok := r.byPath[path]
	return d, ok
}

// Add registers d after the documents already there. A document whose file
// is registered already is not added.
func (r *Registry) Add(d *Document) {
	r.add(d, false)
}

// AddTop registers d, the document of the file being compiled, ahead of the
// documents already there, which are the files it included.
func (r *Registry) AddTop(d *Document) {
	r.add(d, true)
}

// AddInclude registers d, one occurrence of an #include. It is found again
// only by its ID, and an occurrence of a file already registered is another
// document.
func (r *Registry) AddInclude(d *Document) {
	r.includes = append(r.includes, d)
}

func (r *Registry) add(d *Document, first bool) {
	if _, dup := r.byPath[d.Path]; dup {
		return
	}
	if r.byPath == nil {
		r.byPath = make(map[string]*Document)
	}
	r.byPath[d.Path] = d
	if first {
		r.docs = append([]*Document{d}, r.docs...)
	} else {
		r.docs = append(r.docs, d)
	}
}

// Documents returns the registered documents in order.
func (r *Registry) Documents() []*Document { return r.docs }

// ByID returns the registered document with the given ID, an include
// occurrence among them.
func (r *Registry) ByID(id int) (*Document, bool) {
	for _, list := range [][]*Document{r.docs, r.includes} {
		for _, d := range list {
			if d.ID == id {
				return d, true
			}
		}
	}
	return nil, false
}
