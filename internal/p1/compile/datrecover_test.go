package compile

import (
	"slices"
	"testing"
)

// datImage is the image of c after the tables, where the DAT bytes start.
func datImage(c *compiled) []byte { return c.o.Image.Bytes()[tables:] }

// An instruction line that fails is passed over as a long, as a NOP is, that
// keeps its label: the image is the one of the program with each failed
// instruction written as a NOP, though the failed items run on to the next line,
// and the line after is assembled.
func TestAFailedInstructionLineCompilesAsANop(t *testing.T) {
	const src = "PUB main\nDAT\n        org     0\na       long    0\nstart   mov     a, #1\nbad1    mov     a, a +\n" +
		"        mov     a, a\nbad2    add     a, a b\n        jmp     #bad2\n        jmp     #bad1\n"
	want := mustCompileSpin(t, "PUB main\nDAT\n        org     0\na       long    0\nstart   mov     a, #1\nbad1    nop\n"+
		"        mov     a, a\nbad2    nop\n        jmp     #bad2\n        jmp     #bad1\n", nil)
	got := compileRecovering(src)
	if got.err != nil {
		t.Fatalf("%s error: %s", got.stage, report(got.f, got.err))
	}
	if !slices.Equal(got.lines(), []int{7, 8}) {
		t.Errorf("errors at lines %v, want 7 and 8", got.lines())
	}
	if g, w := datImage(got.compiled), datImage(want); !slices.Equal(g, w) {
		t.Errorf("image\n got: % X\nwant: % X", g, w)
	}
	for _, name := range []string{"bad1", "bad2"} {
		if g, w := symbol(t, got.compiled, name), symbol(t, want, name); g.Value != w.Value || g.Value2 != w.Value2 {
			t.Errorf("label %s is %+v, want %+v", name, g, w)
		}
	}
}

// Every error of a block's lines is reported, though some are found on the line
// after the line they began on.
func TestEachFailedLineOfADatBlockIsReported(t *testing.T) {
	const src = "PUB main\nDAT\n        org     0\n        mov     a, #\n        long    1 2\n        bogus   a\na       long    0\n"
	if got := compileRecovering(src); !slices.Equal(got.lines(), []int{5, 5, 6}) {
		t.Errorf("errors at lines %v, want 5, 5 and 6", got.lines())
	}
}

// The second pass does not run when the first had an error: a name the second
// pass would need and does not find is not reported.
func TestTheSecondPassDoesNotRunAfterAnError(t *testing.T) {
	const src = "PUB main\nDAT\n        org     0\n        long    1 2\n        mov     nosuch, #1\n"
	if got := compileRecovering(src); !slices.Equal(got.lines(), []int{4}) {
		t.Errorf("errors at lines %v, want 4", got.lines())
	}
	const alone = "PUB main\nDAT\n        org     0\n        mov     nosuch, #1\n"
	if got := compileRecovering(alone); !slices.Equal(got.lines(), []int{4}) {
		t.Errorf("without the error: errors at lines %v, want 4", got.lines())
	}
}

// A line that fails before it defines its label keeps it.
func TestAFailedLineKeepsItsLabel(t *testing.T) {
	const src = "PUB main\nDAT\n        org     0\nlost    ,\n"
	got := compileRecovering(src)
	if len(got.lines()) != 1 {
		t.Fatalf("errors at lines %v, want one", got.lines())
	}
	symbol(t, got.compiled, "lost")
}

// A line that fails with a size not known leaves the addresses after it not
// known: the error of a FIT that depends on one is not reported until an ORG
// gives an address, and one after it is.
func TestAddressErrorsAreNotReportedAfterALineOfUnknownSize(t *testing.T) {
	const src = "PUB main\nDAT\n        org     0\n        long    1 2\ntbl     long    0\n        fit     1\n" +
		"        org     0\n        long    0, 0\n        fit     1\n"
	if got := compileRecovering(src); !slices.Equal(got.lines(), []int{4, 9}) {
		t.Errorf("errors at lines %v, want 4 and 9", got.lines())
	}
	const known = "PUB main\nDAT\n        org     0\n        mov     a, #\n        long    0\n        fit     1\na       long    0\n"
	if got := compileRecovering(known); !slices.Equal(got.lines(), []int{5, 6}) {
		t.Errorf("after an instruction: errors at lines %v, want 5 and 6", got.lines())
	}
}

// An operand that reads a label defined where the address was not known is not
// judged against its field.
func TestAnOperandOfALabelOfUnknownAddressIsNotJudged(t *testing.T) {
	const src = "PUB main\nDAT\n        org     0\n        long    1 2\ntbl     long    0\n        mov     a, #tbl + $200\na       long    0\n"
	if got := compileRecovering(src); !slices.Equal(got.lines(), []int{4}) {
		t.Errorf("errors at lines %v, want 4", got.lines())
	}
	const known = "PUB main\nDAT\n        org     0\ntbl     long    0\n        mov     a, #tbl + $200\na       long    0\n"
	if got := compileRecovering(known); !slices.Equal(got.lines(), []int{5}) {
		t.Errorf("a known address: errors at lines %v, want 5", got.lines())
	}
}
