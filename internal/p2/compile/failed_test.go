package compile_test

import "testing"

// A constant whose definition failed is reported once, at its definition: the
// constants that use it and its uses in a method are silent, and the error
// after them that is unrelated is reported.
func TestAFailedConstantSilencesItsUses(t *testing.T) {
	const top = "CON\n" + //       1
		"  A = 5 +\n" + //         2
		"  B = A * 2\n" + //       3
		"\n" + //                  4
		"PUB main() | x\n" + //    5
		"  x := B\n" + //          6
		"  x := nosuch\n" //       7
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Expected a constant, unary operator, or \"(\"",
		"top.spin2:7:Expected an expression term (m172)")
}

// A name whose definition failed is a name the source defines: a second
// definition of it is reported, as each kind of block reports one.
func TestARedefinitionOfAFailedNameIsReported(t *testing.T) {
	const top = "CON\n" + //       1
		"  A = 5 +\n" + //         2
		"  A = 3\n" + //           3
		"  B = A\n" + //           4
		"VAR\n" + //               5
		"  long v +\n" + //        6
		"  long v\n" + //          7
		"PUB main() | t\n" + //    8
		"  t := A + B + v\n" + //  9
		"  t := t +\n" //          10
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Expected a constant, unary operator, or \"(\"",
		"top.spin2:3:Expected a unique constant name, \"#\", or STRUCT (m210)",
		"top.spin2:6:Expected \",\" or end of line",
		"top.spin2:7:Expected a unique variable name",
		"top.spin2:10:Expected an expression term (m172)")
}

// An enumeration item that fails leaves the counter unknown to the next #: the
// items after it are silent wherever they are used, and the items after the #
// have their values, which a later error reads.
func TestAFailedEnumerationItemLeavesTheCounterUnknown(t *testing.T) {
	// The counter stops at GREEN, which it did not count: WHITE taken as the
	// counter's next value is 2, which the source does not make it.
	const top = "CON\n" + //                         1
		"  #0, RED, GREEN +, BLUE, WHITE\n" + //     2
		"  #10, P, Q\n" + //                         3
		"  Z = BLUE * 2\n" + //                      4
		"  W = 10 / (WHITE - 2)\n" + //              5
		"PUB main() | x\n" + //                      6
		"  x := BLUE + WHITE + Z + W\n" + //         7
		"  x := P / (Q - 11)\n" + //                 8
		"  x := GREEN\n" + //                        9
		"  x := t +\n" //                            10
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Expected \"=\", \"[\" \",\", or end of line",
		"top.spin2:8:Divide by zero (m145)",
		"top.spin2:10:Expected an expression term (m172)")
}

// A method whose header failed before its counts were known takes every call:
// with any number of parameters, for any number of results, as a term, a
// statement, a parameter, a COGSPIN and a SEND. Its body is not compiled.
func TestAFailedHeaderTakesEveryCall(t *testing.T) {
	const top = "PUB main() | x\n" + //          1
		"  x := f(1)\n" + //                     2
		"  f(1, 2)\n" + //                       3
		"  x := f() + f(3, 4, 5)\n" + //         4
		"  x, x := f(6)\n" + //                  5
		"  x := two(f(1), 2)\n" + //             6
		"  x := two(f(1, 2), 3)\n" + //          7
		"  cogspin(1, f(1, 2), @x)\n" + //       8
		"  send(f(1))\n" + //                    9
		"  x := @f\n" + //                       10
		"  x := t +\n" + //                      11
		"PRI f(a b) : r\n" + //                  12
		"  r := a + +\n" + //                    13
		"PRI two(a, b) : r\n" //                 14
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:12:Expected \",\" or \")\"",
		"top.spin2:11:Expected an expression term (m172)")
}

// A header that fails after its counts were read keeps them: a call with
// other counts is reported. The method's body is not compiled.
func TestAHeaderFailedInItsLocalsKeepsItsCounts(t *testing.T) {
	const top = "PUB main() | x\n" + //          1
		"  x := f(1)\n" + //                     2
		"  x := f(1, 2)\n" + //                  3
		"PRI f(a) : r | b c\n" + //              4
		"  r := a + +\n" //                      5
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:4:Expected \",\" or end of line",
		"top.spin2:3:Expected \")\" (m301)")
}

// A STRUCT whose definition failed is reported once: a variable and a local of
// its type are silent, and so are their uses; the structures after it are
// defined.
func TestAFailedStructSilencesItsUses(t *testing.T) {
	const top = "{Spin2_v45}\n" + //                  1
		"CON\n" + //                                  2
		"  STRUCT pt(x, y +)\n" + //                  3
		"  STRUCT sz(w, h)\n" + //                    4
		"VAR\n" + //                                  5
		"  pt here\n" + //                            6
		"  sz box\n" + //                             7
		"  long after\n" + //                         8
		"PUB main() | pt p, sz s, t\n" + //           9
		"  t := here.x + p.y\n" + //                  10
		"  s.w := 1\n" + //                           11
		"  box.h := sizeof(sz)\n" + //                12
		"  t := t +\n" //                             13
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:3:Expected \",\" or \")\"",
		"top.spin2:13:Expected an expression term (m172)")
}

