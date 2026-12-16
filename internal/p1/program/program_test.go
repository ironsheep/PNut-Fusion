package program

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// corpus is the P1 corpus.
const corpus = "../../../testdata/p1"

// compileIn compiles the program whose top file is top, in the folder dir,
// with the settings cfg gives besides those two, and DefaultEepromSize when
// it gives no EEPROM size.
func compileIn(dir, top string, cfg Config) (*Result, error) {
	cfg.Top, cfg.Files = top, source.Tree{Root: dir}
	if cfg.EepromSize == 0 {
		cfg.EepromSize = DefaultEepromSize
	}
	return Compile(cfg)
}

// An error is placed by the file its line came from and the line's number
// there (ledger entry 39, D9): in an #include, at any depth, the included
// file's name and line; in the object's own file after an #include, its own
// line; at the end of the text, the end of the object's own file, though the
// last text read was an #include's; in a child object's #include, the
// child's included file. The place is the same with and without line tables.
func TestErrorsArePlacedInTheirOwnFile(t *testing.T) {
	const pub = "PUB main\n  return 0\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"in an include", map[string]string{
			"top.spin": "' top\n#include \"inc.spin\"\n" + pub,
			"inc.spin": "CON\n  v = 1\n  w = nothere\n",
		}, "inc.spin(3:7) : error : Undefined symbol\nLine:\n  w = nothere\nOffending Item: nothere\n"},
		{"in an include of an include", map[string]string{
			"top.spin": "' top\n#include \"a.spin\"\n" + pub,
			"a.spin":   "CON\n  v = 1\n#include \"b.spin\"\n",
			"b.spin":   "' b\n  w = nothere\n",
		}, "b.spin(2:7) : error : Undefined symbol\nLine:\n  w = nothere\nOffending Item: nothere\n"},
		{"after an include", map[string]string{
			"top.spin": "' top\n#include \"inc.spin\"\nCON\n  w = nothere\n" + pub,
			"inc.spin": "' one\n' two\n' three\n",
		}, "top.spin(4:7) : error : Undefined symbol\nLine:\n  w = nothere\nOffending Item: nothere\n"},
		{"at the end, after an include", map[string]string{
			"top.spin": "' top\n#include \"inc.spin\"\n",
			"inc.spin": "CON\n  v = 1\n",
		}, "top.spin(3:1) : error : No PUB routines found\nLine:\nEnd Of File\nOffending Item: N/A\n"},
		{"in a child's include", map[string]string{
			"top.spin":   "OBJ\n  c : \"child\"\n" + pub,
			"child.spin": "' child\n#include \"inc.spin\"\n" + pub,
			"inc.spin":   "CON\n  w = nothere\n",
		}, "inc.spin(2:7) : error : Undefined symbol\nLine:\n  w = nothere\nOffending Item: nothere\n"},
	} {
		for _, lines := range []bool{false, true} {
			_, err := compileIn(writeFiles(t, tc.files), "top.spin", Config{Preprocess: preproc.OpenSpin(false), Lines: lines})
			if err == nil || err.Error() != tc.want {
				t.Errorf("%s, line tables %v: error\n%v\nwant\n%s", tc.name, lines, err, tc.want)
			}
		}
	}
}

// A FILE line's open counts toward the run's limit of opens like any other.
// The opens before it are #includes of one file, each of which counts: with
// the log one short of the limit the FILE line's open fits, and with the log
// full it stops the run with too many files.
func TestDataFileOpenCountsTowardTheLimit(t *testing.T) {
	dir := writeFiles(t, map[string]string{"d.bin": "x", "e.spin": "' e\n"})
	compileWith := func(includes int, file bool) (*Result, error) {
		top := strings.Repeat("#include \"e.spin\"\n", includes) + "PUB main\n"
		if file {
			top += "DAT\n  file \"d.bin\"\n"
		}
		if err := os.WriteFile(filepath.Join(dir, "top.spin"), []byte(top), 0o644); err != nil {
			t.Fatal(err)
		}
		return compileIn(dir, "top.spin", Config{Preprocess: preproc.OpenSpin(false)})
	}
	opens := func(includes int, file bool) int {
		res, err := compileWith(includes, file)
		if err != nil {
			t.Fatalf("%d includes, FILE line %v: %v", includes, file, err)
		}
		return len(res.Opened)
	}
	base := opens(0, false)
	if per := opens(1, false) - base; per != 1 {
		t.Fatalf("an #include made %d opens, want 1", per)
	}
	if per := opens(0, true) - base; per != 1 {
		t.Fatalf("a FILE line made %d opens, want 1", per)
	}
	full := source.MaxOpens - base
	if got := opens(full-1, true); got != source.MaxOpens {
		t.Errorf("with one open to spare the FILE line made the run open %d files, want %d", got, source.MaxOpens)
	}
	if _, err := compileWith(full, true); !errors.Is(err, source.ErrTooManyFiles) {
		t.Errorf("with the log full the FILE line gave error %v, want too many files", err)
	}
}

