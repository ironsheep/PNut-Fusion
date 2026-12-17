package cli_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Three lines of one DAT block fail. Each is passed over as a long, as the
// certification rewrites it with a placeholder instruction, the label kept, so
// each is reported as a default run of the program with the ones before it
// repaired reports it, and nothing else follows from a line that failed. The run
// writes no file, and under -u the list is the same.
func TestMaxErrorsReportsEachFailedLineOfADatBlock(t *testing.T) {
	src := "PUB main() | x\n  x := 1\n\nDAT\n        org     0\nstart   mov     a, #1\nbad1    mov     a, b +\n" +
		"        add     a, ,\nbad2    sub     a, #\n        jmp     #bad1\n        jmp     #bad2\na       long    0\nb       long    0\n"
	files := testkit.Files{"top.spin2": src}
	steps := []rewrite{replaced("mov     a, b +", "nop"), replaced("add     a, ,", "nop"), replaced("sub     a, #", "nop")}
	want := rewriteChain(t, files, steps, "-q")
	if n := strings.Count(want, ":error:"); n != len(steps) {
		t.Fatalf("the chain has %d errors, want %d:\n%s", n, len(steps), want)
	}
	wantList(t, files, want, "-q")
	wantList(t, files, want, "-q", "-u")
}

// A line of data fails, and its size is not known: the error of a FIT after it,
// which depends on an address, and the error of a method's statement that reads
// a label defined after it, which depends on the label's value, are not
// reported, though the program with the line repaired reports each. A FIT after
// an ORG that gives an address is.
func TestMaxErrorsReportsNoAddressErrorAfterALineOfUnknownSize(t *testing.T) {
	src := "PUB main() | x\n" + //                     1
		"  org\n" + //                                 2
		"    add x, #$1FF + tbl\n" + //                3
		"  end\n" + //                                 4
		"  x := nosuch\n" + //                         5
		"\n" + //                                      6
		"DAT\n" + //                                   7
		"        org     0\n" + //                     8
		"        long    1 2\n" + //                   9
		"tbl     long    0\n" + //                    10
		"        fit     1\n" + //                    11
		"        org     0\n" + //                    12
		"        long    0, 0\n" + //                 13
		"        fit     1\n" //                      14
	files := testkit.Files{"top.spin2": src}
	steps := []rewrite{replaced("long    1 2", "long    1"), blanked(11, 11), blanked(14, 14),
		replaced("#$1FF + tbl", "#1"), stmt("x := nosuch")}
	chain := strings.SplitAfter(rewriteChain(t, files, steps, "-q"), "\n")
	if len(chain) != len(steps)+1 || !strings.Contains(chain[1], ":11:") || !strings.Contains(chain[3], ":3:") {
		t.Fatalf("the chain is not the errors of lines 9, 11, 14, 3 and 5:\n%s", strings.Join(chain, ""))
	}
	want := chain[0] + chain[2] + chain[4]
	wantList(t, files, want, "-q")
	wantList(t, files, want, "-q", "-u")
}
