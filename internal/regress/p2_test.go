package regress

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The P2 regression suite compiles fixtures, so it is opt-in and the unit
// tests stay fast (make regress, make regress-ref):
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test     (Go compiler, in-process)
//	PNUT_FUSION_REGRESS=1 PNUT_FUSION_COMPILER=/usr/local/bin/pnut-ts \
//	    go -C internal/regress test -run '^(TestP2|TestP2Include)$'   (the reference)
//
// Without package arguments go test shows a passing run's output, which
// holds the declared lines. An external compiler stands for the reference
// the goldens came from: it must report the level testdata/p2/REFERENCE
// names, and the declared list does not apply to it.
//
// PNUT_FUSION_VERIFY_MEMO=1 on a Go-compiler run checks, in every compile,
// each replay of a kept block compile against a real compile, and prints how
// many cases and replays that covered.
//
// Run one suite with -run 'TestP2/EXCEPT$' and one file with
// -run 'TestP2/OBJ/spin_test10$'.

const corpusRoot = "../../testdata/p2"

func runnerFromEnv(t *testing.T) Runner {
	t.Helper()
	if os.Getenv("PNUT_FUSION_REGRESS") == "" {
		t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
	}
	if path := os.Getenv("PNUT_FUSION_COMPILER"); path != "" {
		runner := External{Path: path}
		requireReferenceLevel(t, runner)
		return runner
	}
	if os.Getenv("PNUT_FUSION_VERIFY_MEMO") != "" {
		verifyMemoForTest(t)
	}
	return InProcess{}
}

// casesRun counts the cases the golden tests have compiled in-process.
var casesRun atomic.Int64

// verifyMemoForTest makes every compile of the test, and of its parallel
// subtests, check each replay of a kept block compile against a real compile
// (PNUT_FUSION_VERIFY_MEMO=1 make regress). It writes what was checked when
// the test and its subtests are done.
func verifyMemoForTest(t *testing.T) {
	t.Helper()
	prev := compile.VerifyReplays(true)
	cases, replays := casesRun.Load(), compile.ReplaysChecked()
	t.Cleanup(func() {
		compile.VerifyReplays(prev)
		fmt.Printf("memo verification: %d cases compiled, %d replays checked against a real compile\n",
			casesRun.Load()-cases, compile.ReplaysChecked()-replays)
	})
}

func TestP2(t *testing.T) {
	runner := runnerFromEnv(t)
	declared := declarationsFor(runner)
	t.Logf("compiler under test: %s", runner.Name())
	for _, suite := range P2Suites {
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			dir := stageCorpus(t, suite.Dir)
			for _, file := range suiteFiles(t, suite, dir) {
				name := caseName(dir, file)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					c := newCaseRun(t, runner, suite, file)
					c.run()
					casesRun.Add(1)
					declared.settle(t, os.Stdout, suite.Name+"/"+name, c.problems)
				})
			}
		})
	}
}

// caseName names a suite's source file by its slash-separated path within
// the suite directory, without .spin2: LARGE holds the same basename in
// more than one project folder.
func caseName(suiteDir, file string) string {
	name, _ := filepath.Rel(suiteDir, strings.TrimSuffix(file, ".spin2"))
	return filepath.ToSlash(name)
}

// TestDeclaredCasesExist requires every declared case path to name a case
// of the corpus, so a misspelt entry cannot sit in the list unjudged.
func TestDeclaredCasesExist(t *testing.T) {
	var cases []string
	for _, suite := range P2Suites {
		dir := filepath.Join(corpusRoot, suite.Dir)
		for _, file := range suiteFiles(t, suite, dir) {
			cases = append(cases, suite.Name+"/"+caseName(dir, file))
		}
	}
	for _, c := range includeCases {
		cases = append(cases, "INCLUDE/"+c.name)
	}
	for _, c := range Declared.Unknown(cases) {
		t.Errorf("declared case %s is not a case of the corpus", c)
	}
}

