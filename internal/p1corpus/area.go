package p1corpus

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Load reads the manifest of the area directory dir and checks the directory
// against it (Verify). When the manifest carries a no-golden marker or a
// corrects= list it also reads the defect ledger (FindLedger) and checks
// every marker against it (Manifest.Check); a missing or unreadable ledger
// fails the load. It returns the manifest only when every check passes.
//
// The expected files are accepted here by their suffix alone: which run each
// belongs to is decided by the golden names, which the harness's naming rule
// gives (Manifest.VerifyExpected).
func Load(dir string) (*Manifest, error) {
	m, err := ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		return nil, err
	}
	if m.needsLedger() {
		name, err := FindLedger(dir)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m.Name, err)
		}
		l, err := ReadLedger(name)
		if err != nil {
			return nil, err
		}
		if err := m.Check(l); err != nil {
			return nil, err
		}
	}
	if err := m.Verify(dir); err != nil {
		return nil, err
	}
	return m, nil
}

// Verify checks the area directory dir against the manifest:
//   - every folder of dir is a case or holds a shared folder, every shared
//     folder exists, and so does the folder of every case that names a file;
//     a case whose inputs are all generated may have no folder, since git
//     holds no empty folder and the harness makes it in its staging copy;
//   - every file the manifest names exists, under exactly that name, whatever
//     the host's case rules;
//   - every stub a file step adds exists in its case's StubDir;
//   - every file in dir is named, apart from the manifest itself, the
//     provenance record of the expected files (ProvenanceName), the .GOLD,
//     .EXPECT and .EXPECT-ABSENT files in a case folder, and hidden files;
//   - no generated input is present;
//   - every run's working folder exists, and every include folder lies in its
//     case or in a shared folder;
//   - nothing is a symbolic link.
//
// It reports every problem it finds, each naming the path concerned.
func (m *Manifest) Verify(dir string) error {
	tree, err := scan(dir)
	if err != nil {
		return err
	}
	v := verifier{area: filepath.Base(dir), tree: tree}
	v.errs = append(v.errs, tree.problems...)

	cases := map[string]bool{}
	for _, c := range m.Cases {
		cases[c.Name] = true
	}
	sharedTop := map[string]bool{}
	for _, s := range m.Shared {
		top, _, _ := strings.Cut(s.Dir, "/")
		sharedTop[top] = true
	}
	for _, d := range sortedKeys(tree.dirs) {
		if !strings.Contains(d, "/") && !cases[d] && !sharedTop[d] {
			v.errorf(d, "folder has no manifest entry")
		}
	}

	named := map[string]bool{ManifestName: true, ProvenanceName: true}
	for _, c := range m.Cases {
		v.verifyCase(c, m.Shared, named)
	}
	for _, s := range m.Shared {
		if !tree.dirs[s.Dir] {
			v.errorf(s.Dir, "shared folder is missing")
			continue
		}
		for _, f := range s.Files {
			rel := s.Dir + "/" + f
			named[rel] = true
			if !tree.files[rel] {
				v.errorf(rel, "named file is missing")
			}
		}
	}

	for _, f := range sortedKeys(tree.files) {
		if named[f] {
			continue
		}
		if top, _, inFolder := strings.Cut(f, "/"); inFolder && cases[top] && (strings.HasSuffix(f, goldSuffix) || isExpected(f)) {
			continue
		}
		v.errorf(f, "file is not named by the manifest")
	}
	return errors.Join(v.errs...)
}

type verifier struct {
	area string
	tree *tree
	errs []error
}

func (v *verifier) errorf(rel, format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf("%s/%s: %s", v.area, rel, fmt.Sprintf(format, args...)))
}

func (v *verifier) verifyCase(c Case, shared []Shared, named map[string]bool) {
	if !v.tree.dirs[c.Name] && len(c.Files) > 0 {
		v.errorf(c.Name, "case folder is missing")
		return
	}
	for _, f := range c.Files {
		rel := c.Name + "/" + f
		named[rel] = true
		if !v.tree.files[rel] {
			v.errorf(rel, "named file is missing")
		}
	}
	for _, g := range c.Generated {
		rel := c.Name + "/" + g.Path
		if v.tree.files[rel] {
			v.errorf(rel, "generated input is present; it is made by %s, not committed", g.Generator)
		}
	}
	for _, s := range c.Steps {
		if s.Rewrite.Kind != RewriteFile {
			continue
		}
		rel := c.Name + "/" + StubDir + "/" + s.Rewrite.Stub
		named[rel] = true
		if !v.tree.files[rel] {
			v.errorf(rel, "stub of the step on line %d is missing", s.Line)
		}
	}
	for _, r := range c.Runs {
		work := c.Name
		if r.Dir != "" {
			work = c.Name + "/" + r.Dir
			if !v.tree.dirs[work] {
				v.errorf(work, "working folder of the run on line %d is missing", r.Line)
				continue
			}
		}
		for _, inc := range r.Values(Include) {
			v.verifyInclude(c, r, work, inc, shared)
		}
	}
}

// verifyInclude requires an include folder to exist in the area, inside the
// run's case or inside a shared folder.
func (v *verifier) verifyInclude(c Case, r Run, work, inc string, shared []Shared) {
	target := path.Join(work, inc)
	if !isLocal(target) {
		v.errorf(c.Name, "include %s of the run on line %d leaves the area directory", inc, r.Line)
		return
	}
	if !v.tree.dirs[target] {
		v.errorf(target, "include folder of the run on line %d is missing", r.Line)
		return
	}
	if strings.HasPrefix(target, c.Name+"/") {
		return
	}
	for _, s := range shared {
		if target == s.Dir || strings.HasPrefix(target, s.Dir+"/") {
			return
		}
	}
	v.errorf(target, "include folder of case %s (line %d) is neither in the case nor a shared folder", c.Name, r.Line)
}

// tree is what scan found in an area directory: slash paths relative to it.
type tree struct {
	files    map[string]bool
	dirs     map[string]bool
	problems []error
}

// scan lists the files and folders under dir by their names as stored, so a
// lookup is exact even on a case-insensitive file system. Hidden entries are
// skipped; a symbolic link is a problem.
func scan(dir string) (*tree, error) {
	t := &tree{files: map[string]bool{}, dirs: map[string]bool{}}
	area := filepath.Base(dir)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == dir {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		switch {
		case strings.HasPrefix(d.Name(), "."):
			if d.IsDir() {
				return filepath.SkipDir
			}
		case d.Type()&fs.ModeSymlink != 0:
			t.problems = append(t.problems, fmt.Errorf("%s/%s: symbolic link; the corpus holds none", area, rel))
		case d.IsDir():
			t.dirs[rel] = true
		case d.Type().IsRegular():
			t.files[rel] = true
		default:
			t.problems = append(t.problems, fmt.Errorf("%s/%s: not a regular file", area, rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return t, nil
}

func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
