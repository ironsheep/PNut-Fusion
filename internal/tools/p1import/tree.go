package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// tree is the OBEX All/ folder as staged in the case-sensitive work folder:
// every file, by path and by lower-cased base name, with its digest.
type tree struct {
	root     string              // the staged All/ folder
	files    []string            // every file, slash paths relative to root, in byte order
	digest   map[string]string   // path -> lower-case hex sha256
	size     map[string]int64    // path -> bytes
	byName   map[string][]string // lower-cased base name -> paths, in byte order
	packages map[string][]string // package folder -> its files, in byte order
	tops     []string            // every .spin file (any letter case), in byte order
}

// scanTree reads every file under root and hashes it.
func scanTree(root string) (*tree, error) {
	t := &tree{
		root:     root,
		digest:   map[string]string{},
		size:     map[string]int64{},
		byName:   map[string][]string{},
		packages: map[string][]string{},
	}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return &fs.PathError{Op: "scan", Path: p, Err: fs.ErrInvalid}
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		t.files = append(t.files, rel)
		t.digest[rel] = digestOf(data)
		t.size[rel] = int64(len(data))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(t.files)
	for _, rel := range t.files {
		lname := strings.ToLower(path.Base(rel))
		t.byName[lname] = append(t.byName[lname], rel)
		pkg := packageOf(rel)
		t.packages[pkg] = append(t.packages[pkg], rel)
		if strings.HasSuffix(lname, ".spin") {
			t.tops = append(t.tops, rel)
		}
	}
	return t, nil
}

// abs returns the staged path of rel.
func (t *tree) abs(rel string) string { return filepath.Join(t.root, filepath.FromSlash(rel)) }

// packageOf returns the package folder of a path in All/: its first component.
func packageOf(rel string) string {
	pkg, _, _ := strings.Cut(rel, "/")
	return pkg
}

// digestOf returns the lower-case hex sha256 of data.
func digestOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// version is one content of a file name in the tree: the copies that hold the
// same bytes.
type version struct {
	sha    string
	paths  []string // every copy, in byte order
	source string   // the copy the import takes: the first not in an excluded package, else the first
}

// versions returns the contents of the file name lname (lower-cased base name)
// in rank order: most copies first, ties by the first copy's path. A version
// for which eligible reports false is left out. excluded reports a package
// whose files the import never takes as a source.
func (t *tree) versions(lname string, eligible func(sha string) bool, excluded func(pkg string) bool) []version {
	bySHA := map[string]*version{}
	var order []*version
	for _, rel := range t.byName[lname] {
		h := t.digest[rel]
		v := bySHA[h]
		if v == nil {
			v = &version{sha: h}
			bySHA[h] = v
			order = append(order, v)
		}
		v.paths = append(v.paths, rel)
	}
	var out []version
	for _, v := range order {
		if !eligible(v.sha) {
			continue
		}
		v.source = v.paths[0]
		for _, p := range v.paths {
			if !excluded(packageOf(p)) {
				v.source = p
				break
			}
		}
		out = append(out, *v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i].paths) != len(out[j].paths) {
			return len(out[i].paths) > len(out[j].paths)
		}
		return out[i].paths[0] < out[j].paths[0]
	})
	return out
}

// foldLookup resolves name, a slash path relative to the folder dir of the
// tree, letter case ignored in every component. It returns the path as it is
// spelled in the tree, relative to root, when exactly one file matches.
func (t *tree) foldLookup(dir, name string) (string, bool) {
	want := strings.ToLower(path.Clean(path.Join(dir, name)))
	if strings.HasPrefix(want, "../") || want == ".." {
		return "", false
	}
	var found []string
	for _, rel := range t.byName[path.Base(want)] {
		if strings.ToLower(rel) == want {
			found = append(found, rel)
		}
	}
	if len(found) != 1 {
		return "", false
	}
	return found[0], true
}

// exists reports whether rel is a file of the tree, spelled exactly.
func (t *tree) exists(rel string) bool {
	_, ok := t.digest[rel]
	return ok
}
