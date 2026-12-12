package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// config is what one import is given.
type config struct {
	src      string // the OBEX tree: parallaxinc/propeller libraries/community/p1
	work     string // an empty folder on a case-sensitive file system
	out      string // the corpus folder that receives PROGRAMS/, SOURCES.md and NONCOMPILING.md
	openspin string // the pinned OpenSpin
	ledger   string // the defect ledger, whose entries the manifest's run lines name
	strace   string
	jobs     int
}

// Where a top of All/ ends up. Every top has exactly one.
const (
	dispCase      = "case"
	dispDuplicate = "duplicate"
	dispNotKept   = "not kept"
	dispExcluded  = "licence exclusion"
	dispProof     = "failed read-set proof"
	dispRegister  = "register row"
	dispRefused   = "refused by the command line"
)

// disposition is a top's place in the accounting.
type disposition struct {
	kind   string
	class  string // the exclusion class or the register category
	detail string
}

// registerRow is one top of NONCOMPILING.md: it fails only because a file
// cannot be found.
type registerRow struct {
	top      string
	stage    string // "plain tree" or "after lib/"
	category verdict
	file     string // as OpenSpin printed it
	note     string // the method that would recover the top
}

// pipeline holds one import's state, stage by stage.
type pipeline struct {
	cfg  config
	t    *tree
	c    compiler
	sb   *sandboxes
	res  *resolver
	logf func(format string, args ...any)

	read func(rel string) ([]byte, error)

	plain        map[string]result   // every top: the plain tree, default compile
	afterLib     map[string]result   // the tops a dependency stopped, after lib/
	grantless    map[string][]string // digest -> the copies of a grant-less file
	excludedOnly map[string][]string // digest -> files found only in excluded packages
	cands        []*candidate        // in path order
	byTop        map[string]*candidate
	disp         map[string]disposition
	cases        []*candidate      // the case tops, in path order
	dupOf        map[string]string // duplicate top -> the top of its case
	groupOf      map[string][]string
	register     []registerRow
	mcpAfter     map[string][]outcome // MCP2515 case tops: outcomes with the relicensed files
	mcpChanged   map[string][]string  // MCP2515 case tops: the modes whose output the relicensing changes
}

// prepare makes the work folder, requires it to be case-sensitive, and
// stages All/ in it.
func (p *pipeline) prepare() error {
	if _, err := os.Stat(p.cfg.strace); err != nil {
		return fmt.Errorf("strace is required at %s: %w", p.cfg.strace, err)
	}
	if _, err := os.Stat(p.cfg.openspin); err != nil {
		return fmt.Errorf("OpenSpin is required at %s (make p1-tools): %w", p.cfg.openspin, err)
	}
	if entries, err := os.ReadDir(p.cfg.work); err == nil && len(entries) > 0 {
		return fmt.Errorf("work folder %s is not empty", p.cfg.work)
	}
	if err := os.MkdirAll(p.cfg.work, 0o755); err != nil {
		return err
	}
	folds, err := foldsCase(p.cfg.work)
	if err != nil {
		return err
	}
	if folds {
		return fmt.Errorf("work folder %s resolves names without regard to case; every judgement needs a case-sensitive folder", p.cfg.work)
	}
	all := filepath.Join(p.cfg.work, "All")
	p.logf("staging %s", filepath.Join(p.cfg.src, "All"))
	if err := os.CopyFS(all, os.DirFS(filepath.Join(p.cfg.src, "All"))); err != nil {
		return err
	}
	for _, d := range []string{"lib", "lib2", "tmp"} {
		if err := os.MkdirAll(filepath.Join(p.cfg.work, d), 0o755); err != nil {
			return err
		}
	}
	t, err := scanTree(all)
	if err != nil {
		return err
	}
	p.t = t
	p.read = func(rel string) ([]byte, error) { return os.ReadFile(t.abs(rel)) }
	p.sb = &sandboxes{dir: filepath.Join(p.cfg.work, "tmp")}
	p.res = &resolver{
		t: t, c: p.c, sb: p.sb,
		lib: filepath.Join(p.cfg.work, "lib"), lib2: filepath.Join(p.cfg.work, "lib2"),
		ranks: map[string][]version{}, choice: map[string]int{}, spellings: map[string]map[string]bool{},
		lib2Pick: map[string]int{}, lib2Tops: map[string]bool{}, reversed: map[string]result{},
		fallbackWhy: map[string]string{}, log: p.logf,
	}
	p.logf("tree: %d files, %d .spin tops, %d packages", len(t.files), len(t.tops), len(t.packages))
	return nil
}

