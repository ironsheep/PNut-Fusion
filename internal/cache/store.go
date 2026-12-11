// Package cache keeps compiled objects on disk between compiles, so that an
// object a program uses, and whatever it uses in turn, is not compiled again
// while nothing it is made of has changed.
//
// An entry is five files in one flat folder, named by the entry's key (see
// Store.Key) and an extension:
//
//	<key>.bin   the object file, as the compiler made it. Its existence is
//	            what makes an entry a hit.
//	<key>.dep   the manifest: every file the object and the objects below it
//	            were made of, with the SHA-256 of each, and the SHA-256 of the
//	            entry's own .bin, .sym and .dbg. It is read first.
//	<key>.dbg   what a hit replays into the compile that skips the object: its
//	            DEBUG records, the places in the object file that hold their
//	            numbers, and the like. The compiler owns its shape.
//	<key>.sym   the object's names and its tree of children, for the memory
//	            map. The compiler owns its shape.
//	<key>.meta  a pretty-printed note for people. It is never read.
//
// A hit is an entry whose inputs are current and whose files are the ones its
// manifest declares. An entry whose input changed, or whose .bin is missing, is
// a miss, and the compiler compiles the object and stores it again. An entry
// whose files do not match its manifest is damaged, and is refused.
//
// Files are written to a temporary name and renamed into place, the .bin last,
// so a reader sees a file whole or not at all, and several compiles may share
// one folder.
package cache

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Store is a cache folder opened for one compile. Its counts are those of the
// lookups made through it.
type Store struct {
	dir          string
	hits, misses int
	written      int
}

// Open opens the cache folder dir, which must be absolute, creating it and any
// folder above it that is missing. A folder that cannot be created is a
// *DirError.
func Open(dir string) (*Store, error) {
	s := &Store{dir: dir}
	if err := s.ensureDir(); err != nil {
		return nil, err
	}
	return s, nil
}

// Dir is the cache folder, as an absolute path.
func (s *Store) Dir() string { return s.dir }

// Stats returns how many lookups were hits and how many were misses. A lookup
// that found a damaged entry is neither.
func (s *Store) Stats() (hits, misses int) { return s.hits, s.misses }

// Served counts a lookup whose entry the compile used, as a hit.
func (s *Store) Served() { s.hits++ }

// Missed counts a lookup whose entry the compile did not use, because there was
// none or because it could not stand for the object here, as a miss.
func (s *Store) Missed() { s.misses++ }

// Written returns how many entries were stored through the Store.
func (s *Store) Written() int { return s.written }

