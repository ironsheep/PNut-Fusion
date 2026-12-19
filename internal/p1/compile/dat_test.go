package compile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// tables is the size of the tables before the DAT bytes of a source with one
// method: the object's first long and the method's entry.
const tables = 8

// assemble compiles src, written with "\n" line ends, as far as its DAT
// blocks, with the FILE data files.
func assemble(t *testing.T, src string, files map[string][]byte) *compiled {
	t.Helper()
	f := lexText(src)
	if f.Err != nil {
		t.Fatalf("lexical error %s", report(f, f.Err))
	}
	return compileThroughDat(f, 4+4*methods(f), defaultLimit, func(name string) ([]byte, bool) {
		b, ok := files[name]
		return b, ok
	})
}

// A FILE line whose file the loader did not read is an internal error of the
// DAT block.
func TestFileTheLoaderDidNotRead(t *testing.T) {
	c := assemble(t, "PUB main\nDAT\n        file    \"x.bin\"\n", nil)
	if c.err == nil || c.err.Msg != errtext.DatFileNotFound || c.stage != "dat" {
		t.Errorf("stage %q, error %v; want an %q in dat", c.stage, c.err, errtext.DatFileNotFound)
	}
}

// mustAssemble is assemble, failing on an error.
func mustAssemble(t *testing.T, src string, files map[string][]byte) *compiled {
	t.Helper()
	c := assemble(t, src, files)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(c.f, c.err))
	}
	return c
}

// longs returns b as little-endian longs.
func longs(b []byte) []uint32 {
	out := make([]uint32, len(b)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(b[4*i:])
	}
	return out
}

// symbol returns the symbol name of c's table.
func symbol(t *testing.T, c *compiled, name string) symbols.Entry {
	t.Helper()
	e, ok := c.o.Symbols.Find(name)
	if !ok {
		t.Fatalf("no symbol %q", name)
	}
	return e
}

// Each form of DAT data, with the bytes it writes: values cut to their size,
// alignment to the line's size, a larger size for an item and those after
// it, counts, the characters of a string, a float long, a label's long
// address in the cog and its offset in the object, "$", a register, and a
// file's bytes, unaligned.
func TestDataForms(t *testing.T) {
	src := `PUB main
DAT
        byte    1, 2, 300
        word    $1234
        long    -1
        byte    "ab", 0
        byte    word $102, long 7
        byte    9[3], 8[0], 7[-1]
        long    1.5
        word    lab, @lab
lab     long    $AABBCCDD
        long    $
        file    "x.bin"
        long    par
`
	c := mustAssemble(t, src, map[string][]byte{"x.bin": {0xE1, 0xE2, 0xE3}})
	want := []byte{
		0x01, 0x02, 0x2C, // byte 1, 2, 300: 300 is cut to $2C
		0x00, 0x34, 0x12, // word $1234 after a zero to a word
		0x00, 0x00, 0xFF, 0xFF, 0xFF, 0xFF, // long -1 after two zeros to a long
		0x61, 0x62, 0x00, // byte "ab", 0
		0x02, 0x01, 0x07, 0x00, 0x00, 0x00, // word $102, then long 7, in a byte line
		0x09, 0x09, 0x09, // 9[3]; a count of 0 or less writes nothing
		0x00, 0x00, 0xC0, 0x3F, // long 1.5
		0x08, 0x00, 0x28, 0x00, // lab, the long 8 of the cog; @lab, at $28 in the object
		0xDD, 0xCC, 0xBB, 0xAA, // lab
		0x09, 0x00, 0x00, 0x00, // $, the long 9 of the cog
		0xE1, 0xE2, 0xE3, // the file, unaligned
		0x00, 0xF0, 0x01, 0x00, 0x00, // par, $1F0, after a zero to a long
	}
	if got := c.dat(tables); !bytes.Equal(got, want) {
		t.Errorf("DAT bytes\n got % X\nwant % X", got, want)
	}
	if e := symbol(t, c, "LAB"); e.Type != symbols.DatLong || e.Value != 0x28 || e.Value2 != 0x20 {
		t.Errorf("LAB = %+v, want a long at $28 in the object and $20 in the cog", e)
	}
}

