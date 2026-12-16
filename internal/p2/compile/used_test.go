package compile_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/token"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// treeIn writes the files in a new folder and returns it, for compiles of one
// tree that must see one folder: an object's key holds the top file's.
func treeIn(t *testing.T, fs files) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range fs {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// compileIn compiles top.spin2 of the folder dir, the plain build of it unless
// set changes the options.
func compileIn(t *testing.T, dir string, set ...func(*compile.Options)) (*compile.Result, error) {
	t.Helper()
	opts, toks := topIn(t, dir, set...)
	s := compile.NewSession()
	s.Configure(opts)
	return s.Compile(toks)
}

// topIn reads and lexes top.spin2 of the folder dir, and returns the options
// of the plain build of it, unless set changes them, and its tokens.
func topIn(t *testing.T, dir string, set ...func(*compile.Options)) (compile.Options, []token.Token) {
	t.Helper()
	tree := source.Tree{Root: dir}
	reg := &source.Registry{}
	lines, err := tree.Load("top.spin2")
	if err != nil {
		t.Fatal(err)
	}
	res := preproc.Run(lines, preproc.Env{File: "top.spin2", Tree: tree, Registry: reg, Version: "test",
		Clock: func() time.Time { return time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC) }})
	if res.Err != nil {
		t.Fatalf("preprocess: %v", res.Err)
	}
	reg.AddTop(res.Doc)
	toks, err := token.Lex(res.Doc)
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	opts := compile.Options{Source: res.Doc, Objects: &diskObjects{tree: tree, reg: reg}}
	for _, f := range set {
		f(&opts)
	}
	return opts, toks
}

// applied compiles the program of fs twice, as dead-code removal does: once
// recording what its code names, and once given what the mark of that keeps.
// The first compile must not fail.
func applied(t *testing.T, fs files, set ...func(*compile.Options)) (*compile.Result, error) {
	t.Helper()
	dir := treeIn(t, fs)
	g := &dce.Graph{}
	analysis := func(o *compile.Options) { o.Analysis = &compile.Analysis{Graph: g} }
	if _, err := compileIn(t, dir, append(set, analysis)...); err != nil {
		t.Fatalf("analysis compile: %v", err)
	}
	used, err := g.Mark()
	if err != nil {
		t.Fatalf("mark: %v", err)
	}
	return compileIn(t, dir, append(set, func(o *compile.Options) { o.Used = used })...)
}

// plain compiles the program of fs as a compile without dead-code removal
// does.
func plain(t *testing.T, fs files, set ...func(*compile.Options)) (*compile.Result, error) {
	t.Helper()
	return compileIn(t, treeIn(t, fs), set...)
}

// sameProgram fails the test unless the compile of orig under the used set
// makes the bytes the default compile of the hand-pruned program pruned does.
func sameProgram(t *testing.T, orig, pruned files, set ...func(*compile.Options)) {
	t.Helper()
	got, err := applied(t, orig, set...)
	if err != nil {
		t.Fatalf("compile with the used set: %v", err)
	}
	want, err := plain(t, pruned, set...)
	if err != nil {
		t.Fatalf("compile of the pruned source: %v", err)
	}
	if !bytes.Equal(got.Object(), want.Object()) {
		t.Errorf("object file: %d bytes, the pruned source's %d\n got % x\nwant % x",
			len(got.Object()), len(want.Object()), got.Object(), want.Object())
	}
	if !bytes.Equal(got.Image, want.Image) {
		t.Errorf("image: %d bytes, the pruned source's %d", len(got.Image), len(want.Image))
	}
	if !bytes.Equal(got.Listing.DebugData, want.Listing.DebugData) {
		t.Errorf("DEBUG data:\n got % x\nwant % x", got.Listing.DebugData, want.Listing.DebugData)
	}
	def, err := plain(t, orig, set...)
	if err == nil && len(def.Image) < len(got.Image) {
		t.Errorf("the used set made the program larger: %d bytes, %d without it", len(got.Image), len(def.Image))
	}
}

