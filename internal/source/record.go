package source

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Read is one read of a file by a compile, with how the search that led to it
// found the file.
type Read struct {
	// Path is the absolute path the file was read from.
	Path string
	// Rel is the name the search found the file by, below the folder it found
	// it in, as that folder spells it, without a leading "/" (Located.Rel). The
	// top source is named by its base name.
	Rel string
	// Beside is the index, in the same list, of the read of the file whose
	// folder the name was searched in (Roots.Beside), or -1 for a name searched
	// in the folder of the top source or in the working folder.
	Beside int
	// Kind is the kind of file the search was for.
	Kind Kind
	// Data is the bytes read and Modified the file's modification time, taken
	// before the bytes were.
	Data     []byte
	Modified time.Time
}

// A Recorder is told, by a Tree that holds it, of every search that finds a
// file and every read of a file through the Tree, and keeps the reads in the
// order they happened. A read is joined to the search that found its file: the
// search for a name is followed at once by the read of what it found, and a
// file read with no search before it has no folder to be found in. A compile
// that is not recording has no Recorder, and does none of this.
type Recorder struct {
	top string

	mu      sync.Mutex
	reads   []Read
	pending map[string]search // by the absolute path of the file found
}

// search is what a search that found a file says of it, until the file is read.
type search struct {
	kind   Kind
	rel    string
	beside int
}

// NewRecorder returns a Recorder for a compile of the source at the absolute
// path top: each read of that file is named by its base name and lies beside no
// other file, however a search called it.
func NewRecorder(top string) *Recorder {
	return &Recorder{top: top, pending: make(map[string]search)}
}

// Reads returns the files the compile read, in the order it read them.
func (r *Recorder) Reads() []Read {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Read(nil), r.reads...)
}

// found notes that a search for a file of the kind found it at path, by the
// name rel, in the folder of the file read at beside, if it names one: the
// latest read of that path, which is the file whose directive is being handled.
func (r *Recorder) found(kind Kind, path, rel, beside string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	at := -1
	if beside != "" {
		for i := len(r.reads) - 1; i >= 0; i-- {
			if r.reads[i].Path == beside {
				at = i
				break
			}
		}
	}
	// A name is read below the folder it was found in, whatever that folder
	// was: a leading "/" does not make it absolute.
	r.pending[path] = search{kind: kind, rel: strings.TrimLeft(rel, "/"), beside: at}
}

// read reads the file at path, which a search found just before unless it is
// the top source, and records what it read.
func (r *Recorder) read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	rd := Read{Path: path, Beside: -1, Data: data, Modified: info.ModTime()}
	if s, ok := r.pending[path]; ok {
		rd.Kind, rd.Rel, rd.Beside = s.kind, s.rel, s.beside
		delete(r.pending, path)
	}
	if path == r.top {
		// A P1 compile searches for its top source as for any file, by the name
		// it was given.
		rd.Kind, rd.Rel, rd.Beside = Include, filepath.Base(path), -1
	}
	r.reads = append(r.reads, rd)
	return data, nil
}