// A comma that ends the text ends the list: the items before it are written and
// no error is found, as OpenSpin reads the end of the text after the comma as
// the end of the list.
func TestDataCommaAtTheEndOfTheText(t *testing.T) {
	c := mustAssemble(t, "PUB main\nDAT\n        byte    1, 2,", nil)
	if got, want := c.dat(tables), []byte{1, 2}; !bytes.Equal(got, want) {
		t.Errorf("DAT bytes % X, want % X", got, want)
	}
}

// Each class of PASM instruction assembles to its long: two operands, with
// an immediate source, a condition and an effect; the hub operations, with
// and without a default write; CALL and RET; JMP to a constant and to a
// register; AND, which is also an operator; an instruction of Spin and PASM;
// NOP; a memory instruction; and NR.
func TestInstructionClasses(t *testing.T) {
	src := `PUB main
DAT
                org     0
                mov     a, #5
  if_c_and_z    add     a, b wc
                cogid   a
                lockclr a
                call    #subr
                jmp     #subr
                jmp     a
                and     a, b
                waitpeq a, b
                nop
                rdlong  a, b
subr            neg     a, b nr
subr_ret        ret
a               long    0
b               long    0
`
	c := mustAssemble(t, src, nil)
	want := []uint32{
		0xA0FC1A05, // mov a, #5
		0x81A01A0E, // if_c_and_z add a, b wc
		0x0CFC1A01, // cogid a: HUBOP #1, written
		0x0C7C1A07, // lockclr a: HUBOP #7
		0x5CFC180B, // call #subr: JMPRET subr_ret, #subr
		0x5C7C000B, // jmp #subr
		0x5C3C000D, // jmp a
		0x60BC1A0E, // and a, b
		0xF03C1A0E, // waitpeq a, b
		0x00000000, // nop
		0x08BC1A0E, // rdlong a, b
		0xA43C1A0E, // neg a, b nr
		0x5C7C0000, // ret: JMP #0
		0, 0,
	}
	if got := longs(c.dat(tables)); fmt.Sprintf("%08X", got) != fmt.Sprintf("%08X", want) {
		t.Errorf("longs\n got %08X\nwant %08X", got, want)
	}
}

// Ledger entry 42, kept byte for byte: a RES reserves cog longs and writes
// nothing, so the long after it is the next long of the image, while its cog
// address counts the reserved longs (DAT-PASM/res_dat, top.spin against
// ctl_long.spin, which writes the two longs as data).
func TestEntry42DataAfterRes(t *testing.T) {
	dir := filepath.Join(corpus, "DAT-PASM-tests", "res_dat")
	for _, tc := range []struct {
		top    string
		golden string
		bytes  []byte
		b      symbols.Type
		cOff   int32
	}{
		{"top.spin", "top.v.binary.GOLD", []byte{0x11, 0x11, 0x11, 0x11, 0x22, 0x22, 0x22, 0x22}, symbols.DatLongRes, tables + 4},
		{"ctl_long.spin", "ctl_long.v.binary.GOLD", []byte{0x11, 0x11, 0x11, 0x11, 0, 0, 0, 0, 0, 0, 0, 0, 0x22, 0x22, 0x22, 0x22}, symbols.DatLong, tables + 12},
	} {
		t.Run(tc.top, func(t *testing.T) {
			f := lexSource(t, filepath.Join(dir, tc.top))
			c := compileThroughDat(f, tables, defaultLimit, nil)
			if c.err != nil {
				t.Fatalf("%s error: %s", c.stage, report(f, c.err))
			}
			if got := c.dat(tables); !bytes.Equal(got, tc.bytes) {
				t.Errorf("DAT bytes % X, want % X", got, tc.bytes)
			}
			golden, err := os.ReadFile(filepath.Join(dir, tc.golden))
			if err != nil {
				t.Fatal(err)
			}
			if got := golden[goldenObject+tables : goldenObject+tables+len(tc.bytes)]; !bytes.Equal(got, tc.bytes) {
				t.Errorf("golden DAT bytes % X, want % X", got, tc.bytes)
			}
			if b := symbol(t, c, "B"); b.Type != tc.b || b.Value != tables+4 || b.Value2 != 4 {
				t.Errorf("B = %+v", b)
			}
			// C is the fourth long of the cog either way.
			if e := symbol(t, c, "C"); e.Type != symbols.DatLong || e.Value != tc.cOff || e.Value2 != 0x0C {
				t.Errorf("C = %+v, want the long at %d in the object and $0C in the cog", e, tc.cOff)
			}
		})
	}
	// In DAT-PASM/dat_directives the RES lines and the label after the ORG
	// that follows them share one offset in the image.
	f := lexSource(t, filepath.Join(corpus, "DAT-PASM-tests", "dat_directives", "top.spin"))
	c := compileThroughDat(f, tables, defaultLimit, nil)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	for _, name := range []string{"B", "C", "D", "E"} {
		if e := symbol(t, c, name); e.Value != 0x2C {
			t.Errorf("%s at $%X in the object, want $2C", name, e.Value)
		}
	}
}

