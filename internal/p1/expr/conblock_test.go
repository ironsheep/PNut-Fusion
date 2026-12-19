package expr

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// corpus is the P1 corpus.
const corpus = "../../../testdata/p1"

// missingNames is Absences for a source whose names may be missing and whose
// items do not fail.
type missingNames struct{}

func (missingNames) Name(string, *token.Error) bool               { return true }
func (missingNames) Member(int, string, *token.Error) bool        { return true }
func (missingNames) NoValue(string)                               {}
func (missingNames) Failed(*token.Error, int, int, []string) bool { return false }
func (missingNames) Failure(int) (end int, failed bool)           { return 0, false }
func (missingNames) Gone(string) bool                             { return false }

// A constant is told of with the forms of its value: how it was declared, and
// what its expression, or the enumeration so far, folded. The first pass, which
// need not resolve, has none of what is folded. A constant whose expression has a
// name that is missing is not told of.
func TestFormsOfConstants(t *testing.T) {
	f := lexSrc("CON\n  a = 1 + 2\n  b = 2 * 3 + nosuch\n  c = 1.5 - 0.5\n  z\n  #2 * 3, d[1 << 2], e\n  f = g\n  g = 1\n")
	syms := symbols.NewTable()
	for _, tc := range []struct {
		pass Pass
		want []string
	}{
		{FirstPass, []string{
			"A p1 declaration CON integer value",
			"C p1 declaration CON float value",
			"Z p1 declaration CON enumerated",
			"D p1 declaration CON enumerated from #start",
			"E p1 declaration CON enumerated from #start", "E p1 declaration CON enumerated, after a [step]",
			"G p1 declaration CON integer value",
		}},
		{SecondPass, []string{
			"A p1 operator + folded integer", "A p1 declaration CON integer value",
			"C p1 operator - folded float", "C p1 declaration CON float value",
			"Z p1 declaration CON enumerated",
			"D p1 operator * folded integer", "D p1 declaration CON enumerated from #start",
			"E p1 operator * folded integer", "E p1 operator << folded",
			"E p1 declaration CON enumerated from #start", "E p1 declaration CON enumerated, after a [step]",
			"F p1 declaration CON integer value", "F p1 declaration CON value found by the second pass",
			"G p1 declaration CON integer value",
		}},
	} {
		var got []string
		_, err := ConstantsWith(f, syms, tc.pass, ConOptions{Absent: missingNames{}, Value: func(name string, v ConValue) {
			for _, k := range langform.Union(v.Forms) {
				got = append(got, name+" "+k.String())
			}
		}})
		if err != nil {
			t.Fatal(err.Msg)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("pass %v: got %q, want %q", tc.pass, got, tc.want)
		}
	}
}

