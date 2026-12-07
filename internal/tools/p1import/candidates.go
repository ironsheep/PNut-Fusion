package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// The shared include folders of PROGRAMS, as the manifest names them.
const (
	libDir  = "lib"
	lib2Dir = "lib2"
)

// readFile is one file a top's compile opens: a file of its package, or a file
// of a shared include folder under the spelling the compile asked for.
type readFile struct {
	area string // "" for the package, else libDir or lib2Dir
	rel  string // for the package, the path in All/; for a shared folder, the spelling
	sha  string
	src  string // the path in All/ the bytes come from
}

// candidate is a top that compiles, or fails for a language reason, with what
// its compiles read and did in the tree.
type candidate struct {
	top         string
	inTree      []outcome // one per programModes, run in the package as the tree holds it
	reads       []readFile
	probes      []string // package paths a compile tried to open and could not
	readsDiffer bool     // the default and the unused compiles read different files
	outside     []string // files opened outside the package and the shared folders
	proofErr    string   // why the read-set proof failed; "" when it passed
}

// includes returns the include folders a run of c names, relative to its case
// folder: lib2/ ahead of lib/ when it reads lib2/, lib/ when it reads lib/.
func (c *candidate) includes() []string {
	var lib, lib2 bool
	for _, r := range c.reads {
		lib = lib || r.area == libDir
		lib2 = lib2 || r.area == lib2Dir
	}
	switch {
	case lib2:
		return []string{"../" + lib2Dir, "../" + libDir}
	case lib:
		return []string{"../" + libDir}
	}
	return nil
}

// foldKey identifies c's read set: the top's name and every file it reads,
// by its path from the top's folder and its digest. Two tops with the same
// key compile the same bytes under the same names, so they are one case.
func (c *candidate) foldKey() string {
	dir := path.Dir(c.top)
	items := make([]string, 0, len(c.reads))
	for _, r := range c.reads {
		name := r.area + "/" + r.rel
		if r.area == "" {
			name = relFrom(dir, r.rel)
		}
		items = append(items, name+"\x00"+r.sha)
	}
	sort.Strings(items)
	return path.Base(c.top) + "\x01" + strings.Join(items, "\x01")
}

// relFrom returns the slash path rel as seen from the folder dir.
func relFrom(dir, rel string) string {
	if dir == "." || dir == "" {
		return rel
	}
	d, r := strings.Split(dir, "/"), strings.Split(rel, "/")
	i := 0
	for i < len(d) && i < len(r)-1 && d[i] == r[i] {
		i++
	}
	return strings.Repeat("../", len(d)-i) + strings.Join(r[i:], "/")
}

