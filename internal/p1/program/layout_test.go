package program

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/layout"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// layoutOf compiles the program whose top file is top.spin and returns its
// layout.
func layoutOf(t *testing.T, files map[string]string) *layout.Layout {
	t.Helper()
	res, err := compileIn(writeFiles(t, files), "top.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	l, err := res.Layout()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func paths(instances []*layout.Instance) []string {
	var out []string
	for _, in := range instances {
		out = append(out, in.Path)
	}
	return out
}

// A top object with no child is one image and one instance, whose variables
// start at the end of the image and whose stack follows them and the two stack
// frames.
func TestLayoutOfAnObjectAlone(t *testing.T) {
	l := layoutOf(t, map[string]string{"top.spin": "VAR\n  long a\n  byte b\nPUB main\n  a := b\n"})
	if l.Pasm || l.Overrides || l.ReservedVar || l.HubBase != 0x10 || len(l.Images) != 1 || len(l.Instances) != 1 {
		t.Fatalf("layout %+v", l)
	}
	in := l.Instances[0]
	if in.Path != "(top)" || in.VarBase != l.ImageBytes || in.VarBytes != 8 || l.VarBytes != 8 {
		t.Errorf("instance %+v, image %d bytes, variables %d", in, l.ImageBytes, l.VarBytes)
	}
	if want := l.ImageBytes + 8 + 8; l.Stack.Base != want || l.Stack.Bytes != 64 {
		t.Errorf("stack %+v, want base %d of 64 bytes", *l.Stack, want)
	}
	var vars []string
	for _, v := range in.VarSymbols {
		vars = append(vars, fmt.Sprintf("%s %s +%d %d", v.Name, v.Type, v.Offset, v.Size))
	}
	if want := []string{"A LONG +0 4", "B BYTE +4 1"}; !slices.Equal(vars, want) {
		t.Errorf("variables %q, want %q", vars, want)
	}
	if l.Declarations != 0 {
		t.Errorf("%d declarations", l.Declarations)
	}
}

// _STACK and _FREE set the room the stack takes. A negative one is refused by
// the compile, so no layout has a negative stack.
func TestLayoutStackFollowsTheStackRequirement(t *testing.T) {
	for _, tc := range []struct {
		con   string
		bytes int
	}{{"", 64}, {"CON\n  _stack = 100\n", 400}, {"CON\n  _stack = 10\n  _free = 6\n", 64}, {"CON\n  _stack = 0\n  _free = 0\n", 0}} {
		l := layoutOf(t, map[string]string{"top.spin": tc.con + "PUB main\n"})
		if l.Stack.Bytes != tc.bytes {
			t.Errorf("%q: stack of %d bytes, want %d", tc.con, l.Stack.Bytes, tc.bytes)
		}
	}
}

// An OBJ array is an instance for each element, each with a VAR block of its
// own, and a slot for each in the object table; two lines naming one file, and
// the same file named twice in one line's spelling, run one image.
func TestLayoutOfAnArrayAndIdenticalChildren(t *testing.T) {
	l := layoutOf(t, map[string]string{
		"top.spin":  "OBJ\n  a[3] : \"leaf\"\n  b : \"leaf\"\n  c : \"leaf.spin\"\nPUB main\n  a[0].go\n  b.go\n  c.go\n",
		"leaf.spin": "VAR\n  word w\nPUB go\n  w++\n",
	})
	if want := []string{"(top)", "A[0]", "A[1]", "A[2]", "B", "C"}; !slices.Equal(paths(l.Instances), want) {
		t.Fatalf("instances %q", paths(l.Instances))
	}
	if len(l.Images) != 2 {
		t.Fatalf("%d images, want 2: the top and the leaf", len(l.Images))
	}
	leaf := l.Images[1]
	if len(leaf.Users) != 5 || !slices.Equal(leaf.Sources, []string{"leaf.spin"}) {
		t.Errorf("leaf image: %d users, sources %q", len(leaf.Users), leaf.Sources)
	}
	for i, in := range l.Instances[1:] {
		if in.VarBytes != 4 || in.VarBase != l.TopVarBase+l.Instances[0].VarBytes+4*i {
			t.Errorf("%s: VAR block of %d bytes at %d", in.Path, in.VarBytes, in.VarBase)
		}
	}
	if l.Declarations != 3 {
		t.Errorf("%d declarations, want the 3 of the top file", l.Declarations)
	}
	if d := l.Instances[2].Declaration; d == nil || !d.Array || d.Element != 1 || d.Elements != 3 || d.FirstSlot != 0 {
		t.Errorf("A[1]'s declaration %+v", d)
	}
	if got := l.Images[0].Slots; len(got) != 5 || got[3].Names[0] != "B" {
		t.Errorf("slots %+v", got)
	}
}

// Two files that compile to the same bytes are one image after the distiller,
// with both file names, and a file named with an array of one is an array.
func TestLayoutOfDistilledTwinsAndAnArrayOfOne(t *testing.T) {
	l := layoutOf(t, map[string]string{
		"top.spin": "OBJ\n  a : \"one\"\n  b : \"two\"\n  c[1] : \"one\"\nPUB main\n  a.go\n  b.go\n",
		"one.spin": "DAT\nfirst long 0\nPUB go\n  first := 1\n",
		"two.spin": "DAT\nsecond long 0\nPUB go\n  second := 1\n",
	})
	if len(l.Images) != 2 {
		t.Fatalf("%d images, want 2", len(l.Images))
	}
	img := l.Images[1]
	if !slices.Equal(img.Sources, []string{"one.spin", "two.spin"}) || len(img.Users) != 3 || len(img.Variants) != 2 {
		t.Errorf("shared image: sources %q, %d users, %d variants", img.Sources, len(img.Users), len(img.Variants))
	}
	var names []string
	for _, d := range img.Symbols.Dat {
		names = append(names, d.Name)
	}
	if !slices.Equal(names, []string{"FIRST", "SECOND"}) {
		t.Errorf("the image's DAT labels %q", names)
	}
	if got := paths(l.Instances); !slices.Equal(got, []string{"(top)", "A", "B", "C[0]"}) {
		t.Errorf("instances %q", got)
	}
}

// An object with no VAR has a block of no bytes, which leaves the variables of
// the instances after it where they would be.
func TestLayoutOfAnInstanceWithNoVar(t *testing.T) {
	l := layoutOf(t, map[string]string{
		"top.spin":  "OBJ\n  a : \"bare\"\n  b : \"var\"\nPUB main\n  a.go\n",
		"bare.spin": "PUB go\n",
		"var.spin":  "VAR\n  long x\nPUB go\n",
	})
	a, b := l.Instances[1], l.Instances[2]
	if a.VarBytes != 0 || b.VarBytes != 4 || a.VarBase != b.VarBase {
		t.Errorf("A: %d bytes at %d, B: %d bytes at %d", a.VarBytes, a.VarBase, b.VarBytes, b.VarBase)
	}
}

// A label before any ORG is hub DAT; a label after ORG is a cog label with its
// long address; a RES is a cog register; a label after ORGX runs from the hub;
// a local label has no name to list.
func TestLayoutLabelsByWhereTheyAre(t *testing.T) {
	l := layoutOf(t, map[string]string{"top.spin": "PUB main\n  cognew(@code, 0)\n\nDAT\n" +
		"hubbyte byte 1\nhubword word 2\nhublong long 3\n" +
		"        org 0\ncode    mov dira, #1\n:local  jmp #:local\nreg     res 2\nafter   long 0\n" +
		"        orgx\nrun     nop\n"})
	s := l.Images[0].Symbols
	var dat, cog []string
	for _, d := range s.Dat {
		dat = append(dat, fmt.Sprintf("%s %s", d.Name, d.Type))
	}
	for _, c := range s.Pasm {
		if c.Hub {
			cog = append(cog, c.Name+" hub")
		} else {
			cog = append(cog, fmt.Sprintf("%s $%03X", c.Name, c.Cog))
		}
	}
	if want := []string{"HUBBYTE BYTE", "HUBWORD WORD", "HUBLONG LONG"}; !slices.Equal(dat, want) {
		t.Errorf("DAT labels %q, want %q", dat, want)
	}
	// REG reserves two cog longs and no bytes, so AFTER, which follows them in
	// the cog, is at the same place in the image, and sorts before it by name.
	if want := []string{"CODE $000", "AFTER $004", "REG $002", "RUN hub"}; !slices.Equal(cog, want) {
		t.Errorf("cog labels %q, want %q", cog, want)
	}
}

// A program whose top compiles to a program of no child has the layout of a
// top object that holds PASM and starts it: its code is a cog label, and the
// object is the one image.
func TestLayoutOfAProgramOfPasm(t *testing.T) {
	l := layoutOf(t, map[string]string{"top.spin": "PUB main\n  cognew(@entry, 0)\n\nDAT\n        org 0\nentry   mov dira, #1\n        jmp #entry\n"})
	if len(l.Images) != 1 || len(l.Instances) != 1 || l.VarBytes != 0 || l.Instances[0].VarBytes != 0 {
		t.Fatalf("images %d, instances %d, VAR %d", len(l.Images), len(l.Instances), l.VarBytes)
	}
	if got := l.Images[0].Symbols.Pasm; len(got) != 1 || got[0].Name != "ENTRY" {
		t.Errorf("PASM labels %+v", got)
	}
	if l.Stack.Base != l.ImageBytes+8 {
		t.Errorf("stack at %d, image of %d bytes with no VAR", l.Stack.Base, l.ImageBytes)
	}
}

// A file named by an OBJ line in another letter case than the file the heap
// holds is the file the line names, in the tree.
func TestLayoutNamesTheFileAsTheLineWritesIt(t *testing.T) {
	l := layoutOf(t, map[string]string{
		"top.spin":  "OBJ\n  a : \"Leaf\"\n  b : \"LEAF\"\nPUB main\n  a.go\n",
		"leaf.spin": "PUB go\n",
	})
	var sources []string
	for _, in := range l.Instances {
		sources = append(sources, in.Source)
	}
	if want := []string{"top.spin", "Leaf.spin", "LEAF.spin"}; !slices.Equal(sources, want) {
		t.Errorf("sources %q, want %q", sources, want)
	}
}

// A compile of DAT blocks alone has no program to lay out, and a result with no
// top has no layout.
func TestLayoutErrors(t *testing.T) {
	if _, err := (&Result{}).Layout(); err == nil || !strings.Contains(err.Error(), "no compiled object for the top file") {
		t.Errorf("a result with no top: %v", err)
	}
	var le *layout.Error
	res, err := compileIn(writeFiles(t, map[string]string{"top.spin": "PUB main\n"}), "top.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	res.Top.File.Program[2] = 9 // an object table that starts past the object
	if _, err := res.Layout(); !errors.As(err, &le) {
		t.Errorf("a damaged image: %v", err)
	}
}

// An object table that places a child where no object can start is refused,
// with the place: an offset in the image, and the code of a slot, outside it.
func TestLayoutRefusesAChildPlacedOutsideTheImage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		place func(program []byte) uint16
		want  string
	}{
		{"a child that starts too near the end", func(p []byte) uint16 { return uint16(len(p) - 2) }, "starts outside the image"},
		{"a slot far past the end", func([]byte) uint16 { return 0xFFF0 }, "is outside the image"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := compileIn(writeFiles(t, map[string]string{
				"top.spin":  "OBJ\n  a : \"leaf\"\nPUB main\n  a.go\n",
				"leaf.spin": "PUB go\n",
			}), "top.spin", Config{})
			if err != nil {
				t.Fatal(err)
			}
			program := res.Top.File.Program
			slot := 4 * int(program[2])
			binary.LittleEndian.PutUint16(program[slot:], tc.place(program))
			if _, err := res.Layout(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Layout = %v, want an error that says %q", err, tc.want)
			}
		})
	}
}

