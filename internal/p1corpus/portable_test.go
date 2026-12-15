package p1corpus

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCheckPortableAcceptsOrdinaryPaths(t *testing.T) {
	paths := []string{
		"testdata/p1/UNUSED-tests/MANIFEST",
		"testdata/p1/UNUSED-tests/um_name_lead/P1.spin",
		"testdata/p1/PROGRAMS/Spinneret & Micro SD Card Web Page/web page.spin",
		"testdata/p1/PROGRAMS/lib/FSRW.spin",
		"testdata/p1/PROGRAMS/console/CONSOLE.spin", // a device name only as a prefix
		"testdata/p1/PROGRAMS/x/COM10.spin",         // not a device name
		"testdata/p1/PROGRAMS/x/.gitkeep",           // a leading dot is allowed
		"testdata/p1/UNUSED-tests/um_name_lead/P1.spin",
		"testdata/p1/" + strings.Repeat("a", MaxPathLen-len("testdata/p1/")),
	}
	if err := CheckPortable(paths); err != nil {
		t.Fatal(err)
	}
}

// forbiddenPaths holds one path per form the portability rules forbid, with
// text the problem must hold.
var forbiddenPaths = []struct{ path, want string }{
	{"testdata/p1/lib/fsrw.spin", "testdata/p1/lib/FSRW.spin and testdata/p1/lib/fsrw.spin: equal under case folding"},
	{"testdata/p1/Lib/other.spin", "testdata/p1/Lib and testdata/p1/lib: equal under case folding"},
	{"testdata/p1/x/name.", `component "name." ends in a dot or a space`},
	{"testdata/p1/x/name /a.spin", `component "name " ends in a dot or a space`},
	{"testdata/p1/x/CON", `component "CON" is a Windows device name`},
	{"testdata/p1/x/prn.spin", `component "prn.spin" is a Windows device name`},
	{"testdata/p1/x/Aux.tar.gz", `component "Aux.tar.gz" is a Windows device name`},
	{"testdata/p1/nul/a.spin", `component "nul" is a Windows device name`},
	{"testdata/p1/x/COM1.spin", `component "COM1.spin" is a Windows device name`},
	{"testdata/p1/x/com9", `component "com9" is a Windows device name`},
	{"testdata/p1/x/LPT1.txt", `component "LPT1.txt" is a Windows device name`},
	{"testdata/p1/x/lpt9", `component "lpt9" is a Windows device name`},
	{"testdata/p1/x/a<b.spin", `holds '<'`},
	{"testdata/p1/x/a>b.spin", `holds '>'`},
	{"testdata/p1/x/a:b.spin", `holds ':'`},
	{`testdata/p1/x/a"b.spin`, `holds '"'`},
	{"testdata/p1/x/a|b.spin", `holds '|'`},
	{"testdata/p1/x/a?b.spin", `holds '?'`},
	{"testdata/p1/x/a*b.spin", `holds '*'`},
	{"testdata/p1/x/a\tb.spin", `holds '\t'`},
	{"testdata/p1/x/a\x01b.spin", `holds '\x01'`},
	{"testdata/p1/x/a\x7fb.spin", `holds '\x7f'`},
	{"testdata/p1/" + strings.Repeat("b", MaxPathLen+1-len("testdata/p1/")), fmt.Sprintf("%d characters, over %d", MaxPathLen+1, MaxPathLen)},
}

// TestCheckPortableRejectsEachForm runs each forbidden form beside the clean
// path it might clash with, and requires the problem that names it.
func TestCheckPortableRejectsEachForm(t *testing.T) {
	for _, tc := range forbiddenPaths {
		t.Run(tc.path, func(t *testing.T) {
			err := CheckPortable([]string{"testdata/p1/lib/FSRW.spin", tc.path})
			if err == nil {
				t.Fatalf("CheckPortable accepted %q", tc.path)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not hold %q", err, tc.want)
			}
		})
	}
}

// listedPaths returns what git lists under dir in the repository repo: the
// tracked paths and the untracked ones it does not ignore, so a path is
// checked before it is committed as well as after.
func listedPaths(t *testing.T, repo, dir string) []string {
	t.Helper()
	out, err := exec.Command("git", "-C", repo, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", dir).Output()
	if err != nil {
		t.Fatalf("git ls-files %s in %s: %v", dir, repo, err)
	}
	var paths []string
	for _, p := range bytes.Split(out, []byte{0}) {
		if len(p) > 0 {
			paths = append(paths, string(p))
		}
	}
	return paths
}

// TestCommittedPathsArePortable is the portability check over the whole
// repository as git lists it, source and corpus alike: one path Windows cannot
// create fails every Windows checkout. Git is required, as for the other tests
// that list tracked files: CI's checkout always has it.
func TestCommittedPathsArePortable(t *testing.T) {
	paths := listedPaths(t, "../..", ".")
	if len(paths) == 0 {
		t.Fatal("git lists no path in the repository")
	}
	if err := CheckPortable(paths); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d paths in the repository are portable", len(paths))
}

// TestPortabilityThroughGitFailsOnAScratchRepository gives a scratch
// repository each forbidden path as an index entry, so no file system has to
// hold it, and requires the check over git's listing to report every one.
func TestPortabilityThroughGitFailsOnAScratchRepository(t *testing.T) {
	repo := t.TempDir()
	git := func(stdin string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "core.protectNTFS=false"}, args...)...)
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("", "init", "-q")
	blob := git("PUB main\n", "hash-object", "-w", "--stdin")
	var index strings.Builder
	fmt.Fprintf(&index, "100644 %s\t%s\x00", blob, "testdata/p1/lib/FSRW.spin")
	for _, tc := range forbiddenPaths {
		fmt.Fprintf(&index, "100644 %s\t%s\x00", blob, tc.path)
	}
	git(index.String(), "update-index", "-z", "--add", "--index-info")

	paths := listedPaths(t, repo, "testdata/p1")
	if len(paths) != len(forbiddenPaths)+1 {
		t.Fatalf("git lists %d paths, want %d: %q", len(paths), len(forbiddenPaths)+1, paths)
	}
	err := CheckPortable(paths)
	if err == nil {
		t.Fatal("CheckPortable accepted the scratch repository")
	}
	for _, tc := range forbiddenPaths {
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("no problem holding %q for %q", tc.want, tc.path)
		}
	}
}
