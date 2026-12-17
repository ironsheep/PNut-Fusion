package compile_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// listed compiles the tree whose top is top.spin2 with every error reported,
// and returns the errors as file, line and text, in the order they were found.
func listed(t *testing.T, fs files) []string {
	t.Helper()
	b := compileTree(t, fs, "top.spin2", func(o *compile.Options) { o.Errors = &errlist.Policy{} })
	l, ok := errors.AsType[*errlist.List](b.err)
	if !ok {
		t.Fatalf("error %v, want a list of errors", b.err)
	}
	out := make([]string, len(l.Errs))
	for i, e := range l.Errs {
		ce, ok := errors.AsType[*compile.Error](e)
		if !ok {
			t.Fatalf("error %v is not a compile error", e)
		}
		doc, _ := b.reg.ByID(ce.Pos.File)
		out[i] = fmt.Sprintf("%s:%d:%s", doc.Base, ce.Pos.Line, ce.Msg)
	}
	return out
}

// expectErrors fails the test unless got is want.
func expectErrors(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("errors %q\nwant   %q", got, want)
	}
}

// A name that is not defined is reported at its first use, wherever that is,
// and its other uses, in every kind of block, are silent.
func TestAMissingNameIsReportedOnce(t *testing.T) {
	const top = "CON\n" + //                        1
		"  A = X1 + 1\n" + //                       2
		"  B = X1\n" + //                           3
		"VAR\n" + //                                4
		"  long v[X1]\n" + //                       5
		"PUB main() | t\n" + //                     6
		"  t := X1\n" + //                          7
		"  t := X1 + A\n" + //                      8
		"PUB second() | t\n" + //                   9
		"  t := X1 * B\n" + //                      10
		"DAT\n" + //                                11
		"  long X1\n" //                            12
	expectErrors(t, listed(t, files{"top.spin2": top}), "top.spin2:2:Undefined symbol")
}

// A name in the body of a method is reported once, as it is at its first use.
func TestAMissingNameOfAMethodIsReportedOnce(t *testing.T) {
	const top = "PUB main() | t\n" + // 1
		"  t := nosuch\n" + //          2
		"  t := nosuch + 1\n" + //      3
		"  nosuch := 2\n" + //          4
		"  nosuch()\n" + //             5
		"  t := t +\n" //               6
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Expected an expression term (m172)",
		"top.spin2:6:Expected an expression term (m172)")
}

// An expression with a name that is not there is not folded, so nothing in it
// is a division by zero, and a size that uses one is no size to check.
func TestAMissingNameGivesNoValueError(t *testing.T) {
	const top = "CON\n" + //                   1
		"  A = X1\n" + //                      2
		"  B = 10 / X1\n" + //                 3
		"  C = 10 / A\n" + //                  4
		"VAR\n" + //                           5
		"  long buf[X1]\n" + //                6
		"  long more[$FFFFF]\n" + //           7
		"PUB main() | t, loc[X1]\n" + //       8
		"  t := 10 / X1\n" + //                9
		"  t := string(X1, 65)\n" + //         10
		"  repeat X1\n" + //                   11
		"    next X1\n" //                     12
	expectErrors(t, listed(t, files{"top.spin2": top}), "top.spin2:2:Undefined symbol")
}

// A line of a DAT block with a name that is not there takes the room it takes,
// and has no error of an address or a value.
func TestAMissingNameInDatGivesNoAddressError(t *testing.T) {
	const top = "PUB main()\n" + // 1
		"DAT\n" + //                2
		"  org 0\n" + //            3
		"  mov pa, #X1\n" + //      4
		"  jmp #X1\n" + //          5
		"  rep #X1, #2\n" + //      6
		"  nop\n" + //              7
		"  nop\n" + //              8
		"  fit X1\n" + //           9
		"  long 0[X1]\n" + //       10
		"  org X1\n" + //           11
		"  long 1\n" + //           12
		"  orgh X1\n" + //          13
		"  long 2\n" //             14
	// A directive needs its operand on the first pass, so the FIT is the first
	// use that is an error.
	expectErrors(t, listed(t, files{"top.spin2": top}), "top.spin2:9:Undefined symbol")
}