// lexCase preprocesses and lexes a case's top.spin as a default compile does.
func lexCase(t *testing.T, area, name string) *token.File {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(corpus, area, name, "top.spin"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := preproc.Run("top.spin", src, preproc.State{}, preproc.Env{Options: preproc.OpenSpin(false)})
	if err != nil {
		t.Fatal(err)
	}
	f := token.Lex("top.spin", token.FromUTF8(res.Text))
	if f.Err != nil {
		t.Fatalf("%s: lexical error %v", name, f.Err)
	}
	return f
}

// twoPasses reads the CON blocks of f in both passes, as the compiler does:
// between them, between adds the symbols the compiler defines there.
func twoPasses(f *token.File, between func(*symbols.Table)) (first, second []Constant, tab *symbols.Table, err *token.Error) {
	tab = symbols.NewTable()
	if first, err = Constants(f, tab, FirstPass); err != nil {
		return first, nil, tab, err
	}
	if between != nil {
		between(tab)
	}
	second, err = Constants(f, tab, SecondPass)
	return first, second, tab, err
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

// listed is a constant as a golden listing shows it.
type listed struct {
	name  string
	float bool
	value int32
}

// listing returns the constants of an OpenSpin listing, from its symbol lines
// "TYPE: 43   VALUE: 00000007 (00000000)   NAME: C": the integer constants, 43,
// and the float constants, 44, in the order of the lines.
func listing(t *testing.T, text string) []listed {
	t.Helper()
	var out []listed
	for _, line := range strings.Split(text, "\n") {
		var typ, value, value2 uint32
		var name string
		if n, _ := fmt.Sscanf(line, "TYPE: %x VALUE: %x (%x) NAME: %s", &typ, &value, &value2, &name); n != 4 {
			continue
		}
		if typ == 0x43 || typ == 0x44 {
			out = append(out, listed{name, typ == 0x44, int32(value)})
		}
	}
	return out
}

// The constants the listings of two cases show, in their order: those the
// first pass defines, then those the second does (the method between them is
// not a constant). CON/numbers_lists has a listing golden too, but its
// 4294967296 is refused as a constant past 32 bits (ledger entry 31), so it is
// not compiled to a listing.
func TestListingGoldens(t *testing.T) {
	for _, name := range []string{"enum_forward", "rotate_ops"} {
		t.Run(name, func(t *testing.T) {
			golden, err := os.ReadFile(filepath.Join(corpus, "CON-tests", name, "top.loud.v.stdout.GOLD"))
			if err != nil {
				t.Fatal(err)
			}
			want := listing(t, string(golden))
			first, second, tab, perr := twoPasses(lexCase(t, "CON-tests", name), nil)
			if perr != nil {
				t.Fatalf("error %v", perr.Msg)
			}
			var got []listed
			for _, c := range append(first, second...) {
				got = append(got, listed{c.Name, c.Float, c.Value})
			}
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("constants %v\nwant %v", got, want)
			}
			// The table holds what was defined, in the order it was added.
			var added []string
			for _, e := range tab.Added() {
				added = append(added, e.Name)
			}
			var names []string
			for _, c := range got {
				names = append(names, c.name)
			}
			if fmt.Sprint(added) != fmt.Sprint(names) {
				t.Errorf("table holds %v, want %v", added, names)
			}
		})
	}
}

// Each error of the error area that the CON blocks and their expressions make
// is the error, at the place and with the line and item, its golden shows, or
// the expected file of a corrected run shows.
func TestErrorGoldens(t *testing.T) {
	objectO := func(tab *symbols.Table) { tab.Add("O", symbols.Obj, 3, 0) }
	for _, tc := range []struct {
		name    string
		between func(*symbols.Table)
	}{
		{"con_bad", nil},
		{"con_bad_after_symbol", nil},
		{"con_bad_element", nil},
		{"con_dup_forward", nil},
		{"con_dup_name", nil},
		{"con_enuma_mismatch", nil},
		{"con_enumx_badexpr", nil},
		{"con_enumx_mismatch", nil},
		{"con_enumx_noclose", nil},
		{"con_indented_designator", nil},
		{"con_int_float_mix", nil},
		{"con_missing_comma", nil},
		{"con_name_junk", nil},
		{"con_pound_bad", nil},
		{"con_pound_undefined", nil},
		{"con_siad_mismatch", nil},
		{"res_asm_org_in_con", nil},
		{"res_at_notdat", nil},
		{"res_at_undefined", nil},
		{"res_expect_term", nil},
		{"res_float_after_int", nil},
		{"res_floatkw_in_int", nil},
		{"res_floatkw_noclose", nil},
		{"res_floatkw_noparen", nil},
		{"res_hash_noname", nil},
		{"res_int_after_float", nil},
		{"res_intop_in_float", nil},
		{"res_obj_nohash", objectO},
		{"res_paren_noclose", nil},
		{"res_reg_in_con", nil},
		{"res_round_in_float", nil},
		{"res_round_noclose", nil},
		{"res_round_noparen", nil},
		{"res_sqrt_negative", nil},
		{"res_too_complex", nil},
		{"res_trunc_in_float", nil},
		{"res_trunc_noclose", nil},
		{"res_trunc_noparen", nil},
		{"res_undefined_symbol", nil},
		{"res_unary_intop_in_float", nil},
		{"res_unary_operand_err", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, _ := p1corpus.Expected(filepath.Join(corpus, "EXCEPT-tests", tc.name, "top.errout.GOLD"))
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			f := lexCase(t, "EXCEPT-tests", tc.name)
			_, _, _, perr := twoPasses(f, tc.between)
			if perr == nil {
				t.Fatalf("no error; golden:\n%s", want)
			}
			if got := report(f, perr); got != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// An expression OpenSpin accepts on its first pass and rejects, at the end of
// the line, only when the text after it is read: the CON error here is not
// the golden's, which is a later stage's.
func TestFirstPassAccepts(t *testing.T) {
	f := lexCase(t, "EXCEPT-tests", "con_eof")
	got, err := Constants(f, symbols.NewTable(), FirstPass)
	if err != nil || len(got) != 1 || got[0].Name != "X" {
		t.Fatalf("first pass of con_eof: %+v, %v", got, err)
	}
	if _, err := Constants(f, symbols.NewTable(), SecondPass); err == nil || err.Msg != errtext.ExpectedTerm {
		t.Fatalf("second pass of con_eof: error %v", err)
	}
}

func TestCONSemantics(t *testing.T) {
	type c = Constant
	run := func(t *testing.T, src string, between func(*symbols.Table)) (first, second []Constant) {
		t.Helper()
		first, second, _, err := twoPasses(lexSrc(src), between)
		if err != nil {
			t.Fatalf("error %q at %d:%d", err.Msg, err.Pos.Line, err.Pos.Col)
		}
		return first, second
	}
	names := func(cs []Constant) string {
		var s []string
		for _, k := range cs {
			s = append(s, k.Name+"="+strconv.Itoa(int(k.Value)))
		}
		return strings.Join(s, " ")
	}

	t.Run("enumeration", func(t *testing.T) {
		first, second := run(t, "CON\n  #1, a, b, c[2], d, e = 10, f\n  g\n", nil)
		if got := names(first); got != "A=1 B=2 C=3 D=5 E=10 F=6 G=7" || len(second) != 0 {
			t.Errorf("first pass %s; second %v", got, second)
		}
	})
	t.Run("a block starts its enumeration at 0", func(t *testing.T) {
		first, _ := run(t, "CON\n  a\n  b\nPUB main\nCON\n  c\n  d[3]\n  e\n", nil)
		if got := names(first); got != "A=0 B=1 C=0 D=1 E=4" {
			t.Errorf("first pass %s", got)
		}
	})
	t.Run("an enumeration waits for the constant it needs", func(t *testing.T) {
		first, second := run(t, "CON\n  #later, a, b\n  later = 3\n", nil)
		if names(first) != "LATER=3" || names(second) != "A=3 B=4" {
			t.Errorf("first pass %s; second %s", names(first), names(second))
		}
	})
	t.Run("a step that is not known leaves its name for the second pass", func(t *testing.T) {
		first, second := run(t, "CON\n  a[z]\n  b\n  z = 2\n", nil)
		if names(first) != "Z=2" || names(second) != "A=0 B=2" {
			t.Errorf("first pass %s; second %s", names(first), names(second))
		}
	})
	t.Run("text before the first block is a CON block", func(t *testing.T) {
		first, _ := run(t, "x = 5\ny = x + 1\n\nPUB main\n  return y\n", nil)
		if got := names(first); got != "X=5 Y=6" {
			t.Errorf("first pass %s", got)
		}
	})
	t.Run("a constant may be defined twice when the first was not resolved", func(t *testing.T) {
		first, second := run(t, "CON\n  a = b + 1\n  a = 3\n  b = 2\n", nil)
		if names(first) != "A=3 B=2" || len(second) != 0 {
			t.Errorf("first pass %s; second %s", names(first), names(second))
		}
	})
	t.Run("floats and the interface", func(t *testing.T) {
		src := "CON\n  x = 1.5\n  y = x * 2.0\n  z = round(y)\n  w = later\n  later = 1e-40\n"
		first, second := run(t, src, nil)
		at := func(name string) int { return strings.Index(src, "  "+name+" =") + 2 }
		want := []c{
			{Name: "X", Float: true, Value: int32(math.Float32bits(1.5)), Start: at("x"), End: at("x") + 1},
			{Name: "Y", Float: true, Value: int32(math.Float32bits(3)), Start: at("y"), End: at("y") + 1},
			{Name: "Z", Value: 3, Start: at("z"), End: at("z") + 1},
			{Name: "LATER", Float: true, Value: 0x000116C2, Start: at("later"), End: at("later") + 5},
		}
		if fmt.Sprint(first) != fmt.Sprint(want) {
			t.Errorf("first pass %+v\nwant %+v", first, want)
		}
		if len(second) != 1 || second[0].Name != "W" || !second[0].Float || second[0].Value != 0x000116C2 {
			t.Errorf("second pass %+v", second)
		}
	})
	t.Run("a constant of an object, once the object is known", func(t *testing.T) {
		src := "CON\n  a = o#k + 1\n  b = a * 2\n"
		first, second := run(t, src, func(tab *symbols.Table) {
			tab.Add("O", symbols.Obj, 0, 0)
			tab.Add(symbols.ObjectName("K", 0), symbols.ObjCon, 4, 0)
		})
		if names(first) != "" || names(second) != "A=5 B=10" {
			t.Errorf("first pass %s; second %s", names(first), names(second))
		}
	})
	t.Run("a lexical error is the error", func(t *testing.T) {
		_, err := Constants(lexSrc("CON\n  a = 1 `\n"), symbols.NewTable(), FirstPass)
		if err == nil || err.Msg != errtext.UnrecognizedChar {
			t.Errorf("error %v", err)
		}
	})
	t.Run("a lexical error is found wherever the pass reads", func(t *testing.T) {
		for _, tc := range []struct{ name, src string }{
			{"first element of a line", "CON\n  `\n"},
			{"first element of an expression", "CON\n  a = `\n"},
			{"element after a comma", "CON\n  a = 1, `\n"},
			{"after the last constant of a block", "CON\n  a = 1\nPUB main\n  x := `\n"},
			{"in the block before the first CON", "PUB main\n  x := `\nCON\n  a = 1\n"},
		} {
			f := lexSrc(tc.src)
			_, err := Constants(f, symbols.NewTable(), FirstPass)
			if err == nil || err.Msg != errtext.UnrecognizedChar || string(f.Src[err.Start:err.End]) != "`" {
				t.Errorf("%s: error %v", tc.name, err)
			}
		}
	})
}