// foldsCase probes whether dir resolves names without regard to case: it
// creates "probe" and stats "PROBE".
func foldsCase(dir string) (bool, error) {
	probe := filepath.Join(dir, "probe")
	if err := os.WriteFile(probe, nil, 0o644); err != nil {
		return false, err
	}
	defer func() { _ = os.Remove(probe) }()
	_, err := os.Stat(filepath.Join(dir, "PROBE"))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, err
}

// scanLicences finds, by content, the grant-less files and the files found
// only in excluded packages.
func (p *pipeline) scanLicences() error {
	g, err := grantlessSet(p.t, p.read)
	if err != nil {
		return err
	}
	p.grantless = g
	p.res.eligible = func(sha string) bool { return p.grantless[sha] == nil }
	p.excludedOnly = excludedOnlyContent(p.t)
	for _, h := range sortedKeys(g) {
		p.logf("grant-less by content: %s %s", h[:12], strings.Join(g[h], ", "))
	}
	return nil
}

// classifyPlain compiles every top in the plain tree.
func (p *pipeline) classifyPlain() error {
	res, err := p.res.evaluate(p.t.tops, p.cfg.jobs)
	if err != nil {
		return err
	}
	p.plain = res
	counts := map[verdict]int{}
	for _, r := range res {
		counts[r.verdict]++
	}
	p.logf("plain tree: %d compile, %d language failure, %d case mismatch, %d dependency absent, %d empty file, %d refused",
		counts[compiles], counts[language], counts[caseMismatch], counts[absent], counts[unreadable], counts[refused])
	return nil
}