// Ledger entry 45, kept byte for byte: INA as the destination of TEST is
// assembled as written, with no message (DAT-PASM/ina_dest), while a
// destination above $1FF is refused with the golden's message
// (ina_dest/ctl_range.spin).
func TestEntry45InaDestination(t *testing.T) {
	dir := filepath.Join(corpus, "DAT-PASM-tests", "ina_dest")
	f := lexSource(t, filepath.Join(dir, "top.spin"))
	c := compileThroughDat(f, tables, defaultLimit, nil)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	if got := longs(c.dat(tables)); len(got) != 2 || got[0] != 0x627FE401 {
		t.Errorf("test ina, #1 wz = %08X, want 627FE401 first", got)
	}

	f = lexSource(t, filepath.Join(dir, "ctl_range.spin"))
	c = compileThroughDat(f, tables, defaultLimit, nil)
	want, err := os.ReadFile(filepath.Join(dir, "ctl_range.errout.GOLD"))
	if err != nil {
		t.Fatal(err)
	}
	if c.err == nil || c.stage != "dat" {
		t.Fatalf("no DAT error; golden:\n%s", want)
	}
	if got := report(f, c.err); got != string(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// FIT passes with the cog address exactly at its limit, given or $1F0, and
// fails one long past it with OpenSpin's message, at column 1 of the FIT's
// line, whose end of line is the element read last. RES may reach $1F0 and
// not pass it. A negative ORG is refused as an origin past $1F0. RES and FIT
// compare unsigned: a negative RES count that leaves the cog address in range
// moves it back, one that takes it below 0 is refused, and a negative FIT
// limit is one nothing exceeds (ledger entry 22).
func TestFitAtLimit(t *testing.T) {
	for _, tc := range []struct {
		body string
		msg  errtext.Error
		line int
	}{
		{"        long 0[$1F0]\n        fit\n", "", 0},
		{"        long 0[$10]\n        fit $10\n", "", 0},
		{"        res $1F0\n        fit\n", "", 0},
		{"        long 0[$11]\n        fit $10\n", errtext.OriginExceedsFit, 5},
		{"        long 0[$1F1]\n        fit\n", errtext.OriginExceedsFit, 5},
		{"        res $1F1\n", errtext.OriginTooBig, 4},
		{"        org -1\n", errtext.OriginTooBig, 4},
		{"        res -1\n", errtext.OriginTooBig, 4},
		{"        long 0, 0\n        res -2\n", "", 0},
		{"        long 0, 0\n        res -3\n", errtext.OriginTooBig, 5},
		{"        fit -1\n", "", 0},
		{"        long 0[$1F1]\n        fit -1\n", "", 0},
		{"        res 0\n        fit 0\n", "", 0},
	} {
		c := assemble(t, "PUB main\nDAT\n        org 0\n"+tc.body, nil)
		switch {
		case tc.msg == "" && c.err != nil:
			t.Errorf("%q: %s", tc.body, report(c.f, c.err))
		case tc.msg != "" && c.err == nil:
			t.Errorf("%q: no error, want %q", tc.body, tc.msg)
		case tc.msg != "":
			if c.err.Msg != tc.msg || c.err.Pos != (token.Pos{Line: tc.line, Col: 1}) || c.f.Src[c.err.Start] != '\r' {
				t.Errorf("%q: %s, want %q at the end of line %d", tc.body, report(c.f, c.err), tc.msg, tc.line)
			}
		}
	}
}

// A local label of 28 characters, and one of 29, the longest a local label may
// have, is defined in its scope, at its own long, and found by a jump to it
// (ledger entry 20). One of 30 characters is a name too long, whether it
// defines a label or is jumped to.
func TestLongLocalLabel(t *testing.T) {
	for _, n := range []int{28, 29} {
		name := strings.Repeat("L", n)
		c := mustAssemble(t, "PUB main\nDAT\n        org 0\nglob    nop\n:"+name+"  nop\n        jmp #:"+name+"\n", nil)
		if got := longs(c.dat(tables)); fmt.Sprintf("%08X", got) != "[00000000 00000000 5C7C0001]" {
			t.Errorf("%d characters: longs %08X", n, got)
		}
		e := symbol(t, c, symbols.LocalLabel(name, 1))
		if e.Type != symbols.DatLong || e.Value2 != 4 {
			t.Errorf("%d characters: label %+v", n, e)
		}
	}
	name := strings.Repeat("L", 30)
	for _, tc := range []struct{ what, line string }{
		{"defined", "glob    nop\n:" + name + "  nop\n"},
		{"jumped to", "glob    nop\n        jmp #:" + name + "\n"},
	} {
		c := assemble(t, "PUB main\nDAT\n        org 0\n"+tc.line, nil)
		if c.err == nil || c.err.Msg != errtext.SymbolTooLong {
			t.Errorf("a local label of 30 characters, %s: %v, want %q", tc.what, c.err, errtext.SymbolTooLong)
		}
	}
}

// A destination above $1FF is refused with its message, blaming the
// operand; so is a source, and a hub operation's destination. A negative one
// is outside the range as well (ledger entry 21); a forward reference, unknown
// on the first pass, is not.
func TestRegisterRange(t *testing.T) {
	for _, tc := range []struct {
		line string
		msg  errtext.Error
		item string
	}{
		{"mov $200, #1", errtext.DestinationTooBig, "$200"},
		{"mov 1, #$1FF + 1", errtext.SourceTooBig, "$1FF + 1"},
		{"cogid $3FF", errtext.DestinationTooBig, "$3FF"},
		{"jmp #512", errtext.SourceTooBig, "512"},
		{"mov $1FF, #$1FF", "", ""},
		{"mov 2, #-1", errtext.SourceTooBig, "-1"},
		{"mov 2, #-2", errtext.SourceTooBig, "-2"},
		{"mov -1, #1", errtext.DestinationTooBig, "-1"},
		{"mov 0, #0", "", ""},
	} {
		c := assemble(t, "PUB main\nDAT\n        "+tc.line+"\n", nil)
		switch {
		case tc.msg == "" && c.err != nil:
			t.Errorf("%s: %s", tc.line, report(c.f, c.err))
		case tc.msg == "":
		case c.err == nil:
			t.Errorf("%s: no error, want %q", tc.line, tc.msg)
		case c.err.Msg != tc.msg || string(c.f.Src[c.err.Start:c.err.End]) != tc.item:
			t.Errorf("%s: %s, want %q blaming %q", tc.line, report(c.f, c.err), tc.msg, tc.item)
		}
	}
	mustAssemble(t, "PUB main\nDAT\n        mov later, #later\nlater   long    0\n", nil)
}

// A label alone on its line takes its type from the line before, and is not
// aligned; the first of a pass is a byte. A FILE line's label is a byte's,
// unaligned; a RES line's is a long that is reserved (DAT-PASM/label_size_carry).
func TestLabelTypes(t *testing.T) {
	src := `PUB main
DAT
first
        byte    1
lab_b
        word    2
lab_w
        long    3
lab_l
        byte    4
f       file    "x.bin"
r       res     1
after
`
	c := mustAssemble(t, src, map[string][]byte{"x.bin": {5}})
	for _, tc := range []struct {
		name  string
		typ   symbols.Type
		value int32
	}{
		{"FIRST", symbols.DatByte, tables},
		{"LAB_B", symbols.DatByte, tables + 1},
		{"LAB_W", symbols.DatWord, tables + 4},
		{"LAB_L", symbols.DatLong, tables + 8},
		{"F", symbols.DatByte, tables + 9},
		{"R", symbols.DatLongRes, tables + 12},
		{"AFTER", symbols.DatLong, tables + 12},
	} {
		if e := symbol(t, c, tc.name); e.Type != tc.typ || e.Value != tc.value {
			t.Errorf("%s = %+v, want type %d at %d", tc.name, e, tc.typ, tc.value)
		}
	}
}

// The line table holds, for each line that wrote bytes, where they are, how
// many, and the cog address of the first, the alignment included; a label
// alone, a RES and an ORG write none. In ORGX mode a line has no cog
// address. The lines of every DAT block are entered, each once, from the
// last pass, and a record the table held past the DAT's start is dropped.
func TestLineTable(t *testing.T) {
	src := `PUB main
DAT
        byte    1
lab
        long    2
        res     2
        word    3
        orgx
        long    4
        org     5
        long    5

PUB two
DAT
        file    "x.bin"
`
	f := lexText(src)
	lines := &linetable.Table{}
	o := &Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, lines), Doc: 7,
		Files: func(string) ([]byte, bool) { return []byte{1, 2, 3}, true }}
	const start = 12 // two methods
	if err := o.Image.Reserve(start); err != nil {
		t.Fatal(err)
	}
	lines.Begin(7, 1, start)
	lines.End(start+4, linetable.NoCog)
	if err := o.CompileDat(); err != nil {
		t.Fatal(report(f, err))
	}
	rec := func(line, off, size, cog int) linetable.Record {
		return linetable.Record{Kind: linetable.Source, File: 7, Line: line, Offset: off, Size: size, Cog: cog}
	}
	want := []linetable.Record{
		rec(3, 12, 1, 0),               // byte 1
		rec(5, 13, 7, 1),               // long 2, after three zeros
		rec(7, 20, 2, 16),              // word 3, after the two reserved longs
		rec(8, 22, 2, 18),              // orgx's two zeros, before ORGX mode
		rec(9, 24, 4, linetable.NoCog), // long 4 in ORGX mode
		rec(11, 28, 4, 20),             // long 5 after org 5
		rec(15, 32, 3, 24),             // the file, in the second DAT block
	}
	if got := lines.Records(); !slices.Equal(got, want) {
		t.Errorf("records\n got %+v\nwant %+v", got, want)
	}
	exists := func(file, line int) bool { return file == 7 && line >= 1 && line <= 16 }
	img := o.Image.Bytes()
	recs := lines.Records()
	for i := range recs {
		recs[i].Offset -= start
	}
	if err := linetable.Check(recs, img[start:], img, start, exists, nil); err != nil {
		t.Errorf("Check: %v", err)
	}
}

