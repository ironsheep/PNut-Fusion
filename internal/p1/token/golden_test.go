package token_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// exceptDir is the P1 corpus's error area.
const exceptDir = "../../../testdata/p1/EXCEPT-tests"

// lexicalCases are the cases of the error area whose golden is a lexical
// error, in a top.spin compiled with no options but -q.
var lexicalCases = []string{
	"col_tab",
	"dev_lex_error_inside",
	"lex_bin_e",
	"lex_bin_invalid",
	"lex_brace_eof",
	"lex_const_overflow",
	"lex_dblbin_invalid",
	"lex_docbrace_eof",
	"lex_error_wins",
	"lex_float_double_denormal",
	"lex_float_range",
	"lex_float_toolong",
	"lex_negcon_err",
	"lex_stray_brace",
	"lex_string_cr_cont",
	"lex_string_cr_first",
	"lex_string_empty",
	"lex_string_eof_cont",
	"lex_string_eof_first",
	"lex_sym_toolong",
	"lex_unrecognized",
}

// lexCase preprocesses and lexes a case's top.spin as a default compile
// does.
func lexCase(t *testing.T, dir string) *token.File {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(dir, "top.spin"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := preproc.Run("top.spin", src, preproc.State{}, preproc.Env{Options: preproc.OpenSpin(false)})
	if err != nil {
		t.Fatal(err)
	}
	return token.Lex("top.spin", token.FromUTF8(res.Text))
}

// report is the lexical error of f in the four lines OpenSpin prints.
func report(f *token.File) string {
	e := f.Err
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

// Each lexical error of the error area is found with the message, place, line
// and item its golden shows, or the expected file of a corrected run shows.
func TestLexicalGoldens(t *testing.T) {
	for _, name := range lexicalCases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(exceptDir, name)
			path, _ := p1corpus.Expected(filepath.Join(dir, "top.errout.GOLD"))
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			f := lexCase(t, dir)
			if f.Err == nil {
				t.Fatalf("no lexical error; golden:\n%s", want)
			}
			if got := report(f); got != string(want) {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// CON/numbers_lists has a decimal constant of 4294967296, which is refused as
// past 32 bits (ledger entry 31): its listing run's expected stdout, after the
// two lines a loud compile prints first, is the lexical error.
func TestNumbersListsOverflow(t *testing.T) {
	dir := "../../../testdata/p1/CON-tests/numbers_lists"
	b, err := os.ReadFile(filepath.Join(dir, "top.loud.v.stdout"+p1corpus.ExpectSuffix))
	if err != nil {
		t.Fatal(err)
	}
	want, ok := strings.CutPrefix(string(b), "Compiling...\ntop.spin\n")
	if !ok {
		t.Fatalf("expected stdout does not open with the loud lines:\n%s", b)
	}
	f := lexCase(t, dir)
	if f.Err == nil {
		t.Fatalf("no lexical error; want:\n%s", want)
	}
	if got := report(f); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// A file compiled as written that ends in the lead byte of a sequence of six
// is read as the character the sequence spells with 0 for its missing bytes,
// 0, which the font does not have: an unrecognized character at the lead
// byte's place (ledger entry 35). OpenSpin reads the missing bytes past the
// end of its buffer. CLI/enc_utf8_trunc is held to its expected file.
func TestTruncatedSequenceAtEnd(t *testing.T) {
	dir := "../../../testdata/p1/CLI-tests/enc_utf8_trunc"
	src, err := os.ReadFile(filepath.Join(dir, "top.spin"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(dir, "top.p.errout"+p1corpus.ExpectSuffix))
	if err != nil {
		t.Fatal(err)
	}
	text, ok := token.FromFile(src)
	if !ok {
		t.Fatal("the file is not read")
	}
	f := token.Lex("top.spin", text)
	if f.Err == nil {
		t.Fatalf("no lexical error; want:\n%s", want)
	}
	if got := report(f); got != string(want) {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
	// Every lead byte of a sequence of four or more spells a character above
	// 16 bits from its own bits, so with its missing bytes 0 it is cut to 0.
	for _, lead := range []string{"\xF0", "\xF7", "\xF8", "\xFB", "\xFC", "\xFD"} {
		f := token.Lex("top.spin", token.FromUTF8("PUB go\n  return\n"+lead))
		if f.Err == nil || f.Err.Msg != errtext.UnrecognizedChar || f.Err.Pos != (token.Pos{Line: 3, Col: 1}) {
			t.Errorf("lead byte % X at the end: %+v", lead, f.Err)
		}
	}
}

// CON/sym_256_ok has a name of 256 characters, refused at its 31st as its
// listing run's expected file shows (ledger entry 20).
func TestLongestNameCase(t *testing.T) {
	dir := "../../../testdata/p1/CON-tests/sym_256_ok"
	want, err := os.ReadFile(filepath.Join(dir, "top.v.errout"+p1corpus.ExpectSuffix))
	if err != nil {
		t.Fatal(err)
	}
	f := lexCase(t, dir)
	if f.Err == nil {
		t.Fatalf("no lexical error; want:\n%s", want)
	}
	if got := report(f); got != string(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// An indented block designator on line 1 is in the column it is in on any
// other line, so one leading space puts it in column 2 and two in column 3
// (ledger entry 32): neither is in the first column.
func TestBlockColumnCases(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		want token.Pos
	}{
		{"EXCEPT-tests/block_line1_two_spaces", token.Pos{Line: 1, Col: 3}},
		{"CON-tests/block_line1_space", token.Pos{Line: 1, Col: 2}},
	} {
		f := lexCase(t, filepath.Join("../../../testdata/p1", tc.dir))
		if f.Err != nil {
			t.Fatalf("%s: %v", tc.dir, f.Err)
		}
		if got := f.Tokens[0]; got.Name != "CON" || got.Pos != tc.want {
			t.Errorf("%s: first token %s at %+v, want CON at %+v", tc.dir, got.Name, got.Pos, tc.want)
		}
	}
}
