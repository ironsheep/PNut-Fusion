package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// These tests hold the committed program corpus to the source it was imported
// from. The source is the P1 OBEX, https://github.com/parallaxinc/propeller at
// the commit testdata/p1/SOURCES.md names, placed in the git-ignored
// REF-NO-COMMIT folder. It is not committed, so they skip where it is absent,
// as in CI; the legs that compile also need the pinned OpenSpin (make
// p1-tools).

const repoRoot = "../../.."

var (
	sourceAll   = filepath.Join(repoRoot, "REF-NO-COMMIT", "P1-Obex", "p1", "All") // https://github.com/parallaxinc/propeller
	programsDir = filepath.Join(repoRoot, "testdata", "p1", "PROGRAMS")
	sourcesMD   = filepath.Join(repoRoot, "testdata", "p1", "SOURCES.md")
	registerMD  = filepath.Join(repoRoot, "testdata", "p1", "NONCOMPILING.md")
	openSpinBin = filepath.Join(repoRoot, "dist", "ref", "openspin")
)

func needSource(t *testing.T) {
	t.Helper()
	if _, err := os.Stat(sourceAll); err != nil {
		t.Skipf("the import's source %s is absent (it is never committed), so the corpus is not checked against it", sourceAll)
	}
}

func needOpenSpin(t *testing.T) string {
	t.Helper()
	needSource(t)
	abs, err := filepath.Abs(openSpinBin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Skipf("the pinned OpenSpin %s is absent (make p1-tools)", abs)
	}
	return abs
}

// corpus is the committed program corpus with its two documents, parsed.
type corpus struct {
	m        *p1corpus.Manifest
	folderOf map[string]string // case folder -> folder in All/
	libFrom  map[string]string // lib/ or lib2/ file -> path in All/
	dups     map[string]string // duplicate top -> its case top
	excluded map[string]string // top -> class
	refused  []string
	register map[string]string // top -> category
	aliases  map[string]string // lib/ALIASES spelling -> canonical
}

func loadCorpus(t *testing.T) *corpus {
	t.Helper()
	m, err := p1corpus.Load(programsDir)
	if err != nil {
		t.Fatal(err)
	}
	sources := readText(t, sourcesMD)
	c := &corpus{m: m, folderOf: map[string]string{}, libFrom: map[string]string{}, dups: map[string]string{},
		excluded: map[string]string{}, register: map[string]string{}, aliases: map[string]string{}}
	for _, row := range tableRows(sources, "## Case folders") {
		c.folderOf[codeText(row[0])] = codeText(row[1])
	}
	for _, area := range []string{libDir, lib2Dir} {
		for _, row := range tableRows(sources, "### "+area+"/") {
			c.libFrom[area+"/"+codeText(row[0])] = codeText(row[3])
		}
	}
	for _, row := range tableRows(sources, "## Duplicate tops") {
		c.dups[codeText(row[0])] = codeText(row[1])
	}
	for _, row := range tableRows(sources, "### Tops left out by the licence rule") {
		c.excluded[codeText(row[0])] = strings.TrimSpace(row[1])
	}
	if _, rest, ok := strings.Cut(sources, "## Tops the command line refuses"); ok {
		for _, line := range strings.Split(rest, "\n") {
			if strings.HasPrefix(line, "## ") {
				break
			}
			if strings.HasPrefix(line, "- `") {
				c.refused = append(c.refused, codeText(line[2:]))
			}
		}
	}
	for _, row := range tableRows(readText(t, registerMD), "| Top |") {
		c.register[codeText(row[0])] = strings.TrimSpace(row[1])
	}
	for _, line := range strings.Split(readText(t, filepath.Join(programsDir, libDir, p1run.AliasesName)), "\n") {
		if sp, canon, ok := strings.Cut(line, "\t"); ok && !strings.HasPrefix(line, "#") {
			c.aliases[sp] = canon
		}
	}
	if len(c.folderOf) == 0 || len(c.libFrom) == 0 {
		t.Fatal("SOURCES.md lists no case folder or no shared file")
	}
	return c
}

