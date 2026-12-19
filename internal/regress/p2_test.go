package regress

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The P2 regression suite compiles fixtures, so it is opt-in and the unit
// tests stay fast (make regress, make regress-inproc, make regress-ref):
//
//	PNUT_FUSION_REGRESS=1 go -C internal/regress test     (Go compiler, in-process)
//	PNUT_FUSION_REGRESS=1 PNUT_FUSION_COMPILER=/usr/local/bin/pnut-ts \
//	    go -C internal/regress test -run '^(TestP2|TestP2Include)$'   (the reference)
//
// make regress-ref adds TestMultiError and TestMultiErrorEditedListFails to
// that run list, with MULTI_ERROR_REFERENCE=1: the multi-error cases then run
// their chains on the reference, and the errors it meets, in order, must equal
// each case's .errlist.GOLD.
//
// Without package arguments go test shows a passing run's output, which
// holds the declared lines. The compiler at PNUT_FUSION_COMPILER is told from
// its own -V. A binary that reports pnuts or pnut-fusion is PNut-Fusion's own,
// as make regress runs it: it must report the version in
// PNUT_FUSION_STAMPED_VERSION, which the declared list applies to. Any other
// stands for the reference the goldens came from: it must report the level
// testdata/p2/REFERENCE names, and the declared list does not apply to it.
//
// PNUT_FUSION_VERIFY_MEMO=1 on a Go-compiler run checks, in every compile,
// each replay of a kept block compile against a real compile, and prints how
// many cases and replays that covered.
//
// Run one suite with -run 'TestP2/EXCEPT$' and one file with
// -run 'TestP2/OBJ/spin_test10$'.

// corpusRoot is the P2 corpus, relative to this package's folder.
var corpusRoot = filepath.Join(repoRoot, filepath.FromSlash(TargetP2.Root))

func runnerFromEnv(t *testing.T) Runner {
	t.Helper()
	if os.Getenv("PNUT_FUSION_REGRESS") == "" {
		t.Skip("regression suite is opt-in: set PNUT_FUSION_REGRESS=1 (see make regress)")
	}
	if path := os.Getenv("PNUT_FUSION_COMPILER"); path != "" {
		return holdCompiler(t, External{Path: path})
	}
	if os.Getenv("PNUT_FUSION_VERIFY_MEMO") != "" {
		return InProcess{VerifyReplays: verifyMemoForTest(t)}
	}
	return InProcess{}
}

// holdCompiler identifies the binary by its own -V and holds it to what it
// claims to be: PNut-Fusion's binary to the version the build stamped into it,
// a reference to the level the corpus stamp names. Either failure stops the
// run before any case.
func holdCompiler(t *testing.T, binary External) Runner {
	t.Helper()
	runner := Identify(binary)
	if isOwn(runner) {
		requireOwnVersion(t, runner)
	} else {
		requireReferenceLevel(t, binary)
	}
	return runner
}

// casesRun counts the cases the golden tests have compiled in-process.
var casesRun atomic.Int64

// verifyMemoForTest returns the check that makes every compile of the test,
// and of its parallel subtests, check each replay of a kept block compile
// against a real compile (PNUT_FUSION_VERIFY_MEMO=1 make regress). It writes
// what was checked when the test and its subtests are done.
func verifyMemoForTest(t *testing.T) *compile.ReplayCheck {
	t.Helper()
	check := &compile.ReplayCheck{}
	cases := casesRun.Load()
	t.Cleanup(func() {
		fmt.Printf("memo verification: %d cases compiled, %d replays checked against a real compile\n",
			casesRun.Load()-cases, check.Checked())
	})
	return check
}