// stageCorpus copies the corpus directory testdata/p2/<rel> into a fresh
// temp dir, so outputs never land in the source tree and every run starts
// clean.
func stageCorpus(t *testing.T, rel string) string {
	t.Helper()
	return testkit.StageCorpus(t, "p2/"+rel)
}

func suiteFiles(t *testing.T, suite Suite, dir string) []string {
	t.Helper()
	glob := suite.Glob
	if glob == "" {
		glob = "*.spin2"
	}
	matches, err := filepath.Glob(filepath.Join(dir, glob))
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, m := range matches {
		stem := strings.TrimSuffix(m, ".spin2")
		if suite.Select != nil && !suite.Select(filepath.Base(stem)) {
			continue
		}
		if suite.CaseGold != "" && !exists(stem+suite.CaseGold+".GOLD") {
			continue
		}
		files = append(files, m)
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatalf("suite %s selected no files in %s", suite.Name, glob)
	}
	return files
}

// caseRun is one source file of one suite.
type caseRun struct {
	t      *testing.T
	runner Runner
	suite  Suite
	file   string // absolute path of the .spin2
	base   string // basename without .spin2
	dir    string // directory holding the file
	stem   string // file without .spin2; outputs are stem + ext
	result Result
	// problems are the case's differences from its golden, in the order
	// found. Whether they fail the case is the declarations' decision.
	problems []string
}

func newCaseRun(t *testing.T, runner Runner, suite Suite, file string) *caseRun {
	stem := strings.TrimSuffix(file, ".spin2")
	return &caseRun{t: t, runner: runner, suite: suite, file: file,
		base: filepath.Base(stem), dir: filepath.Dir(file), stem: stem}
}

func (c *caseRun) out(ext string) string  { return c.stem + ext }
func (c *caseRun) gold(ext string) string { return c.stem + ext + ".GOLD" }

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (c *caseRun) compile() {
	args := append(append([]string{}, c.suite.Args(c.base, c.dir)...), "--", c.file)
	c.result = c.runner.Run(c.dir, args)
}

func (c *caseRun) fail(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *caseRun) diagnostics() string {
	return fmt.Sprintf("exit %d\n--- stdout ---\n%s--- stderr ---\n%s", c.result.ExitCode, c.result.Stdout, c.result.Stderr)
}

// compareArtifact compares one output with its GOLD, choosing the listing
// rule for .lst and the byte rule for everything else.
func (c *caseRun) compareArtifact(ext string) {
	c.t.Helper()
	var err error
	if ext == ".lst" {
		err = CompareListing(c.out(ext), c.gold(ext), listingExclusions(c.runner))
	} else {
		err = CompareBinary(c.out(ext), c.gold(ext))
	}
	if err != nil {
		c.fail("%s: %v", ext, err)
	}
}

// listingExclusions are the listing lines left out of the comparison for
// the compiler under test. pnut-ts miscounts the "Redundant OBJ bytes
// removed" total (PNut-TS defects A15 and A16), so the reference's listings
// are compared without it; PNut-Fusion prints PNut's total, and its
// listings are compared with it.
func listingExclusions(r Runner) []string {
	if _, ok := r.(InProcess); !ok {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(DefaultListingExclusions), func(p string) bool {
		return p == "Redundant OBJ bytes removed"
	})
}

// writeErrout records stderr as <base>.errout, the way the in-process jest
// suites capture it.
func (c *caseRun) writeErrout() {
	if err := os.WriteFile(c.out(".errout"), c.result.Stderr, 0o644); err != nil {
		c.t.Fatal(err)
	}
}

func (c *caseRun) run() {
	c.compile()
	switch c.suite.Flow {
	case FlowGolden:
		c.flowGolden()
	case FlowExcept:
		c.flowExcept()
	case FlowLarge:
		c.flowLarge()
	case FlowPreproc:
		c.flowPreproc()
	case FlowFullPreproc:
		if err := CompareListing(c.out(".pre"), c.gold(".pre"), []string{"#", "'"}); err != nil {
			c.fail(".pre: %v\n%s", err, c.diagnostics())
		}
	case FlowResolver:
		if err := CompareResolver(c.out(".resolv"), c.gold(".resolv")); err != nil {
			c.fail(".resolv: %v\n%s", err, c.diagnostics())
		}
	}
}