// An image with no line table assembles the same bytes.
func TestNoLineTable(t *testing.T) {
	f := lexText("PUB main\nDAT\n        long 1\n")
	o := &Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, nil)}
	if err := o.Image.Reserve(tables); err != nil {
		t.Fatal(err)
	}
	if err := o.CompileDat(); err != nil {
		t.Fatal(report(f, err))
	}
	if got := o.Image.Bytes()[tables:]; !bytes.Equal(got, []byte{1, 0, 0, 0}) {
		t.Errorf("% X", got)
	}
}

// The scope counter has two base-32 digits, one to a byte: the label that
// would open scope 32^2 is the error: the 1,024th label that is not local.
func TestScopeLimit(t *testing.T) {
	if got, ok := nextScope(0x1F); !ok || got != 0x100 {
		t.Errorf("after $1F: $%X, %v; want $100", got, ok)
	}
	if got, ok := nextScope(0x1F1F); ok {
		t.Errorf("after $1F1F: $%X, %v; want the error", got, ok)
	}
	scope, n := uint32(0), 0
	for {
		next, ok := nextScope(scope)
		if !ok {
			break
		}
		scope = next
		n++
	}
	if n != 1<<10-1 || scope != 0x1F1F {
		t.Errorf("%d scopes opened, last $%X; want %d and $1F1F", n, scope, 1<<10-1)
	}
}

