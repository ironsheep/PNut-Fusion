package regress

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Every suite finds its cases by listing a corpus directory, so a fixture
// that exists in a local tree but is not tracked by git produces no case at
// all on a clean clone: CI then verifies less than a local run does, and
// nothing says so. These checks name such files.

// fixtureSuffixes are the corpus inputs and reference outputs a suite can
// list; build products never end in them.
var fixtureSuffixes = []string{".spin2", ".pasm2", ".GOLD"}

// generatedFixture matches preprocessor output written beside its source.
var generatedFixture = regexp.MustCompile(`(-pre|__pre)\.spin2$`)

// localOnlyAllowed lists corpus paths (slash-separated, relative to the
// repository) deliberately kept out of git. Each entry needs its reason.
var localOnlyAllowed = []struct{ prefix, why string }{}

// datFileDirective matches a DAT FILE directive's quoted name.
var datFileDirective = regexp.MustCompile(`(?i)\bfile\s+"([^"]+)"`)

// trackedFiles returns the files git tracks under dir (relative to repo),
// as slash-separated paths relative to repo.
func trackedFiles(t *testing.T, repo, dir string) map[string]bool {
	t.Helper()
	out, err := exec.Command("git", "-C", repo, "ls-files", "-z", "--", dir).Output()
	if err != nil {
		t.Fatalf("git ls-files in %s: %v", repo, err)
	}
	tracked := map[string]bool{}
	for _, name := range bytes.Split(out, []byte{0}) {
		if len(name) > 0 {
			tracked[string(name)] = true
		}
	}
	return tracked
}

// untrackedFixtures returns, sorted, the fixtures under repo/dir that git
// does not track and the allowlist does not name.
func untrackedFixtures(t *testing.T, repo, dir string) []string {
	t.Helper()
	tracked := trackedFiles(t, repo, dir)
	var found []string
	err := filepath.WalkDir(filepath.Join(repo, dir), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(repo, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !hasAnySuffix(rel, fixtureSuffixes) || generatedFixture.MatchString(rel) || tracked[rel] || allowedLocalOnly(rel) {
			return nil
		}
		found = append(found, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(found)
	return found
}

// untrackedDataFiles returns, sorted, the files that a tracked .spin2
// fixture under repo/dir names in a FILE directive, that exist beside it,
// and that git does not track. A named file that does not exist is left to
// the case that expects it to be missing.
func untrackedDataFiles(t *testing.T, repo, dir string) []string {
	t.Helper()
	tracked := trackedFiles(t, repo, dir)
	seen := map[string]bool{}
	for fixture := range tracked {
		if !strings.HasSuffix(fixture, ".spin2") {
			continue
		}
		src, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(fixture)))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range datFileDirective.FindAllSubmatch(src, -1) {
			data := path.Join(path.Dir(fixture), string(m[1]))
			if seen[data] || tracked[data] || allowedLocalOnly(data) {
				continue
			}
			if fi, err := os.Stat(filepath.Join(repo, filepath.FromSlash(data))); err == nil && fi.Mode().IsRegular() {
				seen[data] = true
			}
		}
	}
	var found []string
	for data := range seen {
		found = append(found, data)
	}
	sort.Strings(found)
	return found
}

func hasAnySuffix(s string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(s, suffix) {
			return true
		}
	}
	return false
}

func allowedLocalOnly(rel string) bool {
	for _, a := range localOnlyAllowed {
		if strings.HasPrefix(rel, a.prefix) {
			return true
		}
	}
	return false
}

// repoRoot is the repository root: the package directory is internal/regress.
const repoRoot = "../.."

func TestCorpusFixturesAreTracked(t *testing.T) {
	for _, f := range untrackedFixtures(t, repoRoot, "testdata/p2") {
		t.Errorf("%s is not tracked by git: a clean clone has no case for it", f)
	}
}

func TestCorpusDataFilesAreTracked(t *testing.T) {
	for _, f := range untrackedDataFiles(t, repoRoot, "testdata/p2") {
		t.Errorf("%s is named by a FILE directive but not tracked by git", f)
	}
}

// seededRepo makes a git repository holding a committed fixture that names
// a committed data file, then adds one untracked file at each of extra.
func seededRepo(t *testing.T, extra ...string) string {
	t.Helper()
	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q")
	write("corpus/A/ok.spin2", "DAT\n  file \"ok.dat\"\n  file \"blob.bin\"\n  FILE \"missing.bin\"\n")
	write("corpus/A/ok.lst.GOLD", "x")
	write("corpus/A/ok.dat", "x")
	run("add", ".")
	run("commit", "-q", "-m", "seed")
	for _, rel := range extra {
		write(rel, "x")
	}
	return repo
}

func TestUntrackedFixturesNamesASeededFixture(t *testing.T) {
	if got := untrackedFixtures(t, seededRepo(t), "corpus"); len(got) != 0 {
		t.Fatalf("clean repo: got %v, want none", got)
	}
	repo := seededRepo(t, "corpus/A/new.spin2", "corpus/B/new.bin.GOLD", "corpus/A/new.bin", "corpus/A/new__pre.spin2")
	got := untrackedFixtures(t, repo, "corpus")
	want := []string{"corpus/A/new.spin2", "corpus/B/new.bin.GOLD"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestUntrackedDataFilesNamesASeededDataFile(t *testing.T) {
	if got := untrackedDataFiles(t, seededRepo(t), "corpus"); len(got) != 0 {
		t.Fatalf("clean repo: got %v, want none", got)
	}
	got := untrackedDataFiles(t, seededRepo(t, "corpus/A/blob.bin"), "corpus")
	if strings.Join(got, ",") != "corpus/A/blob.bin" {
		t.Fatalf("got %v, want [corpus/A/blob.bin]", got)
	}
}
