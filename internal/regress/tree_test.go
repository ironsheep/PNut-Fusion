package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// treeLeg is what the tree leg of TestP2 saw: the cases whose tree it checked
// against their map, and, for each reason, the cases it did not.
type treeLeg struct {
	mu      sync.Mutex
	checked int
	left    map[string]int
	spent   time.Duration
}

// spend adds the time since start to the leg's.
func (l *treeLeg) spend(start time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.spent += time.Since(start)
}

func (l *treeLeg) count(reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if reason == "" {
		l.checked++
		return
	}
	if l.left == nil {
		l.left = map[string]int{}
	}
	l.left[reason]++
}

// report is the leg's summary: the cases checked, and the cases left out, by
// reason. It is empty when the leg did not run.
func (l *treeLeg) report(target string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	total := l.checked
	reasons := make([]string, 0, len(l.left))
	for r, n := range l.left {
		reasons = append(reasons, r)
		total += n
	}
	if total == 0 {
		return ""
	}
	sort.Strings(reasons)
	var b strings.Builder
	fmt.Fprintf(&b, "%s object trees: %d of %d cases compiled again with -m and --tree, each tree printed equal to the map's; %d left out; %s:\n",
		target, l.checked, total, total-l.checked, workSeconds(l.spent))
	for _, r := range reasons {
		fmt.Fprintf(&b, "  %4d %s\n", l.left[r], r)
	}
	return b.String()
}

// withTree returns the arguments of a compile with -m and --tree added to the
// options, which are the arguments before the "--" that precedes the file.
func withTree(args []string) []string {
	end := slices.Index(args, "--")
	if end < 0 {
		end = len(args)
	}
	return slices.Concat(args[:end], []string{"-m", "--tree"}, args[end:])
}

// checkTree is the tree leg of a case run by PNut-Fusion's compiler. A case
// that compiled is compiled again with -m and --tree, and the object tree the
// run prints must be the OBJECT TREE section of the map it writes, byte for
// byte. A failure fails the case whatever the declared list says of it. A
// reference compiler's run has no leg.
func (c *caseRun) checkTree(leg *treeLeg) {
	if !isOwn(c.runner) {
		return
	}
	defer leg.spend(time.Now())
	args := c.suite.CommandLine(c.file)
	switch {
	case slices.Contains(args, "--pass"):
		leg.count(fmt.Sprintf("%s: --pass ends the build before the image", c.suite.Name))
		return
	case c.result.ExitCode != 0:
		leg.count(fmt.Sprintf("%s: the build fails, exit %d", c.suite.Name, c.result.ExitCode))
		return
	}
	r := c.runner.Run(c.dir, withTree(args))
	if r.ExitCode != 0 {
		c.t.Errorf("object tree: the build that succeeded without -m and --tree fails with them (exit %d)\n%s", r.ExitCode, c.diagnosticsOf(r))
		return
	}
	mapText, err := os.ReadFile(c.out(".map"))
	if err != nil {
		c.t.Errorf("object tree: the build with -m wrote no map: %v\n%s", err, c.diagnosticsOf(r))
		return
	}
	for _, problem := range treeProblems(r.Stdout, mapText) {
		c.t.Errorf("object tree: %s", problem)
	}
	leg.count("")
}

// diagnosticsOf is the exit code and the output of the run r.
func (c *caseRun) diagnosticsOf(r Result) string {
	return fmt.Sprintf("exit %d\n--- stdout ---\n%s--- stderr ---\n%s", r.ExitCode, r.Stdout, r.Stderr)
}

