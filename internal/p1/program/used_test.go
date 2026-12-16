package program

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
)

// applied compiles the program of files twice, as dead-code removal does: once
// recording what its code names, and once given what the mark of that keeps,
// and the interfaces of the objects the first compile made.
func applied(t *testing.T, files map[string]string) (*Result, error) {
	t.Helper()
	dir := writeFiles(t, files)
	g := &dce.Graph{}
	interfaces := map[string]objfile.Interface{}
	_, err := compileIn(dir, "top.spin", Config{
		ReloadParents: true,
		Analysis:      &compile.Analysis{Graph: g},
		Compiled: func(o *Object) {
			interfaces[strings.TrimSuffix(o.Name, ".spin")] = o.File.Interface
		},
	})
	if err != nil {
		t.Fatalf("analysis compile: %v", err)
	}
	used, err := g.Mark()
	if err != nil {
		t.Fatalf("mark: %v", err)
	}
	return compileIn(dir, "top.spin", Config{
		ReloadParents: true,
		Used:          used,
		Interface: func(file string) (objfile.Interface, bool) {
			in, ok := interfaces[file]
			return in, ok
		},
	})
}

// plain compiles the program of files by default.
func plain(t *testing.T, files map[string]string) *Result {
	t.Helper()
	res, err := compileIn(writeFiles(t, files), "top.spin", Config{ReloadParents: true})
	if err != nil {
		t.Fatalf("compile of the pruned source: %v", err)
	}
	return res
}

// sameProgram fails the test unless the compile of orig under the used set
// makes the bytes the default compile of the hand-pruned program pruned does,
// the image and the top object's file, and returns the compile under the set.
func sameProgram(t *testing.T, orig, pruned map[string]string) *Result {
	t.Helper()
	got, err := applied(t, orig)
	if err != nil {
		t.Fatalf("compile with the used set: %v", err)
	}
	want := plain(t, pruned)
	if !bytes.Equal(got.Image, want.Image) {
		t.Errorf("image: %d bytes, the pruned source's %d\n got % x\nwant % x", len(got.Image), len(want.Image), got.Image, want.Image)
	}
	if !bytes.Equal(got.Top.Bytes, want.Top.Bytes) {
		t.Errorf("object file differs: %d bytes, the pruned source's %d", len(got.Top.Bytes), len(want.Top.Bytes))
	}
	if !reflect.DeepEqual(got.Top.Names, want.Top.Names) {
		t.Errorf("declarations:\n got %+v\nwant %+v", got.Top.Names, want.Top.Names)
	}
	if g, w := dataSymbols(got), dataSymbols(want); !reflect.DeepEqual(g, w) {
		t.Errorf("variable and DAT symbols:\n got %+v\nwant %+v", g, w)
	}
	if def := plain(t, orig); len(def.Image) <= len(got.Image) && def.Top.File.VarSize <= got.Top.File.VarSize {
		t.Errorf("the used set removed nothing: %d bytes and %d of variables, %d and %d without it",
			len(got.Image), got.Top.File.VarSize, len(def.Image), def.Top.File.VarSize)
	}
	return got
}

// dataSymbols are the variables and DAT labels the top object defined, which a
// removed variable or region defines none of.
func dataSymbols(res *Result) []symbols.Entry {
	var out []symbols.Entry
	for _, s := range res.Top.Report.Symbols {
		if s.Type >= symbols.VarByte && s.Type <= symbols.VarLong || s.Type >= symbols.DatByte && s.Type <= symbols.DatLongRes {
			out = append(out, s)
		}
	}
	return out
}

// Variables nothing names are not declared: each size group is laid out again
// without them, in the order of the text.
func TestUsedVariablesRemoved(t *testing.T) {
	sameProgram(t,
		map[string]string{"top.spin": `VAR
  long a, deadl
  byte b, deadb
VAR
  word w, deadw
  long c
PUB main
  a := 1
  b := 2
  w := 3
  c := 4
`},
		map[string]string{"top.spin": `VAR
  long a
  byte b
VAR
  word w
  long c
PUB main
  a := 1
  b := 2
  w := 3
  c := 4
`})
}

// A removed VAR statement takes its longs, words and bytes, and the walk of a
// kept statement over one size still lands on its own variables: the long and
// the byte of statement 0 and of statement 2 are laid out with the other
// statements' of their size, past nothing of the removed one.
func TestUsedVarStatementRemoved(t *testing.T) {
	got := sameProgram(t,
		map[string]string{"top.spin": `VAR
  long a, a2
  word w
  byte b
VAR
  long deadl
  word deadw
  byte deadb
VAR
  long c
  byte e
PUB main | x
  x := w
  x := a[1]
  x := a.byte[2]
  x := b
  x := c
  x := @e
  x := byte[@e]
`},
		map[string]string{"top.spin": `VAR
  long a, a2
  word w
  byte b
VAR
  long c
  byte e
PUB main | x
  x := w
  x := a[1]
  x := a.byte[2]
  x := b
  x := c
  x := @e
  x := byte[@e]
`})
	// The longs a, a2 and c, then the word w, then the bytes b and e, each in the
	// order of the text.
	offsets := map[string]int{}
	for _, v := range got.Top.Names.Vars {
		offsets[v.Name] = v.Offset
	}
	if want := map[string]int{"A": 0, "A2": 4, "C": 8, "W": 12, "B": 14, "E": 15}; !reflect.DeepEqual(offsets, want) {
		t.Errorf("variable offsets %v, want %v", offsets, want)
	}
}

