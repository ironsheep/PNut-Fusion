package compile

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/expr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// MethodSet is a set of an object's methods, by name in upper case, as
// symbols.Fold makes it, as a used set that keeps these methods and everything
// else.
type MethodSet map[string]bool

// Kept implements UsedSet.
func (s MethodSet) Kept(n dce.Node) (kept, ok bool) {
	if n.Kind != dce.Method {
		return true, true
	}
	return s[n.Name], true
}

// compileSpin compiles f, an object with no children, through its methods,
// in OpenSpin's order of stages, keeping the methods keep (nil keeps all).
func compileSpin(f *token.File, opts Options, keep MethodSet) *compiled {
	return compileSpinWith(f, spinConfig{opts: opts, keep: keep})
}

// spinConfig is what compileSpinWith compiles an object with besides its
// text.
type spinConfig struct {
	opts Options
	keep MethodSet
	// files finds the files of FILE lines.
	files func(string) ([]byte, bool)
	// children stands in for the stages that read the OBJ blocks and the
	// children's symbols, which are not compiled here: it adds the symbols of
	// the object's children after the methods are declared, as those stages
	// do, and returns how many entries of the object table it gave them.
	children func(*symbols.Table) int
	// report is Object.Report.
	report func(*token.Error) bool
	// forms makes the object's image record forms.
	forms bool
}

// compileSpinWith compiles f through its methods as compileSpin does.
func compileSpinWith(f *token.File, cfg spinConfig) *compiled {
	syms := symbols.NewTable()
	lines := &linetable.Table{}
	o := &Object{Text: f, Symbols: syms, Image: NewImage(defaultLimit, lines), Files: cfg.files, Doc: 1, Options: cfg.opts, Report: cfg.report}
	if cfg.keep != nil {
		o.Used = NewKept(cfg.keep, "test")
	}
	if cfg.forms {
		o.Image.RecordForms()
	}
	c := &compiled{f: f, lines: lines, o: o}
	if err := o.Image.Reserve(4); err != nil {
		panic(err)
	}
	children := func() *token.Error {
		if cfg.children != nil {
			for range cfg.children(syms) {
				if err := o.Image.putLong(0); err != nil {
					panic(err)
				}
			}
		}
		return nil
	}
	con := func(pass expr.Pass) func() *token.Error {
		return func() *token.Error {
			if cfg.forms {
				return o.CompileCon(pass)
			}
			_, err := expr.Constants(f, syms, pass)
			return err
		}
	}
	stages := []struct {
		name string
		run  func() *token.Error
	}{
		{"con", con(expr.FirstPass)},
		{"methods", o.DeclareMethods},
		{"obj", children},
		{"files", func() *token.Error { _, err := DatFileNames(f, syms); return err }},
		{"con", con(expr.SecondPass)},
		{"var", o.DeclareVars},
		{"dat", o.CompileDat},
		{"spin", o.CompileMethods},
	}
	for _, s := range stages {
		if err := s.run(); err != nil {
			c.stage, c.err = s.name, err
			return c
		}
	}
	return c
}

// mustCompileSpin lexes src, written with "\n" line ends, and compiles it
// through its methods, failing on an error.
func mustCompileSpin(t *testing.T, src string, keep MethodSet) *compiled {
	t.Helper()
	f := lexText(src)
	if f.Err != nil {
		t.Fatalf("lexical error %s", report(f, f.Err))
	}
	c := compileSpin(f, Options{}, keep)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	return c
}

// unhex returns the bytes the hex digits s spell, spaces ignored.
func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// checkObject checks c's image after the object's first long against the
// object golden holds, after its 16-byte header, which ends at the size its
// first word gives, and checks that the line table accounts for every byte
// after the first long, which this compile leaves unwritten: the records'
// bytes, read from the golden, are the image's, and each method's return is
// the one byte 0x32.
func checkObject(t *testing.T, c *compiled, golden []byte) {
	t.Helper()
	img := c.o.Image.Bytes()
	object := golden[goldenObject:]
	size := int(binary.LittleEndian.Uint16(object))
	if size < len(img) || size-len(img) > 3 {
		t.Fatalf("golden object of %d bytes, image of %d", size, len(img))
	}
	if !bytes.Equal(img[4:], object[4:len(img)]) {
		i := 4
		for i < len(img) && img[i] == object[i] {
			i++
		}
		t.Fatalf("image differs from offset $%X\n got % X\nwant % X", i, img[i:min(i+24, len(img))], object[i:min(i+24, len(img))])
	}
	const first = 4
	recs := c.lines.Records()
	var structure []linetable.Record
	for i := range recs {
		recs[i].Offset -= first
		if recs[i].Kind == linetable.MethodReturn {
			structure = append(structure, recs[i])
			if recs[i].Size != 1 || img[first+recs[i].Offset] != 0x32 {
				t.Errorf("%s is not a return", recs[i])
			}
		}
	}
	if err := linetable.Check(recs, img[first:], golden, goldenObject+first, lineExists(c.f), structure); err != nil {
		t.Errorf("line table: %v", err)
	}
}

// Every binary golden of the SPIN and VAR areas: its image, after the
// object's first long, and its line table. A run whose corrected compile
// writes no image is held to its expected error instead.
func TestSpinGoldens(t *testing.T) {
	var goldens []string
	for _, area := range []string{"SPIN-tests", "VAR-tests"} {
		g, err := filepath.Glob(filepath.Join(corpus, area, "*", "*.binary.GOLD"))
		if err != nil {
			t.Fatal(err)
		}
		goldens = append(goldens, g...)
	}
	// 18 of the 19 SPIN cases have a binary golden (nest_9_if_next_wrong has
	// none, ledger entry 18), and both VAR cases do.
	if len(goldens) != 20 {
		t.Fatalf("%d binary goldens, want 20", len(goldens))
	}
	for _, path := range goldens {
		dir := filepath.Dir(path)
		name := filepath.Base(filepath.Dir(dir)) + "/" + filepath.Base(dir)
		t.Run(name, func(t *testing.T) {
			f := lexSource(t, filepath.Join(dir, "top.spin"))
			c := compileSpin(f, Options{}, nil)
			expected, absent := p1corpus.Expected(path)
			if absent {
				want, err := os.ReadFile(filepath.Join(dir, "top.errout"+p1corpus.ExpectSuffix))
				if err != nil {
					t.Fatal(err)
				}
				if c.err == nil {
					t.Fatalf("no error, want:\n%s", want)
				}
				if got := report(f, c.err); got != string(want) {
					t.Errorf("%s error:\n%s\nwant:\n%s", c.stage, got, want)
				}
				return
			}
			golden, err := os.ReadFile(expected)
			if err != nil {
				t.Fatal(err)
			}
			if c.err != nil {
				t.Fatalf("%s error: %s", c.stage, report(f, c.err))
			}
			checkObject(t, c, golden)
		})
	}
}

