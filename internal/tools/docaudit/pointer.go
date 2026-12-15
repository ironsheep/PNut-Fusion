package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// classPointer is a committed file that points at content the repository does
// not carry: a path into a git-ignored tree, a working-record name, a question
// or task id. A reader of a clone cannot follow any of them.
const classPointer = "POINTER"

// pointerRule is one shape of pointer the scan looks for.
type pointerRule struct {
	re   *regexp.Regexp
	what string // the verdict
}

// notWordBefore keeps a rule from matching inside a longer name ("replanning/").
const notWordBefore = `(?:^|[^A-Za-z0-9_.-])`

var pointerRules = []pointerRule{
	{regexp.MustCompile(notWordBefore + `(planning/|\.claude/)`), "a path into a git-ignored working tree"},
	{regexp.MustCompile(`CLAUDE\.md`), "the name of an agent file that is not committed"},
	{regexp.MustCompile(notWordBefore + `(studies/)`), "a path into the working studies"},
	{regexp.MustCompile(`openspin-R[0-9]|p1-research|p1-spinc-disagreements\.md|pnut-suspicions|p1-go-design`), "the name of a working record"},
	{regexp.MustCompile(`PNUT-TS-DEFECTS|PNUT-DEFECTS`), "the name of a working record"},
	{regexp.MustCompile(`quirk Q[0-9]|provisional on U[0-9]|\(U[0-9]+(?:, U[0-9]+)*\)|\(R[1-8] D[0-9]+\)|R[1-8] §`), "a research or question id"},
	{regexp.MustCompile(`«#[0-9]+|P1-CORPUS|P2-PORT|P1-PORT|(?i:punch[- ]list)`), "a task, sprint or punch-list name"},
	{regexp.MustCompile(`REF-NO-COMMIT`), "the maintainer's own reference folder, which nothing in the repository depends on"},
}

// refInputs is the one git-ignored folder a committed file may name, and only
// beside where its content comes from: a URL, or the BUILD-RUN.md section that
// lists the sources with their pins.
var (
	refInputs = regexp.MustCompile(notWordBefore + `ref-inputs`)
	refSource = regexp.MustCompile(`https?://|BUILD-RUN\.md`)
)

// refSourceReach is how many lines either side of a ref-inputs mention the
// URL or the BUILD-RUN.md mention may lie.
const refSourceReach = 8

// pointerOwn are the committed files that exist to name the ignored trees, so
// they are not scanned: the audit's own sources, which hold the patterns, and
// the ignore file.
var pointerOwn = []string{"internal/tools/docaudit/", ".gitignore"}

// pointerScanned reports whether the scan reads the tracked file path: every
// file but the goldens, the case sources of the regression corpora, and the
// scan's own files. A file that is not text is skipped when it is read.
func pointerScanned(path string) bool {
	if strings.HasSuffix(path, ".GOLD") {
		return false
	}
	if strings.HasPrefix(path, "testdata/") {
		switch filepath.Ext(path) {
		case ".spin", ".spin2":
			return false
		}
	}
	for _, own := range pointerOwn {
		if path == own || (strings.HasSuffix(own, "/") && strings.HasPrefix(path, own)) {
			return false
		}
	}
	return true
}

// isText reports whether data is text to scan: no NUL byte near its start and
// valid UTF-8 throughout.
func isText(data []byte) bool {
	head := data[:min(len(data), 8000)]
	return !bytes.Contains(head, []byte{0}) && utf8.Valid(data)
}

// checkPointers returns a finding for every pointer in the text of the file
// path.
func checkPointers(path, text string) []Finding {
	var findings []Finding
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		for _, rule := range pointerRules {
			if m := rule.re.FindString(line); m != "" {
				findings = append(findings, Finding{Class: classPointer, Doc: path, Line: i + 1,
					Quote: strings.TrimSpace(m), Verdict: rule.what + "; a clone does not carry it"})
			}
		}
		if refInputs.MatchString(line) && !sourceNear(lines, i) {
			findings = append(findings, Finding{Class: classPointer, Doc: path, Line: i + 1, Quote: "ref-inputs",
				Verdict: fmt.Sprintf("a git-ignored folder named with no URL or BUILD-RUN.md within %d lines to say where its content comes from", refSourceReach)})
		}
	}
	return findings
}

// sourceNear reports whether a URL or a BUILD-RUN.md mention lies within
// refSourceReach lines of line i.
func sourceNear(lines []string, i int) bool {
	lo, hi := max(0, i-refSourceReach), min(len(lines), i+refSourceReach+1)
	return slices.ContainsFunc(lines[lo:hi], refSource.MatchString)
}

// gitListAll returns every file git tracks in root, sorted, each once. A file
// that is only in a working tree (a local editor setting, say) is not part of
// the repository and is not read.
func gitListAll(root string) ([]string, error) {
	return gitLsFiles(root, "--cached")
}

// scanPointers reads the files listed that the scan covers and returns their
// findings, in path and line order, with how many text files it read.
func scanPointers(root string, listed []string) (findings []Finding, read int, err error) {
	for _, p := range listed {
		if !pointerScanned(p) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			if os.IsNotExist(err) {
				continue // listed as tracked, deleted in the working tree
			}
			return nil, 0, err
		}
		if !isText(data) {
			continue
		}
		read++
		findings = append(findings, checkPointers(p, string(data))...)
	}
	sort.SliceStable(findings, func(i, j int) bool {
		a, b := findings[i], findings[j]
		if a.Doc != b.Doc {
			return a.Doc < b.Doc
		}
		return a.Line < b.Line
	})
	return findings, read, nil
}
