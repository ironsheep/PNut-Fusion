package regress

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The P2 regression suite. It is opt-in until the Go compiler exists:
//
//	PNUT_FUSION_REGRESS=1 go test ./internal/regress/           (Go compiler, in-process)
//	PNUT_FUSION_REGRESS=1 PNUT_FUSION_COMPILER=/usr/local/bin/pnut-ts \
//	    go test ./internal/regress/                              (an external compiler)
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
		return External{Path: path}
	}
	return InProcess{}
}

func TestP2(t *testing.T) {
	runner := runnerFromEnv(t)
	t.Logf("compiler under test: %s", runner.Name())
	for _, suite := range P2Suites {
		t.Run(suite.Name, func(t *testing.T) {
			t.Parallel()
			dir := stageCorpus(t, suite.Dir)
			for _, file := range suiteFiles(t, suite, dir) {
				base := strings.TrimSuffix(filepath.Base(file), ".spin2")
				// Name by path within the suite: LARGE holds the same basename
				// in more than one project folder.
				name, _ := filepath.Rel(dir, strings.TrimSuffix(file, ".spin2"))
				t.Run(filepath.ToSlash(name), func(t *testing.T) {
					t.Parallel()
					c := &caseRun{t: t, runner: runner, suite: suite, file: file, base: base,
						dir: filepath.Dir(file), stem: strings.TrimSuffix(file, ".spin2")}
					c.run()
				})
			}
		})
	}
}

// stageCorpus copies a corpus directory into a fresh temp dir, so outputs
// never land in the source tree and every run starts clean.
func stageCorpus(t *testing.T, rel string) string {
	t.Helper()
	src := filepath.Join(corpusRoot, rel)
	dst := filepath.Join(t.TempDir(), filepath.FromSlash(rel))
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatalf("staging %s: %v", rel, err)
	}
	return dst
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
		base := strings.TrimSuffix(filepath.Base(m), ".spin2")
		if suite.Select == nil || suite.Select(base) {
			files = append(files, m)
		}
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
	c.t.Helper()
	c.t.Errorf(format, args...)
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
		err = CompareListing(c.out(ext), c.gold(ext), nil)
	} else {
		err = CompareBinary(c.out(ext), c.gold(ext))
	}
	if err != nil {
		c.fail("%s: %v", ext, err)
	}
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

// flowLarge ports LARGE-tests/pnut-ts-large.test.ts: a file is a case only
// if its .lst.GOLD exists; each artifact with a GOLD is compared.
func (c *caseRun) flowLarge() {
	if !exists(c.gold(".lst")) {
		c.t.Skip("no .lst.GOLD (local-only fixture)")
	}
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
// fixed file list and keeps two of its goldens under flattened/.
func TestP2Include(t *testing.T) {
	runner := runnerFromEnv(t)
	dir := stageCorpus(t, "INCLUDE-tests")
	for _, want := range []string{"lib", "inc", "flattened"} {
		if fi, err := os.Stat(filepath.Join(dir, want)); err != nil || !fi.IsDir() {
			t.Fatalf("INCLUDE-tests/%s missing", want)
		}
	}

	t.Run("inc_test_abs_path", func(t *testing.T) {
		file := filepath.Join(dir, "inc_test_abs_path.spin2")
		r := runner.Run(dir, []string{"-l", "-I", filepath.Join(dir, "lib"), "--", file})
		if !exists(strings.TrimSuffix(file, ".spin2") + ".bin") {
			t.Errorf("no .bin produced (exit %d)\n%s", r.ExitCode, r.Stderr)
		}
	})
	for _, base := range []string{"inc_consts_only", "inc_with_pub"} {
		t.Run(base, func(t *testing.T) {
			file := filepath.Join(dir, base+".spin2")
			r := runner.Run(dir, []string{"-l", "-O", "-I", filepath.Join(dir, "inc"), "--", file})
			if r.ExitCode != 0 {
				t.Fatalf("compile failed (exit %d)\n%s", r.ExitCode, r.Stderr)
			}
			for _, ext := range []string{".lst", ".obj", ".bin"} {
				out := filepath.Join(dir, base+ext)
				gold := filepath.Join(dir, "flattened", base+ext+".GOLD")
				var err error
				if ext == ".lst" {
					err = CompareListing(out, gold, nil)
				} else {
					err = CompareBinary(out, gold)
				}
				if err != nil {
					t.Errorf("%s: %v", ext, err)
				}
			}
		})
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
