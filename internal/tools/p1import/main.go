// Command p1import makes the P1 program corpus, testdata/p1/PROGRAMS, from
// the P1 OBEX (https://github.com/parallaxinc/propeller, folder
// libraries/community/p1, at the commit testdata/p1/SOURCES.md names, placed in
// the git-ignored REF-NO-COMMIT/P1-Obex/p1), and writes its
// third-party notice, testdata/p1/SOURCES.md, and its register of programs
// that do not compile for a missing file, testdata/p1/NONCOMPILING.md.
//
// It is run once, from the repository root, after make p1-tools:
//
//	go run ./internal/tools/p1import -work <empty case-sensitive folder>
//
// It stages the source's All/ folder in the work folder and makes every
// judgement there: the pinned OpenSpin compiles each top in its own folder;
// a top stopped by a missing file is given the shared lib/ (and, for a
// version conflict, lib2/) by the dependency rule; the files each candidate
// top opens are traced with strace and proven sufficient by a fresh copy of
// only those files reproducing every program run byte for byte; tops with
// identical read sets fold into one case; the licence rule leaves out every
// package and file whose terms forbid redistribution. Of the cases that
// remain, only the case folders keep.txt lists are written; every other top is
// recorded in SOURCES.md as not kept, and the shared folders hold only the
// files the kept cases read. The written tree is
// then staged run by run as the harness stages it, with the defect ledger
// (-ledger) beside it as the corpus has it, and compiled again, every
// file is checked against its source by sha256, and no file may hold
// excluded content. Nothing is written to -out unless every check passes, and
// nothing there is overwritten.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

func main() {
	var cfg config
	flag.StringVar(&cfg.src, "src", "REF-NO-COMMIT/P1-Obex/p1", "the source: libraries/community/p1 of https://github.com/parallaxinc/propeller at commit dc21f6a11fe5a16dc8cc8c9751b622f48a68ce05")
	flag.StringVar(&cfg.work, "work", "", "an empty folder on a case-sensitive file system (required)")
	flag.StringVar(&cfg.out, "out", "testdata/p1", "the corpus folder that receives PROGRAMS/, SOURCES.md and NONCOMPILING.md")
	flag.StringVar(&cfg.openspin, "openspin", "dist/ref/openspin", "the pinned OpenSpin (make p1-tools)")
	flag.StringVar(&cfg.ledger, "ledger", "testdata/p1/"+p1corpus.LedgerName, "the defect ledger, whose entries the manifest's run lines name")
	flag.StringVar(&cfg.strace, "strace", "/usr/bin/strace", "strace")
	flag.IntVar(&cfg.jobs, "jobs", runtime.NumCPU(), "compiles run at once")
	flag.Parse()
	if cfg.work == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: p1import -work <empty case-sensitive folder> [-src dir] [-out dir] [-openspin path] [-ledger file] [-strace path] [-jobs n]")
		os.Exit(2)
	}
	for _, p := range []*string{&cfg.src, &cfg.work, &cfg.out, &cfg.openspin, &cfg.ledger} {
		abs, err := filepath.Abs(*p)
		if err != nil {
			fmt.Fprintf(os.Stderr, "p1import: %v\n", err)
			os.Exit(1)
		}
		*p = abs
	}
	start := time.Now()
	logf := func(format string, args ...any) {
		fmt.Printf("p1import: [%5.0fs] %s\n", time.Since(start).Seconds(), fmt.Sprintf(format, args...))
	}
	if err := importPrograms(cfg, logf); err != nil {
		fmt.Fprintf(os.Stderr, "p1import: %v\n", err)
		os.Exit(1)
	}
}

// importPrograms carries out the import.
func importPrograms(cfg config, logf func(string, ...any)) error {
	p := &pipeline{cfg: cfg, c: compiler{openspin: cfg.openspin, strace: cfg.strace}, logf: logf}
	for _, step := range []func() error{
		p.prepare, p.scanLicences, p.classifyPlain, p.resolveDependencies, p.traceCandidates,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	p.fold()
	if err := p.buildRegister(); err != nil {
		return err
	}
	l, err := p.plan()
	if err != nil {
		return err
	}
	if err := p.writeDispositions(); err != nil {
		return err
	}
	counts, err := p.accounting()
	if err != nil {
		return err
	}
	if err := p.proveRelicensing(l); err != nil {
		return err
	}
	files, err := p.files(l)
	if err != nil {
		return err
	}
	stage := filepath.Join(cfg.work, "out")
	programs := filepath.Join(stage, "PROGRAMS")
	if err := writeTree(programs, files, l.manifest(sourceName())); err != nil {
		return err
	}
	// The corpus is loaded with its ledger beside the area folder, so the
	// ledger is staged there for the verification. It is not published.
	if err := copyFile(cfg.ledger, filepath.Join(stage, p1corpus.LedgerName)); err != nil {
		return err
	}
	runs, err := p.verifyStaged(programs, l)
	if err != nil {
		return err
	}
	logf("staged verification: %d runs, every one equal to its outcome in the tree", runs)
	same, err := p.checkDigests(files, l)
	if err != nil {
		return err
	}
	logf("digests: %d of %d files equal their source; the rest are written by the import", same, len(files))
	scanned, err := checkContent(programs, p.forbidden())
	if err != nil {
		return err
	}
	logf("content: %d files hold no excluded or grant-less content", scanned)
	docs := []string{"SOURCES.md", "NONCOMPILING.md"}
	longest, err := portability(files, l, docs)
	if err != nil {
		return err
	}
	logf("portability: every written path and every golden name the runs will have passes; longest %d characters: %s", len([]rune(longest)), longest)

	okD, failD, okU, failU := p.caseCounts()
	proven := 0
	for _, c := range p.cands {
		if c.proofErr == "" {
			proven++
		}
	}
	extra := []string{
		fmt.Sprintf("Read sets: %d candidate tops traced, %d proven (a copy of only the files a top opens reproduces all seven of its runs).", len(p.cands), proven),
		fmt.Sprintf("The written tree, staged as the harness stages it, reproduces the outcome of each of its %d runs.", runs),
	}
	sources, err := p.sourcesDoc(l, files, counts, extra)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, docs[0]), []byte(sources), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, docs[1]), []byte(p.noncompilingDoc()), 0o644); err != nil {
		return err
	}
	if err := publish(stage, cfg.out, docs); err != nil {
		return err
	}
	logf("written to %s", cfg.out)
	logf("cases: %d compile, %d error goldens by default; %d and %d unused", okD, failD, okU, failU)
	logf("accounting: %s", p.accountingLine(counts))
	return nil
}

// publish copies PROGRAMS/ and the documents from stage into out, refusing
// to replace anything there.
func publish(stage, out string, docs []string) error {
	for _, name := range append([]string{"PROGRAMS"}, docs...) {
		if _, err := os.Stat(filepath.Join(out, name)); err == nil {
			return fmt.Errorf("%s exists; the import never replaces it", filepath.Join(out, name))
		}
	}
	if err := os.CopyFS(filepath.Join(out, "PROGRAMS"), os.DirFS(filepath.Join(stage, "PROGRAMS"))); err != nil {
		return err
	}
	for _, name := range docs {
		data, err := os.ReadFile(filepath.Join(stage, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