// Every program of the PROGRAMS area whose golden is a binary and whose top
// object has no children: its image, after the object's first long, and its
// line table.
func TestProgramSpinGoldens(t *testing.T) {
	progs := programGoldens(t)
	libs := programLibs(t)
	checked := 0
	for _, p := range progs {
		golden, err := os.ReadFile(p.golden)
		if err != nil {
			t.Fatal(err)
		}
		if golden[goldenObject+3] != 0 {
			continue
		}
		checked++
		name, err := filepath.Rel(filepath.Join(corpus, "PROGRAMS"), p.top)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(name, func(t *testing.T) {
			f := lexSource(t, p.top)
			dir := filepath.Dir(p.top)
			files := folderFiles(append([]string{dir}, libs...)...)
			c := compileSpinWith(f, spinConfig{files: files})
			if c.err != nil {
				t.Fatalf("%s error: %s", c.stage, report(f, c.err))
			}
			checkObject(t, c, golden)
		})
	}
	t.Logf("%d programs, %d with no children", len(progs), checked)
}

// laterErrors are the cases of the error area, of those TestSpinErrorGoldens
// selects, whose golden error is found after the stages compiled here, or
// outside the compiler, each with where.
var laterErrors = map[string]string{
	"clk_both_freqs":           "the clock rules",
	"clk_freq_float":           "the clock rules",
	"clk_freq_without_mode":    "the clock rules",
	"clk_mode_float":           "the clock rules",
	"clk_mode_zero":            "the clock rules",
	"clk_rc_with_freq":         "the clock rules",
	"clk_two_plls":             "the clock rules",
	"clk_two_xtals":            "the clock rules",
	"clk_xinfreq_float":        "the clock rules",
	"clk_xinfreq_without_mode": "the clock rules",
	"clk_xtal_without_freq":    "the clock rules",
	"debug_not_const":          "the _DEBUG rule",
	"free_not_const":           "the _STACK and _FREE rules",
	"stack_not_const":          "the _STACK and _FREE rules",
	"stack_too_big":            "the _STACK and _FREE rules",
	"dev_archive_33":           "the DEV blocks",
	"dev_archive_badname":      "the DEV blocks",
	"dev_archive_trailing":     "the DEV blocks",
	"dev_bad_element":          "the DEV blocks",
	"dev_indented":             "the DEV blocks",
	"dev_precompile_33":        "the DEV blocks",
	"dev_precompile_badname":   "the DEV blocks",
	"dev_precompile_trailing":  "the DEV blocks",
	"var_total_overflow":       "the object's link, which adds its children's variables",
	"obj_gt64k_control":        "the program's runtime limit",
	"runtime_limit":            "the program's runtime limit",
}

// readErrors are the cases of the error area, of those TestSpinErrorGoldens
// selects, whose golden error is the command line's, which fails to read a
// file before the compiler starts: these stages find the same fault, in
// their own words.
var readErrors = map[string]string{
	"empty_top":        "the top file, which is empty",
	"dat_file_missing": "a FILE that does not exist",
}

// The error of every case of the error area that is one top.spin, with no
// child object, no #include, no lexical error and an error golden of its
// default run: the error the stages compiled here find is the golden's, or
// the expected file that stands in for a corrected run's golden, text,
// place, line and item, unless the case is one of laterErrors, which these
// stages compile without one, or of readErrors. The count of each stage's
// cases is logged.
func TestSpinErrorGoldens(t *testing.T) {
	m, err := p1corpus.ReadFile(filepath.Join(corpus, "EXCEPT-tests", "MANIFEST"))
	if err != nil {
		t.Fatal(err)
	}
	byStage := map[string]int{}
	later, read := 0, 0
	for _, tc := range m.Cases {
		if !slices.Equal(tc.Files, []string{"top.spin"}) || len(tc.Generated) != 0 ||
			!slices.ContainsFunc(tc.Runs, func(r p1corpus.Run) bool {
				return r.NoGolden == 0 && r.Top == "top.spin" && len(r.Options) == 1 && r.Has(p1corpus.Quiet)
			}) {
			continue
		}
		dir := filepath.Join(corpus, "EXCEPT-tests", tc.Name)
		path, _ := p1corpus.Expected(filepath.Join(dir, "top.errout.GOLD"))
		want, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, "top.spin"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(src, []byte("#include")) {
			continue
		}
		f := lexSource(t, filepath.Join(dir, "top.spin"))
		if f.Err != nil || slices.ContainsFunc(f.Tokens, func(tok token.Token) bool {
			return tok.Type == symbols.Block && tok.Value == symbols.BlockObj
		}) {
			continue
		}
		t.Run(tc.Name, func(t *testing.T) {
			c := compileSpinWith(f, spinConfig{files: folderFiles(dir)})
			if where, ok := laterErrors[tc.Name]; ok {
				later++
				if c.err != nil {
					t.Errorf("%s error %s; the golden's is %s's:\n%s", c.stage, report(f, c.err), where, want)
				}
				return
			}
			if _, ok := readErrors[tc.Name]; ok {
				read++
				if c.err == nil {
					t.Errorf("no error; golden:\n%s", want)
				}
				return
			}
			if c.err == nil {
				t.Fatalf("no error; golden:\n%s", want)
			}
			byStage[c.stage]++
			if got := report(f, c.err); got != string(want) {
				t.Errorf("%s error:\n%s\nwant:\n%s", c.stage, got, want)
			}
		})
	}
	if later != len(laterErrors) || read != len(readErrors) {
		t.Errorf("%d of the %d later cases and %d of the %d read cases selected", later, len(laterErrors), read, len(readErrors))
	}
	t.Logf("errors by stage: %v; found later: %d; read errors: %d", byStage, later, read)
}

// thirdPass is a method whose IF block settles only on its third pass. The
// jump at the end of the IF's body passes over a body of 62 bytes. On the
// first pass both jumps take two bytes. On the second, the jump past the
// condition's body reaches and takes one, but the jump at the end of the
// body reads the end the first pass wrote, a byte too far, and takes two. On
// the third it reads the end the second wrote, and takes one; the fourth
// pass is the third's size and ends the loop.
var thirdPass = "PUB main | x\n  if x\n    x := 1\n  else\n" + strings.Repeat("    x := 1\n", 31)

