package program

import (
	"bytes"
	"cmp"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// reach is one child file the walk reached: its level and its name.
type reach struct {
	level int
	file  string
}

// compileWatched compiles as compileIn does, and returns the child files the
// walk reached, in order.
func compileWatched(dir, top string, cfg Config) (*Result, []reach, error) {
	var reached []reach
	cfg.Reached = func(level int, file string) { reached = append(reached, reach{level, file}) }
	res, err := compileIn(dir, top, cfg)
	return res, reached, err
}

// openSpinText is the error as OpenSpin prints it.
func openSpinText(err error) string {
	if errors.Is(err, source.ErrTooManyFiles) {
		return "Too many files!\n"
	}
	return err.Error()
}

// fromHex reads the bytes hex spells, spaces ignored.
func fromHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// readGolden reads a golden of the P1 corpus.
func readGolden(t *testing.T, path ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{corpus}, path...)...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A diamond, a top whose two children each declare one grandchild, compiles
// the grandchild twice, once for each parent, in the order OpenSpin prints
// its tree; both parents link the heap's one object of its name, and the
// image is OpenSpin's. Each parent with children is opened again after them.
func TestDiamond(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"diamond.spin": "OBJ\n  a : \"da\"\n  b : \"db\"\nPUB main\n  a.go\n  b.go\n",
		"da.spin":      "OBJ\n  c : \"dc\"\nPUB go\n  return c.v + 1\n",
		"db.spin":      "OBJ\n  c : \"dc\"\nPUB go\n  return c.v + 2\n",
		"dc.spin":      "VAR\n  long n\nPUB v\n  return n\n",
	})
	res, reached, err := compileWatched(dir, "diamond.spin", Config{ReloadParents: true})
	if err != nil {
		t.Fatal(err)
	}
	if want := []reach{{1, "da.spin"}, {2, "dc.spin"}, {1, "db.spin"}, {2, "dc.spin"}}; !slices.Equal(reached, want) {
		t.Errorf("reached %v, want %v", reached, want)
	}
	a, b := res.Top.Children[0], res.Top.Children[1]
	if a.Children[0] != b.Children[0] {
		t.Errorf("the parents link two objects of dc.spin")
	}
	var opened []string
	for _, p := range res.Opened {
		opened = append(opened, filepath.Base(p))
	}
	if want := []string{"diamond.spin", "da.spin", "dc.spin", "da.spin", "db.spin", "dc.spin", "db.spin", "diamond.spin"}; !slices.Equal(opened, want) {
		t.Errorf("opened %v, want %v", opened, want)
	}
	// OpenSpin 1.00.81 (dist/ref/openspin) writes this image: dc.spin's
	// program is in it once, which both parents' object tables point at.
	want := fromHex(t, `00 1b b7 00 00 91 10 00 64 00 74 00 20 00 78 00
		1c 00 02 02 10 00 00 00 1c 00 00 00 30 00 04 00 01 06 02 01 01 06 03 01 32 00 00 00 14 00 02 01
		0c 00 00 00 2c 00 00 00 00 06 02 01 36 ec 33 32 18 00 02 01 0c 00 00 00 18 00 00 00 00 06 02 01
		37 00 ec 33 32 00 00 00 0c 00 02 00 08 00 00 00 40 33 32 00`)
	if !bytes.Equal(res.Image, want) {
		t.Errorf("image\n got % X\nwant % X", res.Image, want)
	}
}

// An object with children keeps its first load: its preprocessor messages are
// told once and each of its files is opened once. Under ReloadParents, as
// OpenSpin does, it is loaded again after its children, which tells its
// messages again and opens its files again; the child's messages are told
// once either way.
func TestParentLoadedOnce(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "' top\n#define BAR 1\n#define BAR 2\nOBJ\n  k : \"kid\"\nPUB main\n  k.go\n",
		"kid.spin": "' kid\n#define FOO 1\n#define FOO 2\nPUB go\n",
	})
	for _, tc := range []struct {
		reload   bool
		messages []string
		opened   []string
	}{
		{false, []string{"top.spin:3: warning: redefining `BAR'", "kid.spin:3: warning: redefining `FOO'"},
			[]string{"top.spin", "kid.spin"}},
		{true, []string{"top.spin:3: warning: redefining `BAR'", "kid.spin:3: warning: redefining `FOO'", "top.spin:3: warning: redefining `BAR'"},
			[]string{"top.spin", "kid.spin", "top.spin"}},
	} {
		res, err := compileIn(dir, "top.spin", Config{Preprocess: preproc.Unified(), ReloadParents: tc.reload})
		if err != nil {
			t.Fatal(err)
		}
		var messages, opened []string
		for _, m := range res.Messages {
			messages = append(messages, m.String())
		}
		for _, p := range res.Opened {
			opened = append(opened, filepath.Base(p))
		}
		if !slices.Equal(messages, tc.messages) || !slices.Equal(opened, tc.opened) {
			t.Errorf("ReloadParents %v: messages %q, opened %q; want %q, %q", tc.reload, messages, opened, tc.messages, tc.opened)
		}
	}
}

