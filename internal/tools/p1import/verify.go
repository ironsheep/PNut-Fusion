package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// corpusPrefix is the corpus folder from the repository root, for the
// portability check of the paths the import makes.
const corpusPrefix = "testdata/p1"

// proveRelicensing compiles each MCP2515 case top with the relicensed files
// in place of the originals, in its package as the tree holds it, and
// requires the default and the unused compile to be byte-identical to the
// originals': only comment text changed. A difference stops the import.
// The modes whose output does change (those that print the header's
// documentation comment) are recorded.
func (p *pipeline) proveRelicensing(l *layout) error {
	p.mcpAfter = map[string][]outcome{}
	p.mcpChanged = map[string][]string{}
	for _, cf := range l.cases {
		if cf.pkg != mcpPackage {
			continue
		}
		for _, c := range cf.tops {
			after := make([]outcome, len(programModes))
			for i, run := range programRuns(path.Base(c.top), nil) {
				o, err := p.compileRelicensed(cf, c, run)
				if err != nil {
					return err
				}
				after[i] = o
				if !o.equal(c.inTree[i]) {
					if i < 2 {
						return fmt.Errorf("%s: the relicensed files change the %s compile: %s; stop until an independent check settles it",
							c.top, modeName(i), c.inTree[i].diff(o))
					}
					p.mcpChanged[c.top] = append(p.mcpChanged[c.top], modeName(i))
				}
			}
			p.mcpAfter[c.top] = after
			p.logf("MCP2515 %s: default and unused outputs byte-identical after relicensing; changed: %s",
				c.top, strings.Join(p.mcpChanged[c.top], ", "))
		}
	}
	return nil
}

func (p *pipeline) compileRelicensed(cf *caseFolder, c *candidate, run p1corpus.Run) (outcome, error) {
	root, work, err := p.sb.inTree(p.t, c.top)
	if err != nil {
		return outcome{}, err
	}
	defer removeScratch(root)
	for rel, data := range cf.write {
		src, ok := cf.files[rel]
		if !ok || src == "" {
			continue
		}
		dst := filepath.Join(root, filepath.FromSlash(src))
		if err := os.Remove(dst); err != nil {
			return outcome{}, err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return outcome{}, err
		}
	}
	return p.c.compile(work, run)
}

// expected returns what run of the case top c should give: its outcome in the
// tree, or with the relicensed files for MCP2515.
func (p *pipeline) expected(c *candidate, i int) outcome {
	if after, ok := p.mcpAfter[c.top]; ok {
		return after[i]
	}
	return c.inTree[i]
}