// The bytes of thirdPass are OpenSpin 1.00.81's: the IF block took four
// passes, and its final jumps are each one byte. The line table holds the
// method's entry in the method table, as the PUB's line, then the IF's line,
// its body's, the ELSE's and each line of the ELSE's body, each from the pass
// the image keeps.
func TestThirdPass(t *testing.T) {
	c := mustCompileSpin(t, thirdPass, nil)
	// OpenSpin 1.00.81 (dist/ref/openspin) compiles thirdPass to a 96-byte
	// binary whose object is these 70 bytes after its method table.
	want := slices.Concat(unhex(t, "64 0A 04 36 65 04 3E"), bytes.Repeat(unhex(t, "36 65"), 31), []byte{0x32})
	if got := c.o.Image.Bytes()[8:]; !bytes.Equal(got, want) {
		t.Errorf("code\n got % X\nwant % X", got, want)
	}
	if got := binary.LittleEndian.Uint32(c.o.Image.Bytes()[4:]); got != 0x0004_0008 {
		t.Errorf("method table entry $%08X, want $00040008", got)
	}
	if !slices.Equal(c.o.passes, []int{4}) {
		t.Errorf("passes %v, want [4]", c.o.passes)
	}
	recs := c.lines.Records()
	rec := func(line, at, size int) linetable.Record {
		return linetable.Record{File: 1, Line: line, Offset: at, Size: size, Cog: linetable.NoCog}
	}
	wantRecs := []linetable.Record{rec(1, 4, 4), rec(2, 8, 3), rec(3, 11, 2), rec(4, 13, 2)}
	for i := range 31 {
		wantRecs = append(wantRecs, rec(5+i, 15+2*i, 2))
	}
	wantRecs = append(wantRecs, linetable.Record{Kind: linetable.MethodReturn, Offset: 77, Size: 1, Cog: linetable.NoCog})
	if !slices.Equal(recs, wantRecs) {
		t.Errorf("line records\n got %v\nwant %v", recs, wantRecs)
	}
}

// edgeProgram has a local call, a call of a method whose result is used,
// COGNEW of a Spin method as a statement and as a term, a method's name in
// a string, a recursive method, and a cycle of two methods, one of which
// calls the other twice, once catching an abort.
const edgeProgram = `VAR
  long stack[20]
  word w
  byte flag

PUB main | x
  helper(1, 2)
  x := helper(3, x)
  cognew(worker(x), @stack)
  x := cognew(worker(7), @stack[10])
  x := string("ping(1)")
  loop
  pong

PRI helper(a, b) : r
  r := a + b * 2
  w := b

PRI worker(n)
  helper(n, 0)

PRI loop
  loop

PRI ping
  pong

PRI pong
  ping
  \ping
`

// The object OpenSpin 1.00.81 compiles edgeProgram to, after its first long:
// the six entries of its method table, then main, helper, worker, loop, ping
// and pong. main's string is "ping(1)", after its return, at $47.
const edgeObject = "1C 00 04 00 4F 00 00 00 5A 00 00 00 60 00 00 00 64 00 00 00 68 00 00 00" +
	"01 36 37 00 05 02 00 37 21 64 05 02 65 64 39 01 03 43 15 2C 37 22 39 01 03 38 0A DB 00 15 28 65 87 80 47 65 01 05 04 01 05 06 32 70 69 6E 67 28 31 29 00" +
	"64 68 37 00 F4 EC 61 68 A9 50 32" +
	"01 64 35 05 02 32" +
	"01 05 04 32" +
	"01 05 06 32" +
	"01 05 05 03 05 05 32"

// The edges of a small program, each once, in the order first compiled,
// with the image OpenSpin compiles: the name in the string calls nothing,
// the recursion and the cycle give one edge each, and two COGNEWs of one
// method give one.
func TestEdges(t *testing.T) {
	c := mustCompileSpin(t, edgeProgram, nil)
	if got, want := c.o.Image.Bytes()[4:], unhex(t, edgeObject); !bytes.Equal(got, want) {
		t.Errorf("object\n got % X\nwant % X", got, want)
	}
	e := func(caller, callee string, kind CallKind) Edge {
		return Edge{Caller: caller, Child: OwnObject, Callee: callee, Kind: kind}
	}
	want := []Edge{
		e("MAIN", "HELPER", Call), e("MAIN", "WORKER", CogSpin), e("MAIN", "LOOP", Call), e("MAIN", "PONG", Call),
		e("WORKER", "HELPER", Call), e("LOOP", "LOOP", Call), e("PING", "PONG", Call), e("PONG", "PING", Call),
	}
	if got := c.o.Edges.All(); !slices.Equal(got, want) {
		t.Errorf("edges\n got %v\nwant %v", got, want)
	}
	if got := c.o.Edges.From("HELPER"); len(got) != 0 {
		t.Errorf("helper calls %v", got)
	}
	if got := c.o.Edges.From("PONG"); !slices.Equal(got, []Edge{e("PONG", "PING", Call)}) {
		t.Errorf("pong calls %v", got)
	}
	var names []string
	for _, m := range c.o.Methods {
		names = append(names, m.Name)
	}
	if want := []string{"main", "helper", "worker", "loop", "ping", "pong"}; !slices.Equal(names, want) {
		t.Errorf("methods %v, want %v", names, want)
	}
}

// Reading the edges changes no byte: the methods edgeProgram's edges reach
// from its first method, fed back as the methods to keep, are all of them,
// and the object compiled with that keep-set is the object compiled with
// none, line table and edges alike.
func TestEdgesChangeNoByte(t *testing.T) {
	all := mustCompileSpin(t, edgeProgram, nil)
	reach := MethodSet{all.o.Methods[0].Key(): true}
	for queue := []string{all.o.Methods[0].Key()}; len(queue) > 0; queue = queue[1:] {
		for _, e := range all.o.Edges.From(queue[0]) {
			if !reach[e.Callee] {
				reach[e.Callee] = true
				queue = append(queue, e.Callee)
			}
		}
	}
	if len(reach) != len(all.o.Methods) {
		t.Fatalf("reached %v of %d methods", reach, len(all.o.Methods))
	}
	kept := mustCompileSpin(t, edgeProgram, reach)
	if !bytes.Equal(kept.o.Image.Bytes(), all.o.Image.Bytes()) {
		t.Errorf("image\n got % X\nwant % X", kept.o.Image.Bytes(), all.o.Image.Bytes())
	}
	if !slices.Equal(kept.lines.Records(), all.lines.Records()) {
		t.Error("line tables differ")
	}
	if !slices.Equal(kept.o.Edges.All(), all.o.Edges.All()) {
		t.Error("edges differ")
	}
}

// exprProgram has a term of each kind the method compiler compiles, the
// operators at several precedences, each form of a constant, the variables
// of each kind with indexes, sizes and bit ranges, the assignments, an IF
// chain of each condition kind, and the PASM forms of COGNEW and COGINIT.
// A term that starts with FLOAT, ROUND or TRUNC is resolved as a constant
// expression to the end of the expression it starts.
const exprProgram = `CON
  K = 300
DAT
tab     byte 1, 2, 3
tabl    long 5
PUB main | x, y[3]
  x := -5 + -x * 3 << 2
  x := @@tab + @tab + @y[1]
  x := constant(K * 2) + 1 + round(1.5) * 2 - 7
  x := float(3) + -2.0
  x := $FFFF_FF00 + $FFFF_0001 + $8000_0000 + $7FFF_FFFF + $12_3456 + 256
  y[x] := tab[2] + tabl.word[1] + byte[x][1] + spr[3] + outa[3..1] + ina[2]
  ifnot x == 1 and not y
    x~
  elseif ||x > 0
    x++
  elseifnot x
    --y[1]
  x := cogid + clkfreq + clkmode + chipver + strsize(string("ab"))
  x += 2
  cognew(@tab, 0)
  coginit(cogid, @tab, x)
  waitcnt(cnt + 100)
  return x?
`

