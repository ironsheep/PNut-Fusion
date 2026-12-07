// Command p1spinc generates testdata/p1/spinc-classes.txt, the baseline of the
// P1 disagreement detector: the legs of the P1 programs corpus where Spin
// Tools' spinc and OpenSpin disagree, each with the class that accounts for
// it.
//
// The classes were adjudicated in the P1 corpus research, whose member lists
// and results are in its scratch folder; the research is not committed, so the
// baseline is, and this tool joins the two. It is run from the repository
// root:
//
//	go run ./internal/tools/p1spinc [-research planning/studies/p1-research/scratch] [-corpus testdata/p1]
//
// Every research case is either a committed top of PROGRAMS, whose default
// and unused legs give the baseline's lines, or is listed in the baseline's
// comments with the reason it is gone. Nothing is dropped silently: a case
// without a class, a class that cannot show its leg's kind, and a committed
// top without a research case stop the generation and are all reported.
//
// The tool prints the counts it reconciles and, with -out, writes the
// baseline; without it, nothing is written.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	researchDir := flag.String("research", "planning/studies/p1-research/scratch", "the P1 research's scratch folder")
	corpusDir := flag.String("corpus", "testdata/p1", "the P1 corpus")
	out := flag.String("out", "", "write the baseline to this file (default: print the counts only)")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: p1spinc [-research dir] [-corpus dir] [-out file]")
		os.Exit(2)
	}
	b, err := generate(*researchDir, *corpusDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "p1spinc: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(b.summary())
	if *out == "" {
		return
	}
	if err := os.WriteFile(*out, []byte(b.text()), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "p1spinc: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s\n", filepath.ToSlash(*out))
}
