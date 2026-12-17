package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// p1Diagnostics splits the stderr of P1 errors into one text for each, which
// runs from its "top.spin:" line to the next.
func p1Diagnostics(stderr string) []string {
	var out []string
	for part := range strings.SplitSeq(stderr, "top.spin:") {
		if part != "" {
			out = append(out, "top.spin:"+part)
		}
	}
	return out
}

// Three lines of one DAT block fail, the first of them an item that runs on to
// the next line. Each is passed over as a long, as the certification rewrites it
// with a placeholder instruction, the label kept, so each is reported as a
// default run of the program with the ones before it repaired reports it. The
// run writes no file, and under -u the list is the same.
func TestP1MaxErrorsReportsEachFailedLineOfADatBlock(t *testing.T) {
	src := "PUB main | x\n  x := 1\n\nDAT\n        org     0\na       long    0\nstart   mov     a, #1\n" +
		"bad1    mov     a, a +\n        mov     a, a\nbad2    add     a, a b\nbad3    sub     a, a c\n" +
		"        jmp     #bad1\n        jmp     #bad2\n        jmp     #bad3\n"
	files := testkit.Files{"top.spin": src}
	steps := []rewrite{replaced("mov     a, a +", "nop"), replaced("add     a, a b", "nop"), replaced("sub     a, a c", "nop")}
	want := p1RewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, "error"); n != len(steps) {
		t.Fatalf("the chain has %d errors, want %d:\n%s", n, len(steps), want)
	}
	p1WantList(t, files, want, "-q")
	p1WantList(t, files, want, "-q", "-u")
}

// An item that runs on to the next line fails there, and the line it ran on to
// is assembled, so a further error of the block is found after it.
func TestP1MaxErrorsAssemblesTheLineAnItemRanOnTo(t *testing.T) {
	src := "PUB main | x\n  x := 1\n\nDAT\n        org     0\nfirst   mov     a, 5 +\nsecond  long    0\n" +
		"        mov     a, a b\na       long    0\n        jmp     #second\n"
	files := testkit.Files{"top.spin": src}
	steps := []rewrite{replaced("mov     a, 5 +", "nop"), replaced("mov     a, a b", "nop")}
	want := p1RewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, "error"); n != len(steps) {
		t.Fatalf("the chain has %d errors, want %d:\n%s", n, len(steps), want)
	}
	p1WantList(t, files, want, "-q")
}

// A line of data fails, and its size is not known: the error of a FIT after it,
// which depends on an address, is not reported, though the program with the line
// repaired reports it, and the second pass, which does not run after an error of
// the first, reports no name it needs. A FIT after an ORG that gives an address
// is reported, and so is the error of a method's body.
func TestP1MaxErrorsReportsNoAddressErrorAfterALineOfUnknownSize(t *testing.T) {
	src := "PUB main | x\n" + //                    1
		"  x := nosuch2\n" + //                     2
		"\n" + //                                   3
		"DAT\n" + //                                4
		"        org     0\n" + //                  5
		"        long    1 2\n" + //                6
		"tbl     long    0\n" + //                  7
		"        fit     1\n" + //                  8
		"        org     0\n" + //                  9
		"        long    0, 0\n" + //              10
		"        fit     1\n" + //                 11
		"        mov     a, nosuch1\n" + //        12
		"a       long    0\n" //                   13
	files := testkit.Files{"top.spin": src}
	steps := []rewrite{replaced("long    1 2", "long    1"), blanked(8, 8), blanked(11, 11),
		replaced("nosuch1", "a"), stmt("x := nosuch2")}
	chain := p1Diagnostics(p1RewriteChain(t, files, steps, "-q"))
	if len(chain) != len(steps) || !strings.HasPrefix(chain[1], "top.spin:8:") || !strings.HasPrefix(chain[3], "top.spin:12:") {
		t.Fatalf("the chain is not the errors of lines 6, 8, 11, 12 and 2:\n%s", strings.Join(chain, ""))
	}
	want := chain[0] + chain[2] + chain[4]
	p1WantList(t, files, want, "-q")
	p1WantList(t, files, want, "-q", "-u")
}