// The object OpenSpin 1.00.81 compiles exprProgram to, after its first long:
// the method table, the DAT bytes and the method.
const exprObject = "10 00 10 00 01 02 03 00 05 00 00 00" +
	"37 41 64 E6 37 21 37 00 E3 F4 EC 65 84 08 97 00" +
	"87 08 EC 36 DF 08 EC 65 39 02 58 36 EC 37 40 EC" +
	"65 3B 3F 80 00 00 65 37 67 39 FF FE E7 EC 37 1E" +
	"EC 37 3E EC 3A 12 34 56 EC 37 07 EC 65 37 00 94" +
	"08 36 B4 0C EC 64 36 90 EC 37 21 24 EC 37 21 36" +
	"3E 94 EC 37 00 3D 92 EC 64 DD 08 64 36 FC 68 FF" +
	"F0 0B 04 66 18 04 11 64 E9 35 FA 0A 04 66 2E 04" +
	"07 64 0B 04 36 DE 08 36 3F 89 35 C0 EC 38 04 80" +
	"EC 34 80 EC 87 80 B3 16 EC 65 37 00 66 4C 34 87" +
	"08 35 2C 3F 89 87 08 64 2C 3F 91 38 64 EC 23 66" +
	"8C 33 32 61 62 00"

// exprProgram compiles to OpenSpin's bytes, and its IF chain, whose jumps
// all reach in one byte, settles on its second pass: the third pass is the
// second's size.
func TestExpressionForms(t *testing.T) {
	c := mustCompileSpin(t, exprProgram, nil)
	if got, want := c.o.Image.Bytes()[4:], unhex(t, exprObject); !bytes.Equal(got, want) {
		i := 0
		for i < min(len(got), len(want)) && got[i] == want[i] {
			i++
		}
		t.Errorf("object differs from offset $%X\n got % X\nwant % X", i+4, got[i:], want[i:])
	}
	if !slices.Equal(c.o.passes, []int{3}) {
		t.Errorf("passes %v, want [3]", c.o.passes)
	}
}

// COGINIT of a Spin method is an edge of its own kind (SPIN/coginit_sub_ok,
// whose image TestSpinGoldens checks).
func TestCogInitEdges(t *testing.T) {
	f := lexSource(t, filepath.Join(corpus, "SPIN-tests", "coginit_sub_ok", "top.spin"))
	c := compileSpin(f, Options{}, nil)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	want := []Edge{
		{Caller: "MAIN", Child: OwnObject, Callee: "WORKER", Kind: CogSpin},
		{Caller: "MAIN", Child: OwnObject, Callee: "WORKER2", Kind: CogSpin},
	}
	if got := c.o.Edges.All(); !slices.Equal(got, want) {
		t.Errorf("edges %v, want %v", got, want)
	}
}

// A method the object does not keep has no symbol, no entry and no code,
// and the method after it takes its place in the table.
func TestKeepSet(t *testing.T) {
	src := "PUB main\n  b\nPRI a\n  a\nPRI b\n  return 1\n"
	all := mustCompileSpin(t, src, nil)
	kept := mustCompileSpin(t, src, MethodSet{"MAIN": true, "B": true})
	// OpenSpin 1.00.81's objects for src, and for src without PRI a.
	if got, want := all.o.Image.Bytes()[4:], unhex(t, "10 00 00 00 14 00 00 00 18 00 00 00 01 05 03 32 01 05 02 32 36 33 32"); !bytes.Equal(got, want) {
		t.Errorf("all kept: % X, want % X", got, want)
	}
	if got, want := kept.o.Image.Bytes()[4:], unhex(t, "0C 00 00 00 10 00 00 00 01 05 02 32 36 33 32"); !bytes.Equal(got, want) {
		t.Errorf("a dropped: % X, want % X", got, want)
	}
	if _, ok := kept.o.Symbols.Find("A"); ok {
		t.Error("a dropped method has a symbol")
	}
	if a := kept.o.Methods[1]; a.Index != 0 || a.Start != 0 || a.End != 0 {
		t.Errorf("dropped method %+v", a)
	}
	if b := kept.o.Methods[2]; b.Index != 2 || b.Start != 0x10 || b.End != 0x13 {
		t.Errorf("method b %+v", b)
	}
}

// A compile of DAT blocks alone declares the methods, every one at the
// first entry's index, but enters no table and compiles no method.
func TestDatOnly(t *testing.T) {
	f := lexText("PUB main\n  b\nPRI b\n  return 1\nDAT\n  byte 7\n")
	c := compileSpin(f, Options{DatOnly: true}, nil)
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	if got := c.o.Image.Bytes(); !bytes.Equal(got, []byte{0, 0, 0, 0, 7}) {
		t.Errorf("image % X", got)
	}
	if e, _ := c.o.Symbols.Find("B"); e.Type != symbols.Sub || e.Value != 1 {
		t.Errorf("b is %+v", e)
	}
}

// The variables are laid out longs, then words, then bytes, and a variable's
// symbol holds its offset among those of its size.
func TestVarLayout(t *testing.T) {
	c := mustCompileSpin(t, "VAR\n  byte b1, b2[3]\n  long l[2]\n  word w\n  long m\nPUB main\n  b2 := w + m\n", nil)
	if c.o.Vars != (Vars{Long: 12, Word: 2, Byte: 4}) {
		t.Errorf("vars %+v", c.o.Vars)
	}
	for _, s := range []struct {
		name string
		typ  symbols.Type
		at   int32
	}{{"B1", symbols.VarByte, 0}, {"B2", symbols.VarByte, 1}, {"L", symbols.VarLong, 0}, {"W", symbols.VarWord, 0}, {"M", symbols.VarLong, 8}} {
		if e := symbol(t, c, s.name); e.Type != s.typ || e.Value != s.at {
			t.Errorf("%s is %v at %d, want %v at %d", s.name, e.Type, e.Value, s.typ, s.at)
		}
	}
	// OpenSpin 1.00.81's code: w at 12, m at 8, b2 at 12+2+1.
	if got, want := c.o.Image.Bytes()[8:], unhex(t, "A8 0C 48 EC 89 0F 32"); !bytes.Equal(got, want) {
		t.Errorf("code % X, want % X", got, want)
	}
}

