// Command docaudit reports where the tracked user documents have drifted from
// the built binary. It is run by `make doc-audit`:
//
//	docaudit [-root dir] [-bin path] [-corpus dir] [-p1corpus dir] [-makefile file] [-strict]
//
// It finds the documents itself (the '*.md' files git tracks, or would track
// once added, less planning/, .claude/ and testdata/), prints that scope, then reports four classes of
// finding, each with a verdict:
//
//	ORPHAN     CLI output or a command a document quotes that the binary does
//	           not produce or accept
//	DUPLICATE  the same transcript block in two documents
//	COUNT      a number a document asserts that differs from its source: the
//	           case counts of the P2 and P1 regression runs, the option
//	           table's length, the Spin2 range of -V, the step count of the
//	           release gate (in a paragraph that names the gate)
//	POINTER    a path into a git-ignored tree (planning/, .claude/,
//	           REF-NO-COMMIT/, or ref-inputs/ with no URL or BUILD-RUN.md
//	           beside it), or the name of a working record, question, task
//	           or sprint, in any
//	           tracked text file but the goldens, the corpus case sources and
//	           the audit's own sources
//
// The audit is advisory: findings never change the exit status. It exits
// non-zero only when it could not run (no binary, no corpus, no git, an
// unreadable document) or when its scope is empty. With -strict, any finding
// also exits 1; the release gate runs it that way.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/regress"
)

// excludedDirs are the working areas that are not user-facing documents.
var excludedDirs = []string{"planning/", ".claude/", "testdata/"}

func main() {
	root := flag.String("root", ".", "repository root; document paths are relative to it")
	bin := flag.String("bin", "dist/pnuts", "the built binary, relative to -root unless absolute")
	corpus := flag.String("corpus", "testdata/p2", "the P2 regression corpus, relative to -root unless absolute")
	p1corpus := flag.String("p1corpus", "testdata/p1", "the P1 regression corpus, relative to -root unless absolute")
	makefile := flag.String("makefile", "Makefile", "the Makefile whose release-gate labels give the gate's step count, relative to -root unless absolute")
	strict := flag.Bool("strict", false, "exit 1 when the audit has any finding")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: docaudit [-root dir] [-bin path] [-corpus dir] [-p1corpus dir] [-makefile file] [-strict]")
		os.Exit(2)
	}
	cfg := Config{Root: *root, Binary: under(*root, *bin), Corpus: under(*root, *corpus), P1Corpus: under(*root, *p1corpus),
		Makefile: under(*root, *makefile), List: gitList, ListFiles: gitListAll, Strict: *strict}
	os.Exit(run(cfg, os.Stdout, os.Stderr))
}

func under(root, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(root, path)
}

// Config says where the audit looks.
type Config struct {
	Root   string // document paths are relative to it
	Binary string // the built compiler
	Corpus string // the testdata/p2 directory
	// P1Corpus is the testdata/p1 directory.
	P1Corpus string
	// Makefile is the file whose release-gate recipe labels the gate's steps.
	Makefile string
	// List returns every tracked markdown file under root, slash-separated.
	List func(root string) ([]string, error)
	// ListFiles returns every tracked file of any kind under root, slash-
	// separated; the POINTER scan reads them. Nil leaves that scan out.
	ListFiles func(root string) ([]string, error)
	// Strict makes any finding exit non-zero; otherwise findings are advisory.
	Strict bool
}

// gitList returns the markdown files git tracks or would track in root:
// committed ones, and new ones not yet added that no .gitignore rule hides, so
// a page is audited before its first commit.
func gitList(root string) ([]string, error) {
	return gitLsFiles(root, "--cached", "--others", "--exclude-standard", "*.md")
}

