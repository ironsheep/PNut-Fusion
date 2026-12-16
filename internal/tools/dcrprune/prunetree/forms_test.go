package prunetree

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli"
	"github.com/ironsheep/PNut-Fusion/internal/dce"
	p1compile "github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	p1objfile "github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	p2objfile "github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
)

// p2Child compiles a P2 object whose CON block is con under a parent, and
// returns the interface the parent sees of it.
func p2Child(t *testing.T, con string) []p2objfile.Entry {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"top.spin2": "{Spin2_v51}\nOBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
		"c.spin2":   "{Spin2_v51}\nCON\n" + con + "\nPUB go()\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := &compile.Analysis{Graph: &dce.Graph{}}
	var out bytes.Buffer
	args := []string{"-q", "-o", filepath.Join(t.TempDir(), "image"), "top.spin2"}
	if code := cli.Run(args, cli.Env{Stdout: &out, Stderr: &out, Version: "test", WorkDir: dir, Clock: time.Now, Analysis: a}); code != 0 {
		t.Fatalf("compile of CON %q: %s", con, out.String())
	}
	return a.Instances[0].Interface
}

// p1Child is the same for P1.
func p1Child(t *testing.T, con string) p1objfile.Interface {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"top.spin": "OBJ\n  c : \"c\"\nPUB main\n  c.go\n",
		"c.spin":   "CON\n" + con + "\nPUB go\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := &p1compile.Analysis{Graph: &dce.Graph{}}
	var out bytes.Buffer
	args := []string{"-q", "-o", filepath.Join(t.TempDir(), "image"), "top.spin"}
	if code := cli.Run(args, cli.Env{Stdout: &out, Stderr: &out, Version: "test", WorkDir: dir, Clock: time.Now, AnalysisP1: a}); code != 0 {
		t.Fatalf("compile of CON %q: %s", con, out.String())
	}
	return a.Instances[0].Interface
}

// floatSample is float bits to write: special values, then random finite ones
// of both signs.
func floatSample(n int, seed uint64) []uint32 {
	special := []uint32{
		0, 0x3F800000, 0x40490FD0, 0x3DCCCCCD, 0x7F7FFFFF, 0x00800000, 0x00000001, 0x007FFFFF,
		0x4B800000, 0xC0200000, 0xBF800000, 0x42F6E979, 0x2EDBE6FF,
	}
	r := rand.New(rand.NewPCG(seed, seed+1))
	out := append([]uint32(nil), special...)
	for len(out) < n {
		out = append(out, uint32(r.IntN(254)+1)<<23|r.Uint32N(1<<23)|uint32(r.IntN(2))<<31)
	}
	return out
}

// TestP2FloatsReadBackExactBits: the text a P2 float constant is written as is
// read by the compiler as the same 32 bits and as a float; a value no decimal
// literal reaches is an expression that does.
func TestP2FloatsReadBackExactBits(t *testing.T) {
	values := floatSample(600, 1)
	var con []string
	expressions := 0
	for i, v := range values {
		cs := p2Constants([]p2objfile.Entry{{Kind: p2objfile.ConFloat, Name: "F", Value: v}})
		lines, err := cs[0].Source(fmt.Sprintf("X%d", i), nil)
		if err != nil {
			t.Fatalf("float %#08x: %v", v, err)
		}
		if strings.Contains(lines[0], "FLOAT") {
			expressions++
		}
		con = append(con, lines...)
	}
	if expressions == 0 {
		t.Error("no float needed an expression: the test does not reach that form")
	}
	got := make(map[string]p2objfile.Entry)
	for _, e := range p2Child(t, strings.Join(con, "\n")) {
		got[e.Name] = e
	}
	for i, v := range values {
		if e := got[fmt.Sprintf("X%d", i)]; e.Kind != p2objfile.ConFloat || e.Value != v {
			t.Fatalf("float %#08x is written as %q and reads back as kind %v, %#08x", v, con[i], e.Kind, e.Value)
		}
	}
}

// TestP2FloatsRefuseWhatHasNoSourceForm: a value that is no number is an error
// naming its bits.
func TestP2FloatsRefuseWhatHasNoSourceForm(t *testing.T) {
	for _, v := range []uint32{0x7F800000, 0xFF800000, 0x7FC00000, 0x80000000} {
		cs := p2Constants([]p2objfile.Entry{{Kind: p2objfile.ConFloat, Name: "F", Value: v}})
		if lines, err := cs[0].Source("X", nil); err == nil || !strings.Contains(err.Error(), "$") {
			t.Errorf("float %#08x: %q, %v, want an error naming its bits", v, lines, err)
		}
	}
}