func TestP2(t *testing.T) {
	runner := runnerFromEnv(t)
	declared := declarationsFor(runner)
	t.Logf("compiler under test: %s", runner.Name())
	record := language.begin(t, runner)
	var cases atomic.Int64
	var lines lineLeg
	var trees treeLeg
	var archives archiveLeg
	var started time.Time
	t.Cleanup(func() {
		fmt.Printf("%s: %d cases compiled by %s in %s\n", TargetP2.Name, cases.Load(), runner.Name(), seconds(time.Since(started)))
		fmt.Print(lines.report(TargetP2.Name, "cases"))
		fmt.Print(trees.report(TargetP2.Name))
		fmt.Print(archives.report(TargetP2.Name))
	})
	runArchiveLeg(t, runner, archivePrograms["P2"], &archives)
	started = time.Now()
	for _, suite := range P2Suites {
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			dir := stageCorpus(t, suite.Dir)
			for _, file := range suiteFiles(t, suite, dir) {
				name := caseName(dir, file)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					c := newCaseRun(t, record.recording(runner), suite, file)
					c.run()
					c.checkLines(&lines)
					c.checkTree(&trees)
					casesRun.Add(1)
					cases.Add(1)
					casePath := suite.Name + "/" + name
					record.addP2(casePath, c, declared)
					declared.settle(t, os.Stdout, casePath, c.problems)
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
	files, err := SuiteFiles(suite, dir)
	if err != nil {
		t.Fatal(err)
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
	// goldStem is stem, or where the goldens are when they are not beside the
	// file; they are goldStem + ext + .GOLD.
	goldStem string
	result   Result
	// problems are the case's differences from its golden, in the order
	// found. Whether they fail the case is the declarations' decision.
	problems []string
	// compared says that an image or a listing was compared with its golden.
	compared bool
	// errors are the errors of the golden that the case's were compared with.
	errors []listError
}

func newCaseRun(t *testing.T, runner Runner, suite Suite, file string) *caseRun {
	stem := strings.TrimSuffix(file, ".spin2")
	return &caseRun{t: t, runner: runner, suite: suite, file: file,
		base: filepath.Base(stem), dir: filepath.Dir(file), stem: stem, goldStem: stem}
}

func (c *caseRun) out(ext string) string  { return c.stem + ext }
func (c *caseRun) gold(ext string) string { return c.goldStem + ext + ".GOLD" }

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (c *caseRun) compile() {
	c.result = c.runner.Run(c.dir, c.suite.CommandLine(c.file))
}

func (c *caseRun) fail(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *caseRun) diagnostics() string { return c.diagnosticsOf(c.result) }

// compareArtifact compares one output, the listing or an image, with its GOLD,
// choosing the listing rule for .lst and the byte rule for everything else.
func (c *caseRun) compareArtifact(ext string) {
	c.t.Helper()
	c.compared = true
	var err error
	if ext == ".lst" {
		err = CompareListing(c.out(ext), c.gold(ext), listingExclusions())
	} else {
		err = CompareBinary(c.out(ext), c.gold(ext))
	}
	if err != nil {
		c.fail("%s: %v", ext, err)
	}
}

// listingExclusions are the listing lines left out of the comparison, for
// the reference compiler and the in-process one alike: the "Redundant OBJ
// bytes removed" total is compared, and the other default exclusions apply.
func listingExclusions() []string {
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
			} else {
				c.errors = goldenErrors(c.t, c.gold(".errout"))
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

// goldenErrors reads the errors of an .errout golden. One that says only that the
// source is refused has none.
func goldenErrors(t *testing.T, gold string) []listError {
	t.Helper()
	data, err := os.ReadFile(gold)
	if err != nil {
		t.Fatal(err)
	}
	var errs []listError
	for _, line := range jsstr.SplitSpaceCR(string(data)) {
		if e, ok := parseDiagnostic(line); ok && e.Text != "" {
			errs = append(errs, e)
		}
	}
	return errs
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
	record := language.begin(t, runner)
	var cases atomic.Int64
	started := time.Now()
	t.Cleanup(func() {
		fmt.Printf("%s INCLUDE: %d cases compiled by %s in %s\n", TargetP2.Name, cases.Load(), runner.Name(), seconds(time.Since(started)))
	})
	dir := stageCorpus(t, "INCLUDE-tests")
	for _, want := range []string{"lib", "inc", "flattened"} {
		if fi, err := os.Stat(filepath.Join(dir, want)); err != nil || !fi.IsDir() {
			t.Fatalf("INCLUDE-tests/%s missing", want)
		}
	}
	for _, c := range includeCases {
		t.Run(c.name, func(t *testing.T) {
			run := newCaseRun(t, record.recording(runner), Suite{Name: "INCLUDE"}, filepath.Join(dir, c.name+".spin2"))
			c.check(run)
			record.addP2("INCLUDE/"+c.name, run, declared)
			declared.settle(t, os.Stdout, "INCLUDE/"+c.name, run.problems)
			casesRun.Add(1)
			cases.Add(1)
		})
	}
}

// includeCase is one case of TestP2Include. check compiles <name>.spin2, the
// case's file in the staged INCLUDE-tests directory, and compares what the case
// compares.
type includeCase struct {
	name  string
	check func(c *caseRun)
}

var includeCases = []includeCase{
	{"inc_test_abs_path", checkIncludeLibrary},
	{"inc_consts_only", checkIncludeFlattened},
	{"inc_with_pub", checkIncludeFlattened},
}

// checkIncludeLibrary requires a .bin from compiling with lib/ as an
// include folder; the jest suite compares nothing else.
func checkIncludeLibrary(c *caseRun) {
	c.result = c.runner.Run(c.dir, []string{"-l", "-I", filepath.Join(c.dir, "lib"), "--", c.file})
	if !exists(c.out(".bin")) {
		c.fail("no .bin produced (exit %d)\n%s", c.result.ExitCode, c.result.Stderr)
	}
}

// checkIncludeFlattened compiles with inc/ as an include folder and
// compares .lst, .obj and .bin with the goldens under flattened/.
func checkIncludeFlattened(c *caseRun) {
	c.result = c.runner.Run(c.dir, []string{"-l", "-O", "-I", filepath.Join(c.dir, "inc"), "--", c.file})
	if c.result.ExitCode != 0 {
		c.fail("compile failed (exit %d)\n%s", c.result.ExitCode, c.result.Stderr)
		return
	}
	c.goldStem = filepath.Join(c.dir, "flattened", c.base)
	for _, ext := range []string{".lst", ".obj", ".bin"} {
		c.compareArtifact(ext)
	}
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
