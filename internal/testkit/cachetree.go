package testkit

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// CacheTree is a copy of a fixture tree in a folder of its own, with its own
// object cache folder, for the tests that compile it uncached, cold and warm,
// and that change one of its files between the compiles. The fixtures of the
// corpus are never changed: the tests work on the copy.
type CacheTree struct {
	t testing.TB
	// Dir holds the staged files, and CacheDir is the cache folder the cached
	// builds use.
	Dir, CacheDir string
}

// StageCache copies files into a fresh folder. A name is read from the corpus
// folder testdata/p2/CACHE-fixtures unless it is an absolute path, and is
// copied under its base name, so that a data file a program names sits beside
// the program.
func StageCache(t testing.TB, files ...string) *CacheTree {
	t.Helper()
	dir := t.TempDir()
	for _, name := range files {
		src := name
		if !filepath.IsAbs(name) {
			src = filepath.Join(Corpus(t, "p2/CACHE-fixtures"), name)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("testkit: staging %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(name)), data, 0o644); err != nil {
			t.Fatalf("testkit: %v", err)
		}
	}
	return &CacheTree{t: t, Dir: dir, CacheDir: filepath.Join(dir, ".stage-cache")}
}

// NewCacheTree makes a tree of a folder that already holds the files, with a
// cache folder of its own beside them.
func NewCacheTree(t testing.TB, dir string) *CacheTree {
	t.Helper()
	return &CacheTree{t: t, Dir: dir, CacheDir: filepath.Join(dir, ".stage-cache")}
}

// FromCorpus names files of a corpus folder testdata/p2/<rel>, as absolute
// paths StageCache takes.
func FromCorpus(t testing.TB, rel string, names ...string) []string {
	t.Helper()
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = filepath.Join(Corpus(t, "p2/"+rel), name)
	}
	return out
}

// Mutate replaces from with to in a staged file. A mutation that matches
// nothing leaves the source unchanged, the cache correctly hits, and the test
// passes proving nothing, so it fails the test.
func (c *CacheTree) Mutate(name, from, to string) {
	c.t.Helper()
	path := filepath.Join(c.Dir, name)
	data, err := os.ReadFile(path)
	if err != nil {
		c.t.Fatalf("testkit: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, from) {
		c.t.Fatalf("testkit: Mutate: %q not found in %s", from, name)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(text, from, to)), 0o644); err != nil {
		c.t.Fatalf("testkit: %v", err)
	}
}

// Rewrite replaces the whole content of a staged file, which must be there.
func (c *CacheTree) Rewrite(name string, data []byte) {
	c.t.Helper()
	path := filepath.Join(c.Dir, name)
	if _, err := os.Stat(path); err != nil {
		c.t.Fatalf("testkit: Rewrite: %v", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		c.t.Fatalf("testkit: %v", err)
	}
}

// Touch moves the modification time of a staged file on, changing no byte.
func (c *CacheTree) Touch(name string) {
	c.t.Helper()
	later := time.Now().Add(10 * time.Second)
	if err := os.Chtimes(filepath.Join(c.Dir, name), later, later); err != nil {
		c.t.Fatalf("testkit: %v", err)
	}
}

// Run runs the command in the staged folder with the arguments given.
func (c *CacheTree) Run(args ...string) Result { return Run(c.Dir, args...) }

// Read returns a file of the staged folder, nil when it is not there.
func (c *CacheTree) Read(name string) []byte {
	data, _ := os.ReadFile(filepath.Join(c.Dir, name))
	return data
}

// Entries returns the names of the files with the extension ext in the cache
// folder dir, which is the tree's own when dir is empty, in order.
func (c *CacheTree) Entries(dir, ext string) []string {
	c.t.Helper()
	if dir == "" {
		dir = c.CacheDir
	}
	names, err := filepath.Glob(filepath.Join(dir, "*"+ext))
	if err != nil {
		c.t.Fatalf("testkit: %v", err)
	}
	return names
}

// Kind is how a build uses the cache.
type Kind int

const (
	// Uncached builds with no cache.
	Uncached Kind = iota
	// Cold builds with the cache emptied first, filling it.
	Cold
	// Warm builds with the cache as it is.
	Warm
)

// Build is what one build left: its outputs, the exit code and the text it
// wrote, and the cache's counts when it printed them.
type Build struct {
	Result
	// Bin, Lst, Map and Obj are the files the build wrote, nil for a file it
	// did not write.
	Bin, Lst, Map, Obj []byte
	// Hits and Misses are the counts of the "Object cache:" line, -1 when the
	// build printed none.
	Hits, Misses int
}

var cacheCounts = regexp.MustCompile(`Object cache: (\d+) hit\(s\), (\d+) miss\(es\)`)

// Build compiles entry, a staged .spin2 file, writing its listing, memory map
// and object file as well as its binary, with the flags given. The outputs of
// an earlier build are removed first, so what is read is this build's.
func (c *CacheTree) Build(kind Kind, entry string, flags ...string) *Build {
	c.t.Helper()
	base := entry[:len(entry)-len(filepath.Ext(entry))]
	exts := []string{".bin", ".lst", ".map", ".obj"}
	for _, ext := range exts {
		_ = os.Remove(filepath.Join(c.Dir, base+ext))
	}
	args := append([]string{"-q", "-l", "-m", "-O"}, flags...)
	switch kind {
	case Cold:
		args = append(args, "--cache", "--cache-clear", "--cache-dir", c.CacheDir)
	case Warm:
		args = append(args, "--cache", "--cache-dir", c.CacheDir)
	case Uncached:
	}
	args = append(args, "--", entry)
	b := &Build{Result: Run(c.Dir, args...), Hits: -1, Misses: -1}
	if m := cacheCounts.FindStringSubmatch(b.Stdout); m != nil {
		b.Hits, _ = strconv.Atoi(m[1])
		b.Misses, _ = strconv.Atoi(m[2])
	}
	for i, dst := range []*[]byte{&b.Bin, &b.Lst, &b.Map, &b.Obj} {
		if data, err := os.ReadFile(filepath.Join(c.Dir, base+exts[i])); err == nil {
			*dst = data
		}
	}
	return b
}
