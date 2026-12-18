package compile

import (
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// compileFailing compiles src, an object with no children but the ones its OBJ
// lines fail to declare, in the order of OpenSpin's stages as a compile does that
// goes on past errors, and returns every error it was told of, as the line and the
// text, in the order told. It ends with the clock's rules, as a compile that
// links does, and reports whether the object ended unfinished.
func compileFailing(t *testing.T, src string) (told []string, unfinished bool) {
	t.Helper()
	o := newFailingObject(t, src)
	o.Report = func(err *token.Error) bool {
		told = append(told, strconv.Itoa(err.Pos.Line)+":"+string(err.Msg))
		return true
	}
	if err := runStages(o); err != nil {
		t.Fatalf("the compile ended: %v at line %d", err.Msg, err.Pos.Line)
	}
	return told, o.Unfinished()
}

// newFailingObject returns the object of the text src.
func newFailingObject(t *testing.T, src string) *Object {
	t.Helper()
	o := &Object{Text: lexText(src), Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, &linetable.Table{}), Doc: 1}
	if err := o.Image.Reserve(4); err != nil {
		t.Fatal(err)
	}
	return o
}

// runStages runs the stages of o in the order of OpenSpin's, and returns the
// error that ended them, or nil.
func runStages(o *Object) *token.Error {
	stages := []func() *token.Error{
		func() *token.Error { return o.CompileCon(expr.FirstPass) },
		o.DeclareMethods,
		o.DeclareObjects,
		func() *token.Error { _, err := DatFileNames(o.Text, o.Symbols); return err },
		func() *token.Error { return o.AdoptChildren(make([][]byte, len(o.ObjFiles))) },
		func() *token.Error { return o.CompileCon(expr.SecondPass) },
		o.DeclareVars, o.CompileDat, o.CompileMethods, o.DetermineClock,
	}
	for _, stage := range stages {
		if err := stage(); err != nil {
			return err
		}
	}
	return nil
}

// A constant whose definition fails is reported once, at its definition: the
// constants that read it, and every use, in every kind of block, are silent, and
// an error of another kind after them is reported, with nothing between.
func TestAFailedConItemIsReportedOnce(t *testing.T) {
	const src = "CON\n" + //                         1
		"  A = 5 5\n" + //                           2
		"  B = A * 2, C = B + 1\n" + //              3
		"VAR\n" + //                                 4
		"  long v[A], w[C]\n" + //                   5
		"PUB main | t[B]\n" + //                    6
		"  t := A + B + C\n" + //                    7
		"  t := 10 / (A - A)\n" + //                 8
		"  t := string(A, C)\n" + //                 9
		"  t := nosuch\n" + //                      10
		"DAT\n" + //                                11
		"  long A, B, C\n" //                        12
	told, _ := compileFailing(t, src)
	expectTold(t, told, "2:Expected \",\" or end of line", "10:Expected an expression term")
}

// The name that starts the line a failed item runs on to is a definition of the
// source, so it is silent too.
func TestAFailedConItemTakesTheLineItRunsOnTo(t *testing.T) {
	const src = "CON\n" + //          1
		"  A = 5 +\n" + //            2
		"  B = A * 2\n" + //          3
		"  C = 7\n" + //              4
		"PUB main | t\n" + //         5
		"  t := B + C\n" + //         6
		"  t := nosuch\n" //          7
	told, _ := compileFailing(t, src)
	expectTold(t, told, "3:Expected \",\" or end of line", "7:Expected an expression term")
}

// An item of a list that fails ends at its comma: the items after it are defined.
func TestAFailedConItemEndsAtItsComma(t *testing.T) {
	const src = "CON\n" + //                   1
		"  A = 1 2, B = 3, C = 0\n" + //       2
		"  D = 10 / C\n" + //                  3
		"PUB main | t\n" + //                  4
		"  t := A + B\n" + //                  5
		"  t := string(B, C)\n" //             6
	told, _ := compileFailing(t, src)
	expectTold(t, told, "2:Expected \",\" or end of line", "3:Divide by zero", "6:String characters must range from 1 to 255")
}

// A failed item of an enumeration leaves the counter unknown to the next #: the
// names after it have no value and are silent, and the names after the # have
// theirs.
func TestAFailedEnumerationItemLeavesTheCounterUnknown(t *testing.T) {
	const src = "CON\n" + //                         1
		"  #0, RED, GREEN +, BLUE, WHITE\n" + //     2
		"  #10, P, Q\n" + //                         3
		"VAR\n" + //                                4
		"  long v[WHITE]\n" + //                    5
		"PUB main | t[BLUE]\n" + //                 6
		"  t := RED + GREEN + BLUE + WHITE\n" + //  7
		"  t := string(P - 9, Q - 11)\n" + //        8
		"  t := string(WHITE - 2, BLUE - 1)\n" //    9
	told, _ := compileFailing(t, src)
	expectTold(t, told, "2:Expected \"=\" \"[\" \",\" or end of line", "8:String characters must range from 1 to 255")
}