// A VAR item that fails is reported once: the names it declares are silent in
// a method and in a DAT block, and the items after it are declared.
func TestAFailedVariableSilencesItsUses(t *testing.T) {
	const top = "VAR\n" + //                  1
		"  long a, b[4 +], c\n" + //          2
		"  word d\n" + //                     3
		"PUB main() | t\n" + //               4
		"  t := b[2] + c + d\n" + //          5
		"  b[1] := @b\n" + //                 6
		"  t := t +\n" + //                   7
		"DAT\n" + //                          8
		"  org\n" + //                        9
		"  rdlong pa, #b\n" + //              10
		"  long @b, c\n" + //                 11
		"  jmp #$\n" //                       12
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Expected a constant, unary operator, or \"(\"",
		"top.spin2:7:Expected an expression term (m172)")
}

// An OBJ line that fails is a child that is not there; a child's constant or
// method whose definition failed is a member its parent's uses find, silently.
func TestAFailedObjectLineAndAChildsFailedMembers(t *testing.T) {
	const top = "OBJ\n" + //                                                          1
		"  k : \"kid\" | X = 1 +\n" + //                                                2
		"  m : \"kid\"\n" + //                                                          3
		"PUB main() | t\n" + //                                                        4
		"  t := k.go(1, 2) + k.SIZE + m.go(1) + m.BAD + m.pair(4, 5)\n" + //           5
		"  m.pair()\n" + //                                                            6
		"  t := m.go(1, 2)\n" + //                                                     7
		"  t := t +\n" //                                                              8
	const kid = "CON\n" + //       1
		"  SIZE = 4\n" + //        2
		"  BAD = 1 +\n" + //       3
		"PUB go(a) : r\n" + //     4
		"  r := a + BAD\n" + //    5
		"PUB pair(a b)\n" //       6
	expectErrors(t, listed(t, files{"top.spin2": top, "kid.spin2": kid}),
		"top.spin2:2:Expected a constant, unary operator, or \"(\"",
		"kid.spin2:3:Expected a constant, unary operator, or \"(\"",
		"kid.spin2:6:Expected \",\" or \")\"",
		"top.spin2:7:Expected \")\" (m301)",
		"top.spin2:8:Expected an expression term (m172)")
}

// A clock constant whose value depends on a missing name is reported once, as
// a missing name, and the clock is not checked: nor is a constant that reads
// the clock's frequency.
func TestAClockOfAMissingNameIsNotChecked(t *testing.T) {
	const top = "CON\n" + //                                1
		"  _clkfreq = MISSINGFREQ\n" + //                   2
		"  B = 2\n" + //                                    3
		"  C = 1 / (clkfreq_ - 20_000_000)\n" + //          4
		"\n" + //                                           5
		"PUB main() | t\n" + //                             6
		"  t := B + C\n" + //                               7
		"  t := nosuch\n" //                                8
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Undefined symbol",
		"top.spin2:8:Expected an expression term (m172)")
}

// A clock constant whose definition failed is reported once, and the clock is
// not checked: nor is a constant that reads the clock's frequency, nor the
// room an ASMCLK takes.
func TestAFailedClockConstantIsNotChecked(t *testing.T) {
	const top = "CON\n" + //                                1
		"  _clkfreq = 5 6\n" + //                           2
		"  C = 1 / (clkfreq_ - 20_000_000)\n" + //          3
		"PUB main() | t\n" + //                             4
		"  t := C\n" + //                                   5
		"  t := t +\n" + //                                 6
		"DAT\n" + //                                        7
		"  org\n" + //                                      8
		"  asmclk\n" + //                                   9
		"  jmp #$\n" //                                     10
	expectErrors(t, listed(t, files{"top.spin2": top}),
		"top.spin2:2:Expected \",\" or end of line",
		"top.spin2:6:Expected an expression term (m172)")
}

// A clock that fails while a constant it reads waits for a later pass is
// reported, where the reference reports it, once the constant has its value;
// when the constant's value depends on a missing name, only the name is.
func TestAClockOfALaterConstantIsSettled(t *testing.T) {
	const later = "CON\n" + //              1
		"  _clkfreq = 1\n" + //             2
		"  _xtlfreq = XF\n" + //            3
		"  XF = XG\n" + //                  4
		"  XG = XH\n" + //                  5
		"  XH = 20_000_000\n" + //          6
		"PUB main()\n" //                   7
	expectErrors(t, listed(t, files{"top.spin2": later}),
		"top.spin2:8:_CLKFREQ must be from 3_333_333 to 500_000_000")
	// The last pass meets XF and XG before their definitions, which have no
	// value: each is reported where it is used, as the reference reports it.
	const missing = "CON\n" + //            1
		"  _clkfreq = 1\n" + //             2
		"  _xtlfreq = XF\n" + //            3
		"  XF = XG\n" + //                  4
		"  XG = MISSING\n" + //             5
		"PUB main()\n" //                   6
	expectErrors(t, listed(t, files{"top.spin2": missing}),
		"top.spin2:3:Undefined symbol",
		"top.spin2:4:Undefined symbol",
		"top.spin2:5:Undefined symbol")
}