// resolveDependencies applies the dependency rule to the tops a missing file
// stopped in the plain tree.
func (p *pipeline) resolveDependencies() error {
	var stopped []string
	for _, top := range p.t.tops {
		if p.plain[top].verdict == absent {
			stopped = append(stopped, top)
		}
	}
	disc := map[string]result{}
	for _, top := range stopped {
		r, err := p.res.discover(top)
		if err != nil {
			return err
		}
		disc[top] = r
	}
	var resolved []string
	for _, top := range stopped {
		if v := disc[top].verdict; v == compiles || v == language {
			resolved = append(resolved, top)
		}
	}
	final, err := p.res.fallback(resolved, p.cfg.jobs)
	if err != nil {
		return err
	}
	// Every stopped top, judged again with the final lib/ and lib2/.
	again, err := p.res.evaluate(stopped, p.cfg.jobs, p.res.lib)
	if err != nil {
		return err
	}
	p.afterLib = map[string]result{}
	for _, top := range stopped {
		r := again[top]
		if p.res.lib2Tops[top] {
			r = final[top]
		}
		if r.verdict == absent && !strings.ContainsAny(r.missing.name, `/\`) && len(p.res.ranking(strings.ToLower(r.missing.name))) > 0 {
			return fmt.Errorf("%s: %s exists in the tree but the final lib/ does not hold it", top, r.missing.name)
		}
		p.afterLib[top] = r
	}
	counts := map[verdict]int{}
	for _, r := range p.afterLib {
		counts[r.verdict]++
	}
	p.logf("after lib/: %d of %d compile (%d through lib2/), %d language failure, %d case mismatch, %d dependency absent, %d empty file",
		counts[compiles], len(stopped), len(p.res.lib2Tops), counts[language], counts[caseMismatch], counts[absent], counts[unreadable])
	return nil
}

// traceCandidates traces and proves every top that compiles or fails for a
// language reason, plain or after lib/.
func (p *pipeline) traceCandidates() error {
	type job struct {
		top string
		inc []string
	}
	var jobs []job
	for _, top := range p.t.tops {
		r, ok := p.afterLib[top]
		if !ok {
			r = p.plain[top]
		}
		if r.verdict != compiles && r.verdict != language {
			continue
		}
		inc := []string{libDir}
		if p.res.lib2Tops[top] {
			inc = []string{lib2Dir, libDir}
		}
		jobs = append(jobs, job{top, inc})
	}
	p.cands = make([]*candidate, len(jobs))
	err := parallel(len(jobs), p.cfg.jobs, func(i int) error {
		c, err := p.traceCandidate(jobs[i].top, jobs[i].inc)
		if err != nil {
			return err
		}
		if err := p.prove(c, caseName(path.Dir(c.top))); err != nil {
			return err
		}
		p.cands[i] = c
		return nil
	})
	if err != nil {
		return err
	}
	p.byTop = map[string]*candidate{}
	differ, changed, outside, failed := 0, 0, 0, 0
	for _, c := range p.cands {
		p.byTop[c.top] = c
		if c.readsDiffer {
			differ++
		}
		before := p.plain[c.top]
		if r, ok := p.afterLib[c.top]; ok {
			before = r
		}
		if !before.outcome.equal(c.inTree[0]) {
			changed++
			p.logf("default compile of %s differs from its first run: %s", c.top, before.outcome.diff(c.inTree[0]))
		}
		if len(c.outside) > 0 {
			outside++
			p.logf("%s opens files outside its package and the shared folders: %s", c.top, strings.Join(c.outside, ", "))
		}
		if c.proofErr != "" {
			failed++
			p.logf("read-set proof failed: %s: %s", c.top, c.proofErr)
		}
	}
	p.logf("candidates: %d traced; %d proven, %d failed; default and unused read sets differ for %d; first and traced default compile differ for %d; %d read outside",
		len(p.cands), len(p.cands)-failed, failed, differ, changed, outside)
	if outside > 0 {
		return errors.New("a top opens files outside its package and the shared folders")
	}
	return nil
}

// exclusion returns why the licence rule leaves c out, or "".
func (p *pipeline) exclusion(c *candidate) (class, detail string) {
	if cls, term := excludedPackage(packageOf(c.top)); cls != "" {
		return cls, term.why
	}
	for _, rf := range c.reads {
		if paths := p.grantless[rf.sha]; paths != nil {
			return "grant-less", fmt.Sprintf("reads %s, the same bytes as %s", rf.area+pathSep(rf.area)+rf.rel, paths[0])
		}
	}
	for _, rf := range c.reads {
		if paths := p.excludedOnly[rf.sha]; paths != nil {
			return "excluded content", fmt.Sprintf("reads %s, found only in %s", rf.area+pathSep(rf.area)+rf.rel, paths[0])
		}
	}
	return "", ""
}

func pathSep(area string) string {
	if area == "" {
		return ""
	}
	return "/"
}

// fold groups candidates by read set, applies the licence rule, and settles
// every top's disposition.
func (p *pipeline) fold() {
	p.disp = map[string]disposition{}
	p.dupOf = map[string]string{}
	p.groupOf = map[string][]string{}
	var keys []string
	groups := map[string][]*candidate{}
	for _, c := range p.cands {
		k := c.foldKey()
		if groups[k] == nil {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], c)
	}
	for _, k := range keys {
		var rep *candidate
		var members []string
		for _, c := range groups[k] {
			members = append(members, c.top)
			if cls, detail := p.exclusion(c); cls != "" {
				p.disp[c.top] = disposition{kind: dispExcluded, class: cls, detail: detail}
				continue
			}
			if c.proofErr != "" {
				p.disp[c.top] = disposition{kind: dispProof, detail: c.proofErr}
				continue
			}
			if rep == nil {
				rep = c
				p.cases = append(p.cases, c)
				p.disp[c.top] = disposition{kind: dispCase}
				continue
			}
			p.dupOf[c.top] = rep.top
			p.disp[c.top] = disposition{kind: dispDuplicate, detail: rep.top}
		}
		if rep != nil {
			p.groupOf[rep.top] = members
		}
	}
	sort.Slice(p.cases, func(i, j int) bool { return p.cases[i].top < p.cases[j].top })
	for _, top := range p.t.tops {
		if _, ok := p.disp[top]; ok {
			continue
		}
		if p.plain[top].verdict == refused {
			p.disp[top] = disposition{kind: dispRefused, detail: p.plain[top].message}
		}
	}
	p.logf("folded: %d read sets, %d cases, %d duplicates", len(keys), len(p.cases), len(p.dupOf))
}

// buildRegister records every top that fails only because a file cannot be
// found, with the method that would recover it, found by trying it in a
// sandbox. Nothing is recovered.
func (p *pipeline) buildRegister() error {
	for _, top := range p.t.tops {
		r, stage := p.plain[top], "plain tree"
		if a, ok := p.afterLib[top]; ok {
			r, stage = a, "after lib/"
		}
		switch r.verdict {
		case caseMismatch, absent, unreadable:
			p.register = append(p.register, registerRow{top: top, stage: stage, category: r.verdict, file: r.missing.name})
		}
	}
	err := parallel(len(p.register), p.cfg.jobs, func(i int) error {
		note, err := p.recoveryNote(p.register[i])
		p.register[i].note = note
		return err
	})
	if err != nil {
		return err
	}
	for _, row := range p.register {
		p.disp[row.top] = disposition{kind: dispRegister, class: row.category.String(), detail: row.stage}
	}
	return nil
}

// recoveryNote tries, in a sandbox, the methods that could recover a register
// top: a copy of a file under the spelling its source asks for, repeated
// while the compile asks for more; then a same-named file elsewhere in the
// tree.
func (p *pipeline) recoveryNote(row registerRow) (string, error) {
	var inc []string
	if row.stage == "after lib/" {
		inc = []string{p.res.lib}
	}
	root, work, err := p.sb.inTree(p.t, row.top)
	if err != nil {
		return "", err
	}
	defer removeScratch(root)
	var links []string
	linked := func(then string) string {
		if len(links) == 0 {
			return then
		}
		s := "staging link under the spelling the source uses (" + strings.Join(links, "; ") + ")"
		if then != "" {
			s += ", then " + then
		}
		return s
	}
	for range 32 {
		o, err := p.c.compile(work, quietRun(path.Base(row.top), inc...))
		if err != nil {
			return "", err
		}
		r := classify(p.t, row.top, o)
		switch r.verdict {
		case compiles:
			return linked("") + "; the top then compiles", nil
		case language:
			return linked("") + "; the compile then fails for a language reason: " + r.message, nil
		case caseMismatch:
			dst := filepath.Join(work, filepath.FromSlash(r.missing.name))
			if _, err := os.Lstat(dst); err == nil {
				return linked("none known: the spelling already exists in the sandbox"), nil
			}
			if err := copyFile(p.t.abs(r.found), dst); err != nil {
				return "", err
			}
			links = append(links, fmt.Sprintf("%s for %s", r.missing.name, path.Base(r.found)))
		case absent:
			if strings.ContainsAny(r.missing.name, `/\`) {
				return linked(fmt.Sprintf("none known: %s holds a path", r.missing.name)), nil
			}
			vs := p.t.versions(strings.ToLower(r.missing.name), func(string) bool { return true }, isExcludedPackage)
			if len(vs) == 0 {
				return linked(fmt.Sprintf("none known: no file named %s in the tree", r.missing.name)), nil
			}
			copies := 0
			for _, v := range vs {
				copies += len(v.paths)
			}
			how := "all identical"
			if len(vs) > 1 {
				how = fmt.Sprintf("in %d versions", len(vs))
			}
			return linked(fmt.Sprintf("the same-named file from another OBEX package (%s: %d copies, %s)", r.missing.name, copies, how)), nil
		case unreadable:
			return linked(fmt.Sprintf("none known: %s is empty", r.missing.name)), nil
		default:
			return linked("none known: " + r.message), nil
		}
	}
	return linked("none known: the compile asks for more than 32 spellings"), nil
}

// accounting returns the count of every disposition, and an error when a top
// has none or the counts do not add up to the tops of All/.
func (p *pipeline) accounting() (map[string]int, error) {
	counts := map[string]int{}
	for _, top := range p.t.tops {
		d, ok := p.disp[top]
		if !ok {
			return nil, fmt.Errorf("%s has no place in the accounting (plain: %s)", top, p.plain[top].verdict)
		}
		counts[d.kind]++
		counts[d.kind+"/"+d.class]++
	}
	sum := counts[dispCase] + counts[dispDuplicate] + counts[dispNotKept] + counts[dispExcluded] + counts[dispProof] + counts[dispRegister] + counts[dispRefused]
	if sum != len(p.t.tops) {
		return nil, fmt.Errorf("the accounting adds up to %d, All/ holds %d tops", sum, len(p.t.tops))
	}
	return counts, nil
}

// accountingLine is the accounting as one line.
func (p *pipeline) accountingLine(n map[string]int) string {
	firstCase, firstOther := 0, 0
	lateAbsent, lateCase, lateOther := 0, 0, 0
	for _, row := range p.register {
		switch {
		case row.stage == "plain tree" && row.category == caseMismatch:
			firstCase++
		case row.stage == "plain tree":
			firstOther++
		case row.category == absent:
			lateAbsent++
		case row.category == caseMismatch:
			lateCase++
		default:
			lateOther++
		}
	}
	line := fmt.Sprintf("%d tops in All/: %d cases + %d duplicates + %d not kept + %d licence exclusions (%d GPL + %d other terms) + %d failed proofs + %d register rows (%d case mismatch, %d file-not-found after lib/: %d dependency absent, %d case mismatch",
		len(p.t.tops), n[dispCase], n[dispDuplicate], n[dispNotKept], n[dispExcluded], n[dispExcluded+"/GPL"],
		n[dispExcluded]-n[dispExcluded+"/GPL"], n[dispProof], n[dispRegister], firstCase, lateAbsent+lateCase+lateOther, lateAbsent, lateCase)
	if lateOther > 0 || firstOther > 0 {
		line += fmt.Sprintf(", %d empty file after lib/, %d empty file in the plain tree", lateOther, firstOther)
	}
	line += ")"
	if n[dispRefused] > 0 {
		line += fmt.Sprintf(" + %d refused by the command line", n[dispRefused])
	}
	sum := n[dispCase] + n[dispDuplicate] + n[dispNotKept] + n[dispExcluded] + n[dispProof] + n[dispRegister] + n[dispRefused]
	return line + fmt.Sprintf(" = %d", sum)
}

// caseCounts returns how many cases compile and fail, default and unused.
func (p *pipeline) caseCounts() (okDefault, failDefault, okUnused, failUnused int) {
	for _, c := range p.cases {
		if c.inTree[0].exit == 0 {
			okDefault++
		} else {
			failDefault++
		}
		if c.inTree[1].exit == 0 {
			okUnused++
		} else {
			failUnused++
		}
	}
	return
}

// writeDispositions writes every top's place in the accounting to the work
// folder, one line each, for inspection.
func (p *pipeline) writeDispositions() error {
	var b strings.Builder
	for _, top := range p.t.tops {
		d := p.disp[top]
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", top, d.kind, d.class, d.detail)
	}
	return os.WriteFile(filepath.Join(p.cfg.work, "dispositions.tsv"), []byte(b.String()), 0o644)
}