// TestUsedAppliedToMethods: a removed method is not entered, and the methods
// after it are numbered without it, in the program and in what a parent calls
// of a child.
func TestUsedAppliedToMethods(t *testing.T) {
	t.Run("own methods", func(t *testing.T) {
		sameProgram(t, files{"top.spin2": `PUB main() : r
  r := helper() + tail()
PUB deadpub() : r
  r := dead()
PRI helper() : r
  r := 5
PRI dead() : r
  r := 9
PRI tail() : r
  r := helper()
`}, files{"top.spin2": `PUB main() : r
  r := helper() + tail()
PRI helper() : r
  r := 5
PRI tail() : r
  r := helper()
`})
	})
	t.Run("a child PUB removed between two kept ones", func(t *testing.T) {
		sameProgram(t, files{
			"top.spin2": `OBJ
  kid : "kid"
PUB main() : r
  r := kid.third() + kid.first()
`,
			"kid.spin2": `CON
  K = 4
PUB first() : r
  r := K
PUB second() : r
  r := 2
PUB third() : r
  r := fetch()
PRI fetch() : r
  r := 3
PUB fourth() : r
  r := first()
`,
		}, files{
			"top.spin2": `OBJ
  kid : "kid"
PUB main() : r
  r := kid.third() + kid.first()
`,
			"kid.spin2": `CON
  K = 4
PUB first() : r
  r := K
PUB third() : r
  r := fetch()
PRI fetch() : r
  r := 3
`,
		})
	})
}

// TestUsedAppliedToVariables: a removed variable takes no room and the ones
// after it move up, and so do the variables a parent gives each instance of a
// child.
func TestUsedAppliedToVariables(t *testing.T) {
	t.Run("own variables", func(t *testing.T) {
		sameProgram(t, files{"top.spin2": `VAR
  long a
  byte dead1[7]
  word b
  long dead2
  byte c[3]
VAR
  long dead3
PUB main()
  a := 1
  b := 2
  c[0] := 3
`}, files{"top.spin2": `VAR
  long a
  word b
  byte c[3]
PUB main()
  a := 1
  b := 2
  c[0] := 3
`})
	})
	t.Run("a child's variables", func(t *testing.T) {
		sameProgram(t, files{
			"top.spin2": `OBJ
  kid : "kid"
VAR
  long mine
PUB main()
  mine := kid.go()
`,
			"kid.spin2": `VAR
  byte pad[5]
  long x
  long dead[9]
  word y
PUB go() : r
  x := 1
  y := 2
  r := x + y
`,
		}, files{
			"top.spin2": `OBJ
  kid : "kid"
VAR
  long mine
PUB main()
  mine := kid.go()
`,
			"kid.spin2": `VAR
  long x
  word y
PUB go() : r
  x := 1
  y := 2
  r := x + y
`,
		})
	})
}

// TestUsedAppliedToDat: a removed DAT region emits nothing and defines no
// label, and the labels after it move with the image.
func TestUsedAppliedToDat(t *testing.T) {
	t.Run("a region between two kept ones", func(t *testing.T) {
		sameProgram(t, files{"top.spin2": `PUB main() | a, b
  a := @first
  b := @third
DAT
first   long 1, 2
DAT
second  long 3, 4, 5
DAT
third   long 6
`}, files{"top.spin2": `PUB main() | a, b
  a := @first
  b := @third
DAT
first   long 1, 2
DAT
third   long 6
`})
	})
	t.Run("a cog region between two kept ones", func(t *testing.T) {
		sameProgram(t, files{"top.spin2": `PUB main() | a
  a := @first
  coginit(NEWCOG, @entry, 0)
DAT
first   long 1
DAT
        org
dead    add   y, #2
        ret
y       res   1
DAT
        org
entry   mov   z, #1
        ret
z       res   1
`}, files{"top.spin2": `PUB main() | a
  a := @first
  coginit(NEWCOG, @entry, 0)
DAT
first   long 1
DAT
        org
entry   mov   z, #1
        ret
z       res   1
`})
	})
}