// writeFiles writes each file of files, by name, into a new folder, and
// returns the folder.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// A top object with one child, compiled through the tree, is OpenSpin's
// binary byte for byte: PROGRAMS/Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin,
// whose txxdemo.spin declares txx.spin, calls its methods and reads its
// constants with txx#name. The child's calls are edges to the child, and
// the opens are the top, the child, and the top again after its child.
func TestOneChildProgram(t *testing.T) {
	dir := filepath.Join(corpus, "PROGRAMS", "Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin")
	golden, err := os.ReadFile(filepath.Join(dir, "txxdemo.binary.GOLD"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := compileIn(dir, "txxdemo.spin", Config{ReloadParents: true})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(res.Image, golden) {
		i := 0
		for i < min(len(res.Image), len(golden)) && res.Image[i] == golden[i] {
			i++
		}
		t.Fatalf("image of %d bytes differs from the golden's %d at $%04X\n got % X\nwant % X",
			len(res.Image), len(golden), i, res.Image[i:min(i+16, len(res.Image))], golden[i:min(i+16, len(golden))])
	}
	top := res.Top
	if len(top.Children) != 1 || top.Children[0].Name != "txx.spin" {
		t.Fatalf("children %v", top.Children)
	}
	if got := top.File.Program[3]; got != 1 {
		t.Errorf("object table of %d entries, want 1", got)
	}
	want := []compile.Edge{
		{Caller: "DEMO", Child: 0, Callee: "WAIT", Kind: compile.CallChild},
		{Caller: "DEMO", Child: 0, Callee: "STR", Kind: compile.CallChild},
	}
	for _, e := range want {
		if !slices.Contains(top.Edges, e) {
			t.Errorf("no edge %+v", e)
		}
	}
	if len(res.Opened) != 3 || !strings.HasSuffix(res.Opened[1], "/txx.spin") || res.Opened[0] != res.Opened[2] {
		t.Errorf("opened %v", res.Opened)
	}
}

// One source compiled under two sets of defines is two objects: the defines
// in force are an input of its key, though they change no byte of its text.
// The same defines, made in another order, give the same key.
func TestCompileKeyDefines(t *testing.T) {
	dir := writeFiles(t, map[string]string{"top.spin": "PUB main\n  return 1\n"})
	key := func(defs preproc.Defs) Key {
		t.Helper()
		res, err := compileIn(dir, "top.spin", Config{Defines: defs})
		if err != nil {
			t.Fatal(err)
		}
		return res.Top.Key
	}
	plain := key(preproc.Defs{})
	ab := key(preproc.Defs{}.Define("A", "1").Define("B", "1"))
	ba := key(preproc.Defs{}.Define("B", "1").Define("A", "1"))
	if plain == ab {
		t.Errorf("one key %s under no defines and under A and B", plain)
	}
	if ab != ba {
		t.Errorf("A then B gives %s, B then A %s", ab, ba)
	}
	if again := key(preproc.Defs{}.Define("A", "1").Define("B", "1").Undef("B").Define("B", "1")); again != ab {
		t.Errorf("B undefined and defined again gives %s, want %s", again, ab)
	}
}

// dropsObjects is a used set that removes every OBJ line and keeps all else.
type dropsObjects struct{}

func (dropsObjects) Kept(n dce.Node) (kept, ok bool) { return n.Kind != dce.Instance, true }

// A child taken as its interface only gives its constants to obj#name, and
// nothing else: its file is not opened, it has no entry in the object table,
// no variables and no bytes, and its methods are not names. The top object
// compiles to the bytes of the same object with the constant written in its
// place and no OBJ block.
func TestInterfaceOnlyAdoption(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":     "OBJ\n  c : \"child\"\nVAR\n  long v\nPUB main | x\n  x := c#N + v\n",
		"inlined.spin": "VAR\n  long v\nPUB main | x\n  x := 5 + v\n",
		"calls.spin":   "OBJ\n  c : \"child\"\nPUB main\n  c.go\n",
	})
	in := objfile.Interface{{Kind: objfile.Con, Name: "N", Value: 5}, {Kind: objfile.Pub, Name: "GO"}}
	var asked []string
	cfg := Config{
		Used: dropsObjects{},
		Interface: func(file string) (objfile.Interface, bool) {
			asked = append(asked, file)
			return in, true
		},
	}
	res, err := compileIn(dir, "top.spin", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(asked, []string{"child"}) {
		t.Errorf("asked to drop %v", asked)
	}
	if len(res.Opened) != 1 || len(res.Top.Children) != 0 {
		t.Errorf("opened %v, children %v", res.Opened, res.Top.Children)
	}
	prog := res.Top.File.Program
	if prog[3] != 0 || res.Top.File.VarSize != 4 {
		t.Errorf("object table of %d entries, variables of %d bytes", prog[3], res.Top.File.VarSize)
	}
	if size := int(binary.LittleEndian.Uint16(prog)); size != len(prog) {
		t.Errorf("object of %d bytes in a program of %d", size, len(prog))
	}
	inlined, err := compileIn(dir, "inlined.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(res.Image, inlined.Image) {
		t.Errorf("image\n got % X\nwant % X", res.Image, inlined.Image)
	}
	// OpenSpin 1.00.81 (dist/ref/openspin) writes these bytes for
	// inlined.spin, and for top.spin with -u, which drops the child, whose
	// file there holds "CON N = 5" and "PUB go".
	if want := []byte{
		0x00, 0x1B, 0xB7, 0x00, 0x00, 0x7C, 0x10, 0x00, 0x20, 0x00, 0x2C, 0x00, 0x18, 0x00, 0x34, 0x00,
		0x10, 0x00, 0x02, 0x00, 0x08, 0x00, 0x04, 0x00, 0x38, 0x05, 0x40, 0xEC, 0x65, 0x32, 0x00, 0x00,
	}; !bytes.Equal(res.Image, want) {
		t.Errorf("image\n got % X\nwant % X", res.Image, want)
	}
	_, err = compileIn(dir, "calls.spin", cfg)
	want := "calls.spin(4:5) : error : Expected a subroutine name\nLine:\n  c.go\nOffending Item: go\n"
	if err == nil || err.Error() != want {
		t.Errorf("error %v, want:\n%s", err, want)
	}
}

// Result.Constant gives the value of an integer constant of the top object,
// whatever the case it is asked for in, and says when there is none: a float
// constant, a name nothing defines, and a result with no compile.
func TestResultConstant(t *testing.T) {
	res, err := compileIn(writeFiles(t, map[string]string{"top.spin": "CON\n  Size = 12\n  Scale = 1.5\nPUB main\n"}), "top.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want int32
		ok   bool
	}{{"size", 12, true}, {"SIZE", 12, true}, {"scale", 0, false}, {"nothing", 0, false}} {
		if got, ok := res.Constant(tc.name); got != tc.want || ok != tc.ok {
			t.Errorf("Constant(%q) = %d, %v; want %d, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	if got, ok := (&Result{}).Constant("size"); got != 0 || ok {
		t.Errorf("Constant of a result with no compile = %d, %v", got, ok)
	}
}

// A name that a folder spells in two ways, neither the name as written, is
// ambiguous, and the compile says so at the OBJ line's file.
func TestAmbiguousChildFileIsRefused(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":  "OBJ\n  a : \"LEAF\"\nPUB main\n",
		"Leaf.spin": "PUB go\n",
		"lEAF.spin": "PUB go\n",
	})
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 3 {
		t.Skipf("the temporary folder ignores letter case, so it cannot hold two spellings of a name: %d files, %v", len(entries), err)
	}
	_, err := compileIn(dir, "top.spin", Config{})
	if err == nil || !strings.Contains(err.Error(), "is ambiguous") {
		t.Errorf("error %v, want one that says the file is ambiguous", err)
	}
}