// The defines a child makes are undone when its parent is done, and the
// defines the parent made stay, whether or not the parent is loaded again: the
// object compiled next, the parent's sibling, sees the parent's define and
// not the child's.
func TestChildDefinesDoNotLeak(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin": "' top\nOBJ\n  a : \"a\"\n  b : \"b\"\nPUB main\n  a.go\n  b.go\n",
		"a.spin":   "' a\n#define FROMA 1\nOBJ\n  c : \"c\"\nPUB go\n  c.go\n",
		"c.spin":   "' c\n#define LEAK 1\nPUB go\n",
		"b.spin":   "' b\n#ifdef LEAK\n#error b sees LEAK\n#endif\n#ifndef FROMA\n#error b lacks FROMA\n#endif\nPUB go\n",
	})
	for _, reload := range []bool{false, true} {
		if _, err := compileIn(dir, "top.spin", Config{Preprocess: preproc.Unified(), ReloadParents: reload}); err != nil {
			t.Errorf("ReloadParents %v: %v", reload, err)
		}
	}
}

// Two files with the same text are two objects, each in the heap by its own
// name, with the same file; distilling keeps one copy of their program, and
// the image is OpenSpin's.
func TestIdenticalImages(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"twins.spin": "OBJ\n  a : \"twin1\"\n  b : \"twin2\"\nPUB main\n  a.go\n  b.go\n",
		"twin1.spin": "PUB go\n  return 7\n",
		"twin2.spin": "PUB go\n  return 7\n",
	})
	res, err := compileIn(dir, "twins.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	a, b := res.Top.Children[0], res.Top.Children[1]
	if a == b || a.Name != "twin1.spin" || b.Name != "twin2.spin" || !bytes.Equal(a.Bytes, b.Bytes) {
		t.Errorf("children %s and %s, files equal: %v", a.Name, b.Name, bytes.Equal(a.Bytes, b.Bytes))
	}
	if res.Distilled != len(a.File.Program) {
		t.Errorf("distilled %d bytes, want the %d of one copy", res.Distilled, len(a.File.Program))
	}
	want := fromHex(t, `00 1b b7 00 00 d3 10 00 38 00 40 00 20 00 44 00
		1c 00 02 02 10 00 00 00 1c 00 00 00 1c 00 00 00 01 06 02 01 01 06 03 01 32 00 00 00 0c 00 02 00
		08 00 00 00 37 22 33 32`)
	if !bytes.Equal(res.Image, want) {
		t.Errorf("image\n got % X\nwant % X", res.Image, want)
	}
}

// A call of a child's PUB is a child-call edge to the child's number, and a
// call of a PUB of one of an array of children an indexed one; the image is
// OpenSpin's.
func TestChildCallEdges(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"arr.spin":   "OBJ\n  a : \"twin1\"\n  b[2] : \"dc\"\nPUB main | i\n  a.go\n  i := b[1].v\n",
		"twin1.spin": "PUB go\n  return 7\n",
		"dc.spin":    "VAR\n  long n\nPUB v\n  return n\n",
	})
	res, err := compileIn(dir, "arr.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	want := []compile.Edge{
		{Caller: "MAIN", Child: 0, Callee: "GO", Kind: compile.CallChild},
		{Caller: "MAIN", Child: 1, Callee: "V", Kind: compile.CallChildIndexed},
	}
	if !slices.Equal(res.Top.Edges, want) {
		t.Errorf("edges %+v, want %+v", res.Top.Edges, want)
	}
	image := fromHex(t, `00 1b b7 00 00 e4 10 00 48 00 58 00 24 00 60 00
		20 00 02 03 14 00 04 00 20 00 00 00 2c 00 00 00 2c 00 04 00 01 06 02 01 00 36 07 03 01 65 32 00
		0c 00 02 00 08 00 00 00 37 22 33 32 0c 00 02 00 08 00 00 00 40 33 32 00`)
	if !bytes.Equal(res.Image, image) {
		t.Errorf("image\n got % X\nwant % X", res.Image, image)
	}
}