// The tree checks can fail: a tree that differs from the map's by one byte, a
// tree printed twice and no tree at all are each reported, and OpenSpin's file
// names are looked for among the tree's.
func TestTreeProblemsFindWhatIsWrong(t *testing.T) {
	section := "=== OBJECT TREE ===\n\n  Instance  Image  Source\n  --------  -----  ----------\n" +
		"  (top)     #1     top.spin\n    A       #2     my%20a.spin\n\n"
	mapText := []byte("header\n=== SUMMARY ===\n\n" + section + "=== MEMORY LAYOUT ===\n\n")
	if got := treeProblems([]byte("Wrote top.map\r\n"+section+"Done\r\n"), mapText); len(got) != 0 {
		t.Errorf("the map's tree, printed once: %q", got)
	}
	for name, stdout := range map[string]string{
		"a byte changed": strings.Replace(section, "#2", "#3", 1),
		"printed twice":  section + section,
		"not printed":    "Wrote top.map\r\n",
	} {
		if got := treeProblems([]byte(stdout), mapText); len(got) == 0 {
			t.Errorf("%s: no problem found", name)
		}
	}
	if got := treeProblems([]byte(section), []byte("no sections")); len(got) == 0 {
		t.Error("a map with no tree section: no problem found")
	}

	if got, err := treeSources([]byte(section)); err != nil || !slices.Equal(got, []string{"top.spin", "my a.spin"}) {
		t.Errorf("sources %q, %v", got, err)
	}
	for name, bad := range map[string]string{
		"a row with no Source cell": "=== OBJECT TREE ===\n\n  Instance  Image  Source\n  --------  -----  ------\n  (top)     #1\n\n",
		"rows and no header":        "=== OBJECT TREE ===\n\n  (top)     #1     top.spin\n\n",
	} {
		if _, err := treeSources([]byte(bad)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if got, err := treeSources([]byte("=== OBJECT TREE ===\n\n  (none)\n\n")); err != nil || len(got) != 0 {
		t.Errorf("a tree of none: %q, %v", got, err)
	}
	golden := []byte("top.spin\n|-my a.spin\n  |-deep.spin\n")
	if got := treeFilesProblems(golden, []byte("x\n"+section)); len(got) != 1 || !strings.Contains(got[0], `"deep.spin"`) {
		t.Errorf("a file the tree lacks: %q", got)
	}
	if got := treeFilesProblems([]byte("top.spin\n|-my a.spin\n"), []byte(section)); len(got) != 0 {
		t.Errorf("every file in the tree: %q", got)
	}
	if got := treeFilesProblems(golden, []byte("no tree\n")); len(got) == 0 {
		t.Error("no tree at all: no problem found")
	}
}

// A run of a case declared to have no layout must say it made no map and no
// tree, and have made neither.
func TestNoLayoutProblemsFindWhatIsWrong(t *testing.T) {
	said := "pnut-fusion: WARNING: memory map not written: x\r\npnut-fusion: WARNING: object tree not printed: x\r\n"
	if got := noLayoutProblems([]byte(said), false); len(got) != 0 {
		t.Errorf("the right run: %q", got)
	}
	for name, tc := range map[string]struct {
		stdout  string
		written bool
	}{
		"a map written":       {said, true},
		"a tree printed":      {said + "=== OBJECT TREE ===\n\n  (none)\n\n", false},
		"no map warning":      {"pnut-fusion: WARNING: object tree not printed: x\r\n", false},
		"no tree warning":     {"pnut-fusion: WARNING: memory map not written: x\r\n", false},
		"nothing said at all": {"", false},
	} {
		if got := noLayoutProblems([]byte(tc.stdout), tc.written); len(got) == 0 {
			t.Errorf("%s: no problem found", name)
		}
	}
}

// Each case declared to have no layout is a case of the P1 corpus, so that a
// misspelt name cannot stand in the list unjudged.
func TestNoLayoutCasesExist(t *testing.T) {
	root := filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root))
	found := map[string]bool{}
	for _, suite := range P1Suites {
		m, err := p1corpus.Load(filepath.Join(root, suite.Dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range m.Cases {
			found[c.Name] = true
		}
	}
	for name := range noLayout {
		if !found[name] {
			t.Errorf("%s is declared to have no layout, and is not a case of the corpus", name)
		}
	}
}

// The leg's arguments are the case's, with -m and --tree among the options.
func TestWithTreePutsTheOptionsBeforeTheFile(t *testing.T) {
	got := withTree([]string{"-v", "-l", "--", "a.spin2"})
	if want := []string{"-v", "-l", "-m", "--tree", "--", "a.spin2"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