func readText(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// tableRows returns the cells of the Markdown table that follows the line
// starting with heading, less its header and rule rows.
func tableRows(doc, heading string) [][]string {
	i := strings.Index(doc, "\n"+heading)
	if i < 0 {
		return nil
	}
	var rows [][]string
	started := false
	for _, line := range strings.Split(doc[i+1:], "\n")[1:] {
		if !strings.HasPrefix(line, "|") {
			if started {
				break
			}
			continue
		}
		started = true
		cells := splitCells(line)
		if len(cells) == 0 || strings.HasPrefix(cells[0], "---") || (len(rows) == 0 && !strings.Contains(cells[0], "`")) {
			continue
		}
		rows = append(rows, cells)
	}
	return rows
}

// splitCells splits a table row on the bars that are not escaped.
func splitCells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(line[i])
		}
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

// codeText returns the text of the first code span in s.
func codeText(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "``") {
		if end := strings.Index(s[2:], "``"); end >= 0 {
			return s[2 : 2+end]
		}
	}
	if strings.HasPrefix(s, "`") {
		if end := strings.Index(s[1:], "`"); end >= 0 {
			return s[1 : 1+end]
		}
	}
	return s
}

func fileDigest(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return digestOf(data)
}

// TestImportedFilesMatchTheirSource requires every committed file to hold the
// bytes of its source, except the three relicensed MCP2515 sources, whose
// difference must be the licence paragraph alone, and their LICENSE. It also
// requires the imported set to hold a UTF-16, a CR LF and a CR-only file, each
// unchanged.
func TestImportedFilesMatchTheirSource(t *testing.T) {
	needSource(t)
	c := loadCorpus(t)
	checked, utf16Files, crlfFiles, crFiles := 0, 0, 0, 0
	tally := func(data []byte) {
		switch {
		case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
			utf16Files++
		case bytes.Contains(data, []byte("\r\n")):
			crlfFiles++
		case bytes.Contains(data, []byte("\r")) && !bytes.Contains(data, []byte("\n")):
			crFiles++
		}
	}
	for _, mc := range c.m.Cases {
		folder, ok := c.folderOf[mc.Name]
		if !ok {
			t.Errorf("case %s is not in SOURCES.md's case folders", mc.Name)
			continue
		}
		pkg := packageOf(folder)
		for _, f := range mc.Files {
			committed := filepath.Join(programsDir, mc.Name, filepath.FromSlash(f))
			src := filepath.Join(sourceAll, filepath.FromSlash(folder), filepath.FromSlash(f))
			switch {
			case pkg == mcpPackage && f == "LICENSE":
				if readText(t, committed) != mcpLicense {
					t.Errorf("%s/%s is not the MIT LICENSE", mc.Name, f)
				}
				continue
			case pkg == mcpPackage && slices.Contains(mcpFiles, f):
				checkRelicensed(t, committed, src)
				checked++
				continue
			case reLicenceFile.MatchString(f) && !strings.Contains(f, "/"):
				src = packageLicence(t, pkg, f, fileDigest(t, committed))
			}
			data, err := os.ReadFile(committed)
			if err != nil {
				t.Fatal(err)
			}
			if digestOf(data) != fileDigest(t, src) {
				t.Errorf("%s/%s differs from %s", mc.Name, f, src)
			}
			tally(data)
			checked++
		}
	}
	for name, src := range c.libFrom {
		if digestOf([]byte(readText(t, filepath.Join(programsDir, name)))) != fileDigest(t, filepath.Join(sourceAll, src)) {
			t.Errorf("%s differs from %s", name, src)
		}
		checked++
	}
	t.Logf("%d committed sources checked against the source; unchanged: %d UTF-16, %d CR LF, %d CR-only", checked, utf16Files, crlfFiles, crFiles)
	if utf16Files == 0 || crlfFiles == 0 || crFiles == 0 {
		t.Error("the corpus lacks a UTF-16, a CR LF or a CR-only source")
	}
}

// packageLicence returns the licence file named name in package pkg whose
// digest is want, or the first so named when none matches.
func packageLicence(t *testing.T, pkg, name, want string) string {
	t.Helper()
	var first string
	err := filepath.WalkDir(filepath.Join(sourceAll, pkg), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != name {
			return err
		}
		if first == "" || fileDigest(t, p) == want {
			first = p
		}
		return nil
	})
	if err != nil || first == "" {
		t.Fatalf("package %s has no licence file %s: %v", pkg, name, err)
	}
	return first
}

