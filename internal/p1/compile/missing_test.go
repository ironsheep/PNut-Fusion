package compile

import (
	"slices"
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// kidFile and goneFile are the file numbers of the two children the tests give
// an object: one that compiled, with a method GO of one parameter and a
// constant C1, and one whose file was not found.
const (
	kidFile  = 0
	goneFile = 1
)

// compileGoingOn compiles src, an object, in the order of OpenSpin's stages as a
// compile does that goes on past errors, and returns every error it was told of,
// as the line and the text, in the order told and with none dropped. The object
// has the two children the names kid and gone stand for; the second was not
// found.
func compileGoingOn(src string) (told []string, end *token.Error) {
	f := lexText(src)
	o := &Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, &linetable.Table{}), Doc: 1}
	o.Report = func(err *token.Error) bool {
		told = append(told, strconv.Itoa(err.Pos.Line)+":"+string(err.Msg))
		return true
	}
	o.MarkAbsent(goneFile)
	if err := o.Image.Reserve(4); err != nil {
		panic(err)
	}
	children := func() *token.Error {
		o.Symbols.Add("KID", symbols.Obj, kidFile<<8, 0)
		o.Symbols.Add("GONE", symbols.Obj, goneFile<<8, 1)
		o.Symbols.Add(symbols.ObjectName("GO", kidFile), symbols.ObjPub, 1|1<<8, 0)
		o.Symbols.Add(symbols.ObjectName("C1", kidFile), symbols.ObjCon, 7, 0)
		return nil
	}
	stages := []func() *token.Error{
		func() *token.Error { return o.CompileCon(expr.FirstPass) },
		o.DeclareMethods,
		children,
		func() *token.Error { _, err := DatFileNames(f, o.Symbols); return err },
		func() *token.Error { return o.CompileCon(expr.SecondPass) },
		o.DeclareVars, o.CompileDat, o.CompileMethods,
	}
	for _, stage := range stages {
		if err := stage(); err != nil {
			return told, err
		}
	}
	return told, nil
}

// expectTold fails the test unless got, the errors a compile was told of, is want.
func expectTold(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("errors %q\nwant   %q", got, want)
	}
}

// A name that is not defined is reported at its first use, wherever that is, and
// its other uses, in every kind of block, are silent.
func TestAMissingNameIsReportedOnce(t *testing.T) {
	const src = "CON\n" + //                 1
		"  A = X1 + 1\n" + //                 2
		"  B = X1\n" + //                     3
		"VAR\n" + //                          4
		"  long v[X1]\n" + //                 5
		"PUB main | t\n" + //                 6
		"  t := X1\n" + //                    7
		"  t := X1 + A\n" + //                8
		"PUB second | t\n" + //               9
		"  t := X1 * B\n" + //                10
		"DAT\n" + //                          11
		"  long X1\n" //                      12
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "2:Undefined symbol")
}

// A name in the body of a method is reported at its first use, then each
// statement that holds it is passed over silently; an error of another kind is
// still reported.
func TestAMissingNameOfAMethodIsReportedOnce(t *testing.T) {
	const src = "PUB main | t\n" + //          1
		"  t := nosuch\n" + //                   2
		"  t := nosuch + 1\n" + //               3
		"  nosuch := 2\n" + //                   4
		"  nosuch\n" + //                        5
		"  t := t +\n" //                        6
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "2:Expected an expression term", "6:Expected an expression term")
}

// An expression with a name that is not there is not folded, so nothing in it is
// a division by zero, and a size that uses one is no size to check.
func TestAMissingNameGivesNoValueError(t *testing.T) {
	const src = "CON\n" + //                   1
		"  A = X1\n" + //                      2
		"  B = 10 / X1\n" + //                 3
		"  C = 10 / A\n" + //                  4
		"  D = X1 / 0\n" + //                  5
		"VAR\n" + //                           6
		"  long buf[X1]\n" + //                7
		"  long more[A]\n" + //                8
		"PUB main | t\n" + //                  9
		"  t := 10 / X1\n" + //                10
		"  t := string(X1, 65)\n" + //         11
		"  t := constant(X1 + 1)\n" + //       12
		"  t := buf[0] + more[1]\n" //          13
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "2:Undefined symbol")
}

