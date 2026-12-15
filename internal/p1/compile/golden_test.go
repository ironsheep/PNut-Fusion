package compile

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/tools/p1gen"
)

// corpus is the P1 corpus.
const corpus = "../../../testdata/p1"

// defaultLimit is the most bytes an object may hold with no EEPROM size
// given.
const defaultLimit = 0x20000

// The place of the top object's DAT bytes in a golden binary: the image
// starts after a 16-byte header with the top object, whose first long holds
// at byte 2 the index, in longs, of its table of children, and at byte 3 the
// count of its children; its DAT bytes start after the two tables, and end
// where its first method starts, which the first entry of its method table
// holds in its low word.
const (
	goldenObject = 16
	goldenTables = goldenObject + 2
	goldenFirst  = goldenObject + 4
)

// goldenDatStart is where the top object's DAT bytes start in its object.
func goldenDatStart(g []byte) int {
	return 4 * (int(g[goldenTables]) + int(g[goldenTables+1]))
}

// lexSource preprocesses and lexes the file at path as a default compile
// does.
func lexSource(t *testing.T, path string) *token.File {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dir, name := filepath.Split(path)
	env := preproc.Env{Files: source.Tree{Root: dir}, Options: preproc.OpenSpin(false)}
	res, err := preproc.Run(name, src, preproc.State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	return token.Lex(name, token.FromUTF8(res.Text))
}

// lexText lexes src, written with "\n" line ends.
func lexText(src string) *token.File { return token.Lex("top.spin", token.FromUTF8(src)) }

// methods counts the PUB and PRI blocks of f: each has an entry of the
// object's method table, before the DAT bytes.
func methods(f *token.File) int {
	n := 0
	for _, tok := range f.Tokens {
		if tok.Type == symbols.Block && (tok.Value == symbols.BlockPub || tok.Value == symbols.BlockPri) {
			n++
		}
	}
	return n
}

// folderFiles returns the files of the folders dirs, searched in order, by
// name, as the files of FILE lines.
func folderFiles(dirs ...string) func(string) ([]byte, bool) {
	return func(name string) ([]byte, bool) {
		for _, d := range dirs {
			if b, err := os.ReadFile(filepath.Join(d, name)); err == nil {
				return b, true
			}
		}
		return nil, false
	}
}

// compiled is an object compiled as far as its DAT blocks.
type compiled struct {
	f     *token.File
	o     *Object
	lines *linetable.Table
	// stage names the stage whose error err is: "con", "files" or "dat".
	stage string
	err   *token.Error
}

// dat returns the bytes the DAT blocks wrote, after the start offset.
func (c *compiled) dat(start int) []byte { return c.o.Image.Bytes()[start:] }

// compileThroughDat compiles f's CON blocks in their two passes, reads the
// names of its FILE lines, and assembles its DAT blocks after start bytes of
// tables, in an image that may hold limit bytes.
func compileThroughDat(f *token.File, start, limit int, files func(string) ([]byte, bool)) *compiled {
	syms := symbols.NewTable()
	lines := &linetable.Table{}
	c := &compiled{f: f, lines: lines, o: &Object{Text: f, Symbols: syms, Image: NewImage(limit, lines), Files: files, Doc: 1}}
	for _, pass := range []expr.Pass{expr.FirstPass, expr.SecondPass} {
		if _, err := expr.Constants(f, syms, pass); err != nil {
			c.stage, c.err = "con", err
			return c
		}
	}
	if _, err := DatFileNames(f, syms); err != nil {
		c.stage, c.err = "files", err
		return c
	}
	if err := c.o.Image.Reserve(start); err != nil {
		panic(err)
	}
	if err := c.o.CompileDat(); err != nil {
		c.stage, c.err = "dat", err
	}
	return c
}

// report is the error in the four lines OpenSpin prints.
func report(f *token.File, e *token.Error) string {
	s := f.Name + "(" + strconv.Itoa(e.Pos.Line) + ":" + strconv.Itoa(e.Pos.Col) + ") : error : " + string(e.Msg) + "\n"
	if e.Start == e.End && e.Start >= len(f.Src) {
		return s + "Line:\nEnd Of File\nOffending Item: N/A\n"
	}
	line, item := "N/A", "N/A"
	if e.End > e.Start {
		ls, le := f.LineBounds(e.Start)
		line, item = string(f.Src[ls:le]), string(f.Src[e.Start:e.End])
	}
	return s + "Line:\n" + line + "\nOffending Item: " + item + "\n"
}

// lineExists reports whether f's text has the line line, for the records of
// document 1.
func lineExists(f *token.File) func(file, line int) bool {
	n := bytes.Count(f.Src, []byte{'\r'}) + 1
	return func(file, line int) bool { return file == 1 && 1 <= line && line <= n }
}

// checkLines checks that the line table c recorded accounts for its DAT
// bytes, read back from golden at their hub addresses: every byte in one
// record, each holding the golden's bytes.
func checkLines(t *testing.T, c *compiled, start int, golden []byte) {
	t.Helper()
	recs := c.lines.Records()
	for i := range recs {
		recs[i].Offset -= start
	}
	if err := linetable.Check(recs, c.dat(start), golden, goldenObject+start, lineExists(c.f), nil); err != nil {
		t.Errorf("line table: %v", err)
	}
}

var eepromSize = regexp.MustCompile(`\.M=(\d+)\.`)

// Every binary golden of the DAT-PASM area holds the DAT bytes assembled from
// its source, where its own tables say they are, and the line table
// reassembles them. A golden of an image of 64 KiB or more is cut at its
// 16-bit length (ledger entry 8): its DAT bytes are compared as far as it
// holds them, and obj_gt64k_wrap holds none of them, only the 16-byte header.
// A run whose corrected compile writes no image is held to its expected error
// instead, when that error is the DAT blocks'; one whose image is refused once
// whole (ledger entry 8) is still held to the golden's DAT bytes.
func TestDatPasmGoldens(t *testing.T) {
	goldens, err := filepath.Glob(filepath.Join(corpus, "DAT-PASM-tests", "*", "*.binary.GOLD"))
	if err != nil {
		t.Fatal(err)
	}
	const want = 25
	if len(goldens) != want {
		t.Fatalf("%d binary goldens in DAT-PASM, want %d", len(goldens), want)
	}
	compared, whole := 0, 0
	for _, path := range goldens {
		dir, base := filepath.Split(path)
		name := filepath.Base(dir) + "/" + base
		t.Run(name, func(t *testing.T) {
			limit := defaultLimit
			if m := eepromSize.FindStringSubmatch(base); m != nil {
				n, _ := strconv.Atoi(m[1])
				limit = max(n, defaultLimit)
			}
			f := lexSource(t, filepath.Join(dir, base[:strings.IndexByte(base, '.')]+".spin"))
			start := 4 + 4*methods(f)
			c := compileThroughDat(f, start, limit, folderFiles(dir))
			expected, absent := p1corpus.Expected(path)
			if absent {
				stem := filepath.Join(dir, strings.TrimSuffix(base, ".binary.GOLD"))
				want, err := os.ReadFile(stem + ".errout" + p1corpus.ExpectSuffix)
				if errors.Is(err, fs.ErrNotExist) {
					// A loud run prints the error after its two banner lines.
					if loud, lerr := os.ReadFile(stem + ".stdout" + p1corpus.ExpectSuffix); lerr == nil && c.err != nil {
						if got := report(f, c.err); !strings.HasSuffix(string(loud), "\n"+got) {
							t.Errorf("%s error:\n%s\nwant it at the end of:\n%s", c.stage, got, loud)
						}
						return
					}
				}
				switch {
				case errors.Is(err, fs.ErrNotExist):
					// The corrected compile refuses the image only once it is
					// whole, after its DAT blocks, whose bytes are the golden's.
					expected = path
				case err != nil:
					t.Fatal(err)
				default:
					if c.err == nil {
						t.Fatalf("no error, want:\n%s", want)
					}
					if got := report(f, c.err); got != string(want) {
						t.Errorf("%s error:\n%s\nwant:\n%s", c.stage, got, want)
					}
					return
				}
			}
			golden, err := os.ReadFile(expected)
			if err != nil {
				t.Fatal(err)
			}
			if c.err != nil {
				t.Fatalf("%s error: %s", c.stage, report(f, c.err))
			}
			dat := c.dat(start)
			if len(golden) < goldenFirst+2 {
				if len(golden) != goldenObject {
					t.Fatalf("golden of %d bytes", len(golden))
				}
				return
			}
			if got := goldenDatStart(golden); got != start {
				t.Fatalf("golden DAT starts at %d, the source's tables end at %d", got, start)
			}
			if got, want := binary.LittleEndian.Uint16(golden[goldenFirst:]), uint16(start+len(dat)); got != want {
				t.Errorf("golden's first method at $%04X, DAT ends at $%04X", got, want)
			}
			held := golden[goldenObject+start:]
			if len(held) > len(dat) {
				held = held[:len(dat)]
			}
			if !bytes.Equal(dat[:len(held)], held) {
				t.Fatalf("DAT bytes differ\n got % X\nwant % X", dat[:min(len(held), 64)], held[:min(len(held), 64)])
			}
			compared++
			if len(held) == len(dat) {
				whole++
				checkLines(t, c, start, golden)
			}
		})
	}
	t.Logf("%d goldens: %d compared, %d of them whole and line-checked", len(goldens), compared, whole)
}

// The first error of each DAT case of the error area, at the place and with
// the line and item its golden shows: found by the assembler, or, for the
// names of FILE lines, by the read of the names before it.
func TestDatErrorGoldens(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stage string
		limit int
		gen   bool
	}{
		{name: "dat_block_error", stage: "dat"},
		{name: "dat_call_long_symbol", stage: "lex"},
		{name: "dat_call_nopound", stage: "dat"},
		{name: "dat_call_noret", stage: "dat"},
		{name: "dat_call_nosymbol", stage: "dat"},
		{name: "dat_call_notdat", stage: "dat"},
		{name: "dat_call_range", stage: "dat"},
		{name: "dat_call_ret_range", stage: "dat"},
		{name: "dat_call_ret_unaligned", stage: "dat"},
		{name: "dat_call_unaligned", stage: "dat"},
		{name: "dat_call_undef", stage: "dat"},
		{name: "dat_cond_no_instruction", stage: "dat"},
		{name: "dat_count_forward", stage: "dat"},
		{name: "dat_count_noclose", stage: "dat"},
		{name: "dat_count_undef", stage: "dat"},
		{name: "dat_data_ref_unaligned", stage: "dat"},
		{name: "dat_data_trailing", stage: "dat"},
		{name: "dat_data_undef", stage: "dat"},
		{name: "dat_dst_range", stage: "dat"},
		{name: "dat_dst_undef", stage: "dat"},
		{name: "dat_effect_after_comma", stage: "dat"},
		{name: "dat_effect_garbage", stage: "dat"},
		{name: "dat_effect_mem_wr", stage: "dat"},
		{name: "dat_effect_no_comma", stage: "dat"},
		{name: "dat_error_order", stage: "dat"},
		{name: "dat_error_order_ctl", stage: "dat"},
		{name: "dat_file_badchar", stage: "files"},
		{name: "dat_file_badname", stage: "files"},
		{name: "dat_file_trailing", stage: "files"},
		{name: "dat_fit_exceeded", stage: "dat"},
		{name: "dat_fit_trailing", stage: "dat"},
		{name: "dat_fit_undef", stage: "dat"},
		{name: "dat_full_byte", stage: "dat"},
		{name: "dat_full_file", stage: "dat"},
		{name: "dat_full_instr", stage: "dat"},
		{name: "dat_full_long_b3", stage: "dat"},
		{name: "dat_full_long_b4", stage: "dat"},
		{name: "dat_full_nop", stage: "dat"},
		{name: "dat_full_word_hi", stage: "dat"},
		{name: "dat_indented_designator", stage: "files"},
		{name: "dat_jmp_range", stage: "dat"},
		{name: "dat_jmp_undef", stage: "dat"},
		{name: "dat_label_twice", stage: "dat"},
		{name: "dat_line_start_constant", stage: "dat"},
		{name: "dat_line_start_operator", stage: "dat"},
		{name: "dat_local_nosymbol", stage: "dat"},
		{name: "dat_no_comma", stage: "dat"},
		{name: "dat_nop_trailing", stage: "dat"},
		{name: "dat_org_limit", stage: "dat"},
		{name: "dat_org_trailing", stage: "dat"},
		{name: "dat_org_undef", stage: "dat"},
		{name: "dat_orgx_trailing", stage: "dat"},
		{name: "dat_res_in_orgx", stage: "dat"},
		{name: "dat_res_limit", stage: "dat"},
		{name: "dat_res_trailing", stage: "dat"},
		{name: "dat_res_undef", stage: "dat"},
		{name: "dat_size_override", stage: "dat"},
		{name: "dat_src_range", stage: "dat"},
		{name: "dat_src_undef", stage: "dat"},
		{name: "dat_sys_d_range", stage: "dat"},
		{name: "dat_sys_d_undef", stage: "dat"},
		{name: "dat_trailing_comma", stage: "dat"},
		{name: "res_dat_float", stage: "dat"},
		{name: "dat_adv_data", stage: "dat", limit: 131075},
		{name: "dat_adv_fit", stage: "dat", limit: 131075},
		{name: "dat_adv_instr", stage: "dat", limit: 131075},
		{name: "dat_adv_nop", stage: "dat", limit: 131075},
		{name: "dat_adv_org", stage: "dat", limit: 131075},
		{name: "dat_adv_orgx", stage: "dat", limit: 131075},
		{name: "dat_adv_res", stage: "dat", limit: 131075},
		{name: "r3_dat_label_limit", stage: "dat", gen: true},
		{name: "r7_dat_label_limit", stage: "dat", gen: true},
		{name: "dat_label_limit_dup", stage: "dat", gen: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.gen && testing.Short() {
				t.Skip("a generated text of a million labels")
			}
			dir := filepath.Join(corpus, "EXCEPT-tests", tc.name)
			want := errorGolden(t, dir, tc.limit)
			var f *token.File
			if tc.gen {
				f = generatedText(t, "EXCEPT-tests", tc.name)
			} else {
				f = lexSource(t, filepath.Join(dir, "top.spin"))
			}
			if tc.stage == "lex" {
				if f.Err == nil {
					t.Fatalf("no lexical error; golden:\n%s", want)
				}
				if got := report(f, f.Err); got != want {
					t.Errorf("lexical error:\n%s\nwant:\n%s", got, want)
				}
				return
			}
			if f.Err != nil {
				t.Fatalf("lexical error %s", report(f, f.Err))
			}
			c := compileThroughDat(f, 4+4*methods(f), max(tc.limit, defaultLimit), folderFiles(dir))
			if c.err == nil {
				t.Fatalf("no error; golden:\n%s", want)
			}
			if got := report(f, c.err); c.stage != tc.stage || got != want {
				t.Errorf("%s error:\n%s\nwant %s error:\n%s", c.stage, got, tc.stage, want)
			}
		})
	}
}

