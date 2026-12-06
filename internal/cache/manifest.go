package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// File is one input a cached object was built from, and what it held when the
// object was stored: the file's absolute path and the SHA-256 of its bytes, in
// hex. Content decides and not the modification time, because a fresh
// checkout, a CI job and a container mount all rewrite times without changing
// a byte, and a false match is a wrong binary served as right.
type File struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
}

// HashBytes is the SHA-256 of data, in hex.
func HashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// FileOf returns the manifest entry of the file at path, which it reads.
func FileOf(path string) (File, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return File{}, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return File{}, err
	}
	return File{Path: abs, Hash: HashBytes(data)}, nil
}

// Merge joins manifests into one with an entry for each path, the last of a
// path's entries standing, in order of path. A file reached through more than
// one parent is listed by each, which is ordinary and not worth reporting;
// listed once, it is hashed once when an entry is checked.
func Merge(manifests ...[]File) []File {
	byPath := make(map[string]File)
	for _, m := range manifests {
		for _, f := range m {
			byPath[f.Path] = f
		}
	}
	out := make([]File, 0, len(byPath))
	for _, f := range byPath {
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// current reports whether every listed file still holds the bytes it held when
// the entry was stored. A file that is gone or cannot be read is not current:
// the entry cannot be shown to be right, and an entry that cannot is not
// served.
func current(files []File) bool {
	for _, f := range files {
		data, err := os.ReadFile(f.Path)
		if err != nil || HashBytes(data) != f.Hash {
			return false
		}
	}
	return true
}