// The ninth open block is refused, at the element that opens it, with the
// limit's message (ledger entry 18): OpenSpin refuses the tenth, and its
// ninth writes past its tables, so none of these cases has a golden. Each is
// held to its expected file. Eight levels compile, as SPIN/nest_8_if_next_control
// shows in TestSpinGoldens.
func TestNinthBlockLevel(t *testing.T) {
	for _, dir := range []string{
		"EXCEPT-tests/nest_if_10",
		"EXCEPT-tests/nest_case_10",
		"EXCEPT-tests/nest_repeat_10",
		"EXCEPT-tests/nest_lookup_too_deep",
		"SPIN-tests/nest_9_if_next_wrong",
	} {
		t.Run(dir, func(t *testing.T) {
			dir := filepath.Join(corpus, filepath.FromSlash(dir))
			want, err := os.ReadFile(filepath.Join(dir, "top.errout"+p1corpus.ExpectSuffix))
			if err != nil {
				t.Fatal(err)
			}
			f := lexSource(t, filepath.Join(dir, "top.spin"))
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("nine levels compiled")
			}
			if got := report(f, c.err); got != string(want) {
				t.Errorf("error\n%s\nwant\n%s", got, want)
			}
		})
	}
	var b strings.Builder
	b.WriteString("PUB main | x\n")
	for i := range 9 {
		b.WriteString(strings.Repeat("  ", i+1) + "if x\n")
	}
	b.WriteString(strings.Repeat("  ", 10) + "x := 1\n")
	f := lexText(b.String())
	c := compileSpin(f, Options{}, nil)
	want := "top.spin(10:19) : error : Limit of 8 nested blocks exceeded\nLine:\n" + strings.Repeat("  ", 9) + "if x\nOffending Item: if\n"
	if c.err == nil {
		t.Fatal("nine IFs compiled")
	}
	if got := report(f, c.err); got != want {
		t.Errorf("nine IFs:\n%s\nwant:\n%s", got, want)
	}
}

// The ninth open block is refused whatever its kind: a CASE, a REPEAT and a
// LOOKUP, which is a block of its own inside an expression, are refused as an
// IF is.
func TestNinthBlockOfEachKind(t *testing.T) {
	var nest strings.Builder
	nest.WriteString("PUB main | x\n")
	for i := range 8 {
		nest.WriteString(strings.Repeat("  ", i+1) + "if x\n")
	}
	inner := strings.Repeat("  ", 9)
	for _, tc := range []struct{ name, line string }{
		{"CASE", "case x"},
		{"REPEAT", "repeat"},
		{"LOOKUP", "x := lookup(x: 1)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText(nest.String() + inner + tc.line + "\n")
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("nine levels compiled")
			}
			if c.err.Msg != errtext.TooManyNestedBlocks || c.err.Pos.Line != 10 {
				t.Errorf("%s error %s", c.stage, report(f, c.err))
			}
		})
	}
}

// The open blocks share 256 slots, of which a CASE takes 65, an IF 19, a
// REPEAT 3 and a LOOKUP 1; the block that makes the slots in use 256 is
// refused. Three CASEs, three IFs and a REPEAT use 255 and compile; a LOOKUP
// inside them, the eighth block, makes 256.
func TestBlockSlotLimit(t *testing.T) {
	nest := func(blocks []string, inner string) string {
		var b strings.Builder
		b.WriteString("PUB main | x\n")
		depth := 1
		for _, block := range blocks {
			b.WriteString(strings.Repeat("  ", depth) + block + "\n")
			depth++
			if strings.HasPrefix(block, "case") {
				b.WriteString(strings.Repeat("  ", depth) + "1:\n")
				depth++
			}
		}
		b.WriteString(strings.Repeat("  ", depth) + inner + "\n")
		return b.String()
	}
	blocks := []string{"case x", "case x", "case x", "if x", "if x", "if x", "repeat"}
	mustCompileSpin(t, nest(blocks, "x := 1"), nil)

	for _, tc := range []struct {
		name   string
		blocks []string
		inner  string
	}{
		{"255 slots and a LOOKUP", blocks, "x := lookup(x: 1)"},
		{"four CASEs", []string{"case x", "case x", "case x", "case x"}, "x := 1"},
	} {
		f := lexText(nest(tc.blocks, tc.inner))
		c := compileSpin(f, Options{}, nil)
		if c.err == nil || c.err.Msg != errtext.BlockNestOverflow {
			t.Errorf("%s: %s error %v, want %q", tc.name, c.stage, c.err, errtext.BlockNestOverflow)
		}
	}
}

// The list of PUB methods and constants holds 8,192 bytes: each constant takes
// its name and five, each PUB its name and one. 910 constants of four
// characters and a PUB of one fill it exactly; one byte more is refused, at the
// constant or the method that does not fit.
func TestPubConListLimit(t *testing.T) {
	object := func(constants int, pub string) string {
		var b strings.Builder
		b.WriteString("CON\n")
		for i := range constants {
			fmt.Fprintf(&b, "  c%03d = %d\n", i, i)
		}
		b.WriteString("PUB " + pub + "\n  return 0\n")
		return b.String()
	}
	// declare reads the constants and declares the methods, the two stages that
	// fill the list, and returns the first error.
	declare := func(src string) *token.Error {
		lines := &linetable.Table{}
		o := &Object{Text: lexText(src), Symbols: symbols.NewTable(), Image: NewImage(defaultLimit, lines), Doc: 1}
		if err := o.Image.Reserve(4); err != nil {
			t.Fatal(err)
		}
		if err := o.CompileCon(expr.FirstPass); err != nil {
			return err
		}
		return o.DeclareMethods()
	}
	if err := declare(object(910, "m")); err != nil {
		t.Errorf("a list of 8,192 bytes: %s", err.Msg)
	}
	for _, tc := range []struct{ name, src string }{
		{"911 constants", object(911, "m")},
		{"a PUB of two characters", object(910, "mm")},
	} {
		if err := declare(tc.src); err == nil || err.Msg != errtext.PubConListOverflow {
			t.Errorf("%s: error %v, want %q", tc.name, err, errtext.PubConListOverflow)
		}
	}
}

// A CASE has 64 case lines at most besides OTHER; the 65th is refused, blaming
// its value.
func TestCaseCountLimit(t *testing.T) {
	cases := func(n int) string {
		var b strings.Builder
		b.WriteString("PUB main | x\n  case x\n")
		for i := range n {
			fmt.Fprintf(&b, "    %d: x := 1\n", i)
		}
		return b.String()
	}
	mustCompileSpin(t, cases(64), nil)
	f := lexText(cases(65))
	c := compileSpin(f, Options{}, nil)
	if c.err == nil || c.err.Msg != errtext.TooManyCases {
		t.Fatalf("%s error %v, want %q", c.stage, c.err, errtext.TooManyCases)
	}
	if got := string(f.Src[c.err.Start:c.err.End]); got != "64" || c.err.Pos.Line != 67 {
		t.Errorf("blames %q at line %d, want 64 at line 67", got, c.err.Pos.Line)
	}
}

// A name the object does not define is refused in every place an expression
// reads one: after a binary operator, after a unary one, in parentheses, after
// @@, in the argument of a call, and in the value of a RETURN.
func TestUndefinedNameInEachPlaceOfAnExpression(t *testing.T) {
	for _, expr := range []string{
		"1 + nothing", "1 * 2 + nothing", "- nothing", "(nothing)", "(1 + nothing)", "@@nothing", "!nothing",
		"main(nothing)", "lookup(1: nothing)", "||nothing", "(x := nothing)", "(x += nothing)",
	} {
		t.Run(expr, func(t *testing.T) {
			f := lexText("PUB main | x\n  x := " + expr + "\n")
			c := compileSpin(f, Options{}, nil)
			if c.err == nil || c.err.Pos.Line != 2 {
				t.Errorf("%s error %v, want one at line 2", c.stage, c.err)
			}
		})
	}
}