// A program that opens 2048 files, the most OpenSpin opens: three objects each
// declare twenty others, each of which declares thirty-two leaves, every file
// named in more than one place. Its 1984 instances are four images, since the
// files of a level compile to one object. One open more is "Too many files!",
// and a failed compile has no layout.
func TestLayoutOfAProgramOf2048Files(t *testing.T) {
	files := func(extraLeaf bool) map[string]string {
		m := map[string]string{}
		var leaves, subs, mids strings.Builder
		for i := 1; i <= 32; i++ {
			m[fmt.Sprintf("leaf%02d.spin", i)] = "PUB go\n"
			fmt.Fprintf(&leaves, "  l%d : \"leaf%02d\"\n", i, i)
		}
		for i := 1; i <= 20; i++ {
			m[fmt.Sprintf("sub%02d.spin", i)] = "OBJ\n" + leaves.String() + "PUB go\n"
			fmt.Fprintf(&subs, "  s%d : \"sub%02d\"\n", i, i)
		}
		top := "OBJ\n"
		for i := 1; i <= 3; i++ {
			m[fmt.Sprintf("mid%d.spin", i)] = "OBJ\n" + subs.String() + "PUB go\n"
			fmt.Fprintf(&mids, "  m%d : \"mid%d\"\n", i, i)
		}
		top += mids.String()
		if extraLeaf {
			top += "  x : \"leaf01\"\n"
		}
		m["top.spin"] = top + "PUB main\n"
		return m
	}
	res, err := compileIn(writeFiles(t, files(false)), "top.spin", Config{ReloadParents: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Opened) != source.MaxOpens {
		t.Fatalf("%d files opened, want %d", len(res.Opened), source.MaxOpens)
	}
	l, err := res.Layout()
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Instances) != 1+3+3*20+3*20*32 || len(l.Images) != 4 {
		t.Errorf("%d instances in %d images, want 1984 in 4", len(l.Instances), len(l.Images))
	}
	leaf := l.Images[3]
	if len(leaf.Users) != 1920 || len(leaf.Sources) != 32 {
		t.Errorf("leaf image: %d users from %d files", len(leaf.Users), len(leaf.Sources))
	}
	if l.Declarations != 3+3*20+20*32 {
		t.Errorf("%d declarations", l.Declarations)
	}

	res, err = compileIn(writeFiles(t, files(true)), "top.spin", Config{ReloadParents: true})
	if !errors.Is(err, source.ErrTooManyFiles) {
		t.Fatalf("one open more: %v", err)
	}
	if res.Top != nil {
		t.Error("a failed compile has a top object")
	}
	if _, err := res.Layout(); err == nil {
		t.Error("a failed compile has a layout")
	}
}
