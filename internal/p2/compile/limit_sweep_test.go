package compile_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
)

// listedMax compiles the tree whose top is top.spin2 with at most limit errors
// reported (0 for no limit), and returns the errors as file, line and text, in
// the order they were found.
func listedMax(t *testing.T, fs files, limit int) []string {
	t.Helper()
	b := compileTree(t, fs, "top.spin2", func(o *compile.Options) { o.Errors = &errlist.Policy{Max: limit} })
	l, ok := errors.AsType[*errlist.List](b.err)
	if !ok {
		t.Fatalf("limit %d: error %v, want a list of errors", limit, b.err)
	}
	out := make([]string, len(l.Errs))
	for i, e := range l.Errs {
		ce, ok := errors.AsType[*compile.Error](e)
		if !ok {
			t.Fatalf("limit %d: error %v is not a compile error", limit, e)
		}
		doc, _ := b.reg.ByID(ce.Pos.File)
		out[i] = fmt.Sprintf("%s:%d:%s", doc.Base, ce.Pos.Line, ce.Msg)
	}
	return out
}

// A child's dot with no member name after it is the error of a member that is
// not there, and the statements after it are compiled.
func TestADotWithNoMemberNameIsAMissingMember(t *testing.T) {
	const top = "OBJ\n" + //                1
		"  k : \"kid\"\n" + //              2
		"PUB main() | t\n" + //             3
		"  t := k.3\n" + //                 4
		"  t := t +\n" //                   5
	expectErrors(t, listed(t, files{"top.spin2": top, "kid.spin2": "PUB go()\n"}),
		"top.spin2:4:Expected an object constant, structure, or method",
		"top.spin2:5:Expected an expression term (m172)")
}