// A local array whose size has no closing bracket is refused where the method
// is declared.
func TestLocalArrayWithNoClosingBracket(t *testing.T) {
	f := lexText("PUB main | a[3\n")
	c := compileSpin(f, Options{}, nil)
	if c.err == nil || c.err.Msg != errtext.ExpectedRightBracket {
		t.Errorf("%s error %v, want %q", c.stage, c.err, errtext.ExpectedRightBracket)
	}
}

// An error in the body of an ELSE, or of the OTHER of a CASE, is found where the
// body is: the line of the name the body does not define.
func TestErrorInTheLastBodyOfABlock(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"ELSE", "PUB main | x\n  if x\n    x := 1\n  else\n    x := nothing\n"},
		{"OTHER", "PUB main | x\n  case x\n    1: x := 1\n    other: x := nothing\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText(tc.src)
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("a body with an undefined name compiled")
			}
			if line := strings.Count(tc.src, "\n"); c.err.Pos.Line != line {
				t.Errorf("%s error %s, want it at line %d", c.stage, report(f, c.err), line)
			}
		})
	}
}

// The 257th STRING of a method is refused, at the "(" after its STRING, with
// the limit's message (ledger entry 19): OpenSpin refuses the 258th, and its
// 257th writes past its tables, so none of these cases has a golden. Each is
// held to its expected file; 256 strings compile.
func TestStringCountLimit(t *testing.T) {
	for _, name := range []string{"string_count_257", "string_count_258", "string_too_many"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(corpus, "EXCEPT-tests", name)
			want, err := os.ReadFile(filepath.Join(dir, "top.errout"+p1corpus.ExpectSuffix))
			if err != nil {
				t.Fatal(err)
			}
			f := lexSource(t, filepath.Join(dir, "top.spin"))
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("compiled")
			}
			if got := report(f, c.err); got != string(want) {
				t.Errorf("error\n%s\nwant\n%s", got, want)
			}
		})
	}
	strs := func(n int) string {
		return "PUB main | x\n" + strings.Repeat("  x := string(\"a\")\n", n)
	}
	if c := compileSpin(lexText(strs(256)), Options{}, nil); c.err != nil {
		t.Errorf("256 strings: %s", report(c.f, c.err))
	}
	f := lexText(strs(257))
	c := compileSpin(f, Options{}, nil)
	want := "top.spin(258:14) : error : Too many string constants\nLine:\n  x := string(\"a\")\nOffending Item: (\n"
	if c.err == nil {
		t.Fatal("257 strings compiled")
	}
	if got := report(f, c.err); got != want {
		t.Errorf("257 strings:\n%s\nwant:\n%s", got, want)
	}
}

// A string whose 0 the full pool has no room for fails nothing itself: the
// next constant expression fails, here the first character of the next
// string, with the pool's error (EXCEPT/string_chars_overflow).
func TestStringPoolOverflow(t *testing.T) {
	dir := filepath.Join(corpus, "EXCEPT-tests", "string_chars_overflow")
	want := errorGolden(t, dir, 0)
	f := lexSource(t, filepath.Join(dir, "top.spin"))
	c := compileSpin(f, Options{}, nil)
	if c.err == nil {
		t.Fatalf("no error; golden:\n%s", want)
	}
	if got := report(f, c.err); c.stage != "spin" || got != want {
		t.Errorf("%s error:\n%s\nwant:\n%s", c.stage, got, want)
	}
}

// The pool's error waits for a constant expression in a later method too:
// the size of a local array, here, which fails at its first term, past the
// "+" before it. The pool's 32768 bytes are 127 strings of 255 characters,
// each with its 0, and one of 256, whose 0 has no room. The text and place
// are OpenSpin 1.00.81's.
func TestStringPoolOverflowPending(t *testing.T) {
	var b strings.Builder
	b.WriteString("PUB a | x\n")
	for range 127 {
		b.WriteString("  x := string(\"" + strings.Repeat("a", 255) + "\")\n")
	}
	b.WriteString("  x := string(\"" + strings.Repeat("a", 256) + "\")\n")
	b.WriteString("PUB b | y[+2 * 3]\n")
	f := lexText(b.String())
	c := compileSpin(f, Options{}, nil)
	if c.err == nil {
		t.Fatal("no error")
	}
	want := "top.spin(130:12) : error : Too many string constant characters\nLine:\nPUB b | y[+2 * 3]\nOffending Item: 2\n"
	if got := report(f, c.err); c.stage != "spin" || got != want {
		t.Errorf("%s error:\n%s\nwant:\n%s", c.stage, got, want)
	}
}

// TestStringPoolOverflowPendingFirstTerm checks what the pending error of a
// full string pool blames for each kind of first term of the next constant
// expression, as OpenSpin d1991aa reports them.
func TestStringPoolOverflowPendingFirstTerm(t *testing.T) {
	cases := []struct{ size, want string }{
		{"+2 * 3", "top.spin(130:12) : error : Too many string constant characters\nLine:\nPUB b | y[+2 * 3]\nOffending Item: 2\n"},
		{"(2 * 3)", "top.spin(130:14) : error : Expected \")\"\nLine:\nPUB b | y[(2 * 3)]\nOffending Item: *\n"},
		{"-2 + 8", "top.spin(130:12) : error : Too many string constant characters\nLine:\nPUB b | y[-2 + 8]\nOffending Item: 2\n"},
		{"!0 & 3", "top.spin(130:12) : error : Too many string constant characters\nLine:\nPUB b | y[!0 & 3]\nOffending Item: 0\n"},
	}
	for _, tc := range cases {
		var b strings.Builder
		b.WriteString("PUB a | x\n")
		for range 127 {
			b.WriteString("  x := string(\"" + strings.Repeat("a", 255) + "\")\n")
		}
		b.WriteString("  x := string(\"" + strings.Repeat("a", 256) + "\")\n")
		b.WriteString("PUB b | y[" + tc.size + "]\n")
		f := lexText(b.String())
		c := compileSpin(f, Options{}, nil)
		if c.err == nil {
			t.Errorf("%s: no error", tc.size)
			continue
		}
		if got := report(f, c.err); got != tc.want {
			t.Errorf("%s:\n%s\nwant:\n%s", tc.size, got, tc.want)
		}
	}
}