// A DAT of 1,023 labels that are not local assembles, and a 1,024th is the
// error that names the limit.
func TestDatLabelLimit(t *testing.T) {
	labels := func(n int) string {
		var b strings.Builder
		b.WriteString("PUB main\nDAT\n")
		for i := range n {
			fmt.Fprintf(&b, "l%d long 0\n", i)
		}
		return b.String()
	}
	mustAssemble(t, labels(1023), nil)
	c := assemble(t, labels(1024), nil)
	if c.err == nil || c.err.Msg != errtext.TooManyDatSymbols {
		t.Errorf("1,024 labels: %v, want %q", c.err, errtext.TooManyDatSymbols)
	}
}

// The assembler keeps no state outside the object it assembles: objects
// assembled at once give the bytes each gives alone.
func TestObjectsAssembleApart(t *testing.T) {
	srcs := []string{
		"PUB main\nDAT\n        org 0\na       mov a, #1\n:x      jmp #:x\n",
		"PUB main\nDAT\n        org 4\nb       long 1, 2\n:x      jmp #:x\nc       res 3\n        long $\n",
	}
	alone := make([][]byte, len(srcs))
	for i, s := range srcs {
		alone[i] = mustAssemble(t, s, nil).dat(tables)
	}
	var wg sync.WaitGroup
	got := make([][]byte, 8*len(srcs))
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f := lexText(srcs[i%len(srcs)])
			c := compileThroughDat(f, tables, defaultLimit, nil)
			if c.err == nil {
				got[i] = c.dat(tables)
			}
		}()
	}
	wg.Wait()
	for i, b := range got {
		if !bytes.Equal(b, alone[i%len(srcs)]) {
			t.Errorf("object %d: % X, want % X", i, b, alone[i%len(srcs)])
		}
	}
}