// verifyStaged loads the written PROGRAMS tree with its manifest, stages every
// run as the harness does (p1run.Stage), compiles it there, and requires the
// outcome the run had in the tree. It returns the number of runs checked.
func (p *pipeline) verifyStaged(dir string, l *layout) (int, error) {
	m, err := p1corpus.Load(dir)
	if err != nil {
		return 0, err
	}
	type leg struct {
		c   p1corpus.Case
		run p1corpus.Run
		top *candidate
		i   int
	}
	var legs []leg
	for _, mc := range m.Cases {
		cf := l.byName[mc.Name]
		if cf == nil {
			return 0, fmt.Errorf("manifest case %s is not a case of the layout", mc.Name)
		}
		perTop := map[string]int{}
		for _, run := range mc.Runs {
			var top *candidate
			for _, c := range cf.tops {
				if path.Base(c.top) == run.Top {
					top = c
				}
			}
			if top == nil {
				return 0, fmt.Errorf("case %s: run top %s is no case top", mc.Name, run.Top)
			}
			legs = append(legs, leg{mc, run, top, perTop[run.Top]})
			perTop[run.Top]++
		}
	}
	var problems []string
	results := make([]string, len(legs))
	err = parallel(len(legs), p.cfg.jobs, func(k int) error {
		lg := legs[k]
		dst, err := p.sb.fresh()
		if err != nil {
			return err
		}
		defer removeScratch(dst)
		work, err := p1run.Stage(dir, m, lg.c, lg.run, dst)
		if err != nil {
			return err
		}
		o, err := p.c.compile(work, lg.run)
		if err != nil {
			return err
		}
		if want := p.expected(lg.top, lg.i); !want.equal(o) {
			results[k] = fmt.Sprintf("%s/%s %s: %s", lg.c.Name, lg.run.Top, modeName(lg.i), want.diff(o))
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	for _, r := range results {
		if r != "" {
			problems = append(problems, r)
		}
	}
	if len(problems) > 0 {
		return len(legs), fmt.Errorf("%d staged runs differ from the tree:\n%s", len(problems), strings.Join(problems, "\n"))
	}
	return len(legs), nil
}

// checkDigests requires every written file to hold the bytes of its source
// in All/, except the files the import writes itself (the relicensed MCP2515
// sources, their LICENSE, the ALIASES files). It returns how many matched.
func (p *pipeline) checkDigests(files []committed, l *layout) (int, error) {
	written := map[string]bool{}
	for _, cf := range l.cases {
		for rel := range cf.write {
			written[cf.name+"/"+rel] = true
		}
	}
	same := 0
	var errs []error
	for _, f := range files {
		switch {
		case written[f.path]:
			continue
		case f.src == "":
			if path.Base(f.path) != p1run.AliasesName {
				errs = append(errs, fmt.Errorf("%s has no source", f.path))
			}
			continue
		case digestOf(f.data) != p.t.digest[f.src]:
			errs = append(errs, fmt.Errorf("%s differs from %s", f.path, f.src))
		default:
			same++
		}
	}
	return same, errors.Join(errs...)
}

// forbidden returns, by digest, the content no committed file may hold: the
// grant-less files, every file of an excluded package found nowhere else, and
// the original MCP2515 sources and COPYING.
func (p *pipeline) forbidden() map[string]string {
	out := map[string]string{}
	for h, paths := range p.grantless {
		out[h] = "grant-less: " + paths[0]
	}
	for h, paths := range p.excludedOnly {
		out[h] = "excluded package: " + paths[0]
	}
	for _, rel := range p.t.packages[mcpPackage] {
		base := path.Base(rel)
		if contains(mcpFiles, base) || base == "COPYING" {
			out[p.t.digest[rel]] = "GPL original: " + rel
		}
	}
	return out
}

// checkContent hashes every file under dir and reports each whose content is
// forbidden, naming the file and why.
func checkContent(dir string, forbidden map[string]string) (int, error) {
	var errs []error
	n := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		n++
		if why, ok := forbidden[digestOf(data)]; ok {
			rel, _ := filepath.Rel(dir, p)
			errs = append(errs, fmt.Errorf("%s holds forbidden content (%s)", filepath.ToSlash(rel), why))
		}
		return nil
	})
	if err != nil {
		return n, err
	}
	return n, errors.Join(errs...)
}

// portability checks every path the import writes, and every golden name the
// capture will write beside the case tops, against the corpus's portability
// rules (p1corpus.CheckPortable). It returns the longest path checked.
func portability(files []committed, l *layout, docs []string) (string, error) {
	prefix := corpusPrefix + "/PROGRAMS/"
	paths := []string{prefix + p1corpus.ManifestName}
	for _, d := range docs {
		paths = append(paths, corpusPrefix+"/"+d)
	}
	for _, f := range files {
		paths = append(paths, prefix+f.path)
	}
	for _, cf := range l.cases {
		for _, c := range cf.tops {
			for _, run := range programRuns(path.Base(c.top), c.includes()) {
				names, err := p1run.NamesOf(run, p1run.Programs)
				if err != nil {
					return "", err
				}
				for _, n := range names.All() {
					paths = append(paths, prefix+cf.name+"/"+n)
				}
			}
		}
	}
	longest := ""
	for _, p := range paths {
		if utf8.RuneCountInString(p) > utf8.RuneCountInString(longest) {
			longest = p
		}
	}
	return longest, p1corpus.CheckPortable(paths)
}
