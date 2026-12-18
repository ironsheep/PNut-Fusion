package regress

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// includeTop and includeInc are a P1 top that includes a file on its line 4,
// with a missing name on its line 7, and the included file, with one on its
// line 3. OpenSpin's text of the top is its lines 1 to 3, the #include line
// made empty, inc.spin's three lines (5 to 7), then the top's lines 5 to 8
// (8 to 11).
const (
	includeTop = "CON\n  A = 5\n\n#include \"inc.spin\"\n\nPUB main | x\n  x := nosuch1\n  x := helper(A)\n"
	includeInc = "PRI helper(v) : r\n  r := v * 2\n  r := nosuch2 + v\n"
)

// fakeOpenSpin stands in for OpenSpin with its D9: it reads the top as its
// preprocessor does, an #include line made empty and the included file's lines
// after it, and reports the line of that text that holds "nosuch1", else the
// one that holds "nosuch2" (the PUB method's error, then the PRI's, in the
// order OpenSpin compiles them), on stdout in OpenSpin's form, at its line in
// the text and with the top's name. A text with neither compiles.
type fakeOpenSpin struct{}

func (fakeOpenSpin) Name() string { return "fake OpenSpin" }

func (fakeOpenSpin) Run(dir string, args []string) Result {
	top := args[len(args)-1]
	var text []string
	var read func(name string) error
	read = func(name string) error {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		for line := range strings.Lines(string(data)) {
			line = strings.TrimSuffix(line, "\n")
			if inc, ok := strings.CutPrefix(line, "#include "); ok {
				text = append(text, "")
				if err := read(strings.Trim(inc, `"`)); err != nil {
					return err
				}
				continue
			}
			text = append(text, line)
		}
		return nil
	}
	if err := read(top); err != nil {
		return Result{ExitCode: 2, Stderr: []byte(err.Error())}
	}
	for _, word := range []string{"nosuch1", "nosuch2"} {
		for i, line := range text {
			if strings.Contains(line, word) {
				return Result{ExitCode: 1, Stdout: fmt.Appendf(nil, "%s(%d:8) : error : Expected an expression term\nLine:\n%s\n", filepath.Join(dir, top), i+1, line)}
			}
		}
	}
	return Result{}
}

// writeP1Area writes a P1 multi-error area of manifest and files, with the
// committed ledger beside it, and loads it for suite.
func writeP1Area(t *testing.T, suite MultiErrorSuite, manifest string, files map[string]string) (*multiErrorArea, error) {
	t.Helper()
	dir := writeArea(t, manifest, files)
	ledger, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(TargetP1.Root), p1corpus.LedgerName))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), p1corpus.LedgerName), ledger, 0o644); err != nil {
		t.Fatal(err)
	}
	return loadMultiErrorArea(suite, dir)
}

// includeArea is a P1 area of one case, c, of includeTop and includeInc, whose
// run carries the marks marks, with the steps of its two errors.
func includeArea(t *testing.T, marks string, files map[string]string) (*multiErrorArea, error) {
	t.Helper()
	all := map[string]string{"c/top.spin": includeTop, "c/inc.spin": includeInc}
	for k, v := range files {
		all[k] = v
	}
	manifest := "case c\n\tfile inc.spin\n\tfile top.spin\n\trun " + marks + "top.spin quiet\n\tstep top.spin:7 blank 7\n\tstep inc.spin:3 blank 3\n"
	return writeP1Area(t, MultiErrorSuites[1], manifest, all)
}

// expectFile is a well-formed expected list for includeArea.
var expectFile = map[string]string{"c/top.errlist.EXPECT": "top.spin:7:error:Expected an expression term\ninc.spin:3:error:Expected an expression term\n"}