// A size in a method's header that is not defined is reported when the header is
// read, which is before the CON blocks are read the second time; and a constant
// defined later in the blocks is the forward reference the first reading cannot
// find.
func TestAHeaderSizeIsReportedBeforeTheSecondReadingOfCon(t *testing.T) {
	const src = "CON\n" + //                   1
		"  LATE = EARLY + 1\n" + //            2
		"  EARLY = 2\n" + //                   3
		"  C = NOTDEF\n" + //                  4
		"PUB m | a[LATE]\n" + //               5
		"  a[0] := C\n" //                     6
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "5:Undefined symbol", "4:Undefined symbol")
}

// A line of a DAT block with a name that is not there takes the room it takes,
// and has no error of a value: the name is reported once.
func TestAMissingNameInDatIsReportedOnce(t *testing.T) {
	const src = "PUB main\n" + // 1
		"DAT\n" + //            2
		"  org 0\n" + //        3
		"  mov dira, #X1\n" + // 4
		"  jmp #X1\n" + //      5
		"  long 1, X1\n" + //   6
		"  call #L1\n" + //     7
		"  call #L1\n" + //     8
		"  nop\n" //            9
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "4:Undefined symbol", "7:Undefined symbol")
}

// A count in DAT that is not defined is reported once, on the first pass, and
// the second pass does not run.
func TestAMissingCountInDatIsReportedOnce(t *testing.T) {
	const src = "PUB main\n" + // 1
		"DAT\n" + //            2
		"  long 0[X1]\n" + //   3
		"  byte 0[X1]\n" //     4
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "3:Undefined symbol")
}

// A method of a child that is not found takes the parameters it is given, as a
// term, as a statement and as a parameter, and its constants are values no check
// reads. Nothing is reported for them; the error of the line after is.
func TestAMissingObjectHasEveryMember(t *testing.T) {
	const src = "CON\n" + //                         1
		"  A = gone#C9 + 1\n" + //                   2
		"PUB main | t\n" + //                        3
		"  t := gone.start(1, 2, 3)\n" + //          4
		"  gone.go\n" + //                           5
		"  gone.go()\n" + //                         6
		"  second(gone.x(t))\n" + //                 7
		"  t := gone#K + 10 / gone#K\n" + //         8
		"  t := gone[2].x(1) + A\n" + //             9
		"  \\gone.y(1)\n" + //                       10
		"  t := t +\n" + //                          11
		"PRI second(x)\n" //                         12
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "11:Expected an expression term")
}

// A child that has no such member is reported once for the child and the member,
// whatever the kind of use, and the member is then silent; another member is
// reported on its own.
func TestAChildLackingAMemberIsReportedOncePerMember(t *testing.T) {
	const src = "CON\n" + //                   1
		"  A = kid#NOSUCH\n" + //              2
		"  B = kid#NOSUCH + kid#C1\n" + //     3
		"  C = kid#OTHER\n" + //               4
		"PUB main | t\n" + //                  5
		"  t := kid#NOSUCH\n" + //             6
		"  kid.nosuch(1)\n" + //               7
		"  t := kid.go(1) + kid#C1\n" + //     8
		"  kid.other(t)\n" //                  9
	told, end := compileGoingOn(src)
	if end != nil {
		t.Fatalf("the compile ended: %v", end.Msg)
	}
	expectTold(t, told, "2:Expected a constant name", "4:Expected a constant name")
}

// A compile that ends at its first error does so at the first use of a name that
// is not there, as it always has.
func TestWithoutReportAMissingNameEndsTheCompile(t *testing.T) {
	for src, want := range map[string]string{
		"CON\n  A = X1\n  B = X1\nPUB main\n":              "Undefined symbol",
		"PUB main | t\n  t := X1\n  t := 10 / X1\n":        "Expected an expression term",
		"VAR\n  long buf[X1]\nPUB main\n":                  "Undefined symbol",
		"PUB main\nDAT\n  long 0[X1]\n":                    "Undefined symbol",
		"PUB main | t\n  t := X1\n  t := 10 / (X1 - X1)\n": "Expected an expression term",
		"PUB main | a[X1]\n  a[0] := 1\n":                  "Undefined symbol",
		"CON\n  A = 10 / 0\n  B = X1\nPUB main\n":          "Divide by zero",
	} {
		c := compileSpin(lexText(src), Options{}, nil)
		if c.err == nil || string(c.err.Msg) != want {
			t.Errorf("%q: error %v, want %q", src, c.err, want)
		}
	}
}