// ensureDir creates the cache folder, one level at a time, so that a folder
// where creating a level fails (under /proc, say, where mkdir of a missing
// level reports ENOENT) is an ordinary error at the level that failed.
func (s *Store) ensureDir() error {
	var missing []string
	for dir := s.dir; ; {
		if _, err := os.Stat(dir); err == nil {
			break
		}
		missing = append(missing, dir)
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	for i := len(missing) - 1; i >= 0; i-- {
		if err := os.Mkdir(missing[i], 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return &DirError{Action: "create", Dir: s.dir, Err: err}
		}
	}
	return nil
}

// Clear removes the cache folder dir, which must be absolute, and everything
// in it. It reports whether there was a folder to remove.
func Clear(dir string) (bool, error) {
	if _, err := os.Stat(dir); err != nil {
		return false, nil
	}
	if err := os.RemoveAll(dir); err != nil {
		return false, &DirError{Action: "clear", Dir: dir, Err: err}
	}
	return true, nil
}

func (s *Store) path(key, ext string) string { return filepath.Join(s.dir, key+ext) }

// Entry is what is stored for one object.
type Entry struct {
	// Bin is the object file.
	Bin []byte
	// Sym and Dbg are the entry's two payloads. A payload that is nil is not
	// written and not declared: an entry without one is how the entry was
	// made, and a file of that name beside it is not part of it.
	Sym, Dbg []byte
	// Meta is the note for people, nil for none.
	Meta []byte
	// Manifest lists the files the object was made of.
	Manifest []File
}

// depFile is the .dep file.
type depFile struct {
	Version  int       `json:"cacheFormatVersion"`
	Entries  []File    `json:"entries"`
	Sidecars *sidecars `json:"sidecars,omitempty"`
}

// sidecars are the SHA-256 of the files the entry was stored with, in hex. Bin
// is always declared; Sym and Dbg are declared exactly when they were written.
type sidecars struct {
	Bin string `json:"bin"`
	Sym string `json:"sym,omitempty"`
	Dbg string `json:"dbg,omitempty"`
}

// Put stores an entry under key: the payloads, the manifest that declares
// them, the note, and then the .bin. A failure to write is a *DirError.
func (s *Store) Put(key string, e Entry) error {
	if _, err := os.Stat(s.dir); err != nil {
		if err := s.ensureDir(); err != nil {
			return err
		}
	}
	bin := e.Bin
	if bin == nil {
		bin = []byte{}
	}
	decl := &sidecars{Bin: HashBytes(bin)}
	if e.Sym != nil {
		decl.Sym = HashBytes(e.Sym)
	}
	if e.Dbg != nil {
		decl.Dbg = HashBytes(e.Dbg)
	}
	manifest := e.Manifest
	if manifest == nil {
		manifest = []File{}
	}
	dep, err := json.Marshal(depFile{Version: FormatVersion, Entries: manifest, Sidecars: decl})
	if err != nil {
		return err
	}
	for _, f := range []struct {
		ext  string
		data []byte
	}{{".sym", e.Sym}, {".dbg", e.Dbg}, {".dep", dep}, {".meta", e.Meta}, {".bin", bin}} {
		if f.data == nil {
			continue
		}
		if err := s.write(s.path(key, f.ext), f.data); err != nil {
			return &DirError{Action: "write", Dir: s.dir, Err: err}
		}
	}
	s.written++
	return nil
}

// write puts data in the file name, whole or not at all.
func (s *Store) write(name string, data []byte) (err error) {
	tmp, err := os.CreateTemp(s.dir, ".tmp-")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// Hit is an entry found current and whole.
type Hit struct {
	Bin, Sym, Dbg []byte
	// Manifest is the files the entry was made of, which the entry above it
	// folds into its own.
	Manifest []File
}

// Lookup finds the entry stored under key, as Find does, and counts what it
// found: a hit for an entry, a miss for none. A compile that may find the entry
// cannot stand for its object counts the lookup itself, with Find.
func (s *Store) Lookup(key string) (*Hit, error) {
	hit, err := s.Find(key)
	switch {
	case err != nil:
	case hit == nil:
		s.Missed()
	default:
		s.Served()
	}
	return hit, err
}

// Find finds the entry stored under key, and counts nothing.
//
// The entry is a hit, and Find returns it, when every file in its manifest
// still holds what it held and its files match what the manifest declares. A
// changed input, a manifest of another format, or a missing .bin, is a miss,
// and Find returns nil with no error. A file that does not match the
// manifest is a *CorruptError: the entry's inputs are current, so the compile
// is about to trust it, and a damaged cache is never served and never
// recompiled over in silence.
func (s *Store) Find(key string) (*Hit, error) {
	dep, ok := s.readDep(key)
	if !ok || !current(dep.Entries) {
		return nil, nil
	}
	bin, err := os.ReadFile(s.path(key, ".bin"))
	if err != nil {
		return nil, nil
	}
	decl := dep.Sidecars
	if decl == nil || decl.Bin == "" {
		return nil, &CorruptError{File: ".dep"}
	}
	if HashBytes(bin) != decl.Bin {
		return nil, &CorruptError{File: ".bin"}
	}
	sym, err := s.declared(key, ".sym", decl.Sym)
	if err != nil {
		return nil, err
	}
	dbg, err := s.declared(key, ".dbg", decl.Dbg)
	if err != nil {
		return nil, err
	}
	return &Hit{Bin: bin, Sym: sym, Dbg: dbg, Manifest: dep.Entries}, nil
}

// declared reads the payload file of an entry and checks it against the hash
// the manifest declares for it, the empty string for a payload it declares
// none of. A declared file that is missing or differs is corrupt, and so is a
// file that is there but not declared.
func (s *Store) declared(key, ext, hash string) ([]byte, error) {
	data, err := os.ReadFile(s.path(key, ext))
	switch {
	case hash == "" && err == nil:
		return nil, &CorruptError{File: ext}
	case hash == "":
		return nil, nil
	case err != nil || HashBytes(data) != hash:
		return nil, &CorruptError{File: ext}
	}
	return data, nil
}

// readDep reads the entry's manifest. A file that is missing, malformed or of
// another format is no manifest.
func (s *Store) readDep(key string) (depFile, bool) {
	data, err := os.ReadFile(s.path(key, ".dep"))
	if err != nil {
		return depFile{}, false
	}
	var dep depFile
	if err := json.Unmarshal(data, &dep); err != nil || dep.Version != FormatVersion || dep.Entries == nil {
		return depFile{}, false
	}
	return dep, true
}