// The D9 map gives each line of OpenSpin's text the place it comes from, and
// fails closed on a source it does not model.
func TestMultiErrorD9Map(t *testing.T) {
	work := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(work, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("top.spin", includeTop)
	write("inc.spin", includeInc)
	got, err := d9Origins(work, "top.spin")
	if err != nil {
		t.Fatal(err)
	}
	var want []p1corpus.Place
	for _, n := range []int{1, 2, 3, 4} {
		want = append(want, p1corpus.Place{File: "top.spin", Line: n})
	}
	for _, n := range []int{1, 2, 3} {
		want = append(want, p1corpus.Place{File: "inc.spin", Line: n})
	}
	for _, n := range []int{5, 6, 7, 8} {
		want = append(want, p1corpus.Place{File: "top.spin", Line: n})
	}
	if !slices.Equal(got, want) {
		t.Errorf("the map: %v; want %v", got, want)
	}
	place := d9Placer(p1corpus.Run{Corrects: []int{d9Entry}}, work)
	for _, tc := range []struct{ printed, at listError }{
		{listError{File: "top.spin", Line: 10, Text: "x"}, listError{File: "top.spin", Line: 7, Text: "x"}},
		{listError{File: "top.spin", Line: 7, Text: "x"}, listError{File: "inc.spin", Line: 3, Text: "x"}},
		{listError{File: "top.spin", Line: 2, Text: "x"}, listError{File: "top.spin", Line: 2, Text: "x"}},
		{listError{File: "gone.spin", Text: "x"}, listError{File: "gone.spin", Text: "x"}},
	} {
		if at, err := place(tc.printed); err != nil || at != tc.at {
			t.Errorf("%s placed at %s, %v; want %s", tc.printed, at, err, tc.at)
		}
	}
	if _, err := place(listError{File: "top.spin", Line: 12, Text: "x"}); err == nil || !strings.Contains(err.Error(), "past the text's 11 lines") {
		t.Errorf("a line past the text: %v", err)
	}
	if at, err := d9Placer(p1corpus.Run{}, work)(listError{File: "top.spin", Line: 10}); err != nil || at.Line != 10 {
		t.Errorf("a run that does not correct D9 placed top.spin:10 at %s, %v", at, err)
	}

	for _, tc := range []struct{ name, top, inc, want string }{
		{"a carriage return", "CON\r\n#include \"inc.spin\"\r\n", includeInc, "carriage return or a brace"},
		{"a brace", "CON { x }\n#include \"inc.spin\"\n", includeInc, "carriage return or a brace"},
		{"a byte order mark", "\uFEFFCON\n#include \"inc.spin\"\n", includeInc, "byte order mark"},
		{"a conditional", "#ifdef X\n#include \"inc.spin\"\n#endif\n", includeInc, "#ifdef, a conditional"},
		{"a run-on include", "CON\n#include \"inc.spin\"\nPUB main\n", "PRI p", "does not end in a line feed"},
		{"a missing include", "CON\n#include \"none.spin\"\n", includeInc, "none.spin"},
		{"a self include", "CON\n#include \"top.spin\"\n", includeInc, "top.spin includes itself"},
		{"no quoted name", "CON\n#include inc.spin\n", includeInc, "#include names no quoted file"},
	} {
		write("top.spin", tc.top)
		write("inc.spin", tc.inc)
		if _, err := d9Origins(work, "top.spin"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v; want an error holding %q", tc.name, err, tc.want)
		}
	}
}

// An expected list is held to its gold: the same errors in the same order,
// with the gold's texts, each at the place the D9 map gives the gold's error,
// which is its step's. One that moves an error D9 left where it is, keeps or
// misplaces one D9 moved, changes a text or the order, or drops an error
// fails.
func TestMultiErrorExpectCheck(t *testing.T) {
	work := t.TempDir()
	top := strings.Replace(includeTop, "  A = 5", "  A = 5 5", 1)
	for name, text := range map[string]string{"top.spin": top, "inc.spin": includeInc} {
		if err := os.WriteFile(filepath.Join(work, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const msg = "Expected an expression term"
	e := func(file string, line int) listError { return listError{File: file, Line: line, Text: msg} }
	gold := []listError{e("top.spin", 2), e("top.spin", 10), e("top.spin", 7)}
	expect := []listError{e("top.spin", 2), e("top.spin", 7), e("inc.spin", 3)}
	places := []p1corpus.Place{{File: "top.spin", Line: 2}, {File: "top.spin", Line: 7}, {File: "inc.spin", Line: 3}}
	place := d9Placer(p1corpus.Run{Corrects: []int{d9Entry}}, work)
	edit := func(f func(l []listError) []listError) []listError { return f(slices.Clone(expect)) }
	for _, tc := range []struct {
		name   string
		expect []listError
		places []p1corpus.Place
		want   string // in the first problem; "" for a list that passes
	}{
		{"the corrected list", expect, places, ""},
		{"an error D9 left in place, moved", edit(func(l []listError) []listError { l[0].Line = 3; return l }), places,
			"error 1: the gold's top.spin:2:error:" + msg + " lies at top.spin:2 in the source; the expected list says top.spin:3:error:"},
		{"an error D9 moved, kept at the gold's place", edit(func(l []listError) []listError { l[1].Line = 10; return l }), places,
			"error 2: the gold's top.spin:10:error:" + msg + " lies at top.spin:7 in the source; the expected list says top.spin:10:error:"},
		{"an error D9 moved, misplaced", edit(func(l []listError) []listError { l[2].Line = 2; return l }), places,
			"error 3: the gold's top.spin:7:error:" + msg + " lies at inc.spin:3 in the source; the expected list says inc.spin:2:error:"},
		{"a text changed", edit(func(l []listError) []listError { l[1].Text = "Undefined symbol"; return l }), places,
			"error 2: the text is not the gold's"},
		{"the order changed", edit(func(l []listError) []listError { l[1], l[2] = l[2], l[1]; return l }), places,
			"error 2: the gold's top.spin:10:error:" + msg + " lies at top.spin:7 in the source; the expected list says inc.spin:3:error:"},
		{"an error dropped", expect[:2], places, "2 errors, and the gold has 3"},
		{"a place not its step's", expect, []p1corpus.Place{{File: "top.spin", Line: 2}, {File: "top.spin", Line: 7}, {File: "inc.spin", Line: 2}},
			"error 3: inc.spin:3:error:" + msg + " is not at its step's place inc.spin:2"},
	} {
		problems := expectProblems(gold, tc.expect, place, tc.places)
		switch {
		case tc.want == "" && len(problems) > 0:
			t.Errorf("%s: %q", tc.name, problems)
		case tc.want != "" && (len(problems) == 0 || !strings.Contains(problems[0], tc.want)):
			t.Errorf("%s: %q; want a first problem holding %q", tc.name, problems, tc.want)
		}
	}
}

// A multi-error run names no ledger entry, but a P1 run may carry corrects=39
// alone, and then has an expected list beside its gold; no other run has one.
func TestMultiErrorLedgerMarks(t *testing.T) {
	if _, err := includeArea(t, "corrects=39 ", expectFile); err != nil {
		t.Errorf("corrects=39 with an expected list: %v", err)
	}
	for _, tc := range []struct {
		name, marks string
		files       map[string]string
		want        string
	}{
		{"another entry", "corrects=28 ", expectFile, "names no ledger entry but corrects=39, on P1, alone"},
		{"39 and another", "corrects=39,28 ", expectFile, "names no ledger entry but corrects=39, on P1, alone"},
		{"no-golden", "no-golden=4 ", nil, "a multi-error run names no ledger entry"},
		{"corrects=39 with no expected list", "corrects=39 ", nil, "beside its gold, which is missing"},
		{"an expected list with no corrects=", "", expectFile, "carries no corrects="},
	} {
		if _, err := includeArea(t, tc.marks, tc.files); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v; want a refusal holding %q", tc.name, err, tc.want)
		}
	}
	p2 := map[string]string{"c/top.spin2": "PUB main() | x\n  x := nosuch\n", "c/top.errlist.EXPECT": "top.spin2:2:error:x\n"}
	_, err := writeP1Area(t, MultiErrorSuites[0], "case c\n\tfile top.spin2\n\trun corrects=39 top.spin2 quiet\n\tstep top.spin2:2 blank 2\n", p2)
	if err == nil || !strings.Contains(err.Error(), "names no ledger entry but corrects=39, on P1, alone") {
		t.Errorf("corrects=39 on P2: %v", err)
	}
}

// For a run that corrects D9 the chain judges each error OpenSpin prints at its
// place in the source, and keeps it as printed: the second error, printed at
// the line the first step rewrote, is inc.spin's. The same steps on a run that
// does not correct D9 are judged where OpenSpin prints, and fail.
func TestMultiErrorChainUnderD9(t *testing.T) {
	area, err := includeArea(t, "corrects=39 ", expectFile)
	if err != nil {
		t.Fatal(err)
	}
	list, err := area.chain(fakeOpenSpin{}, area.m.Cases[0], t.TempDir())
	want := []listError{
		{File: "top.spin", Line: 10, Text: "Expected an expression term"},
		{File: "top.spin", Line: 7, Text: "Expected an expression term"},
	}
	if err != nil || listDifference(list, want) != "" {
		t.Fatalf("the chain: %v, %v; want %v", list, err, want)
	}
	plain, err := includeArea(t, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = plain.chain(fakeOpenSpin{}, plain.m.Cases[0], t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "step 1 expects the reference's error at top.spin:7; it reports top.spin:10:error:") {
		t.Errorf("the chain of a run that does not correct D9: %v", err)
	}
}
