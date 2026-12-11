// Package archive makes the project zip that --archive writes: every file a
// build read, each at the place a build from the unpacked archive looks for it,
// behind a _README_.txt that names the project, the day, the tool and the
// object tree.
//
// The package knows nothing of either chip. A build hands it the object tree
// and the files it read, each with the place it belongs at, from the compile;
// Build takes each file's bytes from the build, or reads them, and writes the
// zip. Its bytes depend on the files, the clock it is given and
// the version it is given, and on nothing about the host: the README is CRLF
// text, each entry's time is the file's own in UTC, and every entry carries the
// same permission bits.
package archive

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// ReadmeName is the name of the first entry of every archive.
const ReadmeName = "_README_.txt"

// Node is one object of the program's tree: the name of its file, and the
// objects its OBJ declarations name, in order. A file an OBJ block names more
// than once is a node for each declaration.
type Node struct {
	File     string
	Children []*Node
}

// Project is what an archive is made of.
type Project struct {
	// Name is the project's name: the top file's name without its extension.
	Name string
	// Tree is the object tree of the program, the README's body.
	Tree *Node
	// Files are the files the build read, in the order they go in the archive:
	// the top source first.
	Files []File
	// Tool is the line of the README that says which program made it, such as
	// "pnut-fusion v0.2.0".
	Tool string
	// Now is when the archive is made: the README's date, and the time of its
	// entry.
	Now time.Time
}

// File is one file of a build and the place a rebuild from the archive looks
// for it.
type File struct {
	// Path is the file on disk.
	Path string
	// Name is the path the file is stored at, slash separated and relative to
	// the archive's root. A name that is empty is the base name of Path; a name
	// that is absolute, or leads out of the root, is an *OutsideError.
	Name string
	// Data and Modified are the bytes of the file and its modification time, as
	// the build read them. A file with no Data is read from Path, with the time
	// it has there.
	Data     []byte
	Modified time.Time
}

// contents are what a file holds and when it was last changed.
type contents struct {
	data     []byte
	modified time.Time
}

// ClashError is two files of one build that would be stored under the same
// name: they have the same path in the archive, in any letter case, and
// different bytes. An archive unpacked on a file system that ignores case, or
// that holds one file of a name, could keep only one of them.
type ClashError struct {
	// Name is the entry name of the first file.
	Name          string
	First, Second string
}

func (e *ClashError) Error() string {
	return fmt.Sprintf("two files would be stored as %q with different contents: %s and %s", e.Name, e.First, e.Second)
}

// FileName is the name of the zip of the project called name, made at now: the
// project, the day and the minute, as in top-Archive-Date-2026.03.04-Time-05.06.zip.
func FileName(name string, now time.Time) string {
	return fmt.Sprintf("%s-Archive-Date-%s-Time-%s.zip", name, now.Format("2006.01.02"), now.Format("15.04"))
}

// entry is one file of the archive: the name it is stored under, where it came
// from, and what it held.
type entry struct {
	name, path string
	data       []byte
	modified   time.Time
}

// Build returns the zip of p. The README comes first, then the files in the
// order p lists them, each under its Name. Two files stored under one name and
// with the same bytes are stored once; names are compared without regard to
// letter case, folders included. Two files of one name and different bytes are
// a *ClashError, and no zip is made; the same holds for a file that would be
// stored under the README's name, or as a folder of another entry. A file whose
// name is outside the archive's root is an *OutsideError. Entry names use "/",
// and never hold "..", begin with "/" or carry a drive.
func Build(p Project) ([]byte, error) {
	entries, err := collect(p.Files)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	readme := []byte(Readme(p))
	if err := put(zw, ReadmeName, readme, p.Now); err != nil {
		return nil, err
	}
	for _, e := range entries {
		if err := put(zw, e.name, e.data, e.modified); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// OutsideError is a file whose place, where a rebuild from the archive would
// look for it, is outside the archive's root: no archive can hold it there.
type OutsideError struct {
	Path string
}

func (e *OutsideError) Error() string {
	return fmt.Sprintf("%s is not under the source's folder or an include folder, so the archive could not keep it where a rebuild would find it", e.Path)
}

// entryName is the name f is stored under: its Name, cleaned, or the base name
// of its path when it has none.
func entryName(f File) (string, error) {
	name := f.Name
	if name == "" {
		return filepath.Base(f.Path), nil
	}
	name = path.Clean(name)
	if !fs.ValidPath(name) || name == "." || filepath.VolumeName(name) != "" {
		return "", &OutsideError{Path: f.Path}
	}
	return name, nil
}

// collides returns the entry already kept whose name is a folder of key, or
// that key is a folder of, as "a" and "a/b" are: no file system keeps both.
func collides(key string, entries []entry) (entry, bool) {
	for _, e := range entries {
		k := strings.ToLower(e.name)
		if strings.HasPrefix(k, key+"/") || strings.HasPrefix(key, k+"/") {
			return e, true
		}
	}
	return entry{}, false
}

// collect reads the files and applies the rules for names. The key of a name
// is the whole of its path in lower case, which is how names that differ only
// in case, in a file or in a folder, meet.
func collect(files []File) ([]entry, error) {
	var entries []entry
	byKey := map[string]int{}
	onDisk := map[string]contents{}
	for _, f := range files {
		p := filepath.Clean(f.Path)
		name, err := entryName(f)
		if err != nil {
			return nil, err
		}
		key := strings.ToLower(name)
		if key == strings.ToLower(ReadmeName) {
			return nil, &ClashError{Name: ReadmeName, First: "(the README the archive writes)", Second: p}
		}
		c := contents{f.Data, f.Modified}
		if f.Data == nil {
			var ok bool
			if c, ok = onDisk[p]; !ok {
				if c, err = readFile(p); err != nil {
					return nil, err
				}
				onDisk[p] = c
			}
		}
		if at, ok := byKey[key]; ok {
			if !bytes.Equal(entries[at].data, c.data) {
				return nil, &ClashError{Name: entries[at].name, First: entries[at].path, Second: p}
			}
			continue
		}
		if e, ok := collides(key, entries); ok {
			return nil, &ClashError{Name: name, First: e.path, Second: p}
		}
		byKey[key] = len(entries)
		entries = append(entries, entry{name: name, path: p, data: c.data, modified: c.modified})
	}
	return entries, nil
}

// readFile reads the file at path, and takes its modification time first, so
// that the time is no later than the bytes.
func readFile(path string) (contents, error) {
	info, err := os.Stat(path)
	if err != nil {
		return contents{}, err
	}
	data, err := os.ReadFile(path)
	return contents{data, info.ModTime()}, err
}

// permission is the mode every entry carries, so that the archive does not
// take the mode of the host's files.
const permission = 0o644

// put adds an entry. The time is stored in UTC, which the zip's extended
// timestamp keeps to the second whatever the host's zone.
func put(zw *zip.Writer, name string, data []byte, modified time.Time) error {
	h := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: modified.UTC()}
	h.SetMode(permission)
	w, err := zw.CreateHeader(h)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// Unpack writes the files of the zip data, the README excepted, into the
// folder dir, each at its entry name, as an unzip would. A name that is not a
// local path is refused.
func Unpack(data []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if f.Name == ReadmeName {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(f.Name)) {
			return fmt.Errorf("the archive holds %q, which is not a path below its folder", f.Name)
		}
		to := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		body, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(to, body, 0o644); err != nil {
			return err
		}
	}
	return nil
}