// flowProgram has each form of CASE, REPEAT, NEXT and QUIT, and each LOOKUP
// and LOOKDOWN: a CASE of values, ranges and OTHER, holding a REPEAT that
// ends in WHILE and holds a CASE whose lines are NEXT and QUIT; REPEAT WHILE,
// REPEAT UNTIL, REPEAT n with QUIT and NEXT, REPEAT FROM TO with and without
// STEP, and a REPEAT that ends in UNTIL and holds a QUIT.
const flowProgram = `PUB main | x, i
  case x
    1, 3..5:
      x := 1
    7:
      repeat
        case i
          2: next
          3: quit
        i++
      while i < 10
    other:
      x := 2
  repeat while x < 5
    x++
    if x == 3
      next
  repeat until x == 0
    x--
  repeat 4
    i++
    if i > 9
      quit
    next
  repeat i from 1 to 10 step 2
    x += i
    if x > 20
      quit
  repeat i from x to 0
    next
  x := lookup(i: 10, 20, 30..32) + lookupz(i: 5) + lookdown(x: 1..3, 9) + lookdownz(x: 7, 8)
  repeat
    quit
  until x
`

// The object OpenSpin 1.00.81 compiles flowProgram to, after its first long.
const flowObject = "08 00 08 00" +
	"38 40 64 36 0D 0E 37 21 38 05 0E 08 37 22 0D 07 37 00 65 0C 36 65 0C 38" +
	"37 68 37 00 0D 05 37 21 0D 07 0C 37 02 14 04 09 0C 37 02 14 04 09 0C 6A" +
	"2E 68 38 0A F9 0B 60 0C 64 38 05 F9 0A 0C 66 2E 64 37 21 FC 0A 02 04 70" +
	"04 6E 64 35 FC 0B 04 66 3E 04 77 37 01 08 0E 6A 2E 68 38 09 FA 0A 02 0B" +
	"04 04 00 09 72 36 69 68 66 4C 64 38 14 FA 0A 02 04 08 37 00 36 38 0A 6A" +
	"06 6D 64 69 04 00 64 35 6A 02 79 36 38 9B 68 38 0A 10 38 14 10 38 1E 37" +
	"04 12 0F 35 38 A3 68 38 05 10 0F EC 36 38 B0 64 36 37 21 13 38 09 11 0F" +
	"EC 35 38 BC 64 37 22 11 37 02 11 0F EC 65 04 03 64 0A 7B 32"

// flowProgram compiles to OpenSpin's bytes, and its line table accounts for
// every byte of its method.
func TestFlowForms(t *testing.T) {
	c := mustCompileSpin(t, flowProgram, nil)
	got, want := c.o.Image.Bytes()[4:], unhex(t, flowObject)
	if !bytes.Equal(got, want) {
		i := 0
		for i < min(len(got), len(want)) && got[i] == want[i] {
			i++
		}
		t.Fatalf("object differs from offset $%X\n got % X\nwant % X", i+4, got[i:], want[i:])
	}
	golden := slices.Concat(make([]byte, goldenObject+4), want)
	binary.LittleEndian.PutUint16(golden[goldenObject:], uint16(len(golden)-goldenObject))
	checkObject(t, c, golden)
}

// childProgram calls the methods of two child objects, one an array, with
// and without an index, for their results and not, catching an abort, and
// reads their constants.
const childProgram = `OBJ
  c : "child"
  arr[3] : "child2"
PUB main | x
  c.start(1, 2)
  x := c.start(3, 4)
  arr[x].halt
  x := arr[1].go(x) + c#K + arr#N
  \c.stop
  x := \arr[2].halt
  x := c#F
  c.start(x, c.start(1, 1))
`

// childInterface stands in for the children of childProgram, as OpenSpin
// would enter them, child.spin and child2.spin:
//
//	CON                      CON
//	  K = 5                    N = 300
//	  F = 1.5                PUB go(a)
//	PUB start(a, b)            return a
//	  return a + b           PUB halt
//	PUB stop
//
// c is file 0 and takes entry 2 of the object table, after main's; arr is
// file 1 and takes entries 3 to 5.
func childInterface(syms *symbols.Table) int {
	syms.Add("C", symbols.Obj, 0<<8|2, 0)
	syms.Add("ARR", symbols.Obj, 1<<8|3, 0)
	syms.Add(symbols.ObjectName("K", 0), symbols.ObjCon, 5, 0)
	syms.Add(symbols.ObjectName("F", 0), symbols.ObjConFloat, 0x3FC0_0000, 0)
	syms.Add(symbols.ObjectName("START", 0), symbols.ObjPub, 2<<8|1, 0)
	syms.Add(symbols.ObjectName("STOP", 0), symbols.ObjPub, 0<<8|2, 0)
	syms.Add(symbols.ObjectName("N", 1), symbols.ObjCon, 300, 0)
	syms.Add(symbols.ObjectName("GO", 1), symbols.ObjPub, 1<<8|1, 0)
	syms.Add(symbols.ObjectName("HALT", 1), symbols.ObjPub, 0<<8|2, 0)
	return 4
}

// The calls of child methods compile to OpenSpin's bytes, and each gives one
// edge to its child's method, of the kind its index says.
func TestChildCalls(t *testing.T) {
	f := lexText(childProgram)
	c := compileSpinWith(f, spinConfig{children: childInterface})
	if c.err != nil {
		t.Fatalf("%s error: %s", c.stage, report(f, c.err))
	}
	// OpenSpin 1.00.81 compiles main, with the children above, to these
	// bytes, after the object's five table entries.
	want := unhex(t, "01 36 37 00 06 02 01 00 37 21 37 01 06 02 01 65 01 64 07 03 02"+
		"00 64 36 07 03 01 38 05 EC 39 01 2C EC 65 03 06 02 02"+
		"02 37 00 07 03 02 65 3B 3F C0 00 00 65 01 64 00 36 36 06 02 01 06 02 01 32")
	if got := c.o.Image.Bytes()[24:]; !bytes.Equal(got, want) {
		t.Errorf("code\n got % X\nwant % X", got, want)
	}
	e := func(child int, callee string, kind CallKind) Edge {
		return Edge{Caller: "MAIN", Child: child, Callee: callee, Kind: kind}
	}
	wantEdges := []Edge{
		e(0, "START", CallChild), e(1, "HALT", CallChildIndexed), e(1, "GO", CallChildIndexed), e(0, "STOP", CallChild),
	}
	if got := c.o.Edges.All(); !slices.Equal(got, wantEdges) {
		t.Errorf("edges\n got %v\nwant %v", got, wantEdges)
	}
}

// A child's symbol is found only under its own object: a name that is not
// one of its methods, or one of its constants, is refused at the name. Each
// text and column is OpenSpin 1.00.81's for the statement, with the children
// childInterface stands in for.
func TestChildSymbolErrors(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		msg       errtext.Error
		col       int
	}{
		{"constant as method", "c.K", errtext.ExpectedSubroutineName, 5},
		{"other child's method", "c.go(1)", errtext.ExpectedSubroutineName, 5},
		{"method as constant", "x := c#stop", errtext.ExpectedConstantName, 10},
		{"index before constant", "x := arr[1]#N", errtext.ExpectedDot, 14},
		{"number as method", "c.5", errtext.ExpectedSubroutineName, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText("PUB main | x\n  " + tc.src + "\n")
			c := compileSpinWith(f, spinConfig{children: childInterface})
			if c.err == nil {
				t.Fatal("no error")
			}
			if c.err.Msg != tc.msg || c.err.Pos.Line != 2 || c.err.Pos.Col != tc.col {
				t.Errorf("%s error %s", c.stage, report(f, c.err))
			}
		})
	}
}

