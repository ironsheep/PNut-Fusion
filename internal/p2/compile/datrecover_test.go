package compile

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// recovered compiles src with every error reported, and returns the object
// and the errors it recorded.
func recovered(t *testing.T, src string) (*built, []error) {
	t.Helper()
	s := NewSession()
	s.errs = errlist.New(&errlist.Policy{})
	b, _, err := s.compileTree(lexV(t, spin2.MaxVersion, src))
	if !errors.Is(err, errlist.ErrRecorded) || b == nil {
		t.Fatalf("compileTree: %v, %v; want the object and ErrRecorded", b, err)
	}
	l, ok := errors.AsType[*errlist.List](s.errs.Err(err))
	if !ok {
		t.Fatalf("no errors recorded")
	}
	return b, l.Errs
}

// messages are the texts of errs.
func messages(errs []error) []string {
	out := make([]string, len(errs))
	for i, e := range errs {
		out[i] = e.Error()
	}
	return out
}

// An instruction line that fails is passed over as a placeholder instruction
// of one long that keeps its label: the image is the one of the program with
// each failed instruction written as a NOP, though the labels the later lines
// use are defined after it and before it.
func TestAFailedInstructionLineCompilesAsAPlaceholder(t *testing.T) {
	const src = "DAT\n        org     0\nstart   mov     a, #1\nbad1    mov     a, b +\n        jmp     #a\n" +
		"bad2    add     a, ,\n        jmp     #bad2\n        jmp     #bad1\n        mov     a, ##$12345 +\n" +
		"        jmp     #b\na       long    0\nb       long    0\n"
	rewritten := strings.NewReplacer("mov     a, b +", "nop", "add     a, ,", "nop", "mov     a, ##$12345 +", "nop").Replace(src)
	want, _, err := NewSession().compileTree(lexV(t, spin2.MaxVersion, rewritten))
	if err != nil {
		t.Fatalf("the program with its failed lines as placeholders: %v", err)
	}
	got, errs := recovered(t, src)
	if len(errs) != 3 {
		t.Errorf("errors %q, want three", messages(errs))
	}
	if !bytes.Equal(got.o.image.bytes(), want.o.image.bytes()) {
		t.Errorf("image\n got: % x\nwant: % x", got.o.image.bytes(), want.o.image.bytes())
	}
}

// Three lines of a block fail, of three kinds, and each is reported.
func TestEachFailedLineOfADatBlockIsReported(t *testing.T) {
	const src = "DAT\n        org     0\n        mov     a, #\n        long    1 2\n        bogus   a\na       long    0\n"
	_, errs := recovered(t, src)
	if len(errs) != 3 {
		t.Errorf("errors %q, want three", messages(errs))
	}
}

// A line that fails with a size not known leaves the address of what follows
// not known, so the error of a FIT that depends on it is not reported, until
// an ORG gives an address; a FIT after that is reported.
func TestAddressErrorsAreNotReportedAfterALineOfUnknownSize(t *testing.T) {
	const src = "DAT\n        org     0\n        mov     a, #1\n        long    1 2\ntbl     long    0\n" +
		"        fit     1\n        org     0\n        mov     a, #1\n        mov     a, #1\n        fit     1\na       long    0\n"
	_, errs := recovered(t, src)
	got := messages(errs)
	if len(got) != 2 || !strings.HasPrefix(got[0], "Expected") || got[1] != "Cog address exceeds FIT limit" {
		t.Errorf("errors %q, want the line's, then the second FIT's", got)
	}
}

// After a line of known size the FIT is judged: the placeholder is a long.
func TestAddressErrorsAreReportedAfterAFailedInstruction(t *testing.T) {
	const src = "DAT\n        org     0\n        mov     a, #\n        mov     a, #1\n        fit     1\na       long    0\n"
	got := messages(func() []error { _, e := recovered(t, src); return e }())
	if len(got) != 2 || got[1] != "Cog address exceeds FIT limit" {
		t.Errorf("errors %q, want the line's, then the FIT's", got)
	}
}

// A line that fails before it defines its label keeps the label, so the name is
// not reported as undefined where it is used.
func TestAFailedLineKeepsItsLabel(t *testing.T) {
	const src = "DAT\n        org     0\nlost    ,\n        jmp     #lost\na       long    0\n"
	_, errs := recovered(t, src)
	if len(errs) != 1 {
		t.Errorf("errors %q, want one", messages(errs))
	}
}

// A line of a DITTO block that fails ends the compile there: the block's lines
// are assembled again for each repetition, and its end is read for the start of
// another block.
func TestAFailedLineOfADittoBlockEndsTheCompile(t *testing.T) {
	const src = "DAT\n  ditto 2\n  long ,\n  ditto end\n  long 1 2\na long 0\n"
	s := NewSession()
	s.errs = errlist.New(&errlist.Policy{})
	_, _, err := s.compileTree(lexV(t, spin2.MaxVersion, src))
	l, ok := errors.AsType[*errlist.List](s.errs.Err(err))
	if !ok || len(l.Errs) != 1 || !l.Stopped {
		t.Errorf("%v; want one error and a compile that stopped there", s.errs.Err(err))
	}
}

// A line the first pass failed is not reported again when the second pass
// fails it with another error: the first pass reads the name it does not yet
// need, the second needs it.
func TestTheSecondPassDoesNotReportALineTheFirstFailed(t *testing.T) {
	const src = "DAT\n        org     0\n        mov     nosuch, a +\na       long    0\n"
	_, errs := recovered(t, src)
	if len(errs) != 1 {
		t.Errorf("errors %q, want one", messages(errs))
	}
}

// A statement of a method that reads a label defined where the address was not
// known does not report an error that depends on its value.
func TestAMethodDoesNotReportAnErrorOfALabelOfUnknownAddress(t *testing.T) {
	const src = "PUB main() | x\n  org\n    add x, #$1FF + tbl\n  end\n  x := nosuch\n\n" +
		"DAT\n        org     0\n        long    1 2\ntbl     long    0\n"
	_, errs := recovered(t, src)
	got := messages(errs)
	if len(got) != 2 || strings.Contains(strings.Join(got, "\n"), "0 to 511") {
		t.Errorf("errors %q, want the line's and the statement's", got)
	}
}

// With an address given by an ORG the label is the source's, and so is its
// error.
func TestAMethodReportsAnErrorOfALabelOfAKnownAddress(t *testing.T) {
	const src = "PUB main() | x\n  org\n    add x, #$1FF + tbl\n  end\n  x := nosuch\n\n" +
		"DAT\n        org     0\n        long    1\ntbl     long    0\n"
	_, errs := recovered(t, src)
	if got := messages(errs); len(got) != 2 || !strings.Contains(got[0], "0 to 511") {
		t.Errorf("errors %q, want the constant's, then the statement's", got)
	}
}