// systemPath reports a file the dynamic loader or C library opens, which is
// no input of the compile.
func systemPath(p string) bool {
	for _, prefix := range []string{"/etc/", "/lib", "/usr/", "/proc/", "/sys/", "/dev/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// traceCandidate runs every program run of top in its package as the tree
// holds it, against the shared folders inc (libDir, lib2Dir in order), and
// traces the default and the unused compile for the files they open.
func (p *pipeline) traceCandidate(top string, inc []string) (*candidate, error) {
	c := &candidate{top: top, inTree: make([]outcome, len(programModes))}
	var abs []string
	for _, d := range inc {
		abs = append(abs, p.sharedAbs(d))
	}
	seen := map[string]bool{}
	var sets [2]map[string]bool
	for i, run := range programRuns(path.Base(top), abs) {
		root, work, err := p.sb.inTree(p.t, top)
		if err != nil {
			return nil, err
		}
		if i >= 2 {
			c.inTree[i], err = p.c.compile(work, run)
			_ = os.RemoveAll(root)
			if err != nil {
				return nil, err
			}
			continue
		}
		o, accesses, err := p.c.trace(work, run, filepath.Join(root, ".strace.log"))
		if err != nil {
			_ = os.RemoveAll(root)
			return nil, err
		}
		c.inTree[i] = o
		sets[i] = map[string]bool{}
		for _, a := range accesses {
			rf, probe, ok, err := p.placeAccess(root, a)
			if err != nil {
				_ = os.RemoveAll(root)
				return nil, fmt.Errorf("%s: %w", top, err)
			}
			switch {
			case probe != "":
				if !seen["?"+probe] {
					seen["?"+probe] = true
					c.probes = append(c.probes, probe)
				}
			case ok:
				key := rf.area + "/" + rf.rel
				sets[i][key] = true
				if !seen[key] {
					seen[key] = true
					c.reads = append(c.reads, rf)
				}
			case !systemPath(a.path) && a.ok:
				c.outside = append(c.outside, a.path)
			}
		}
		_ = os.RemoveAll(root)
	}
	c.readsDiffer = len(sets[0]) != len(sets[1])
	for k := range sets[0] {
		c.readsDiffer = c.readsDiffer || !sets[1][k]
	}
	return c, nil
}

// placeAccess maps one traced open in a sandbox rooted at root to a read file
// (ok), or to a package path the compile probed and did not find (probe).
func (p *pipeline) placeAccess(root string, a access) (rf readFile, probe string, ok bool, err error) {
	if rel, err := filepath.Rel(root, a.path); err == nil && !strings.HasPrefix(rel, "..") {
		rel = filepath.ToSlash(rel)
		if !a.ok {
			return readFile{}, rel, false, nil
		}
		if !p.t.exists(rel) {
			return readFile{}, "", false, fmt.Errorf("opened %s, which is not a file of the tree", rel)
		}
		return readFile{rel: rel, sha: p.t.digest[rel], src: rel}, "", true, nil
	}
	for _, area := range []string{libDir, lib2Dir} {
		if filepath.Dir(a.path) != p.sharedAbs(area) {
			continue
		}
		if !a.ok {
			return readFile{}, "", false, nil
		}
		spelling := filepath.Base(a.path)
		v, err := p.sharedVersion(area, spelling)
		if err != nil {
			return readFile{}, "", false, err
		}
		return readFile{area: area, rel: spelling, sha: v.sha, src: v.source}, "", true, nil
	}
	return readFile{}, "", false, nil
}

// sharedAbs returns the work folder of the shared folder area.
func (p *pipeline) sharedAbs(area string) string {
	if area == lib2Dir {
		return p.res.lib2
	}
	return p.res.lib
}

// sharedVersion returns the version the shared folder area holds under
// spelling.
func (p *pipeline) sharedVersion(area, spelling string) (version, error) {
	lname := strings.ToLower(spelling)
	index, ok := p.res.choice[lname], p.res.spellings[lname][spelling]
	if area == lib2Dir {
		index, ok = p.res.lib2Pick[lname]
	}
	if !ok {
		return version{}, fmt.Errorf("%s/%s was opened but never placed", area, spelling)
	}
	return p.res.ranking(lname)[index], nil
}

// stageReadSet lays out only the files c read in a fresh folder, as the
// corpus holds them: the package files under caseName, relative to the top's
// folder, and the shared files under the spelling read. It returns the case
// folder in the copy, or an error naming a file that lies outside the top's
// folder.
func (p *pipeline) stageReadSet(c *candidate, caseName string, content func(rf readFile) ([]byte, error)) (root, work string, err error) {
	root, err = p.sb.fresh()
	if err != nil {
		return "", "", err
	}
	work = filepath.Join(root, caseName)
	if err := os.MkdirAll(work, 0o755); err != nil {
		return "", "", err
	}
	dir := path.Dir(c.top)
	for _, rf := range c.reads {
		dst := filepath.Join(root, rf.area, rf.rel)
		if rf.area == "" {
			rel := relFrom(dir, rf.rel)
			if strings.HasPrefix(rel, "../") {
				return root, "", fmt.Errorf("reads %s, outside its folder", rf.rel)
			}
			dst = filepath.Join(work, filepath.FromSlash(rel))
		}
		data, err := content(rf)
		if err != nil {
			return root, "", err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return root, "", err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return root, "", err
		}
	}
	return root, work, nil
}

// prove copies only the files c read into a fresh folder laid out as the
// corpus will hold them and requires every program run there to reproduce its
// outcome in the tree byte for byte.
func (p *pipeline) prove(c *candidate, caseName string) error {
	root, work, err := p.stageReadSet(c, caseName, p.sourceBytes)
	if root != "" {
		defer removeScratch(root)
	}
	if err != nil {
		c.proofErr = err.Error()
		return nil
	}
	for i, run := range programRuns(path.Base(c.top), c.includes()) {
		o, err := p.c.compile(work, run)
		if err != nil {
			return err
		}
		if !c.inTree[i].equal(o) {
			c.proofErr = fmt.Sprintf("%s: %s", modeName(i), c.inTree[i].diff(o))
			return nil
		}
	}
	return nil
}

// sourceBytes returns the bytes of a read file as the tree holds them.
func (p *pipeline) sourceBytes(rf readFile) ([]byte, error) {
	return os.ReadFile(p.t.abs(rf.src))
}

// modeName names the run of programModes at index i, as the manifest writes
// its terms.
func modeName(i int) string {
	var terms []string
	for _, t := range programModes[i] {
		terms = append(terms, string(t))
	}
	return strings.Join(terms, " ")
}

// unusedMode reports whether the run of programModes at index i compiles with
// unused method elimination.
func unusedMode(i int) bool {
	for _, t := range programModes[i] {
		if t == p1corpus.Unused {
			return true
		}
	}
	return false
}