// checkRelicensed requires the relicensed MCP2515 source committed to differ
// from its original src only in a run of header lines that held the GPL
// paragraph and now hold the MIT text, with the byte-order mark and every line
// ending kept.
func checkRelicensed(t *testing.T, committed, src string) {
	t.Helper()
	got, err := os.ReadFile(committed)
	if err != nil {
		t.Fatal(err)
	}
	orig, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(got, []byte{0xFF, 0xFE}) {
		t.Errorf("%s lost its byte-order mark", committed)
	}
	a, b := strings.Split(decodeText(orig), "\r\n"), strings.Split(decodeText(got), "\r\n")
	if strings.Contains(decodeText(got), "\n") && strings.Count(decodeText(got), "\n") != len(b)-1 {
		t.Errorf("%s has a line ending other than CR LF", committed)
	}
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}
	tail := 0
	for tail < len(a)-head && tail < len(b)-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	removed, added := strings.Join(a[head:len(a)-tail], "\n"), strings.Join(b[head:len(b)-tail], "\n")
	header := slices.IndexFunc(a, func(line string) bool { return strings.TrimSpace(line) == "}}" })
	if header < 0 || len(a)-tail > header {
		t.Errorf("%s: the change reaches past the header comment", committed)
	}
	if !strings.Contains(removed, "GNU General Public License") || strings.Contains(added, "General Public License") ||
		!strings.Contains(added, "Permission is hereby granted, free of charge") || !strings.Contains(strings.Join(b, "\n"), mcpCopyright) {
		t.Errorf("%s: the changed lines are not the GPL paragraph made MIT:\n-%s\n+%s", committed, removed, added)
	}
}