// A negative count of a VAR array or a local array is refused as a count past
// its limit, blaming the count (ledger entry 11). OpenSpin takes the count as
// a size, and lays the variables out with it.
func TestNegativeArrayCounts(t *testing.T) {
	for _, tc := range []struct {
		name, src string
		msg       errtext.Error
		line, col int
	}{
		{"VAR array", "VAR\n  long a[-1]\nPUB main\n", errtext.TooMuchVariableSpace, 2, 10},
		{"VAR byte array", "VAR\n  byte a[-4]\nPUB main\n", errtext.TooMuchVariableSpace, 2, 10},
		{"local array", "PUB a\nPRI b | x[-1]\n", errtext.TooManyLocals, 2, 11},
		{"local array after another", "PUB a\nPRI b | y[4], x[-1]\n", errtext.TooManyLocals, 2, 17},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText(tc.src)
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("no error")
			}
			if c.err.Msg != tc.msg || c.err.Pos.Line != tc.line || c.err.Pos.Col != tc.col {
				t.Errorf("%s error %s", c.stage, report(f, c.err))
			}
		})
	}
	for _, src := range []string{"VAR\n  long a[0]\nPUB main\n", "PUB a | x[1]\n"} {
		if c := compileSpin(lexText(src), Options{}, nil); c.err != nil {
			t.Errorf("%q: %s", src, report(c.f, c.err))
		}
	}
}

// Errors of the declarations and the statements, each with the text and the
// place OpenSpin 1.00.81 reports for the source, a column on line 1 counted as
// on every other line (ledger entry 32).
func TestMethodDeclarationErrors(t *testing.T) {
	for _, tc := range []struct {
		name, src, stage string
		msg              errtext.Error
		line, col        int
	}{
		{"no PUB", "PRI a\n", "methods", errtext.NoPubMethods, 2, 1},
		{"name taken", "CON\n  a = 1\nPUB a\n", "methods", errtext.ExpectedUniqueSubroutineName, 3, 5},
		{"16 parameters", "PUB a(p1,p2,p3,p4,p5,p6,p7,p8,p9,p10,p11,p12,p13,p14,p15,p16)\n", "methods", errtext.TooManyParameters, 1, 58},
		{"parameter twice", "PUB a(p, p)\n", "spin", errtext.ExpectedUniqueParameterName, 1, 10},
		{"no pipe", "PUB a x\n", "methods", errtext.ExpectedPipeOrEnd, 1, 7},
		{"no operator", "PUB a | x\n  x\n", "spin", errtext.VariableNeedsOperator, 2, 3},
		{"not a statement", "PUB a\n  7\n", "spin", errtext.ExpectedInstructionOrVariable, 2, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText(tc.src)
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("no error")
			}
			if c.stage != tc.stage || c.err.Msg != tc.msg || c.err.Pos.Line != tc.line || c.err.Pos.Col != tc.col {
				t.Errorf("%s error %s", c.stage, report(f, c.err))
			}
		})
	}
}

// A lexical error in a method's body, in a DAT block or in any other block is
// found by the first reading of the CON blocks, which reads every element of
// the text, before any later stage reads the element.
func TestLexicalErrorIsFoundByTheFirstConReading(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"statement", "PUB main | x\n  x := `\n"},
		{"condition", "PUB main | x\n  if `\n    x := 1\n"},
		{"case line", "PUB main | x\n  case x\n    `\n"},
		{"repeat form", "PUB main | x\n  repeat `\n"},
		{"call", "PUB main\n  main(`)\n"},
		{"DAT line", "PUB main\n  return 0\nDAT\n  byte `\n"},
		{"FILE line", "PUB main\n  return 0\nDAT\n  FILE `\n"},
		{"VAR line", "PUB main\n  return 0\nVAR\n  long `\n"},
		{"second method", "PUB main\n  return 0\nPRI other\n  return `\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lexText(tc.src)
			c := compileSpin(f, Options{}, nil)
			if c.err == nil {
				t.Fatal("no error")
			}
			if c.stage != "con" || c.err.Msg != errtext.UnrecognizedChar || string(f.Src[c.err.Start:c.err.End]) != "`" {
				t.Errorf("%s error %s", c.stage, report(f, c.err))
			}
		})
	}
}

// DatFileNames, given a text that no earlier stage has read, reports a lexical
// error in a DAT block, in a line of any kind and in the name of a FILE line.
func TestDatFileNamesFindsALexicalError(t *testing.T) {
	for _, src := range []string{"DAT\n  byte `\n", "DAT\n  FILE `\n"} {
		f := lexText(src)
		names, err := DatFileNames(f, symbols.NewTable())
		if err == nil || err.Msg != errtext.UnrecognizedChar || len(names) != 0 {
			t.Errorf("%q: names %q, error %v", src, names, err)
		}
	}
}

// An image refuses the byte after its limit, whether it is written as a byte,
// as a long or as the room for the tables, with the limit's message; so does
// the method table, which enters a long for each method.
func TestImageLimit(t *testing.T) {
	want := errtext.ObjectExceeds(6)
	img := NewImage(6, nil)
	if err := img.Reserve(4); err != nil {
		t.Fatalf("Reserve(4) = %v", err)
	}
	if err := img.putLong(0); !errors.Is(err, want) {
		t.Errorf("putLong over the limit = %v, want %v", err, want)
	}
	if got := img.Len(); got != 6 {
		t.Errorf("image holds %d bytes after a long that did not fit, want 6", got)
	}
	if err := img.Reserve(1); !errors.Is(err, want) {
		t.Errorf("Reserve over the limit = %v, want %v", err, want)
	}

	f := lexText("PUB main\n  return 0\n")
	o := &Object{Text: f, Symbols: symbols.NewTable(), Image: NewImage(3, nil)}
	err := o.DeclareMethods()
	if err == nil || err.Msg != errtext.ObjectExceeds(3) {
		t.Errorf("a method table past the image's limit: %v", err)
	}
}

// A call kind that has no name is named by its number.
func TestCallKindString(t *testing.T) {
	for k, want := range map[CallKind]string{Call: "call", CogSpin: "cog start", CallKind(9): "call kind 9"} {
		if got := k.String(); got != want {
			t.Errorf("CallKind(%d) = %q, want %q", k, got, want)
		}
	}
}

// A compile of DAT blocks alone writes no listing and no documentation.
func TestDatOnlyWritesNoListing(t *testing.T) {
	o := &Object{Text: lexText("PUB main\n  return 0\n"), Symbols: symbols.NewTable(), Options: Options{DatOnly: true, Doc: true}}
	if err := o.PrintObject(); err != nil {
		t.Errorf("PrintObject = %v", err)
	}
	if err := o.Document(); err != nil || o.Documentation != nil {
		t.Errorf("Document = %v, documentation %v", err, o.Documentation)
	}
}