// A variable whose declaration fails is reported once: its uses in a method and
// in DAT are silent, the items after it are declared, and an error after it is
// reported.
func TestAFailedVariableIsReportedOnce(t *testing.T) {
	const src = "VAR\n" + //                         1
		"  long a b, c\n" + //                       2
		"  byte d[2 2], e\n" + //                    3
		"  word f[1, g, h\n" + //                    4
		"PUB main | t\n" + //                       5
		"  t := a + c + d[0] + e + g + h\n" + //     6
		"  d[0] := f[0]\n" + //                      7
		"  t := nosuch\n" + //                       8
		"DAT\n" + //                                 9
		"  long d, f\n" //                          10
	told, _ := compileFailing(t, src)
	expectTold(t, told,
		"2:Expected \",\" or end of line",
		"3:Expected \"]\"",
		"4:Expected \"]\"",
		"8:Expected an expression term")
}

// An OBJ line that fails is a child that is not there: every member of it is
// there, and the object ends before it is linked.
func TestAFailedObjectLineIsAChildThatIsNotThere(t *testing.T) {
	const src = "CON\n" + //                         1
		"  A = k#C1 + 1\n" + //                      2
		"OBJ\n" + //                                3
		"  k \"kid\"\n" + //                         4
		"  m[3 : \"kid\"\n" + //                     5
		"PUB main | t\n" + //                       6
		"  t := k#C2 + m#C3\n" + //                  7
		"  k.go(1, 2)\n" + //                        8
		"  t := m[1].go + k.go(t)\n" + //            9
		"  t := nosuch\n" //                         10
	told, unfinished := compileFailing(t, src)
	expectTold(t, told, "4:Expected \":\"", "5:Expected \"]\"", "10:Expected an expression term")
	if !unfinished {
		t.Error("the object with a child that failed was not unfinished")
	}
}

// A header that fails before its parameters are counted takes every call, as a
// term, a statement, a parameter and a COGNEW's method; its body is not compiled.
func TestAFailedHeaderTakesEveryCall(t *testing.T) {
	const src = "PUB main | t\n" + //                  1
		"  t := f(1)\n" + //                           2
		"  f(1, 2, 3)\n" + //                          3
		"  t := f + f()\n" + //                        4
		"  g(f(1, 2), 3)\n" + //                       5
		"  cognew(f(1, 2, 3), @t)\n" + //               6
		"  t := nosuch\n" + //                          7
		"PRI f(a b) : r\n" + //                         8
		"  r := nosuch2\n" + //                         9
		"PRI g(a, b)\n" //                             10
	told, unfinished := compileFailing(t, src)
	expectTold(t, told, "8:Expected \",\" or \")\"", "7:Expected an expression term")
	if !unfinished {
		t.Error("the object with a method whose body was not compiled was not unfinished")
	}
}

// A header that fails after its parameters are counted keeps the count: a call
// with another is an error of the call; its body is not compiled.
func TestAFailedHeaderAfterItsParametersKeepsTheCount(t *testing.T) {
	const src = "PUB main | t\n" + //                  1
		"  t := f(1)\n" + //                           2
		"  t := f(1, 2)\n" + //                         3
		"PRI f(a, b) : 5\n" + //                        4
		"  r := nosuch2\n" //                           5
	told, _ := compileFailing(t, src)
	expectTold(t, told, "4:Expected a unique result name", "2:Expected \",\"")
}

// A clock setting that reads a name that is not there is unknown: the name is
// reported, and no rule of the clock is judged on it.
func TestAClockOfAMissingNameIsUnknown(t *testing.T) {
	const src = "CON\n" + //                         1
		"  _clkmode = xtal1 + pll16x\n" + //         2
		"  _xinfreq = MISSINGFREQ\n" + //             3
		"PUB main | t\n" + //                        4
		"  t := nosuch\n" //                          5
	told, _ := compileFailing(t, src)
	expectTold(t, told, "3:Undefined symbol", "5:Expected an expression term")
}

// A clock setting whose definition fails is unknown too.
func TestAClockOfAFailedItemIsUnknown(t *testing.T) {
	const src = "CON\n" + //                         1
		"  _clkmode = xtal1 + pll16x\n" + //         2
		"  _xinfreq = 5000000 5\n" + //               3
		"PUB main | t\n" + //                        4
		"  t := nosuch\n" //                          5
	told, _ := compileFailing(t, src)
	expectTold(t, told, "3:Expected \",\" or end of line", "5:Expected an expression term")
}

// A compile that ends at its first error does so at a failed definition, as it
// always has.
func TestWithoutReportAFailedDefinitionEndsTheCompile(t *testing.T) {
	for src, want := range map[string]string{
		"CON\n  A = 5 5\n  B = 1 2\nPUB main\n":       "Expected \",\" or end of line",
		"VAR\n  long a b\n  long c d\nPUB main\n":     "Expected \",\" or end of line",
		"OBJ\n  k \"kid\"\nPUB main\n":                "Expected \":\"",
		"PUB main\nPRI f(a b)\n":                      "Expected \",\" or \")\"",
		"CON\n  #0, A, B +\nPUB main | t\n  t := C\n": "Expected \"=\" \"[\" \",\" or end of line",
	} {
		err := runStages(newFailingObject(t, src))
		if err == nil || string(err.Msg) != want {
			t.Errorf("%q: error %v, want %q", src, err, want)
		}
	}
}