// However many errors a compile is let report, it reports the first of the
// errors it would report with no limit, wherever in the source the limit falls:
// in a definition that failed, a name or member that is missing, an object that
// is not there, or a method whose header failed.
func TestTheLimitFallsAnywhereInARecoveredCompile(t *testing.T) {
	sources := map[string]files{
		"failed constants": {"top.spin2": "CON\n  A = 5 +\n  B = A * +\n  #0, RED, GREEN +, BLUE\n  C = (3 + , D\n  E = D\n" +
			"PUB main() | x\n  x := B\n  x := nosuch\n  x := x +\n"},
		"redefinitions": {"top.spin2": "CON\n  A = 5 +\n  A = 3\nVAR\n  long v +\n  long v\nPUB main() | t\n  t := A + v\n  t := t +\n"},
		"failed headers": {"top.spin2": "PUB main() | x\n  x := f(1)\n  f(1, 2)\n  x := two(f(1), 2)\n  cogspin(1, f(1, 2), @x)\n  send(f(1))\n  x := @f\n  x := t +\n" +
			"PRI f(a b) : r\n  r := a + +\nPRI two(a, b) : r\n"},
		"failed locals": {"top.spin2": "{Spin2_v45}\nCON\n  STRUCT pt(x, y +)\n  STRUCT sz(w, h)\nVAR\n  pt here\n  sz box\nPUB main() | pt p, sz s, t\n" +
			"  t := here.x + p.y\n  s.w := 1\n  box.h := sizeof(sz)\n  t := t +\n"},
		"missing names": {"top.spin2": "CON\n  A = X1 + 1\nVAR\n  long v[X1]\nPUB main() | t, loc[X1]\n  t := X1\n  t := nosuch\n  nosuch := 2\n" +
			"  nosuch()\n  t := 10 / X1\n  t := t +\nDAT\n  org 0\n  mov pa, #X1\n  fit X1\n"},
		"missing objects": {"top.spin2": "OBJ\n  k : \"nofile1\"\n  n : \"nofile2\"\n  m : \"kid\"\nCON\n  A = k.SIZE\n  B = m.MISS1\nVAR\n  long buf[n.SIZE]\n" +
			"PUB main() | t\n  t := k.go(1, 2) + 1\n  k.stop()\n  t := two(n.pair(t), 3)\n  t, t := n.pair(t)\n  t := @k.go\n  t := m.nothere(3) + m.MISS2\n  t := t +\n" +
			"PUB two(a, b) : r\n", "kid.spin2": "CON\n  HAVE = 1\nPUB go()\n"},
		"clock of a later constant":   {"top.spin2": "CON\n  _clkfreq = 1\n  _xtlfreq = XF\n  XF = XG\n  XG = XH\n  XH = 20_000_000\n  C = CLKFREQ_ / 0\n  D = C +\nPUB main()\n"},
		"clock set late":              {"top.spin2": "CON\n  _clkfreq = F\n  F = 100_000_000\n  C = CLKFREQ_ / 0\n  D = NOSUCH1\n  E = NOSUCH2\n  F = CLKMODE_ +\n  G = 1 +\n  H = 2 +\nPUB main() | t\n  t := CLKMODE_ / 0\n  t := t +\n"},
		"clock of a missing constant": {"top.spin2": "CON\n  _clkfreq = 1\n  _xtlfreq = XF\n  XF = XG\n  XG = MISSING\n  C = CLKFREQ_ +\nPUB main() | t\n  t := CLKMODE_ +\n"},
		"failed clock":                {"top.spin2": "CON\n  _clkfreq = 5 6\n  C = 1 / (clkfreq_ - 20_000_000)\n  D = CLKFREQ_ +\nPUB main() | t\n  t := C\n  t := t +\n"},
		"missing clock":               {"top.spin2": "CON\n  _clkfreq = MISSINGFREQ\n  B = 2\n  C = 1 / (clkfreq_ - 20_000_000)\nPUB main() | t\n  t := B + C + CLKMODE_\n  t := nosuch\n"},
		"failed types in headers": {"top.spin2": "{Spin2_v45}\nCON\n  STRUCT pt(x, y +)\n  K = 1\nPUB main() | t\n  t := f(1, 2)\n  t := g(1)\n" +
			"PRI f(pt a, b) : r\n  r := a.x\nPRI g(pt K) : r\nPRI h(^pt a) : r\nPRI i(pt\nPRI j(pt a, pt)\nPRI k(a) : pt\nPRI l(^pt\nPRI m(a) | pt K\nPRI n(a) | pt\n"},
		"failed variable types": {"top.spin2": "{Spin2_v45}\nCON\n  STRUCT pt(x, y +)\n  K = 1\nVAR\n  pt here, there\n  pt a[3]\n  pt K\n  long b,\n" +
			"PUB main() | pt p[3], t\n  t := here.x\nPUB bare\nPUB bare2 x\n"},
		"obj lines": {"top.spin2": "OBJ\n  a : \"kid\"\n  a : \"kid\"\n  b \"kid\"\n  c : \"nofile3\"\n  d : \"kid\" | X = MISS\nPUB main()\n", "kid.spin2": "CON\n  X = 1\nPUB go()\n"},
		"values of layouts": {"top.spin2": "{Spin2_v53}\nCON\n  A = X1\n  STRUCT S(LONG B[X1], WORD C)\n  STRUCT T(LONG D.lo[X1..0])\n  STRUCT U(LONG E, WORD F[2])\n" +
			"PUB main() | t\n  t := offsetof(U.F[X1])\n  org X1\n  nop\n  end\n  repeat\n    next X1\n  repeat\n    quit X1\n  case_fast t\n    X1: t := 1\n    3..X1: t := 2\n" +
			"DAT\n  org 0\n  byte fvar X1\n  byte fvars X1\n  ditto X1\n  long 1\n  ditto end\n"},
		"calls of missing members": {"top.spin2": "OBJ\n  k : \"nofile\"\nPUB main() | t\n  k.go\n  t := k.go\n  k.go 3\n  k.go(1 +\n  cogspin(1, k.go(1, 2), @t)\n  cogspin(1, k.go 3, @t)\n  send(k.go(1))\n  t := f(1 +\n" +
			"PRI f(a b) : r\n"},
		"nested constructs": {"top.spin2": "PUB main() | t\n  repeat\n    if t +\n      t := 1\n  t := 3\n  if t +\n    t := 4\n  else\n    t := 5\n  t := 6 +\n"},
		"unfinished inline": {"top.spin2": "PUB main() | t\n  org +\n    nop"},
		"failed dat lines":  {"top.spin2": "DAT\n  org 0\n  long ,\n  long 1 2\n  mov pa, +\n  add +\n  ditto 2\n  long ,\n  ditto end\nPUB main\n"},
		"missing in a child": {"top.spin2": "OBJ\n  m : \"mid\"\nPUB main() | t\n  t := m.f(1) + m.SIZE\n  t := m.nothere\n  t := t +\n",
			"mid.spin2": "OBJ\n  c : \"nofile\"\nCON\n  SIZE = 4\nPUB f(a) : r\n  r := c.thing(a)\n  r := a +\n"},
	}
	for name, fs := range sources {
		t.Run(name, func(t *testing.T) {
			all := listed(t, fs)
			// A limit of 1 is a compile that does not go on past its first error.
			for limit := 2; limit <= len(all)+1; limit++ {
				got := listedMax(t, fs, limit)
				if want := all[:min(limit, len(all))]; !slices.Equal(got, want) {
					t.Errorf("limit %d: errors %q, want %q", limit, got, want)
				}
			}
		})
	}
}