// flowGolden ports the execSync suites (CON, SPIN, OBJ, DBG, ...): a
// non-zero exit fails the case, then every listed artifact must match.
func (c *caseRun) flowGolden() {
	if c.result.ExitCode != 0 {
		c.fail("compile failed\n%s", c.diagnostics())
		return
	}
	for _, ext := range c.suite.Compare {
		c.compareArtifact(ext)
	}
}

// flowExcept ports EXCEPT-tests/pnut-ts-except.test.ts. Only artifacts
// with a GOLD are compared; .errout holds stderr and is written only when
// stderr is non-empty and an .errout.GOLD exists. A generated fixture with
// no GOLD at all is an error. With CheckAbsent, an artifact with no GOLD
// must not have been produced.
func (c *caseRun) flowExcept() {
	if c.result.ExitCode != 0 && c.result.ExitCode != 1 {
		c.fail("unexpected exit code\n%s", c.diagnostics())
	}
	hasGold := func(ext string) bool { return exists(c.gold(ext)) }
	if len(c.result.Stderr) > 0 && hasGold(".errout") {
		c.writeErrout()
	}
	var expected []string
	for _, ext := range []string{".lst", ".obj", ".bin", ".errout"} {
		if hasGold(ext) {
			expected = append(expected, ext)
		}
	}
	if len(expected) == 0 {
		if reLangFeatGen.MatchString(strings.TrimPrefix(c.base, "debug_")) {
			c.fail("%s: generated fixture has no GOLD to compare against", c.base)
		}
	} else {
		var missing []string
		for _, ext := range expected {
			if !exists(c.out(ext)) {
				missing = append(missing, ext)
			}
		}
		if len(missing) > 0 {
			c.fail("missing outputs %v - compare aborted\n%s", missing, c.diagnostics())
		} else {
			for _, ext := range []string{".lst", ".obj", ".bin"} {
				if hasGold(ext) {
					c.compareArtifact(ext)
				}
			}
			if !exists(c.out(".errout")) {
				c.fail("(MISSING) exception file\n%s", c.diagnostics())
			} else if err := CompareException(c.out(".errout"), c.gold(".errout")); err != nil {
				c.fail(".errout: %v", err)
			}
		}
	}
	if c.suite.CheckAbsent {
		for _, ext := range []string{".lst", ".obj", ".bin"} {
			if !hasGold(ext) && exists(c.out(ext)) {
				c.fail("artifact should NOT exist after a failed compile: %s", filepath.Base(c.out(ext)))
			}
		}
	}
}

// flowLarge ports LARGE-tests/pnut-ts-large.test.ts: each artifact with a
// GOLD is compared. Its cases are only the files with a .lst.GOLD (the
// suite's CaseGold).
func (c *caseRun) flowLarge() {
	if len(c.result.Stderr) > 0 {
		c.writeErrout()
	}
	for _, ext := range []string{".lst", ".obj", ".bin"} {
		if exists(c.gold(ext)) {
			c.compareArtifact(ext)
		}
	}
	if exists(c.gold(".errout")) {
		if err := CompareException(c.out(".errout"), c.gold(".errout")); err != nil {
			c.fail(".errout: %v", err)
		}
	}
}

// flowPreproc ports PREPROC-tests/pnut-ts-preproc.test.ts.
func (c *caseRun) flowPreproc() {
	if len(c.result.Stderr) > 0 {
		c.writeErrout()
	}
	required := []string{".pre"}
	if c.base != "include" {
		required = append(required, ".lst", ".bin")
	}
	var missing []string
	for _, ext := range required {
		if !exists(c.out(ext)) {
			missing = append(missing, ext)
		}
	}
	if len(missing) > 0 {
		c.fail("missing outputs %v - compare aborted\n%s", missing, c.diagnostics())
		return
	}
	if err := CompareListing(c.out(".pre"), c.gold(".pre"), []string{"' Run:"}); err != nil {
		c.fail(".pre: %v", err)
	}
	for _, ext := range []string{".lst", ".bin"} {
		if exists(c.gold(ext)) {
			c.compareArtifact(ext)
		}
	}
	if exists(c.out(".errout")) {
		if exists(c.gold(".errout")) {
			if err := CompareException(c.out(".errout"), c.gold(".errout")); err != nil {
				c.fail(".errout: %v", err)
			}
		} else {
			c.fail("unexpected stderr output\n%s", c.diagnostics())
		}
	}
}

