// Command dcrprune writes a program with everything dead-code removal removes
// from it deleted, as source: the program a person would write who kept only
// what removal keeps. Compiled without removal, the written program makes the
// bytes the original makes with removal. It reproduces a program a user sends
// for a defect in removal, and makes the sources the reference compilers judge
// removal by.
//
//	dcrprune [-I dir]... [-D symbol]... [-p1 | -p2] top.spin2 outdir
//
// The chip is the extension of the top source's, as the compiler's command line
// has it, unless -p1 or -p2 says. The program's folder, and each include
// folder as outdir/includeN, are copied to outdir, the files removal changes
// written over the copies. A program removal does not apply to is copied as it
// is. A construct removal makes that cannot be written as source stops the
// command with a message naming it, and writes nothing.
//
// It is a development tool: it is not part of a release.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/tools/dcrprune/prunetree"
)

// list is a flag that may be given more than once.
type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

func main() {
	var cfg prunetree.Config
	var includes, defines list
	var p1, p2 bool
	flag.Var(&includes, "I", "an include folder (may be repeated)")
	flag.Var(&defines, "D", "a preprocessor symbol to define (may be repeated)")
	flag.BoolVar(&p1, "p1", false, "compile for P1, whatever the extension")
	flag.BoolVar(&p2, "p2", false, "compile for P2, whatever the extension")
	flag.Parse()
	if flag.NArg() != 2 || (p1 && p2) {
		fmt.Fprintln(os.Stderr, "usage: dcrprune [-I dir]... [-D symbol]... [-p1 | -p2] top.spin2 outdir")
		os.Exit(2)
	}
	cfg.Top, cfg.Out, cfg.Includes, cfg.Defines = flag.Arg(0), flag.Arg(1), includes, defines
	switch {
	case p1:
		cfg.Chip = "-p1"
	case p2:
		cfg.Chip = "-p2"
	}
	res, err := prunetree.Prune(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "dcrprune: %v\n", err)
		os.Exit(1)
	}
	report(res)
}

// describe names an item as the report lists it: its kind, and its name when
// it has one, and for a span its last line.
func describe(it dce.Item) string {
	what := it.Node.Kind.String()
	if it.Node.Name != "" {
		what += " " + it.Node.Name
	}
	if it.At.End > it.At.Line {
		what += fmt.Sprintf(" (to line %d)", it.At.End)
	}
	return what
}

// report tells what was written.
func report(res *prunetree.Result) {
	if res.Off != "" {
		fmt.Printf("removal not applied: %s; the program is copied as it is\n", res.Off)
		return
	}
	for _, it := range res.Removed {
		fmt.Printf("removed %s at %s\n", describe(it), it.At.Pos())
	}
	for _, f := range res.Files {
		fmt.Printf("wrote %s\n", f)
	}
}