// gitLsFiles runs git ls-files with args in root and returns the paths it
// lists, slash-separated, sorted, each once.
func gitLsFiles(root string, args ...string) ([]string, error) {
	cmd := exec.Command("git", append([]string{"ls-files", "-z"}, args...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			files = append(files, p)
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

// scope splits the tracked documents into those audited and those left out.
func scope(tracked []string) (audited, left []string) {
	for _, p := range tracked {
		if excluded(p) {
			left = append(left, p)
		} else {
			audited = append(audited, p)
		}
	}
	return audited, left
}

func excluded(path string) bool {
	for _, dir := range excludedDirs {
		if strings.HasPrefix(path, dir) {
			return true
		}
	}
	return false
}

// run audits and writes the report to out, and the reason for any failure to
// errw. It returns the exit status: 0 when it ran over a non-empty scope.
func run(cfg Config, out, errw io.Writer) int {
	// A report that cannot be written has nowhere to say so.
	say := func(format string, args ...any) { _, _ = fmt.Fprintf(out, format, args...) }
	fail := func(format string, args ...any) int {
		_, _ = fmt.Fprintf(errw, "docaudit: "+format+"\n", args...)
		return 1
	}
	tracked, err := cfg.List(cfg.Root)
	if err != nil {
		return fail("%v", err)
	}
	audited, left := scope(tracked)
	say("doc-audit scope\n")
	say("  documents: %d ('*.md' tracked or not ignored, less %s)\n", len(audited), strings.Join(excludedDirs, " "))
	for _, p := range audited {
		say("    %s\n", p)
	}
	say("  left out: %d tracked", len(left))
	if len(left) > 0 {
		say(" (%s)", strings.Join(left, ", "))
	}
	say("\n")
	say("  not audited: docs/coverage/ is HTML generated by `make coverage-report`\n")
	if len(audited) == 0 {
		return fail("no documents in scope: nothing was audited")
	}

	truth, err := gather(cfg)
	if err != nil {
		return fail("%v", err)
	}
	say("truth\n")
	say("  binary: %s -> %q\n", cfg.Binary, truth.VersionLine)
	say("  option table: %d options (internal/cli/cmdline)\n", len(truth.Terms))
	say("  corpus: %d P2 golden cases (counted as TestP2 selects them, %s)\n", truth.Cases, cfg.Corpus)
	say("  corpus: %d P1 golden cases (counted as TestP1 judges them, one per case folder, %s)\n", truth.P1Cases, cfg.P1Corpus)
	say("  multi-error area: %d P2 cases, %d P1 cases (counted as TestMultiError runs them, %s and %s)\n",
		truth.MultiErrorCases, truth.P1MultiErrorCases,
		filepath.Join(cfg.Corpus, regress.MultiErrorSuites[0].Dir), filepath.Join(cfg.P1Corpus, regress.MultiErrorSuites[1].Dir))
	say("  release gate: %d steps (the n/%d labels of release-gate in %s)\n", truth.GateSteps, truth.GateSteps, cfg.Makefile)

	docs := make([]Doc, 0, len(audited))
	for _, p := range audited {
		text, err := os.ReadFile(filepath.Join(cfg.Root, filepath.FromSlash(p)))
		if err != nil {
			return fail("%v", err)
		}
		docs = append(docs, Doc{Path: p, Text: string(text)})
	}

	findings, seen := audit(docs, truth)
	say("examined\n")
	say("  %d fenced blocks: %d help, %d version, %d quoted command lines, %d option-help lines\n",
		seen.FencedBlocks, seen.HelpBlocks, seen.VersionBlocks, seen.CommandLines, seen.OptionLines)
	say("  %d quoted message spans, %d count claims\n", seen.MessageSpans, seen.CountClaims)
	if cfg.ListFiles != nil {
		listed, err := cfg.ListFiles(cfg.Root)
		if err != nil {
			return fail("%v", err)
		}
		pointers, read, err := scanPointers(cfg.Root, listed)
		if err != nil {
			return fail("%v", err)
		}
		if read == 0 {
			return fail("the pointer scan read no text file: nothing was audited")
		}
		say("  %d text files scanned for pointers (every tracked file less goldens, corpus case sources, binary files, %s)\n",
			read, strings.Join(pointerOwn, " and "))
		findings = append(findings, pointers...)
	}

	tally := map[string]int{}
	say("findings\n")
	for _, f := range findings {
		tally[f.Class]++
		say("%-9s %s:%d: %q -> %s\n", f.Class, f.Doc, f.Line, f.Quote, f.Verdict)
	}
	if len(findings) == 0 {
		say("  none\n")
	}
	status := "advisory; the exit status says only that the audit ran"
	if cfg.Strict {
		status = "strict; any finding exits 1"
	}
	say("summary: %d %s, %d %s, %d %s, %d %s over %d documents (%s)\n",
		tally[classOrphan], classOrphan, tally[classDuplicate], classDuplicate, tally[classCount], classCount,
		tally[classPointer], classPointer, len(audited), status)
	if cfg.Strict && len(findings) > 0 {
		return fail("%d findings under -strict", len(findings))
	}
	return 0
}

// versionOutput is the binary's -V line, under either name it can be started as.
var versionOutput = regexp.MustCompile(`^(?:pnuts|pnut-fusion) v(\S+) \(Spin2 v(\d+)[–-]v(\d+)\)$`)

// gateLabel is the label of a release-gate step in the Makefile: the echo
// "release-gate $(VERSION): n/N name".
var gateLabel = regexp.MustCompile(`release-gate \$\(VERSION\): (\d+)/(\d+) `)

// gateStepCount returns the number of steps the release-gate recipe of the
// Makefile text labels. Every label must give the same total and the labels
// must number the steps 1 to that total in order; a recipe that does not is an
// error, so that a half-renumbered gate is not read as either count.
func gateStepCount(makefile string) (int, error) {
	labels := gateLabel.FindAllStringSubmatch(makefile, -1)
	if len(labels) == 0 {
		return 0, errors.New("no 'release-gate $(VERSION): n/N' label found")
	}
	total := atoi(labels[0][2])
	for i, l := range labels {
		if atoi(l[2]) != total {
			return 0, fmt.Errorf("the label %s/%s says %s steps, the first label says %d", l[1], l[2], l[2], total)
		}
		if atoi(l[1]) != i+1 {
			return 0, fmt.Errorf("the label %d of the recipe is numbered %s; the steps are numbered 1 to %d in order", i+1, l[1], total)
		}
	}
	if len(labels) != total {
		return 0, fmt.Errorf("%d labels say the gate has %d steps", len(labels), total)
	}
	return total, nil
}

// gather reads the truth the documents are checked against: the binary's -V
// and -h output, the option table, the case counts of the P2 and P1 corpora,
// and the release gate's step count.
func gather(cfg Config) (Truth, error) {
	binary := cfg.Binary
	vout, err := capture(binary, "-V")
	if err != nil {
		return Truth{}, err
	}
	vline := strings.TrimSpace(vout)
	m := versionOutput.FindStringSubmatch(vline)
	if m == nil {
		return Truth{}, fmt.Errorf("%s -V printed %q, which is not 'pnuts v<version> (Spin2 vNN–vNN)'", binary, vline)
	}
	vline = asPnuts(vline)
	hout, err := capture(binary, "-h")
	if err != nil {
		return Truth{}, err
	}
	// The truth is how the binary prints under the name it is built as.
	helpLines := strings.Split(hout, "\n")
	for i, l := range helpLines {
		helpLines[i] = asPnuts(l)
	}
	hout = strings.Join(helpLines, "\n")
	if !helpOpening.MatchString(strings.TrimSpace(hout)) {
		return Truth{}, fmt.Errorf("%s -h printed no usage block", binary)
	}
	cases, err := regress.CaseCount(cfg.Corpus)
	if err != nil {
		return Truth{}, fmt.Errorf("corpus: %w", err)
	}
	p1Cases, err := regress.P1CaseCount(cfg.P1Corpus)
	if err != nil {
		return Truth{}, fmt.Errorf("P1 corpus: %w", err)
	}
	areaCases, err := regress.MultiErrorCaseCount(cfg.Corpus, regress.TargetP2)
	if err != nil {
		return Truth{}, fmt.Errorf("corpus: %w", err)
	}
	p1AreaCases, err := regress.MultiErrorCaseCount(cfg.P1Corpus, regress.TargetP1)
	if err != nil {
		return Truth{}, fmt.Errorf("P1 corpus: %w", err)
	}
	makefile, err := os.ReadFile(cfg.Makefile)
	if err != nil {
		return Truth{}, err
	}
	steps, err := gateStepCount(string(makefile))
	if err != nil {
		return Truth{}, fmt.Errorf("%s: %w", cfg.Makefile, err)
	}
	image, err := os.ReadFile(binary)
	if err != nil {
		return Truth{}, err
	}
	mark := func(s string) string { return strings.ReplaceAll(s, "v"+m[1], versionMark) }
	return Truth{
		Help:        mark(strings.ReplaceAll(hout, "\r\n", "\n")),
		VersionLine: mark(vline),
		Version:     m[1],
		Terms:       cmdline.Terms(),
		Binary:      image,
		SpinLow:     atoi(m[2]),
		SpinHigh:    atoi(m[3]),
		Cases:       cases,
		P1Cases:     p1Cases,
		GateSteps:   steps,

		MultiErrorCases:   areaCases,
		P1MultiErrorCases: p1AreaCases,
	}, nil
}

// capture runs the binary and returns its standard output. A non-zero exit
// is no failure when the output is there; failing to start it is.
func capture(binary string, args ...string) (string, error) {
	out, err := exec.Command(binary, args...).Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || len(out) == 0) {
		return "", fmt.Errorf("%s %s: %w", binary, strings.Join(args, " "), err)
	}
	return string(out), nil
}