// forbiddenContent returns, by digest, the content no committed file may
// hold, judged from the source: every grant-less .spin file, every file of an
// excluded package found nowhere else, and the GPL originals of MCP2515.
func forbiddenContent(t *testing.T) (map[string]string, string) {
	t.Helper()
	out := map[string]string{}
	elsewhere := map[string]bool{}
	inExcluded := map[string]string{}
	planted := ""
	err := filepath.WalkDir(sourceAll, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(sourceAll, p)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		h := digestOf(data)
		if strings.HasSuffix(strings.ToLower(rel), ".spin") && grantless(data) {
			out[h] = "grant-less: " + rel
			if planted == "" {
				planted = p
			}
		}
		pkg := packageOf(rel)
		if pkg == mcpPackage && (slices.Contains(mcpFiles, path.Base(rel)) || path.Base(rel) == "COPYING") {
			out[h] = "GPL original: " + rel
		}
		if isExcludedPackage(pkg) {
			inExcluded[h] = rel
		} else {
			elsewhere[h] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for h, rel := range inExcluded {
		if !elsewhere[h] {
			out[h] = "excluded package: " + rel
		}
	}
	return out, planted
}

// TestNoExcludedOrGrantlessContent searches the committed corpus by content
// for any file of an excluded package, any grant-less file and the MCP2515
// GPL originals, and requires the search to find one planted in a scratch copy.
func TestNoExcludedOrGrantlessContent(t *testing.T) {
	needSource(t)
	forbidden, planted := forbiddenContent(t)
	n, err := checkContent(programsDir, forbidden)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d committed files hold none of %d forbidden contents", n, len(forbidden))
	if planted == "" {
		t.Fatal("the source holds no grant-less file to plant")
	}
	scratch := filepath.Join(t.TempDir(), "PROGRAMS")
	if err := os.CopyFS(filepath.Join(scratch, libDir), os.DirFS(filepath.Join(programsDir, libDir))); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(planted, filepath.Join(scratch, "some_case", filepath.Base(planted))); err != nil {
		t.Fatal(err)
	}
	_, err = checkContent(scratch, forbidden)
	if want := "some_case/" + filepath.Base(planted) + " holds forbidden content"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("the planted %s was not found: %v", planted, err)
	}
}

// TestEveryTopIsAccountedForOnce requires every .spin file of the source's
// All/ to be exactly one of: a case top, a duplicate folded into one, a licence
// exclusion, a top the command line refuses, or a register row.
func TestEveryTopIsAccountedForOnce(t *testing.T) {
	needSource(t)
	c := loadCorpus(t)
	place := map[string][]string{}
	for _, mc := range c.m.Cases {
		seen := map[string]bool{}
		for _, run := range mc.Runs {
			if !seen[run.Top] {
				seen[run.Top] = true
				top := c.folderOf[mc.Name] + "/" + run.Top
				place[top] = append(place[top], "case")
			}
		}
	}
	for top := range c.dups {
		place[top] = append(place[top], "duplicate")
	}
	for top := range c.excluded {
		place[top] = append(place[top], "excluded")
	}
	for _, top := range c.refused {
		place[top] = append(place[top], "refused")
	}
	caseMismatchRows := 0
	for top, category := range c.register {
		place[top] = append(place[top], "register")
		if category == caseMismatch.String() {
			caseMismatchRows++
		}
	}
	var tops []string
	err := filepath.WalkDir(sourceAll, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".spin") {
			rel, _ := filepath.Rel(sourceAll, p)
			tops = append(tops, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, top := range tops {
		switch places := place[top]; len(places) {
		case 1:
			counts[places[0]]++
		case 0:
			t.Errorf("%s is accounted for nowhere", top)
		default:
			t.Errorf("%s is accounted for more than once: %v", top, places)
		}
		delete(place, top)
	}
	for top := range place {
		t.Errorf("%s is accounted for but is no top of All/", top)
	}
	t.Logf("%d tops: %v", len(tops), counts)
	if caseMismatchRows == 0 {
		t.Error("no case-mismatch top in the register")
	}
}

// staged stages run of case mc from area and compiles it with OpenSpin.
func staged(t *testing.T, openspin, area string, m *p1corpus.Manifest, mc p1corpus.Case, run p1corpus.Run, drop ...string) (int, string) {
	t.Helper()
	dst := t.TempDir()
	work, err := p1run.Stage(area, m, mc, run, dst)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range drop {
		if err := os.Remove(filepath.Join(dst, mc.Name, filepath.FromSlash(f))); err != nil {
			t.Fatal(err)
		}
	}
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(openspin, args...)
	cmd.Dir = work
	out, err := cmd.Output()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0, string(out)
	case errors.As(err, &exitErr):
		return exitErr.ExitCode(), string(out)
	}
	t.Fatal(err)
	return 0, ""
}

// defaultRuns returns the default compile of every top of mc.
func defaultRuns(mc p1corpus.Case) []p1corpus.Run {
	var runs []p1corpus.Run
	for _, r := range mc.Runs {
		if len(r.Options) > 0 && r.Options[0].Term == p1corpus.Quiet && !r.Has(p1corpus.Unused) && r.NoGolden == 0 {
			runs = append(runs, r)
		}
	}
	return runs
}

// TestDatFileInputsAreNeeded requires each non-.spin input of a case (a DAT
// FILE include) to be what a top of the case needs: with it the top
// compiles, without it OpenSpin cannot open it.
func TestDatFileInputsAreNeeded(t *testing.T) {
	openspin := needOpenSpin(t)
	c := loadCorpus(t)
	found := 0
	for _, mc := range c.m.Cases {
		for _, f := range mc.Files {
			if strings.HasSuffix(strings.ToLower(f), ".spin") || reLicenceFile.MatchString(f) {
				continue
			}
			needed := false
			for _, run := range defaultRuns(mc) {
				if exit, _ := staged(t, openspin, programsDir, c.m, mc, run); exit != 0 {
					continue
				}
				if exit, out := staged(t, openspin, programsDir, c.m, mc, run, f); exit != 0 && strings.Contains(out, "Cannot find/open dat file: "+path.Base(f)) {
					needed = true
				}
			}
			if !needed {
				t.Errorf("%s/%s: no top of the case needs it", mc.Name, f)
			}
			found++
		}
	}
	t.Logf("%d DAT FILE inputs, each needed by its case", found)
	if found == 0 {
		t.Error("no case has a DAT FILE input")
	}
}

// TestLib2IsSearchedFirst requires every run that searches lib2/ ahead of
// lib/ to compile, and to fail with the folders the other way round.
func TestLib2IsSearchedFirst(t *testing.T) {
	openspin := needOpenSpin(t)
	c := loadCorpus(t)
	found := 0
	for _, mc := range c.m.Cases {
		for _, run := range defaultRuns(mc) {
			inc := run.Values(p1corpus.Include)
			if !slices.Contains(inc, "../"+lib2Dir) {
				continue
			}
			found++
			if exit, out := staged(t, openspin, programsDir, c.m, mc, run); exit != 0 {
				t.Errorf("%s/%s does not compile with lib2/ first: %s", mc.Name, run.Top, out)
			}
			rev := run
			rev.Options = nil
			for _, o := range run.Options {
				if o.Term != p1corpus.Include {
					rev.Options = append(rev.Options, o)
				}
			}
			slices.Reverse(inc)
			for _, d := range inc {
				rev.Options = append(rev.Options, p1corpus.Option{Term: p1corpus.Include, Value: d})
			}
			if exit, out := staged(t, openspin, programsDir, c.m, mc, rev); exit == 0 || !strings.Contains(out, "Expected a subroutine name") {
				t.Errorf("%s/%s with lib/ first: exit %d, %q; want a failure, Expected a subroutine name", mc.Name, run.Top, exit, out)
			}
		}
	}
	t.Logf("%d tops search lib2/ first", found)
	if found == 0 {
		t.Error("no run searches lib2/")
	}
}

// TestSensirionDemoUsesTheMITFloat32 requires lib/Float32.spin to be the MIT
// copy from Enhanced Servo Controller with Acceleration, and SensirionDemo to
// compile against it.
func TestSensirionDemoUsesTheMITFloat32(t *testing.T) {
	openspin := needOpenSpin(t)
	c := loadCorpus(t)
	const mit = "Enhanced Servo Controller with Acceleration/Float32.spin"
	if got := c.libFrom["lib/Float32.spin"]; got != mit {
		t.Fatalf("lib/Float32.spin is taken from %q, want %q", got, mit)
	}
	data, err := os.ReadFile(filepath.Join(sourceAll, filepath.FromSlash(mit)))
	if err != nil {
		t.Fatal(err)
	}
	if grantless(data) || !strings.Contains(decodeText(data), "Permission is hereby granted, free of charge") {
		t.Fatalf("%s does not carry the MIT grant", mit)
	}
	for _, mc := range c.m.Cases {
		if c.folderOf[mc.Name] != "Sensirion Demo" {
			continue
		}
		for _, run := range defaultRuns(mc) {
			if run.Top == "SensirionDemo.spin" {
				if exit, out := staged(t, openspin, programsDir, c.m, mc, run); exit != 0 {
					t.Fatalf("SensirionDemo does not compile: %s", out)
				}
				return
			}
		}
	}
	t.Fatal("no case top Sensirion Demo/SensirionDemo.spin")
}

// TestAliasSpellingsAreNeeded requires the tops that ask for a lib/ file under
// another spelling to compile through ALIASES and to fail with it emptied. The
// emptied leg first probes whether its folder folds case; there every spelling
// reaches its file anyway, so the leg skips.
func TestAliasSpellingsAreNeeded(t *testing.T) {
	openspin := needOpenSpin(t)
	c := loadCorpus(t)
	area := filepath.Join(t.TempDir(), "PROGRAMS")
	for _, d := range []string{libDir, lib2Dir} {
		if err := os.CopyFS(filepath.Join(area, d), os.DirFS(filepath.Join(programsDir, d))); err != nil {
			t.Fatal(err)
		}
	}
	folds, err := foldsCase(area)
	if err != nil {
		t.Fatal(err)
	}
	if folds {
		t.Skip("the temp folder resolves names without regard to case, so every spelling reaches its file without ALIASES")
	}
	empty := "# " + generatedBy + "\n"
	if err := os.WriteFile(filepath.Join(area, libDir, p1run.AliasesName), []byte(empty), 0o644); err != nil {
		t.Fatal(err)
	}
	needs := map[string]int{}
	for _, mc := range c.m.Cases {
		for _, run := range defaultRuns(mc) {
			if !slices.Contains(run.Values(p1corpus.Include), "../"+libDir) {
				continue
			}
			for _, f := range mc.Files {
				if err := copyFile(filepath.Join(programsDir, mc.Name, filepath.FromSlash(f)), filepath.Join(area, mc.Name, filepath.FromSlash(f))); err != nil {
					t.Fatal(err)
				}
			}
			exit, out := staged(t, openspin, area, c.m, mc, run)
			m, ok := missingFile([]byte(out))
			if exit == 0 || !ok || c.aliases[m.name] == "" {
				continue
			}
			needs[m.name]++
			if exit, out := staged(t, openspin, programsDir, c.m, mc, run); exit != 0 && strings.Contains(out, "Can not find/open file") {
				t.Errorf("%s/%s cannot find a file even through ALIASES: %s", mc.Name, run.Top, out)
			}
		}
	}
	t.Logf("tops that fail with ALIASES emptied, by the spelling they ask for: %v", needs)
	if len(needs) == 0 {
		t.Error("no top fails with ALIASES emptied")
	}
}
