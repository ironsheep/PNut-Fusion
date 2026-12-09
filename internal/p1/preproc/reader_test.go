package preproc_test

import (
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
)

// stripped is the text of a result without the byte order marks.
func stripped(res preproc.Result) string { return strings.ReplaceAll(res.Text, mark, "") }

const topBody = "' first line is not a directive\nCON\n  v = 1\n"

func TestFirstLineOfAFileIsNeverADirective(t *testing.T) {
	got := plain(t, "#define Y 2\nY\n", preproc.State{}, preproc.OpenSpin(false))
	wantLines(t, got, []string{"#define Y 2", "Y", ""})
	control := plain(t, "\n#define Y 2\nY\n", preproc.State{}, preproc.OpenSpin(false))
	wantLines(t, control, []string{"", "", "2", ""})

	files := memFS{"top.spin": "\n#include \"inc.spin\"\nY\n", "inc.spin": "#define Y 2\n"}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if res.State.Defs.Defined("Y") {
		t.Error("the first line of an include was a directive")
	}
}

func TestUTF16WithoutMarkLosesItsFirstCharacter(t *testing.T) {
	nomark := runCase(t, corpus("PREPROC-tests", "utf16_nobom"), predefined(), preproc.OpenSpin(false))
	const rest = " utf16 test\nCON\n  v = 1\n\nPUB main\n  return v\n"
	if got := stripped(nomark); got != rest {
		t.Errorf("no mark: %q, want %q", got, rest)
	}
	marked := runCase(t, corpus("PREPROC-tests", "utf16_control"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(marked), "'"+rest; got != want {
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

func TestCRLFValueKeepsItsCarriageReturn(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "crlf_define"), predefined(), preproc.OpenSpin(false))
	if !strings.Contains(res.Text, "  v = 5\r\r\n") {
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

// A file of two bytes is read back from its start after the sniff, and its
// first byte comes twice.
func TestTwoByteIncludeRepeatsItsFirstByte(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "include_2byte"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(res), topBody+"\n55\nPUB main\n  return v\n"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	control := runCase(t, corpus("PREPROC-tests", "include_3byte_control"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(control), topBody+"\n5\n\nPUB main\n  return v\n"; got != want {
		t.Errorf("control %q, want %q", got, want)
	}
}

// A file of one byte is read back before its start. What lies there is read as
// a NUL, which ends the line and takes its "\n" with it.
func TestOneByteIncludeStepsBackPastTheStart(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "include_1byte"), predefined(), preproc.OpenSpin(false))
	if got, want := stripped(res), topBody+"\n5PUB main\n  return v\n"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestFileOfOnlyANewline(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "only_newline"), predefined(), preproc.OpenSpin(false))
	if want := mark + "\n\n"; res.Text != want {
		t.Errorf("%q, want %q", res.Text, want)
	}
}

func TestEmptyFile(t *testing.T) {
	res := runMem(t, memFS{"top.spin": ""}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if res.Text != "" || len(res.Messages) != 0 {
		t.Errorf("text %q, messages %q", res.Text, messages(res))
	}
}

func TestUnderscoreMacroCorpusCase(t *testing.T) {
	res := runCase(t, corpus("PREPROC-tests", "underscore_macro"), predefined(), preproc.OpenSpin(false))
	if !strings.Contains(res.Text, "  v = _X\n") {
		t.Errorf("_X was substituted: %q", res.Text)
	}
	got := plain(t, "\n__SPIN__ __TARGET__\n#ifdef __SPIN__\nyes\n#endif\n", predefined(), preproc.OpenSpin(false))
	wantLines(t, got, []string{"", "__SPIN__ __TARGET__", "", "yes", "", ""})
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

func TestBraceCorpusCases(t *testing.T) {
	for _, tt := range []struct {
		name      string
		inComment int
	}{
		{"brace_string", 1},
		{"brace_string_control", 0},
		{"linecomment_brace", 1},
		{"linecomment_ctl", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := runCase(t, corpus("PREPROC-tests", tt.name), predefined(), preproc.OpenSpin(false))
			if res.State.InComment != tt.inComment {
				t.Errorf("InComment %d, want %d", res.State.InComment, tt.inComment)
			}
		})
	}
}