// errorGolden returns the error a case's golden shows: its errout golden, or,
// for a run with an EEPROM size, the error lines of its listing's golden. A
// corrected run's expected file stands in for its golden.
func errorGolden(t *testing.T, dir string, limit int) string {
	t.Helper()
	name := "top.errout.GOLD"
	if limit != 0 {
		name = "top.loud.M=" + strconv.Itoa(limit) + ".stdout.GOLD"
	}
	path, _ := p1corpus.Expected(filepath.Join(dir, name))
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if limit != 0 {
		_, after, ok := strings.Cut(s, "top.spin(")
		if !ok {
			t.Fatalf("%s holds no error", name)
		}
		s = "top.spin(" + after
	}
	return s
}

// generatedText makes and lexes the top.spin the manifest of area generates
// for the case name.
func generatedText(t *testing.T, area, name string) *token.File {
	t.Helper()
	m, err := p1corpus.ReadFile(filepath.Join(corpus, area, "MANIFEST"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range m.Cases {
		if c.Name != name {
			continue
		}
		for _, g := range c.Generated {
			if g.Path != "top.spin" {
				continue
			}
			var b bytes.Buffer
			if err := p1gen.Generate(&b, g); err != nil {
				t.Fatal(err)
			}
			return token.Lex("top.spin", token.FromUTF8(b.String()))
		}
	}
	t.Fatalf("%s generates no top.spin for %s", area, name)
	return nil
}

// Two controls of the error area whose DAT blocks assemble: the long of a
// label's address, @lab, matches its binary golden
// (EXCEPT/dat_data_ref_unaligned_ctl), and 131064 bytes of data fill the
// object to its last byte, so the golden's error is the method's
// (EXCEPT/dat_full_byte_fits, "top.spin(2:1)").
func TestDatErrorControls(t *testing.T) {
	dir := filepath.Join(corpus, "EXCEPT-tests", "dat_data_ref_unaligned_ctl")
	golden, err := os.ReadFile(filepath.Join(dir, "top.binary.GOLD"))
	if err != nil {
		t.Fatal(err)
	}
	f := lexSource(t, filepath.Join(dir, "top.spin"))
	start := 4 + 4*methods(f)
	c := compileThroughDat(f, start, defaultLimit, nil)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	dat := c.dat(start)
	if goldenDatStart(golden) != start || !bytes.Equal(golden[goldenObject+start:goldenObject+start+len(dat)], dat) {
		t.Errorf("DAT bytes % X differ from the golden's", dat)
	}
	checkLines(t, c, start, golden)

	dir = filepath.Join(corpus, "EXCEPT-tests", "dat_full_byte_fits")
	f = lexSource(t, filepath.Join(dir, "top.spin"))
	c = compileThroughDat(f, 4+4*methods(f), defaultLimit, nil)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	if c.o.Image.Len() != defaultLimit {
		t.Errorf("image of %d bytes, want %d", c.o.Image.Len(), defaultLimit)
	}
	want, err := os.ReadFile(filepath.Join(dir, "top.errout.GOLD"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(want), "top.spin(2:1) : error : "+string(errtext.ObjectTooBig)) {
		t.Errorf("golden is not the method's error:\n%s", want)
	}
}

// DAT-PASM/dat_label_limit_minus1 has far more labels than a DAT may have
// scopes for, and its DAT blocks are refused at the 1,024th, as its expected
// file shows.
func TestDatLabelsPastTheLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("a generated text of a million labels")
	}
	path, _ := p1corpus.Expected(filepath.Join(corpus, "DAT-PASM-tests", "dat_label_limit_minus1", "top.errout.GOLD"))
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f := generatedText(t, "DAT-PASM-tests", "dat_label_limit_minus1")
	c := compileThroughDat(f, 4+4*methods(f), defaultLimit, nil)
	if c.err == nil {
		t.Fatalf("no error; want:\n%s", want)
	}
	if got := report(f, c.err); got != string(want) {
		t.Errorf("%s error:\n%s\nwant:\n%s", c.stage, got, want)
	}
}

// programGolden is a program of the PROGRAMS area compiled with no option:
// its golden binary and its top file.
type programGolden struct {
	golden, top string
}

// programGoldens returns every program of the PROGRAMS area compiled with no
// option whose golden is a binary.
func programGoldens(t *testing.T) []programGolden {
	t.Helper()
	var out []programGolden
	root := filepath.Join(corpus, "PROGRAMS")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		base := d.Name()
		top, ok := strings.CutSuffix(base, ".binary.GOLD")
		if !ok || strings.Contains(top, ".") {
			return nil
		}
		out = append(out, programGolden{golden: path, top: filepath.Join(filepath.Dir(path), top+".spin")})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// programLibs returns the shared folders of the PROGRAMS area, as its manifest
// declares them, in its order.
func programLibs(t *testing.T) []string {
	t.Helper()
	root := filepath.Join(corpus, "PROGRAMS")
	m, err := p1corpus.ReadFile(filepath.Join(root, "MANIFEST"))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, s := range m.Shared {
		dirs = append(dirs, filepath.Join(root, filepath.FromSlash(s.Dir)))
	}
	return dirs
}

// Every program of the PROGRAMS area whose golden is a binary, compiled as
// far as the DAT blocks of its top object: the DAT bytes are the golden's,
// where the top object's own tables in the golden say they are, and the line
// table reassembles them. The tables' size is read from the golden, as the
// children that size them are compiled by later stages. A top object whose
// CON blocks need a child's constants is not compiled here, nor one whose DAT
// blocks name a child's constant; each is counted, by the error that stops it.
func TestProgramDatGoldens(t *testing.T) {
	progs := programGoldens(t)
	libs := programLibs(t)
	var checked, withDat, datBytes int
	skipped := map[string]int{}
	for _, p := range progs {
		golden, err := os.ReadFile(p.golden)
		if err != nil {
			t.Fatal(err)
		}
		if len(golden) < goldenFirst+2 {
			t.Errorf("%s: golden of %d bytes", p.golden, len(golden))
			continue
		}
		f := lexSource(t, p.top)
		if f.Err != nil {
			t.Errorf("%s: lexical error %s", p.top, report(f, f.Err))
			continue
		}
		start := goldenDatStart(golden)
		dir := filepath.Dir(p.top)
		c := compileThroughDat(f, start, defaultLimit, folderFiles(append([]string{dir}, libs...)...))
		if c.err != nil {
			if reason, ok := needsChild(c); ok {
				skipped[reason]++
				continue
			}
			t.Errorf("%s: %s error: %s", p.top, c.stage, report(f, c.err))
			continue
		}
		dat := c.dat(start)
		end := int(binary.LittleEndian.Uint16(golden[goldenFirst:]))
		if end != start+len(dat) || goldenObject+end > len(golden) {
			t.Errorf("%s: golden DAT $%04X-$%04X, assembled $%04X-$%04X", p.top, start, end, start, start+len(dat))
			continue
		}
		if want := golden[goldenObject+start : goldenObject+end]; !bytes.Equal(dat, want) {
			i := 0
			for i < len(dat) && dat[i] == want[i] {
				i++
			}
			t.Errorf("%s: DAT bytes differ from DAT offset $%X (object $%04X)", p.top, i, start+i)
			continue
		}
		checkLines(t, c, start, golden)
		checked++
		if len(dat) > 0 {
			withDat++
			datBytes += len(dat)
		}
	}
	t.Logf("%d programs: %d checked, %d of them with DAT bytes (%d bytes); not compiled here: %v", len(progs), checked, withDat, datBytes, skipped)
}

// objectConstant is a constant of a child object, "name#constant".
var objectConstant = regexp.MustCompile(`[A-Za-z_]\w*\s*#\s*[A-Za-z_]`)

// needsChild reports why c stopped where a child object is needed, which this
// test does not compile: a DAT operand that names a child's constant, whose
// object name is no symbol here, or a CON expression on a line that names
// one, which the CON blocks cannot resolve without the child.
func needsChild(c *compiled) (string, bool) {
	switch c.stage {
	case "dat":
		after := bytes.TrimLeft(c.f.Src[c.err.End:], " \t")
		if c.err.Msg == errtext.UndefinedSymbol && len(after) > 0 && after[0] == '#' {
			return "dat: a child's constant", true
		}
	case "con":
		ls, le := c.f.LineBounds(c.err.Start)
		if objectConstant.Match(c.f.Src[ls:le]) {
			return "con: a child's constant", true
		}
	}
	return "", false
}