// TestP2Include ports INCLUDE-tests/pnut-ts-include.test.ts, which uses a
// fixed file list and keeps two of its goldens under flattened/. Its cases
// are settled through the declared list as "INCLUDE/<name>".
func TestP2Include(t *testing.T) {
	runner := runnerFromEnv(t)
	declared := declarationsFor(runner)
	dir := stageCorpus(t, "INCLUDE-tests")
	for _, want := range []string{"lib", "inc", "flattened"} {
		if fi, err := os.Stat(filepath.Join(dir, want)); err != nil || !fi.IsDir() {
			t.Fatalf("INCLUDE-tests/%s missing", want)
		}
	}
	for _, c := range includeCases {
		t.Run(c.name, func(t *testing.T) {
			declared.settle(t, os.Stdout, "INCLUDE/"+c.name, c.check(runner, dir, c.name))
			casesRun.Add(1)
		})
	}
}

// includeCase is one case of TestP2Include. check compiles <name>.spin2 in
// the staged INCLUDE-tests directory and returns its differences from its
// golden, in the order found.
type includeCase struct {
	name  string
	check func(runner Runner, dir, name string) []string
}

var includeCases = []includeCase{
	{"inc_test_abs_path", checkIncludeLibrary},
	{"inc_consts_only", checkIncludeFlattened},
	{"inc_with_pub", checkIncludeFlattened},
}

// checkIncludeLibrary requires a .bin from compiling with lib/ as an
// include folder; the jest suite compares nothing else.
func checkIncludeLibrary(runner Runner, dir, name string) []string {
	file := filepath.Join(dir, name+".spin2")
	r := runner.Run(dir, []string{"-l", "-I", filepath.Join(dir, "lib"), "--", file})
	if !exists(filepath.Join(dir, name+".bin")) {
		return []string{fmt.Sprintf("no .bin produced (exit %d)\n%s", r.ExitCode, r.Stderr)}
	}
	return nil
}

// checkIncludeFlattened compiles with inc/ as an include folder and
// compares .lst, .obj and .bin with the goldens under flattened/.
func checkIncludeFlattened(runner Runner, dir, name string) []string {
	file := filepath.Join(dir, name+".spin2")
	r := runner.Run(dir, []string{"-l", "-O", "-I", filepath.Join(dir, "inc"), "--", file})
	if r.ExitCode != 0 {
		return []string{fmt.Sprintf("compile failed (exit %d)\n%s", r.ExitCode, r.Stderr)}
	}
	var problems []string
	for _, ext := range []string{".lst", ".obj", ".bin"} {
		out := filepath.Join(dir, name+ext)
		gold := filepath.Join(dir, "flattened", name+ext+".GOLD")
		var err error
		if ext == ".lst" {
			err = CompareListing(out, gold, listingExclusions(runner))
		} else {
			err = CompareBinary(out, gold)
		}
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", ext, err))
		}
	}
	return problems
}

// TestCorpusPresent guards against a partial checkout: every suite's
// directory must exist and hold at least one source. It always runs.
func TestCorpusPresent(t *testing.T) {
	for _, suite := range P2Suites {
		root := filepath.Join(corpusRoot, suite.Dir)
		found := false
		_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, _ error) error {
			if d != nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".spin2") {
				found = true
				return filepath.SkipAll
			}
			return nil
		})
		if !found {
			t.Errorf("suite %s: no .spin2 under %s", suite.Name, root)
		}
	}
}