// A child's variables take space in its parents once for each instance, and
// only the ones it keeps do.
func TestUsedChildVariablesSummed(t *testing.T) {
	got := sameProgram(t,
		map[string]string{
			"top.spin": "OBJ\n  kid  : \"kid\"\n  kids[2] : \"kid\"\nVAR\n  long t\nPUB main\n  t := 1\n  kid.go\n  kids[1].go\n",
			"kid.spin": "VAR\n  long used, dead1\n  byte dead2\nPUB go\n  used := 1\n",
		},
		map[string]string{
			"top.spin": "OBJ\n  kid  : \"kid\"\n  kids[2] : \"kid\"\nVAR\n  long t\nPUB main\n  t := 1\n  kid.go\n  kids[1].go\n",
			"kid.spin": "VAR\n  long used\nPUB go\n  used := 1\n",
		})
	if want := 4 + 3*4; got.Top.File.VarSize != want {
		t.Errorf("variable space %d, want %d", got.Top.File.VarSize, want)
	}
}

// A removed method's strings leave the pool with it, and the methods after it
// are numbered without it.
func TestUsedMethodStringsRemoved(t *testing.T) {
	orig := map[string]string{"top.spin": `PUB main | x
  x := string("keep")
  tail
PRI dead | x
  x := string("gone")
PRI tail
`}
	got := sameProgram(t, orig, map[string]string{"top.spin": `PUB main | x
  x := string("keep")
  tail
PRI tail
`})
	if bytes.Contains(got.Image, []byte("gone")) || !bytes.Contains(got.Image, []byte("keep")) {
		t.Error("the strings of the removed method are not the ones left out")
	}
	if !bytes.Contains(plain(t, orig).Image, []byte("gone")) {
		t.Error("the default compile does not hold the string")
	}
}

// A DAT region nothing names emits nothing and defines no label: the labels
// after it move with the image. Regions are those of DAT statements, and of
// ORG lines.
func TestUsedDatRegionsRemoved(t *testing.T) {
	t.Run("statement", func(t *testing.T) {
		sameProgram(t,
			map[string]string{"top.spin": `PUB main | x
  x := tbl
  x := more
DAT
tbl     long    1, 2
DAT
dead    long    9, 9
DAT
more    long    3
`},
			map[string]string{"top.spin": `PUB main | x
  x := tbl
  x := more
DAT
tbl     long    1, 2
DAT
more    long    3
`})
	})
	t.Run("org", func(t *testing.T) {
		sameProgram(t,
			map[string]string{"top.spin": `PUB main | x
  cognew(@entry, 0)
  cognew(@second, 0)
DAT
        org
entry   mov     t, #1
t       long    0
        org
unused  mov     u, t
u       long    0
        org
second  mov     v, #2
v       long    0
`},
			map[string]string{"top.spin": `PUB main | x
  cognew(@entry, 0)
  cognew(@second, 0)
DAT
        org
entry   mov     t, #1
t       long    0
        org
second  mov     v, #2
v       long    0
`})
	})
}

// An OBJ line the used set removes takes its child as its interface only: the
// child is not compiled, and its constants stay.
func TestUsedInstanceDropped(t *testing.T) {
	sameProgram(t,
		map[string]string{
			"top.spin":  "OBJ\n  kid  : \"kid\"\n  dead : \"dead\"\nPUB main | x\n  kid.go\n  x := dead#k\n",
			"kid.spin":  "PUB go\n",
			"dead.spin": "CON\n  k = 5\nVAR\n  long v\nPUB x\n  v := 1\n",
		},
		map[string]string{
			"top.spin": "OBJ\n  kid  : \"kid\"\nPUB main | x\n  kid.go\n  x := 5\n",
			"kid.spin": "PUB go\n",
		})
}

// A used set that does not know the program is an error of the compile.
func TestUsedSetOfAnotherProgram(t *testing.T) {
	dir := writeFiles(t, map[string]string{"top.spin": "VAR\n  long a\nPUB main\n  a := 1\n"})
	_, err := compileIn(dir, "top.spin", Config{Used: unknownSet{}})
	if err == nil || !strings.Contains(err.Error(), "the used set does not know") {
		t.Errorf("error %v, want the used set not knowing the program", err)
	}
}

type unknownSet struct{}

func (unknownSet) Kept(dce.Node) (bool, bool) { return false, false }

// A compile with a used set uses no object cache.
func TestUsedSetUsesNoCache(t *testing.T) {
	cfg := Config{Cache: &CacheOptions{}}
	if !cfg.caches() {
		t.Fatal("a compile with a cache does not cache")
	}
	cfg.Used = unknownSet{}
	if cfg.caches() {
		t.Error("a compile with a used set caches")
	}
}