// OBJ-tests/nest_ok nests its objects 16 deep, the top's level among them:
// it compiles, and the walk reaches its files in the order and at the levels
// of the tree OpenSpin prints for it. OBJ-tests/nest_limit nests 17 deep and
// fails at the file that would be the 17th, as OpenSpin does.
func TestNestingLimit(t *testing.T) {
	dir := filepath.Join(corpus, "OBJ-tests", "nest_ok")
	_, reached, err := compileWatched(dir, "top.spin", Config{})
	if err != nil {
		t.Fatal(err)
	}
	tree := strings.Split(strings.TrimSuffix(string(readGolden(t, "OBJ-tests", "nest_ok", "top.loud.t.stdout.GOLD")), "\n"), "\n")
	var want []reach
	for _, line := range tree[1:] {
		indent := strings.Index(line, "|-")
		want = append(want, reach{indent/2 + 1, line[indent+2:]})
	}
	if !slices.Equal(reached, want) {
		t.Errorf("reached %v, want %v", reached, want)
	}
	if deepest := reached[len(reached)-1].level; deepest != nestLimit-1 {
		t.Errorf("deepest level %d, want %d", deepest, nestLimit-1)
	}
	_, err = compileIn(filepath.Join(corpus, "OBJ-tests", "nest_limit"), "top.spin", Config{})
	if want := string(readGolden(t, "OBJ-tests", "nest_limit", "top.errout.GOLD")); err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
}

// includes returns a top file whose text includes inc.spin n times, after a
// first line that is not a directive, as no first line of a file is.
func includes(n int) string {
	var b strings.Builder
	b.WriteString("' includes\n")
	for i := range n {
		b.WriteString("#include \"inc.spin\" ' " + strconv.Itoa(i) + "\n")
	}
	b.WriteString("PUB main\n")
	return b.String()
}

// A compile may open 2048 files, as OpenSpin records them: a top that
// includes a file 2047 times compiles. One more include is the 2049th open,
// which ends the compile with "Too many files!". OpenSpin 1.00.81 compiles the
// first and refuses the second, with its exit code 254.
func TestFileLimit(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"ok.spin":   includes(source.MaxOpens - 1),
		"over.spin": includes(source.MaxOpens),
		"inc.spin":  "' included\n",
	})
	res, err := compileIn(dir, "ok.spin", Config{})
	if err != nil {
		t.Fatalf("2048 files: %v", err)
	}
	if len(res.Opened) != source.MaxOpens {
		t.Errorf("opened %d files, want %d", len(res.Opened), source.MaxOpens)
	}
	res, err = compileIn(dir, "over.spin", Config{})
	if !errors.Is(err, source.ErrTooManyFiles) || len(res.Opened) != source.MaxOpens {
		t.Errorf("2049 files: %v after %d opens; want too many files after %d", err, len(res.Opened), source.MaxOpens)
	}
}

// A child that cannot be found fails the compile where OpenSpin reaches it:
// after the children declared before it are compiled, naming it as its OBJ
// line does, with ".spin" added.
func TestMissingChild(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"top.spin":   "OBJ\n  a : \"twin1\"\n  b : \"gone\"\nPUB main\n",
		"twin1.spin": "PUB go\n",
	})
	res, reached, err := compileWatched(dir, "top.spin", Config{})
	if want := "gone.spin : error : Can not find/open file.\n"; err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
	if want := []reach{{1, "twin1.spin"}, {1, "gone.spin"}}; !slices.Equal(reached, want) {
		t.Errorf("reached %v, want %v", reached, want)
	}
	if n := len(res.Opened); n != 3 || res.Opened[2] != "gone.spin" {
		t.Errorf("opened %v; want the top, twin1.spin and gone.spin", res.Opened)
	}
}