// The names of the FILE lines, each once, in their order, read with the
// constants that stand for characters; the 33rd name is the error.
func TestDatFileNames(t *testing.T) {
	f := lexText("PUB main\nDAT\n  file \"a.bin\"\n  file \"a\", \".\", B, \"in2\"\nDAT\n  file \"a.bin\"\n  file \"c.bin\"\n")
	syms := symbols.NewTable()
	syms.Add("B", symbols.Con, 'b', 0)
	names, err := DatFileNames(f, syms)
	if err != nil {
		t.Fatal(report(f, err))
	}
	var got []string
	for _, n := range names {
		got = append(got, n.Name+" at "+string(f.Src[n.At.Start:n.At.End]))
	}
	if want := []string{`a.bin at "a.bin"`, `a.bin2 at "a", ".", B, "in2"`, `c.bin at "c.bin"`}; !slices.Equal(got, want) {
		t.Errorf("names %q, want %q", got, want)
	}
	var src strings.Builder
	src.WriteString("PUB main\nDAT\n")
	for i := range 33 {
		fmt.Fprintf(&src, "  file \"f%d.bin\"\n", i)
	}
	f = lexText(src.String())
	if _, err := DatFileNames(f, symbols.NewTable()); err == nil || err.Msg != errtext.TooManyDatFiles || string(f.Src[err.Start:err.End]) != `"f32.bin"` {
		t.Errorf("33 names: %v", err)
	}
}

// A name's character is a whole constant from space to tilde: DEL, a control
// character, a negative value and a value whose low byte alone is printable
// are each refused, blaming that character.
func TestDatFileNameCharacters(t *testing.T) {
	for _, tc := range []struct {
		char string
		ok   bool
	}{
		{"$20", true},
		{"$7E", true},
		{"$1F", false},
		{"$7F", false},
		{"$80", false},
		{"$141", false},
		{"$FFFFFFC1", false},
	} {
		t.Run(tc.char, func(t *testing.T) {
			f := lexText("PUB main\nDAT\n  file \"a\", " + tc.char + "\n")
			_, err := DatFileNames(f, symbols.NewTable())
			switch {
			case tc.ok && err != nil:
				t.Fatal(report(f, err))
			case !tc.ok && (err == nil || err.Msg != errtext.BadFilenameChar):
				t.Fatalf("error %v, want %q", err, errtext.BadFilenameChar)
			case !tc.ok && string(f.Src[err.Start:err.End]) != tc.char:
				t.Errorf("blames %q, want %q", f.Src[err.Start:err.End], tc.char)
			}
		})
	}
}