// An object that is not found is reported at its OBJ line, once for the file
// however many lines name it, and then has every member: its constants are
// values no check reads, and its methods take the parameters they are given, as
// a term, as a statement and as a parameter.
func TestAMissingObjectHasEveryMember(t *testing.T) {
	const top = "OBJ\n" + //                              1
		"  k : \"nofile1\"\n" + //                        2
		"  j : \"nofile1\"\n" + //                        3
		"  n : \"nofile2\"\n" + //                        4
		"CON\n" + //                                     5
		"  A = k.SIZE\n" + //                            6
		"  B = 10 / j.SIZE\n" + //                       7
		"VAR\n" + //                                     8
		"  long buf[n.SIZE]\n" + //                      9
		"PUB main() | t\n" + //                          10
		"  t := k.go(1, 2) + 1\n" + //                   11
		"  k.stop()\n" + //                              12
		"  t := two(j.run(), 3)\n" + //                  13
		"  t := two(n.pair(t), n.pair(t))\n" + //        14
		"  t, t := n.pair(t)\n" + //                     15
		"  t := @k.go\n" + //                            16
		"  t := j.SIZE / 0 + A + B\n" + //               17
		"  t := t +\n" + //                              18
		"PUB two(a, b) : r\n" //                         19
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Cannot find nofile1.spin2",
		"top.spin2:4:Cannot find nofile2.spin2",
		"top.spin2:18:Expected an expression term (m172)")
}

// An object whose child is not found goes on: its methods are compiled, and its
// parent takes its interface and goes on too.
func TestTheParentOfAMissingObjectGoesOn(t *testing.T) {
	expectErrors(t, listed(t, files{
		"top.spin2": "OBJ\n  m : \"mid\"\nPUB main() | t\n  t := m.f(1) + m.SIZE\n  t := m.nothere\n  t := t +\n",
		"mid.spin2": "OBJ\n  c : \"nofile\"\nCON\n  SIZE = 4\nPUB f(a) : r\n  r := c.thing(a)\n  r := a +\n",
	}),
		"mid.spin2:2:Cannot find nofile.spin2",
		"mid.spin2:7:Expected an expression term (m172)",
		"top.spin2:5:Expected an object constant, structure, or method",
		"top.spin2:6:Expected an expression term (m172)")
}

// A child that exists and lacks a member is reported once for the child and the
// member, in a constant and in a call.
func TestAMissingMemberIsReportedOncePerMember(t *testing.T) {
	const top = "OBJ\n" + //                         1
		"  k : \"kid\"\n" + //                       2
		"CON\n" + //                                3
		"  A = k.MISS1\n" + //                      4
		"  B = 10 / k.MISS1\n" + //                 5
		"  C = k.MISS2 + k.HAVE\n" + //             6
		"VAR\n" + //                                7
		"  long buf[k.MISS1]\n" + //                8
		"PUB main() | t\n" + //                     9
		"  t := k.MISS1 + A + B + C\n" + //         10
		"  k.nothere()\n" + //                      11
		"  k.nothere(1, 2)\n" + //                  12
		"  t := k.nothere(3) + k.MISS2\n" + //      13
		"  t := t +\n" //                           14
	expectErrors(t, listed(t, files{"top.spin2": top, "kid.spin2": "CON\n  HAVE = 1\nPUB go()\n"}),
		"top.spin2:4:Expected an object constant, structure, or method",
		"top.spin2:6:Expected an object constant, structure, or method",
		"top.spin2:11:Expected an object constant, structure, or method",
		"top.spin2:14:Expected an expression term (m172)")
}

// The member a child lacks is found in the pass that has the child's interface,
// before a name not defined is found in the pass that requires every name.
func TestAMissingMemberComesBeforeAMissingName(t *testing.T) {
	expectErrors(t, listed(t, files{
		"top.spin2": "OBJ\n  k : \"kid\"\nCON\n  A = UNDEFINEDNAME\n  B = k.NOPE\nPUB main() | t\n  t := A + B\n",
		"kid.spin2": "PUB go()\n",
	}),
		"top.spin2:5:Expected an object constant, structure, or method",
		"top.spin2:4:Undefined symbol")
}

// A name that is not there and a later error that is unrelated are both
// reported, and nothing between them.
func TestAMissingNameAndALaterErrorAreBothReported(t *testing.T) {
	const top = "CON\n" + //                 1
		"  A = X1\n" + //                    2
		"PUB main() | t\n" + //               3
		"  t := A\n" + //                     4
		"  t := X1 / 0\n" + //                5
		"PUB second() | t\n" + //              6
		"  t := t +\n" //                      7
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Undefined symbol",
		"top.spin2:7:Expected an expression term (m172)")
}

// With no list of errors to fill, the first use of a missing name ends the
// compile, as a compile without recovery has always ended.
func TestTheFirstMissingNameEndsACompileThatKeepsOneError(t *testing.T) {
	const top = "CON\n  A = X1\nPUB main() | t\n  t := X1\n"
	for _, set := range []func(*compile.Options){
		func(*compile.Options) {},
		func(o *compile.Options) { o.Errors = &errlist.Policy{Max: 1} },
	} {
		b := compileTree(t, files{"top.spin2": top}, "top.spin2", set)
		file, line := b.where()
		if e, ok := errors.AsType[*compile.Error](b.err); !ok || e.Error() != "Undefined symbol" || file != "top.spin2" || line != 2 {
			t.Errorf("error %v at %s:%d, want Undefined symbol at top.spin2:2", b.err, file, line)
		}
	}
}