// An eeprom image too small for the program is refused with OpenSpin's
// message: EXCEPT-tests/eeprom_exceeded, at -e -M 28.
func TestEepromExceeded(t *testing.T) {
	dir := filepath.Join(corpus, "EXCEPT-tests", "eeprom_exceeded")
	res, err := compileIn(dir, "top.spin", Config{EepromSize: 28})
	if err != nil {
		t.Fatal(err)
	}
	_, err = res.Eeprom(28)
	want := string(readGolden(t, "EXCEPT-tests", "eeprom_exceeded", "top.e.M=28.errout.GOLD"))
	if err == nil || "ERROR: "+err.Error()+"\n" != want {
		t.Errorf("error %v, want %q", err, want)
	}
}

// walkErrors are the corpus's error goldens of the compile of a program as a
// whole, and of the stages after its objects' methods: the walk of the
// object tree, the link of the children, distilling, the object's interface
// and the runtime memory check.
var walkErrors = []struct {
	dir, top, golden string
	eeprom           int
	includes         []string
	datOnly          bool
	// zeros are the files of zero bytes the case's manifest generates, by
	// name, with their sizes.
	zeros map[string]int
}{
	{dir: "OBJ-tests/nest_limit"},
	{dir: "OBJ-tests/too_many_files"},
	{dir: "OBJ-tests/heap_overflow"},
	{dir: "OBJ-tests/obj_over_128k", golden: "top.M=262144.errout.GOLD", eeprom: 262144},
	{dir: "OBJ-tests/dis_ovf_id"},
	{dir: "OBJ-tests/dis_ovf_num"},
	{dir: "OBJ-tests/dis_ovf_off"},
	{dir: "OBJ-tests/dis_ovf_subid"},
	{dir: "OBJ-tests/dis_ovf_trail"},
	{dir: "OBJ-tests/dis_lim_4097"},
	{dir: "EXCEPT-tests/circular_self"},
	{dir: "EXCEPT-tests/missing_obj"},
	{dir: "EXCEPT-tests/empty_top"},
	{dir: "EXCEPT-tests/self_include"},
	{dir: "EXCEPT-tests/runtime_limit"},
	{dir: "EXCEPT-tests/obj_gt64k_control"},
	{dir: "CLI-tests/own_size_over_64k_truncated"},
	{dir: "CLI-tests/big_eeprom_no_distill", golden: "top.M=262144.errout.GOLD", eeprom: 262144},
	{dir: "EXCEPT-tests/dat_file_missing"},
	{dir: "EXCEPT-tests/dat_file_too_big", zeros: map[string]int{"big.bin": 0x20001}},
	{dir: "EXCEPT-tests/var_total_overflow"},
	{dir: "EXCEPT-tests/obj_var_overflow"},
	{dir: "EXCEPT-tests/obj_instances_overflow"},
	{dir: "EXCEPT-tests/obj_limit_byte"},
	{dir: "EXCEPT-tests/obj_limit_long", golden: "top.M=262144.errout.GOLD", eeprom: 262144},
	{dir: "EXCEPT-tests/align_overflow", golden: "top.M=140001.errout.GOLD", eeprom: 140001},
	{dir: "EXCEPT-tests/final_pubcon_overflow", golden: "top.M=140000.errout.GOLD", eeprom: 140000},
	{dir: "EXCEPT-tests/final_header_overflow", golden: "top.M=140000.errout.GOLD", eeprom: 140000},
	{dir: "EXCEPT-tests/final_checksum_overflow", golden: "top.M=140000.errout.GOLD", eeprom: 140000},
	{dir: "EXCEPT-tests/obj_image_overflow", golden: "top.I=..%2F_shared%2Fbig_children.errout.GOLD",
		includes: []string{"../_shared/big_children"}},
	{dir: "EXCEPT-tests/var_count_too_big"},
	{dir: "EXCEPT-tests/var_class_overflow"},
	{dir: "CON-tests/stack_negative"},
	{dir: "DAT-PASM-tests/dat_file_missing"},
	{dir: "DAT-PASM-tests/filename_253_ok"},
	{dir: "CLI-tests/datonly_bad_obj", golden: "top.c.errout.GOLD", datOnly: true},
	{dir: "CLI-tests/datonly_bad_obj_first", golden: "top.c.errout.GOLD", datOnly: true},
	{dir: "DAT-PASM-tests/dat_file_big", zeros: map[string]int{"big.bin": 0x20001}},
	{dir: "CLI-tests/include_path", golden: "top.I=lib2.errout.GOLD", includes: []string{"lib2"}},
}

