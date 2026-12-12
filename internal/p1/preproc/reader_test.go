package preproc_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
)

// stripped is the text of a result without the byte order marks.
func stripped(res preproc.Result) string { return strings.ReplaceAll(res.Text, mark, "") }

const topBody = "' first line is not a directive\nCON\n  v = 1\n"

// The byte order mark a file's first line begins with in the merged text is
// read past, so a directive on a file's first line is one, in the file
// preprocessed first and in an include alike, in every encoding (ledger entry
// 29). Characters are read as bytes from 0 to 255 on every host.
func TestFirstLineOfAFileCanBeADirective(t *testing.T) {
	got := plain(t, "#define Y 2\nY\n", preproc.State{}, preproc.OpenSpin(false))
	wantLines(t, got, []string{"", "2", ""})
	control := plain(t, "\n#define Y 2\nY\n", preproc.State{}, preproc.OpenSpin(false))
	wantLines(t, control, []string{"", "", "2", ""})

	files := memFS{"top.spin": "\n#include \"inc.spin\"\nY\n", "inc.spin": "#define Y 2\n"}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if !res.State.Defs.Defined("Y") || !strings.HasSuffix(res.Text, "\n2\n") {
		t.Errorf("the first line of an include was not a directive: %q", res.Text)
	}
	for _, src := range []string{"\xEF\xBB\xBF#define Y 2\nY\n", "\xFF\xFE#\x00d\x00e\x00f\x00i\x00n\x00e\x00 \x00Y\x00 \x002\x00\n\x00Y\x00\n\x00"} {
		if got := plain(t, src, preproc.State{}, preproc.OpenSpin(false)); strings.Join(got, "|") != "|2|" {
			t.Errorf("%q: lines %q", src, got)
		}
	}
}

// A file of UTF-16 with no mark is read from its first byte, so its first
// character is kept (ledger entry 39, D6): the text is that of the same file
// with its mark.
func TestUTF16WithoutMarkKeepsItsFirstCharacter(t *testing.T) {
	nomark := runCase(t, corpus("PREPROC-tests", "utf16_nobom"), predefined(), preproc.OpenSpin(false))
	const want = "' utf16 test\nCON\n  v = 1\n\nPUB main\n  return v\n"
	if got := stripped(nomark); got != want {
		t.Errorf("no mark: %q, want %q", got, want)
	}
	marked := runCase(t, corpus("PREPROC-tests", "utf16_control"), predefined(), preproc.OpenSpin(false))
	if got := stripped(marked); got != want {
		t.Errorf("with mark: %q, want %q", got, want)
	}
}

