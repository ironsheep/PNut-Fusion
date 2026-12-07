package p1run

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/tools/p1gen"
)

// AliasesName is the file of a shared folder that lists other spellings of
// its files (testdata/p1/PROGRAMS/lib/ALIASES). A line is a spelling, a tab
// and the canonical name of a file of the folder; a line that starts with #
// is a comment, and a blank line is ignored. Only the canonical spelling is
// committed, since two names that differ only in case cannot both be checked
// out on macOS or Windows; staging creates the others.
const AliasesName = "ALIASES"

// Stage copies what run reads into dst, an empty folder, laid out as in the
// area directory: the files case c names under dst/<case>, and every shared
// folder of m that one of the run's include options reaches under
// dst/<shared folder>. It then makes the case's generated inputs (package
// p1gen) and, in each staged shared folder that holds an ALIASES file,
// copies each canonical file under its other spellings. Nothing else is
// copied: not the goldens, not another case, not a file the manifest does not
// name. It returns the run's working folder in dst: the case folder, or the
// run's dir= below it.
//
// An ALIASES line that is malformed, whose canonical file is not a file of
// its folder, or whose spelling is itself committed stops staging, naming
// the line. When dst resolves names without regard to case, every spelling
// already reaches its canonical file, and no spelling is created.
//
// area is the area directory in the corpus, which Stage only reads. A raw
// run's arguments are not interpreted, so it is given its case folder alone.
func Stage(area string, m *p1corpus.Manifest, c p1corpus.Case, run p1corpus.Run, dst string) (string, error) {
	for _, f := range c.Files {
		if err := copyFile(area, dst, path.Join(c.Name, f)); err != nil {
			return "", err
		}
	}
	work := path.Join(c.Name, run.Dir)
	var aliased []p1corpus.Shared
	for _, s := range reachedShared(m.Shared, work, run.Values(p1corpus.Include)) {
		for _, f := range s.Files {
			if err := copyFile(area, dst, path.Join(s.Dir, f)); err != nil {
				return "", err
			}
			if f == AliasesName {
				aliased = append(aliased, s)
			}
		}
	}
	if len(c.Generated) > 0 {
		if err := p1gen.WriteCase(filepath.Join(dst, filepath.FromSlash(c.Name)), c); err != nil {
			return "", fmt.Errorf("case %s: %w", c.Name, err)
		}
	}
	if len(aliased) > 0 {
		folds, err := foldsCase(dst)
		if err != nil {
			return "", err
		}
		for _, s := range aliased {
			if err := stageAliases(dst, s, folds); err != nil {
				return "", err
			}
		}
	}
	workDir := filepath.Join(dst, filepath.FromSlash(work))
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return "", err
	}
	return workDir, nil
}

// alias is one line of an ALIASES file.
type alias struct {
	line                int
	spelling, canonical string
}

// stageAliases reads the ALIASES file of the shared folder s, staged under
// dst, checks every line, and, unless folds, copies each canonical file
// under its spelling.
func stageAliases(dst string, s p1corpus.Shared, folds bool) error {
	name := path.Join(s.Dir, AliasesName)
	folder := filepath.Join(dst, filepath.FromSlash(s.Dir))
	data, err := os.ReadFile(filepath.Join(folder, AliasesName))
	if err != nil {
		return err
	}
	committed := map[string]bool{}
	for _, f := range s.Files {
		committed[f] = true
	}
	var aliases []alias
	for i, text := range strings.Split(string(data), "\n") {
		text = strings.TrimSuffix(text, "\r")
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		a := alias{line: i + 1}
		var ok bool
		a.spelling, a.canonical, ok = strings.Cut(text, "\t")
		switch {
		case !ok || a.spelling == "" || a.canonical == "" || strings.Contains(a.canonical, "\t"):
			return fmt.Errorf("%s:%d: %q is not <spelling> TAB <canonical name>", name, a.line, text)
		case strings.ContainsAny(a.spelling, `/\`) || a.spelling == "." || a.spelling == "..":
			return fmt.Errorf("%s:%d: spelling %q is not a name in the folder", name, a.line, a.spelling)
		case !committed[a.canonical]:
			return fmt.Errorf("%s:%d: canonical file %q is not a file of %s", name, a.line, a.canonical, s.Dir)
		case committed[a.spelling]:
			return fmt.Errorf("%s:%d: spelling %q is itself a committed file of %s", name, a.line, a.spelling, s.Dir)
		}
		aliases = append(aliases, a)
	}
	if folds {
		return nil
	}
	for _, a := range aliases {
		content, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(a.canonical)))
		if err != nil {
			return fmt.Errorf("%s:%d: %w", name, a.line, err)
		}
		if err := os.WriteFile(filepath.Join(folder, a.spelling), content, 0o644); err != nil {
			return fmt.Errorf("%s:%d: %w", name, a.line, err)
		}
	}
	return nil
}

// FoldsCase reports whether the folder dir resolves names without regard to
// case, by writing a probe file in it and looking it up under another case.
// Staging in such a folder cannot tell a file from its other spelling, so a
// capture refuses to run there.
func FoldsCase(dir string) (bool, error) { return foldsCase(dir) }

// foldsCase is FoldsCase's probe. It is a variable so a test can stand in for
// a case-insensitive folder on a host that has none.
var foldsCase = probeFoldsCase

// probeFoldsCase writes a probe file in dir and looks it up under another
// case.
func probeFoldsCase(dir string) (bool, error) {
	probe := filepath.Join(dir, ".p1run-case-probe")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		return false, err
	}
	defer func() { _ = os.Remove(probe) }()
	_, err := os.Stat(filepath.Join(dir, ".P1RUN-CASE-PROBE"))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, err
	}
}

// reachedShared returns, in manifest order, the shared folders that an
// include folder, relative to the working folder work, lies in.
func reachedShared(shared []p1corpus.Shared, work string, includes []string) []p1corpus.Shared {
	var reached []p1corpus.Shared
	for _, s := range shared {
		for _, inc := range includes {
			target := path.Join(work, inc)
			if target == s.Dir || strings.HasPrefix(target, s.Dir+"/") {
				reached = append(reached, s)
				break
			}
		}
	}
	return reached
}

// copyFile copies the file at the slash path rel from the folder src to the
// same path under dst.
func copyFile(src, dst, rel string) error {
	data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(rel)))
	if err != nil {
		return fmt.Errorf("staging %s: %w", rel, err)
	}
	to := filepath.Join(dst, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