// TestUsedAppliedToInstances: a dropped OBJ declaration keeps its symbol, so
// the constants through it resolve, and makes no instance, no variables and no
// image; the instances after it are numbered without it. Its object is compiled
// as its interface, with the objects it declares.
func TestUsedAppliedToInstances(t *testing.T) {
	orig := files{
		"top.spin2": `CON
  Y = spare.K + 1
OBJ
  spare  : "spare"
  one    : "kid"
  two[2] : "kid"
PUB main() : r
  r := one.go() + two[1].go() + Y + spare.Q
`,
		"spare.spin2": `CON
  K = 7
  Q = grand.W
OBJ
  grand : "grand"
VAR
  long z[10]
PUB go() : r
  r := grand.go()
`,
		"grand.spin2": `CON
  W = 3
PUB go() : r
  r := W
`,
		"kid.spin2": `VAR
  long v
PUB go() : r
  v := 1
  r := v
`,
	}
	pruned := files{
		"top.spin2": `CON
  Y = 8
OBJ
  one    : "kid"
  two[2] : "kid"
PUB main() : r
  r := one.go() + two[1].go() + Y + 3
`,
		"kid.spin2": orig["kid.spin2"],
	}
	sameProgram(t, orig, pruned)
}

// TestUsedAppliedToDebug: the DEBUG records of a removed method are not
// entered, and the numbers of the records after it close up.
func TestUsedAppliedToDebug(t *testing.T) {
	sameProgram(t, files{"top.spin2": debugClock + `PUB main() | x
  debug("first", udec(x))
  keep()
PRI dead() | y
  debug("dead", udec(y))
PRI keep() | z
  debug("kept", udec(z))
`}, files{"top.spin2": debugClock + `PUB main() | x
  debug("first", udec(x))
  keep()
PRI keep() | z
  debug("kept", udec(z))
`}, withDebug)
}

// hubTable is a DAT table too large for the hub with the program's own code.
const hubTable = "big     byte  0[600000]\n"

// TestUsedHubLimit: a program too large for the hub by default builds when
// what it keeps fits, and one that is still too large fails as the default
// compile of it does.
func TestUsedHubLimit(t *testing.T) {
	over := files{"top.spin2": `PUB main() | a
  a := @live
DAT
live    long 1
DAT
` + hubTable}
	if _, err := plain(t, over); err == nil || !strings.Contains(err.Error(), "exceeds 512KB hub RAM") {
		t.Fatalf("the default compile: %v, want the hub limit", err)
	}
	sameProgram(t, over, files{"top.spin2": `PUB main() | a
  a := @live
DAT
live    long 1
`})

	still := files{"top.spin2": `PUB main() | a
  a := @big
DAT
` + hubTable + `DAT
dead    long 5
`}
	pruned := files{"top.spin2": `PUB main() | a
  a := @big
DAT
` + hubTable}
	_, want := plain(t, pruned)
	if want == nil || !strings.Contains(want.Error(), "exceeds 512KB hub RAM") {
		t.Fatalf("the pruned source: %v, want the hub limit", want)
	}
	if _, err := applied(t, still); err == nil || err.Error() != want.Error() {
		t.Errorf("with the used set: %v, want %v", err, want)
	}
}

// TestUsedDebugLimit: a program with more DEBUG records than the table holds
// builds when the methods that hold them are removed, and fails as the default
// compile does when it keeps them.
func TestUsedDebugLimit(t *testing.T) {
	many := numbered("  debug(\"record %d\")\n", 0, 300)
	over := files{"top.spin2": debugClock + "PUB main()\n  debug(\"kept\")\nPRI dead()\n" + many}
	if _, err := plain(t, over, withDebug); err == nil || !strings.Contains(err.Error(), "DEBUG data is too long") {
		t.Fatalf("the default compile: %v, want the DEBUG limit", err)
	}
	sameProgram(t, over, files{"top.spin2": debugClock + "PUB main()\n  debug(\"kept\")\n"}, withDebug)

	still := files{"top.spin2": debugClock + "PUB main()\n  debug(\"kept\")\n  all()\nPRI all()\n" + many}
	_, want := plain(t, still, withDebug)
	if want == nil {
		t.Fatal("the program that keeps its records compiled")
	}
	if _, err := applied(t, still, withDebug); err == nil || err.Error() != want.Error() {
		t.Errorf("with the used set: %v, want %v", err, want)
	}
}