// The runtime memory limit is the EEPROM's size, and never more than the
// 16-bit words of an image's header and tables can address (ledger entry 8):
// an -M above 64 KiB holds an object to 64 KiB, unless the compile writes the
// bytes of its DAT blocks alone, which have no tables.
func TestRuntimeLimit(t *testing.T) {
	for _, tc := range []struct {
		eeprom  int
		datOnly bool
		want    uint32
	}{
		{32768, false, 32768},
		{65535, false, 65535},
		{65536, false, 65536},
		{65537, false, 65536},
		{262144, false, 65536},
		{262144, true, 262144},
		{32768, true, 32768},
	} {
		if got := runtimeLimit(tc.eeprom, tc.datOnly); got != tc.want {
			t.Errorf("runtimeLimit(%d, %v) = %d, want %d", tc.eeprom, tc.datOnly, got, tc.want)
		}
	}
}

// An object image of 64 KiB or more is kept whole, not distilled over offsets
// cut to 16 bits, and no image is written: with -M of 256 KiB, a program of
// 70,012 bytes, its variables and its stack are 1,139 longs over the 64 KiB
// limit, and a compile of the same file's DAT blocks alone, of 120,000 bytes,
// fits the EEPROM.
func TestImageOf64KiBIsRefused(t *testing.T) {
	dir := filepath.Join(corpus, "DAT-PASM-tests", "dat_array_wrap")
	res, err := compileIn(dir, "top.spin", Config{EepromSize: 262144})
	if err == nil {
		t.Fatalf("compiled an image of %d bytes", len(res.Image))
	}
	if want := "top.spin : error : Object exceeds runtime memory limit by 1139 longs.\n"; openSpinText(err) != want {
		t.Errorf("error %q, want %q", openSpinText(err), want)
	}
	dir = filepath.Join(corpus, "CLI-tests", "datonly_big")
	res, err = compileIn(dir, "top.spin", Config{EepromSize: 262144, DatOnly: true})
	if err != nil {
		t.Fatalf("DAT blocks alone: %s", openSpinText(err))
	}
	want := readGolden(t, "CLI-tests", "datonly_big", "top.c.M=262144.dat.GOLD")
	if !bytes.Equal(res.Image, want) {
		t.Errorf("DAT blocks alone: %d bytes, not the golden's %d", len(res.Image), len(want))
	}
}

// A child whose program is 32 KiB or more links as a smaller one does: its
// size word is read unsigned (ledger entry 9), and the image is the one its
// expected file holds, the control's with the child's 10,000 more DAT bytes.
func TestChildOf32KiBOrMoreLinks(t *testing.T) {
	dir := filepath.Join(corpus, "EXCEPT-tests", "child_psize_over_32k")
	res, err := compileIn(dir, "top.spin", Config{EepromSize: 65536})
	if err != nil {
		t.Fatal(openSpinText(err))
	}
	want := readGolden(t, "EXCEPT-tests", "child_psize_over_32k", "top.M=65536.binary"+p1corpus.ExpectSuffix)
	if !bytes.Equal(res.Image, want) {
		t.Errorf("image of %d bytes is not the expected %d", len(res.Image), len(want))
	}
}

// Each error golden of walkErrors, or the expected file of a corrected run, is
// the error the compile ends with, byte for byte: its message, and its line
// and column where it has them.
func TestWalkErrorGoldens(t *testing.T) {
	for _, tc := range walkErrors {
		t.Run(tc.dir, func(t *testing.T) {
			top, golden := cmp.Or(tc.top, "top.spin"), cmp.Or(tc.golden, "top.errout.GOLD")
			dir := filepath.Join(corpus, filepath.FromSlash(tc.dir))
			if tc.zeros != nil {
				staged := t.TempDir()
				if err := os.CopyFS(staged, os.DirFS(dir)); err != nil {
					t.Fatal(err)
				}
				for name, size := range tc.zeros {
					if err := os.WriteFile(filepath.Join(staged, name), make([]byte, size), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				dir = staged
			}
			_, err := compileIn(dir, top, Config{EepromSize: tc.eeprom, Includes: tc.includes, DatOnly: tc.datOnly})
			path, _ := p1corpus.Expected(filepath.Join(corpus, filepath.FromSlash(tc.dir), golden))
			b, rerr := os.ReadFile(path)
			if rerr != nil {
				t.Fatal(rerr)
			}
			want := string(b)
			if err == nil {
				t.Fatalf("compiled; want %q", want)
			}
			if got := openSpinText(err); got != want {
				t.Errorf("error\n%s\nwant\n%s", got, want)
			}
		})
	}
}