// TestP2IntegersReadBackExactBits: an integer constant is written as text the
// compiler reads as the same 32 bits.
func TestP2IntegersReadBackExactBits(t *testing.T) {
	values := []uint32{0, 1, 41, 1<<31 - 1, 1 << 31, 0xFFFFFFFB, 0xFFFFFFFF}
	var con []string
	for i, v := range values {
		cs := p2Constants([]p2objfile.Entry{{Kind: p2objfile.ConInt, Name: "N", Value: v}})
		lines, _ := cs[0].Source(fmt.Sprintf("X%d", i), nil)
		con = append(con, lines...)
	}
	got := make(map[string]p2objfile.Entry)
	for _, e := range p2Child(t, strings.Join(con, "\n")) {
		got[e.Name] = e
	}
	for i, v := range values {
		if e := got[fmt.Sprintf("X%d", i)]; e.Kind != p2objfile.ConInt || e.Value != v {
			t.Errorf("%#08x is written as %q and reads back as kind %v, %#08x", v, con[i], e.Kind, e.Value)
		}
	}
}

// TestP2StructsReadBackTheSameRecord: the STRUCT lines a structure is written
// as define a structure with the same record, byte for byte: sizes, offsets,
// arrays, nested structures and bitfields.
func TestP2StructsReadBackTheSameRecord(t *testing.T) {
	original := p2Child(t, "  STRUCT point(long x, long y)\n"+
		"  STRUCT shape(point corner, byte tag[3], word w.lo[3..0].mid[7].hi[15..8], point pts[2])\n"+
		"  STRUCT flag(byte)\n"+
		"  STRUCT bits(long b.one[0].run[9..4])")
	structs := 0
	for _, e := range original {
		if e.Kind != p2objfile.ConStruct {
			continue
		}
		structs++
		cs := p2Constants([]p2objfile.Entry{e})
		if len(cs) != 1 {
			t.Fatalf("%s: %d constants written of its one interface entry", e.Name, len(cs))
		}
		taken := map[string]bool{}
		fresh := func(h string) string {
			n := strings.ToUpper(h)
			for i := 2; taken[n]; i++ {
				n = fmt.Sprintf("%s_%d", strings.ToUpper(h), i)
			}
			taken[n] = true
			return n
		}
		lines, err := cs[0].Source("REWRITTEN", fresh)
		if err != nil {
			t.Fatalf("%s: %v", e.Name, err)
		}
		var got []byte
		for _, again := range p2Child(t, strings.Join(lines, "\n")) {
			if again.Name == "REWRITTEN" && again.Kind == p2objfile.ConStruct {
				got = again.Record
			}
		}
		if string(got) != string(e.Record) {
			t.Errorf("%s written as\n%s\nreads back as\n% x\nwant\n% x", e.Name, strings.Join(lines, "\n"), got, e.Record)
		}
	}
	if structs != 4 {
		t.Fatalf("%d structures, want 4", structs)
	}
}

// TestP1ConstantsReadBackExactBits: P1 integers and floats are written as text
// the compiler reads as the same 32 bits and the same type, a float that no
// literal reaches as an expression.
func TestP1ConstantsReadBackExactBits(t *testing.T) {
	floats := floatSample(600, 3)
	ints := []int32{0, 1, 41, 1<<31 - 1, -1, -7, -1 << 31}
	var con []string
	expressions := 0
	for i, v := range floats {
		cs := p1Constants(p1objfile.Interface{{Kind: p1objfile.ConFloat, Name: "F", Value: int32(v)}})
		lines, err := cs[0].Source(fmt.Sprintf("F%d", i), nil)
		if err != nil {
			t.Fatalf("float %#08x: %v", v, err)
		}
		if strings.Contains(lines[0], "FLOAT") {
			expressions++
		}
		con = append(con, lines...)
	}
	for i, v := range ints {
		cs := p1Constants(p1objfile.Interface{{Kind: p1objfile.Con, Name: "N", Value: v}})
		lines, _ := cs[0].Source(fmt.Sprintf("N%d", i), nil)
		con = append(con, lines...)
	}
	if expressions == 0 {
		t.Error("no float needed an expression: the test does not reach that form")
	}
	got := make(map[string]p1objfile.Entry)
	for _, e := range p1Child(t, strings.Join(con, "\n")) {
		got[e.Name] = e
	}
	for i, v := range floats {
		if e := got[fmt.Sprintf("F%d", i)]; e.Kind != p1objfile.ConFloat || uint32(e.Value) != v {
			t.Fatalf("float %#08x is written as %q and reads back as kind %v, %#08x", v, con[i], e.Kind, uint32(e.Value))
		}
	}
	for i, v := range ints {
		if e := got[fmt.Sprintf("N%d", i)]; e.Kind != p1objfile.Con || e.Value != v {
			t.Errorf("%d reads back as kind %v, %d", v, e.Kind, e.Value)
		}
	}
}