func TestUTF16EndsAtAnOddByte(t *testing.T) {
	src := "\xFF\xFEa\x00b\x00\n\x00c"
	res := runMem(t, memFS{"top.spin": src}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if got, want := stripped(res), "ab\n"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestUTF16UnitsAreUTF8(t *testing.T) {
	src := "\xFF\xFE\n\x00\xE9\x00\x34\x20\n\x00"
	res := runMem(t, memFS{"top.spin": src}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if got, want := stripped(res), "\n\xC3\xA9\xE2\x80\xB4\n"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestLatin1FirstByteIsNotConverted(t *testing.T) {
	res := runMem(t, memFS{"top.spin": "\xE9 x\n\xE9\n"}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if want := mark + "\xE9 x\n\xC3\xA9\n"; res.Text != want {
		t.Errorf("%q, want %q", res.Text, want)
	}
}

func TestUTF8MarkIsReadByte(t *testing.T) {
	res := runMem(t, memFS{"top.spin": "\xEF\xBB\xBF\xC3\xA9\n"}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if want := mark + "\xC3\xA9\n"; res.Text != want {
		t.Errorf("%q, want %q", res.Text, want)
	}
}

// The value of a define on a CRLF line ends before the line's "\r", so a line
// that uses it is still one line (ledger entry 39, D5).
func TestCRLFValueEndsBeforeTheLineEnd(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "crlf_define"), predefined(), preproc.OpenSpin(false))
	if !strings.Contains(res.Text, "  v = 5\r\n  w = undefined_symbol\r\n") {
		t.Errorf("text %q", res.Text)
	}
}

func TestNULEndsALine(t *testing.T) {
	res := runMem(t, memFS{"top.spin": "ab\x00cd\nef\n"}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	// The cut drops the line's "\n", and the next line follows at once.
	if want := mark + "abef\n"; res.Text != want {
		t.Errorf("%q, want %q", res.Text, want)
	}
}

// After the first bytes are looked at to choose the encoding, the reading
// goes on from where the text starts, never before the first byte, so a short
// file is read once, whole (ledger entry 39, D8). A file of two bytes is its
// two bytes.
func TestTwoByteIncludeIsReadOnce(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "include_2byte"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(res), topBody+"\n5\nPUB main\n  return v\n"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	control := runCase(t, corpus("PREPROC-tests", "include_3byte_control"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(control), topBody+"\n5\n\nPUB main\n  return v\n"; got != want {
		t.Errorf("control %q, want %q", got, want)
	}
}

// A file of one byte is that byte. With no line end, it runs into the next
// line of its includer, as the last line of any included file without a line
// end does (ledger entry 39, D8).
func TestOneByteInclude(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "include_1byte"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(res), topBody+"\n5PUB main\n  return v\n"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	files := memFS{"top.spin": "\n#include \"inc.spin\"\nPUB main\n", "inc.spin": "\xEF\xBB\xBF5"}
	marked := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if got, want := stripped(marked), "\n\n5PUB main\n"; got != want {
		t.Errorf("a one-character file with a mark: %q, want %q", got, want)
	}
}

// A file that is one line end is one empty line (ledger entry 39, D8).
func TestFileOfOnlyANewline(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "only_newline"), predefined(), preproc.OpenSpin(false))
	if want := mark + "\n"; res.Text != want {
		t.Errorf("%q, want %q", res.Text, want)
	}
	if want := []preproc.Origin{{File: 0, Line: 1}, {File: 0, Line: 2}}; !slices.Equal(res.Lines, want) {
		t.Errorf("lines %v, want %v", res.Lines, want)
	}
}

func TestEmptyFile(t *testing.T) {
	res := runMem(t, memFS{"top.spin": ""}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if res.Text != "" || len(res.Messages) != 0 {
		t.Errorf("text %q, messages %q", res.Text, messages(res))
	}
}

// A name that starts with an underscore is substituted, OpenSpin's own
// __SPIN__ and __TARGET__ among them (ledger entry 39, D13).
func TestUnderscoreMacroCorpusCase(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "underscore_macro"), predefined(), preproc.OpenSpin(false))
	if !strings.Contains(res.Text, "  v = 1\n") {
		t.Errorf("_X was not substituted: %q", res.Text)
	}
	got := plain(t, "\n__SPIN__ __TARGET__\n#ifdef __SPIN__\nyes\n#endif\n", predefined(), preproc.OpenSpin(false))
	wantLines(t, got, []string{"", "1 P1", "", "yes", "", ""})
}

func TestCaseSensitiveCorpusCase(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "case_sensitive"), predefined(), preproc.OpenSpin(false))
	if len(res.Messages) != 0 {
		t.Errorf("messages %q", messages(res))
	}
}

func TestMacroNonRecursiveCorpusCase(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "macro_nonrecursive"), predefined(), preproc.OpenSpin(false))
	if len(res.Messages) != 0 {
		t.Errorf("messages %q", messages(res))
	}
}

// A brace in a string or in a ' comment opens no comment, so the define after
// it is substituted, as in the cases' controls (ledger entry 39, D2 and D3).
func TestBraceCorpusCases(t *testing.T) {
	for _, name := range []string{"brace_string", "brace_string_control", "linecomment_brace", "linecomment_ctl"} {
		t.Run(name, func(t *testing.T) {
			res := runCase(t, corpus("PREPROC-tests", name), predefined(), preproc.OpenSpin(false))
			if !strings.HasSuffix(res.Text, "  return 1\n") {
				t.Errorf("X was not substituted: %q", res.Text)
			}
		})
	}
}
