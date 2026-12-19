package preproc_test

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

const mark = "\xEF\xBB\xBF"

// memFS is files held in memory, found only by the exact name.
type memFS map[string]string

func (m memFS) Exists(path string) bool { _, ok := m[path]; return ok }

func (m memFS) Names(string) ([]string, error) { return nil, errors.New("no listing") }

func (m memFS) LoadBinary(name string) ([]byte, error) {
	s, ok := m[name]
	if !ok {
		return nil, os.ErrNotExist
	}
	return []byte(s), nil
}

// predefined is the state OpenSpin starts every compile from.
func predefined() preproc.State {
	return preproc.State{Defs: preproc.Defs{}.WithBuiltins()}
}

// OpenSpin defines __SPIN__ as 1 and then __TARGET__ as P1 before any file is
// read, after the command line's defines.
func TestBuiltins(t *testing.T) {
	defs := preproc.Defs{}.Define("X", "1").WithBuiltins()
	want := []preproc.Define{{Name: "X", Value: "1"}, {Name: "__SPIN__", Value: "1"}, {Name: "__TARGET__", Value: "P1"}}
	if got := defs.All(); !slices.Equal(got, want) {
		t.Errorf("WithBuiltins defines %q, want %q", got, want)
	}
	given := preproc.Defs{}.Define("__TARGET__", "X")
	if v, _ := given.WithBuiltins().Lookup("__TARGET__"); v != "P1" {
		t.Errorf("a command-line __TARGET__ is %q after the built-ins, want P1", v)
	}
}

// runMem preprocesses the file top of files with OpenSpin's plain rules,
// asking for the files read and the lines' origins.
func runMem(t *testing.T, files memFS, top string, st preproc.State, opts preproc.Options) preproc.Result {
	t.Helper()
	res, err := preproc.Run(top, []byte(files[top]), st, preproc.Env{Files: files, Options: opts, Lines: true})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return res
}

// plain is the text of a one-file preprocess, as lines, without the byte order
// mark of the first.
func plain(t *testing.T, src string, st preproc.State, opts preproc.Options) []string {
	t.Helper()
	res := runMem(t, memFS{"top.spin": src}, "top.spin", st, opts)
	return strings.Split(strings.ReplaceAll(res.Text, mark, ""), "\n")
}

func messages(res preproc.Result) string {
	var b strings.Builder
	for _, m := range res.Messages {
		b.WriteString(m.String() + "\n")
	}
	return b.String()
}

// corpus is a case folder of the committed P1 corpus.
func corpus(area, name string) string {
	return filepath.Join("..", "..", "..", "testdata", "p1", area, name)
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// runCase preprocesses top.spin of a corpus case, asking for the files read
// and the lines' origins.
func runCase(t *testing.T, dir string, st preproc.State, opts preproc.Options) preproc.Result {
	t.Helper()
	env := preproc.Env{Files: source.Tree{Root: dir}, Options: opts, Lines: true}
	res, err := preproc.Run("top.spin", readFile(t, filepath.Join(dir, "top.spin")), st, env)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return res
}

func wantLines(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("lines:\n got %q\nwant %q", got, want)
	}
}

func TestConditionalsAndMessagesOfCorpusCase(t *testing.T) {
	dir := corpus("PREPROC-tests", "dir_cond")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := string(readFile(t, filepath.Join(dir, "top.stderr.GOLD"))); messages(res) != want {
		t.Errorf("messages:\n got %q\nwant %q", messages(res), want)
	}
	src := string(readFile(t, filepath.Join(dir, "top.spin")))
	got := strings.Split(strings.ReplaceAll(res.Text, mark, ""), "\n")
	if n, want := len(got), strings.Count(src, "\n")+1; n != want {
		t.Fatalf("%d lines, want %d: directives and skipped lines must stay as empty lines", n, want)
	}
	for _, c := range []struct {
		line int
		text string
	}{
		{1, "' first line is not a directive"},
		{2, ""},
		{11, ""},
		{12, ""},
		{16, "  one_yes = 1"},
		{23, "  gone_no = 1"},
		{28, ""},
		{40, "  elseifndef_taken = 22"},
		{57, ""},
		{61, "  spin_defined = 1"},
		{65, "  target_defined = 1"},
		{69, ""},
		{75, "  else_taken_after_skip = 1"},
		{78, "  b_val = 1 "},
		{81, "  return one_yes + 22"},
	} {
		if got[c.line-1] != c.text {
			t.Errorf("line %d = %q, want %q", c.line, got[c.line-1], c.text)
		}
	}
}

// expected is the text a corpus case's run must produce in place of the
// golden gold: its expected file where the run is corrected, else the golden.
func expected(t *testing.T, dir, gold string) string {
	t.Helper()
	path, absent := p1corpus.Expected(filepath.Join(dir, gold))
	if absent {
		t.Fatalf("%s: the corrected run produces no %s", dir, gold)
	}
	return string(readFile(t, path))
}

// An #elseifdef or #elseifndef with no conditional open is reported with its
// own keyword (ledger entry 39, D14).
func TestEveryDirectiveErrorOfCorpusCase(t *testing.T) {
	dir := corpus("EXCEPT-tests", "dir_errors")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := expected(t, dir, "top.stderr.GOLD"); messages(res) != want {
		t.Errorf("messages:\n got %q\nwant %q", messages(res), want)
	}
	if res.Stop {
		t.Error("an #error stopped the run without -a")
	}
}

func TestDirectiveRules(t *testing.T) {
	st := preproc.State{}.Define("X", "1")
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"column zero only", "\n  #define Y 2\nY\n", []string{"", "  #define Y 2", "Y", ""}},
		{"spaces after the hash", "\n#   define Y 2\nY\n", []string{"", "", "2", ""}},
		{"names are case sensitive", "\n#define Foo 1\nfoo Foo\n#ifdef FOO\nyes\n#endif\n",
			[]string{"", "", "foo 1", "", "", "", ""}},
		{"keywords are lower case", "\n#DEFINE Y 2\nY\n", []string{"", "#DEFINE Y 2", "Y", ""}},
		{"#if and #elseif are text", "\n#if X\n#elseif X\n", []string{"", "#if 1", "#elseif 1", ""}},
		{"only a name that starts with a letter or an underscore is replaced",
			"\n#define _U 1\n#define 9N 2\n#define L 3\n_U 9N L\n#ifdef _U\nu\n#endif\n#ifdef 9N\nn\n#endif\n",
			[]string{"", "", "", "", "1 9N 3", "", "u", "", "", "n", "", ""}},
		{"one pass", "\n#define A B\n#define B 5\nA B\n", []string{"", "", "", "B 5", ""}},
		{"a value is read when it is defined", "\n#define B 5\n#define A B\n#define B 6\nA B\n", []string{"", "", "", "", "5 6", ""}},
		{"undef shadows", "\n#undef X\nX\n#define X 7\nX\n", []string{"", "", "X", "", "7", ""}},
		{"else", "\n#ifdef X\na\n#else\nb\n#endif\n#ifndef X\nc\n#else\nd\n#endif\n",
			[]string{"", "", "a", "", "", "", "", "", "", "d", "", ""}},
		{"elseifdef is skipped once a branch is taken", "\n#ifdef X\na\n#elseifdef X\nb\n#elseifndef Q\nc\n#endif\n",
			[]string{"", "", "a", "", "", "", "", "", ""}},
		{"elseifdef after else may open again", "\n#ifdef Q\na\n#else\nb\n#elseifdef X\nc\n#endif\n",
			[]string{"", "", "", "", "b", "", "c", "", ""}},
		{"nesting in a skipped branch", "\n#ifdef Q\n#ifdef X\na\n#else\nb\n#endif\nc\n#else\nd\n#endif\n",
			[]string{"", "", "", "", "", "", "", "", "", "d", "", ""}},
		{"a skipped branch holds no define", "\n#ifdef Q\n#define Z 1\n#endif\nZ\n", []string{"", "", "", "", "Z", ""}},
		{"an empty define", "\n#define E\n[E]\n", []string{"", "", "[]", ""}},
		{"a CRLF line end is not part of a value", "\n#define V 1\r\n[V]\n", []string{"", "", "[1]", ""}},
		{"a carriage return inside a value stays", "\n#define V 1\r2\r\n[V]\n", []string{"", "", "[1\r2]", ""}},
		{"a string is one word", "\n\"X\" X\n", []string{"", "\"X\" 1", ""}},
		{"a quoted string runs to the end of an unterminated line", "\n\"X X\n", []string{"", "\"X X", ""}},
		{"line one can be a directive", "#define Y 2\nY\n", []string{"", "2", ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantLines(t, plain(t, tt.src, st, preproc.OpenSpin(false)), tt.want)
		})
	}
}

func TestDirectiveMessages(t *testing.T) {
	src := "\n#define A 1\n#define A 2\n#info i\n#warn  w\n#warning x\n#error e\n#ifdef Q\n#error skipped\n#warn skipped\n#endif\n"
	res := runMem(t, memFS{"top.spin": src}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	want := "top.spin:3: warning: redefining `A'\n" +
		"top.spin:4: info: #info:  i\n" +
		"top.spin:5: warning: #warning:   w\n" +
		"top.spin:6: warning: #warning:  x\n" +
		"top.spin:7: error: #error:  e\n"
	if got := messages(res); got != want {
		t.Errorf("messages:\n got %q\nwant %q", got, want)
	}
	if res.Stop {
		t.Error("an #error stopped the run without -a")
	}
}

func TestUnterminatedIfIsReportedOnce(t *testing.T) {
	dir := corpus("PREPROC-tests", "unterm_ctl")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := string(readFile(t, filepath.Join(dir, "top.stderr.GOLD"))); messages(res) != want {
		t.Errorf("messages:\n got %q\nwant %q", messages(res), want)
	}
}

func TestStrayEndifOfCorpusCase(t *testing.T) {
	dir := corpus("PREPROC-tests", "stray_endif")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := string(readFile(t, filepath.Join(dir, "top.stderr.GOLD"))); messages(res) != want {
		t.Errorf("messages:\n got %q\nwant %q", messages(res), want)
	}
}

// An unterminated conditional belongs to the reading of the file it began in,
// so a file read again from inside itself through another keeps the outer
// reading's conditional to the outer reading's end: each is reported once, at
// the end of its own reading (ledger entry 39, D11).
func TestUnterminatedIfCrossFileOfCorpusCase(t *testing.T) {
	dir := corpus("EXCEPT-tests", "unterminated_cross")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := expected(t, dir, "top.stderr.GOLD"); messages(res) != want {
		t.Errorf("messages:\n got %q\nwant %q", messages(res), want)
	}
}

func TestIncludeMergesLines(t *testing.T) {
	files := memFS{
		"top.spin": "A\n#include \"inc.spin\"\nB\n",
		"inc.spin": "x\ny\n",
	}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	want := mark + "A\n" + "\n" + mark + "x\ny\n" + "B\n"
	if res.Text != want {
		t.Errorf("text %q, want %q", res.Text, want)
	}
}

// Each line of the merged text names the line of the file it came from: the
// lines of an #include follow the #include line, which names its own line,
// and the includer's lines after them name theirs, whatever the includes
// added (PREPROC-tests/include_basic). Every file read is listed, with its
// own lines, one that adds no text among them. There is a line of the map for
// each line the lexer counts.
func TestLineMapOfAnIncludeCase(t *testing.T) {
	dir := corpus("PREPROC-tests", "include_basic")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	top, inc := func(n int) preproc.Origin { return preproc.Origin{File: 0, Line: n} }, func(n int) preproc.Origin { return preproc.Origin{File: 1, Line: n} }
	want := []preproc.Origin{
		top(1), top(2), // the #include of inc.spin
		inc(1), inc(2), inc(3), inc(4),
		top(3), top(4), // the #includes of empty.spin and missing.spin
		top(5), top(6), top(7), top(8), top(9),
		top(10), // the line the text's last line end starts
	}
	if !slices.Equal(res.Lines, want) {
		t.Errorf("lines\n got %v\nwant %v", res.Lines, want)
	}
	if n := len(token.LineStarts(res.Text)); n != len(res.Lines) {
		t.Errorf("%d lines of the map, %d of the lexer", len(res.Lines), n)
	}
	var names []string
	for _, f := range res.Files {
		names = append(names, fmt.Sprintf("%s:%d", f.Name, len(f.Lines)))
	}
	if got := strings.Join(names, " "); got != "top.spin:9 inc.spin:4 empty.spin:0 missing.spin:0" {
		t.Errorf("files %s", got)
	}
	if f := res.Files[1]; f.Path == "" || f.Lines[2] != "CON" || res.Files[3].Path != "" {
		t.Errorf("inc.spin read from %q, line 3 %q; missing.spin from %q", f.Path, f.Lines[2], res.Files[3].Path)
	}
	if got := res.Files[0].Lines[8]; got != "  return total" {
		t.Errorf("top.spin line 9 %q", got)
	}
}

// A file whose first character is "\n" has an empty first line, in bytes and
// in UTF-16 with no mark alike: the file's lines are its own, and each line of
// the merged text names the file line its text is on.
func TestLineMapOfAFileThatStartsWithALineEnd(t *testing.T) {
	line := func(n int) preproc.Origin { return preproc.Origin{File: 0, Line: n} }
	for _, tc := range []struct {
		name, src string
		want      []preproc.Origin
	}{
		{"bytes", "\nPUB main\n", []preproc.Origin{line(1), line(2), line(3)}},
		{"UTF-16 with no mark", "\n\x00P\x00U\x00B\x00 \x00m\x00a\x00i\x00n\x00\n\x00", []preproc.Origin{line(1), line(2), line(3)}},
	} {
		res := runMem(t, memFS{"top.spin": tc.src}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
		if got := res.Files[0].Lines; !slices.Equal(got, []string{"", "PUB main"}) {
			t.Errorf("%s: the file's lines %q", tc.name, got)
		}
		if !slices.Equal(res.Lines, tc.want) {
			t.Errorf("%s: lines of %q\n got %v\nwant %v", tc.name, res.Text, res.Lines, tc.want)
		}
		if n := len(token.LineStarts(res.Text)); n != len(res.Lines) {
			t.Errorf("%s: %d lines of the map, %d of the lexer", tc.name, len(res.Lines), n)
		}
	}
}

// Every run has the files read and the lines' origins, the map an error is
// placed by; only a run that asks for lines has each file's own lines and what
// the run decided about them. Asked or not, it merges the same text.
func TestLineMapWithoutLines(t *testing.T) {
	dir := corpus("PREPROC-tests", "include_basic")
	asked := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	env := preproc.Env{Files: source.Tree{Root: dir}, Options: preproc.OpenSpin(false)}
	res, err := preproc.Run("top.spin", readFile(t, filepath.Join(dir, "top.spin")), predefined(), env)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !slices.Equal(res.Lines, asked.Lines) || len(res.Files) != len(asked.Files) {
		t.Errorf("not asked for lines, the run has %d files and origins %v", len(res.Files), res.Lines)
	}
	for i, f := range res.Files {
		if f.Name != asked.Files[i].Name || f.Path != asked.Files[i].Path || f.Lines != nil || f.Activity.Active != nil || f.Activity.Tests != nil {
			t.Errorf("file %d not asked for lines: %+v", i, f)
		}
	}
	if res.Text != asked.Text {
		t.Errorf("the merged text differs when lines are asked for")
	}
}

// A lone "\r" ends a line for the lexer, and the map counts a file's lines as
// the lexer does: a read of the file that holds two lines names each. The
// "\r" of a CRLF line end is no part of a define's value, so a line that uses
// one is still one line (ledger entry 39, D5).
func TestLineMapCountsLinesAsTheLexer(t *testing.T) {
	files := memFS{"top.spin": "'\r\n#define V 5\r\nX V Y\r\nA\rB\r\n"}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	line := func(n int) preproc.Origin { return preproc.Origin{File: 0, Line: n} }
	want := []preproc.Origin{line(1), line(2), line(3), line(4), line(5), line(6)}
	if !slices.Equal(res.Lines, want) {
		t.Errorf("lines of %q\n got %v\nwant %v", res.Text, res.Lines, want)
	}
	if n := len(token.LineStarts(res.Text)); n != len(res.Lines) {
		t.Errorf("%d lines of the map, %d of the lexer", len(res.Lines), n)
	}
	if got := res.Files[0].Lines; !slices.Equal(got, []string{"'", "#define V 5", "X V Y", "A", "B"}) {
		t.Errorf("the file's lines %q", got)
	}
}

func TestIncludeIsFoundBySearchOrder(t *testing.T) {
	files := memFS{
		"top.spin":   "\n#include \"b.spin\"\n#include \"missing.spin\"\n",
		"lib/b.spin": "from lib\n",
		"b.spin":     "from here\n",
	}
	log := &source.OpenLog{}
	env := preproc.Env{Files: files, Roots: source.Roots{Includes: []string{"lib"}}, Opens: log}
	res, err := preproc.Run("top.spin", []byte(files["top.spin"]), preproc.State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if want := "\n" + "\n" + mark + "from here\n" + "\n"; res.Text != mark+want {
		t.Errorf("text %q, want %q", res.Text, mark+want)
	}
	if want := "top.spin:3: error: Unable to open file missing.spin\n"; messages(res) != want {
		t.Errorf("messages %q, want %q", messages(res), want)
	}
	if got := strings.Join(log.Opened(), " "); got != "b.spin missing.spin" {
		t.Errorf("opens %q", got)
	}
}

func TestIncludeFoundInIncludeFolder(t *testing.T) {
	files := memFS{"top.spin": "\n#include \"b.spin\"\n", "lib/b.spin": "from lib\n"}
	env := preproc.Env{Files: files, Roots: source.Roots{Includes: []string{"lib"}}}
	res, err := preproc.Run("top.spin", []byte(files["top.spin"]), preproc.State{}, env)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Text, "from lib\n") {
		t.Errorf("text %q", res.Text)
	}
}

// An empty file adds nothing and says nothing; a file that is not there is
// reported, with the line of its #include, and the run goes on (ledger entry
// 39, D12).
func TestIncludeOfAMissingFileIsReported(t *testing.T) {
	dir := corpus("PREPROC-tests", "include_basic")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := expected(t, dir, "top.stderr.GOLD"); messages(res) != want || res.Stop {
		t.Errorf("messages %q, stop %v; want %q", messages(res), res.Stop, want)
	}
	if !strings.Contains(res.Text, "  return total\n") {
		t.Errorf("the run did not go on past the missing file: %q", res.Text)
	}
}

func TestIncludeWithoutQuotesIsReported(t *testing.T) {
	dir := corpus("EXCEPT-tests", "include_badquote")
	res := runCase(t, dir, predefined(), preproc.OpenSpin(false))
	if want := string(readFile(t, filepath.Join(dir, "top.stderr.GOLD"))); messages(res) != want {
		t.Errorf("messages:\n got %q\nwant %q", messages(res), want)
	}
}

func TestMessageInIncludeNamesTheIncludedFile(t *testing.T) {
	files := memFS{
		"top.spin": "\n\n#include \"inc.spin\"\n",
		"inc.spin": "x\n#warn here\n",
	}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if want := "inc.spin:2: warning: #warning:  here\n"; messages(res) != want {
		t.Errorf("messages %q, want %q", messages(res), want)
	}
}

func TestIfStateIsSharedAcrossFiles(t *testing.T) {
	files := memFS{
		"top.spin": "\n#ifdef Q\n#include \"inc.spin\"\n#endif\nin top\n",
		"inc.spin": "x\n",
	}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if strings.Contains(res.Text, "x\n") || len(res.Messages) != 0 {
		t.Errorf("text %q, messages %q", res.Text, messages(res))
	}
	files = memFS{
		"top.spin": "\n#ifdef Q\n#include \"inc.spin\"\nskipped\n",
		"inc.spin": "\n#endif\n",
	}
	res = runMem(t, files, "top.spin", preproc.State{}.Define("Q", ""), preproc.OpenSpin(false))
	if len(res.Messages) != 0 || !strings.Contains(res.Text, "skipped\n") {
		t.Errorf("an #endif of another file did not close the #ifdef: %q", messages(res))
	}
}

// A file that includes itself, directly or through another file, in the
// state it began in, is refused at the #include that would read it again,
// before that file is opened (ledger entry 39, D15).
func TestRecursiveIncludeIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files memFS
		path  string
		want  string
		at    string
	}{
		{"itself", memFS{"top.spin": "\n#include \"top.spin\"\n"}, "", "top.spin", "top.spin:2"},
		{"itself, by its path", memFS{"top.spin": "\n#include \"top.spin\"\n"}, "./top.spin", "top.spin", "top.spin:2"},
		{"through another", memFS{"top.spin": "\n#include \"a.spin\"\n", "a.spin": "\n#include \"b.spin\"\n", "b.spin": "\n\n#include \"a.spin\"\n"}, "", "a.spin", "b.spin:3"},
		{"after a define it makes each time", memFS{"top.spin": "\n#define X\n#include \"top.spin\"\n"}, "", "top.spin", "top.spin:3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := &source.OpenLog{Max: 2048}
			env := preproc.Env{Files: tc.files, Path: tc.path, Opens: log}
			_, err := preproc.Run("top.spin", []byte(tc.files["top.spin"]), preproc.State{}, env)
			var rec *preproc.RecursiveIncludeError
			if !errors.As(err, &rec) || rec.Name != tc.want {
				t.Fatalf("err %v, want a recursive include of %s", err, tc.want)
			}
			if got, want := err.Error(), "File ["+tc.want+"] includes itself; remove this #include, or guard the file with #ifndef"; got != want {
				t.Errorf("text %q, want %q", got, want)
			}
			var inc *preproc.IncludeError
			if !errors.As(err, &inc) || inc.File+":"+strconv.Itoa(inc.Line) != tc.at {
				t.Errorf("err %+v, want it at %s", inc, tc.at)
			}
			if n := len(log.Opened()); n > 2 {
				t.Errorf("%d opens: %q", n, log.Opened())
			}
		})
	}
}

// A file included again from inside itself in another state, as a file
// guarded by a name it defines is, is read: the guard ends the recursion.
func TestGuardedRecursiveIncludeIsRead(t *testing.T) {
	files := memFS{"top.spin": "\n#ifndef ONCE\n#define ONCE\n#include \"top.spin\"\n#endif\nbody\n"}
	res, err := preproc.Run("top.spin", []byte(files["top.spin"]), preproc.State{}, preproc.Env{Files: files})
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(res.Text, "body\n"); n != 2 {
		t.Errorf("the body is read %d times, want 2: %q", n, res.Text)
	}
}

// An #include that opens a file past the limit of the open log ends the run.
func TestIncludeChainEndsAtTheFileLimit(t *testing.T) {
	files := memFS{"top.spin": "\n#include \"a.spin\"\n", "a.spin": "\n#include \"b.spin\"\n", "b.spin": "\n#include \"c.spin\"\n", "c.spin": "\n"}
	log := &source.OpenLog{Max: 2}
	_, err := preproc.Run("top.spin", []byte(files["top.spin"]), preproc.State{}, preproc.Env{Files: files, Opens: log})
	if !errors.Is(err, source.ErrTooManyFiles) {
		t.Fatalf("err %v, want ErrTooManyFiles", err)
	}
}

// An #include of a file that is not there counts as an open too, so one past the
// limit of the open log ends the run.
func TestIncludeOfAMissingFileEndsAtTheFileLimit(t *testing.T) {
	files := memFS{"top.spin": "\n#include \"missing.spin\"\n"}
	log := &source.OpenLog{Max: 1}
	if err := log.Record("top.spin"); err != nil {
		t.Fatal(err)
	}
	_, err := preproc.Run("top.spin", []byte(files["top.spin"]), preproc.State{}, preproc.Env{Files: files, Opens: log})
	if !errors.Is(err, source.ErrTooManyFiles) {
		t.Fatalf("err %v, want ErrTooManyFiles", err)
	}
}

// unreadableFS is files held in memory, one of which is found but cannot be
// read.
type unreadableFS struct {
	memFS
	bad string
}

func (u unreadableFS) LoadBinary(name string) ([]byte, error) {
	if name == u.bad {
		return nil, errors.New("read failed")
	}
	return u.memFS.LoadBinary(name)
}

// An #include of a file that is found and cannot be read is reported as a file
// that cannot be opened, and the run goes on after it.
func TestIncludeOfAnUnreadableFileIsReported(t *testing.T) {
	files := unreadableFS{memFS{"top.spin": "\n#include \"bad.spin\"\nx\n", "bad.spin": "y\n"}, "bad.spin"}
	res, err := preproc.Run("top.spin", []byte(files.memFS["top.spin"]), preproc.State{}, preproc.Env{Files: files})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := messages(res); !strings.Contains(got, "error: Unable to open file bad.spin") {
		t.Errorf("messages %q", got)
	}
	if strings.Contains(res.Text, "y") || !strings.Contains(res.Text, "x") {
		t.Errorf("text %q holds the unreadable file or lacks the text after the #include", res.Text)
	}
}

// listedFS is files held in memory whose folder can be listed.
type listedFS struct{ memFS }

func (l listedFS) Names(string) ([]string, error) {
	return slices.Sorted(maps.Keys(l.memFS)), nil
}

// An #include whose name the folder holds in two spellings, neither the one
// written, ends the run with the ambiguity, and reads neither file.
func TestIncludeOfAnAmbiguousNameEndsTheRun(t *testing.T) {
	files := listedFS{memFS{"top.spin": "#include \"two.spin\"\nx\n", "Two.spin": "y\n", "tWO.spin": "z\n"}}
	res, err := preproc.Run("top.spin", []byte(files.memFS["top.spin"]), preproc.State{}, preproc.Env{Files: files})
	var amb *source.AmbiguousError
	if !errors.As(err, &amb) {
		t.Fatalf("err %v, want a *source.AmbiguousError", err)
	}
	if amb.Name != "two.spin" || !slices.Equal(amb.Matches, []string{"Two.spin", "tWO.spin"}) {
		t.Errorf("ambiguity of %q among %q, want two.spin among Two.spin and tWO.spin", amb.Name, amb.Matches)
	}
	if strings.ContainsAny(res.Text, "yz") {
		t.Errorf("text %q holds a file of the ambiguous name", res.Text)
	}
}

func TestNestedBracesAcrossLines(t *testing.T) {
	st := preproc.State{}.Define("X", "1")
	src := "\n{ X\n{ X\n} X\n} X\nX\n"
	got := plain(t, src, st, preproc.OpenSpin(false))
	wantLines(t, got, []string{"", "{ X", "{ X", "} X", "} 1", "1", ""})
}

func TestDirectiveInsideBraceCommentIsText(t *testing.T) {
	got := plain(t, "\n{\n#define Y 2\n}\nY\n", preproc.State{}, preproc.OpenSpin(false))
	wantLines(t, got, []string{"", "{", "#define Y 2", "}", "Y", ""})
}

// A brace in a string, or after a ' on its line, opens no comment, as the
// compiler reads neither as one (ledger entry 39, D2 and D3); a brace after a
// brace comment closes on its line does.
func TestBraceInStringOrQuoteCommentOpensNoComment(t *testing.T) {
	st := preproc.State{}.Define("X", "1")
	for _, tt := range []struct {
		name, src string
		want      string
	}{
		{"string", "\n\"{\"\nX\n", "1"},
		{"line comment", "\n' {\nX\n", "1"},
		{"doc line comment", "\n'' {\nX\n", "1"},
		{"string, then a brace", "\n\"{\" {\nX\n", "X"},
		{"brace comment, then a line comment", "\n{ } ' {\nX\n", "1"},
		{"line comment inside a brace comment", "\n{ ' }\nX\n", "1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := plain(t, tt.src, st, preproc.OpenSpin(false))
			if got[len(got)-2] != tt.want {
				t.Errorf("the line after the brace is %q, want %q: %q", got[len(got)-2], tt.want, got)
			}
		})
	}
}

// A brace comment open where a file's text ends is open no further: an
// #include's text, the rest of its includer and the next preprocess each start
// outside any comment (ledger entry 39, D4).
func TestBraceDepthEndsWithTheFile(t *testing.T) {
	first := runMem(t, memFS{"top.spin": "\n{\n"}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	second := runMem(t, memFS{"child.spin": "\n#define Y 2\nY\n"}, "child.spin", first.State, preproc.OpenSpin(false))
	if !second.State.Defs.Defined("Y") || !strings.Contains(second.Text, "2\n") {
		t.Errorf("the next preprocess began inside the comment: %q", second.Text)
	}
	files := memFS{
		"top.spin": "\n#include \"inc.spin\"\n#define Y 2\nY\n",
		"inc.spin": "\n{\n",
	}
	res := runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if !strings.HasSuffix(res.Text, "\n2\n") {
		t.Errorf("the includer went on inside the include's comment: %q", res.Text)
	}
	files = memFS{
		"top.spin": "\n{\n#include \"inc.spin\"\n}\nY\n",
		"inc.spin": "\n#define Y 2\n",
	}
	res = runMem(t, files, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	if !strings.HasSuffix(res.Text, "}\nY\n") || res.State.Defs.Defined("Y") {
		t.Errorf("a directive inside the includer's comment was done: %q", res.Text)
	}
}

func TestAlternateRules(t *testing.T) {
	src := "\n#define E\n#define F 2\n[E F]\n"
	got := plain(t, src, preproc.State{}, preproc.OpenSpin(false))
	wantLines(t, got, []string{"", "", "", "[ 2]", ""})
	got = plain(t, src, preproc.State{}, preproc.OpenSpin(true))
	wantLines(t, got, []string{"", "", "", "[E 2]", ""})
}

func TestAlternateEmptyDefineOfCorpusCase(t *testing.T) {
	dir := corpus("PREPROC-tests", "alt_empty")
	line13 := func(res preproc.Result) string {
		return strings.Split(res.Text, "\n")[12]
	}
	alt := runCase(t, dir, preproc.State{}.Define("FOO", "").Define("BAR", ""), preproc.OpenSpin(true))
	if got, want := line13(alt), "  total = 5 NOVALUE"; got != want {
		t.Errorf("under -a line 13 = %q, want %q", got, want)
	}
	plainRun := runCase(t, dir, preproc.State{}.Define("FOO", "1").Define("BAR", "1"), preproc.OpenSpin(false))
	if got, want := line13(plainRun), "  total = 5 "; got != want {
		t.Errorf("without -a line 13 = %q, want %q", got, want)
	}
}

func TestWhatAnErrorStops(t *testing.T) {
	live := "\nA\n#error stop\nB\n"
	skipped := "\nA\n#ifdef Q\n#error never\n#endif\nB\n"
	tests := []struct {
		name  string
		opts  preproc.Options
		src   string
		stop  bool
		wantB bool
	}{
		{"OpenSpin, live", preproc.OpenSpin(false), live, false, true},
		{"OpenSpin -a, live", preproc.OpenSpin(true), live, true, false},
		{"OpenSpin -a, skipped", preproc.OpenSpin(true), skipped, true, false},
		{"unified, live", preproc.Unified(), live, true, false},
		{"unified, skipped", preproc.Unified(), skipped, false, true},
		// Any other error is a message to OpenSpin and fails a unified compile,
		// which reads on for the errors after it.
		{"OpenSpin, an error", preproc.OpenSpin(false), "\n#endif\nB\n", false, true},
		{"OpenSpin -a, an error", preproc.OpenSpin(true), "\n#endif\nB\n", false, true},
		{"unified, an error", preproc.Unified(), "\n#endif\nB\n", true, true},
		{"unified, an error in a skipped branch", preproc.Unified(), "\n#ifdef Q\n#include none\n#endif\nB\n", false, true},
		{"unified, a warning", preproc.Unified(), "\n#warning careful\nB\n", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := runMem(t, memFS{"top.spin": tt.src}, "top.spin", preproc.State{}, tt.opts)
			if res.Stop != tt.stop {
				t.Errorf("Stop %v, want %v", res.Stop, tt.stop)
			}
			if got := strings.Contains(res.Text, "B"); got != tt.wantB {
				t.Errorf("text %q: B present %v, want %v", res.Text, got, tt.wantB)
			}
		})
	}
}

func TestErrorDirectiveUnderAlternateOfCorpusCase(t *testing.T) {
	res := runCase(t, corpus("CLI-tests", "alt_error"), predefined(), preproc.OpenSpin(true))
	if !res.Stop {
		t.Error("an #error under -a did not stop")
	}
	if want := "top.spin:4: error: #error:  alternate mode exits here\n"; messages(res) != want {
		t.Errorf("messages %q, want %q", messages(res), want)
	}
}

func TestDefinesCarryFromObjectToObject(t *testing.T) {
	top := preproc.State{}.Define("A", "1")
	parent := runMem(t, memFS{"top.spin": "\n#define TOPDEF 2\n"}, "top.spin", top, preproc.OpenSpin(false))
	if v, ok := parent.State.Defs.Lookup("TOPDEF"); !ok || v != "2" {
		t.Fatalf("TOPDEF = %q, %v", v, ok)
	}
	saved := parent.State
	child := runMem(t, memFS{"c.spin": "\nA TOPDEF\n#define LEAK 3\n"}, "c.spin", parent.State, preproc.OpenSpin(false))
	if want := "\n1 2\n\n"; strings.ReplaceAll(child.Text, mark, "") != want {
		t.Errorf("child text %q, want %q", child.Text, want)
	}
	sibling := runMem(t, memFS{"d.spin": "\nLEAK\n"}, "d.spin", child.State, preproc.OpenSpin(false))
	if !strings.Contains(sibling.Text, "3") {
		t.Errorf("a sibling does not see the define left by the one before: %q", sibling.Text)
	}
	again := runMem(t, memFS{"top.spin": "\nLEAK TOPDEF\n"}, "top.spin", preproc.State{Defs: saved.Defs}, preproc.OpenSpin(false))
	if !strings.Contains(again.Text, "LEAK 2") {
		t.Errorf("going back to a saved Defs kept a later define: %q", again.Text)
	}
}

func TestDefsAreImmutable(t *testing.T) {
	var d preproc.Defs
	d1 := d.Define("A", "1")
	d2 := d1.Define("A", "2").Define("B", "")
	d3 := d2.Undef("A")
	if v, _ := d1.Lookup("A"); v != "1" {
		t.Errorf("d1 A = %q", v)
	}
	if v, _ := d2.Lookup("A"); v != "2" {
		t.Errorf("d2 A = %q", v)
	}
	if d3.Defined("A") || !d2.Defined("A") {
		t.Error("Undef changed an older Defs, or did not shadow")
	}
	if !d2.Defined("B") || d.Defined("A") {
		t.Error("an empty value is a definition, and the zero Defs defines nothing")
	}
}

// The run records, of each line of each file, whether the line is active:
// text on a branch that is not skipped. A directive is not, on a file's first
// line as on any other, and a "#" line whose word is no directive's is text. It
// records each test of a conditional that chooses a branch: none of one
// inside a skipped branch, nor of an #elseifdef after a branch was taken.
func TestActivityIsTheRun(t *testing.T) {
	lines := []struct {
		text   string
		active bool
	}{
		{"#define LINE_ONE 1", false},
		{"CON", true},
		{"#0, IDLE, BUSY", true},
		{"  #ifdef Y", true},
		{"#DEFINE Q 1", true},
		{"#define Y 2", false},
		{"#ifdef Y", false},
		{"  INSIDE", true},
		{"#else", false},
		{"  LEFT_OUT", false},
		{"#ifdef Y", false},
		{"#endif", false},
		{"#endif", false},
		{"#ifndef Y", false},
		{"  NOT_HERE", false},
		{"#elseifdef NOWHERE", false},
		{"#elseifndef NOWHERE", false},
		{"  HERE", true},
		{"#elseifdef Y", false},
		{"#endif", false},
		{"#info note", false},
		{"PUB go", true},
	}
	var text strings.Builder
	for _, l := range lines {
		text.WriteString(l.text + "\n")
	}
	res := runMem(t, memFS{"top.spin": text.String()}, "top.spin", preproc.State{}, preproc.OpenSpin(false))
	a := res.Files[0].Activity
	if len(a.Active) != len(lines) {
		t.Fatalf("%d lines recorded, want %d", len(a.Active), len(lines))
	}
	for i, l := range lines {
		if a.Active[i] != l.active {
			t.Errorf("line %d %q: active %v, want %v", i+1, l.text, a.Active[i], l.active)
		}
	}
	want := []source.SymbolTest{{Name: "Y", Defined: true}, {Name: "Y", Defined: true},
		{Name: "NOWHERE", Defined: false}, {Name: "NOWHERE", Defined: false}}
	if !slices.Equal(a.Tests, want) {
		t.Errorf("tests %+v, want %+v", a.Tests, want)
	}
}

// The lines of an #include are recorded with the included file, and the
// #include line is a directive of its includer.
func TestActivityOfAnInclude(t *testing.T) {
	files := memFS{
		"top.spin": "' top\n#include \"inc.spin\"\nPUB go\n",
		"inc.spin": "' inc\n#ifdef __SPIN__\nCON A = 1\n#else\nCON B = 2\n#endif\n",
	}
	res := runMem(t, files, "top.spin", predefined(), preproc.OpenSpin(false))
	if len(res.Files) != 2 {
		t.Fatalf("%d files read, want 2", len(res.Files))
	}
	if got := res.Files[0].Activity.Active; !slices.Equal(got, []bool{true, false, true}) {
		t.Errorf("top.spin active %v, want [true false true]", got)
	}
	if got := res.Files[1].Activity.Active; !slices.Equal(got, []bool{true, false, true, false, false, false}) {
		t.Errorf("inc.spin active %v, want [true false true false false false]", got)
	}
	if got := res.Files[1].Activity.Tests; !slices.Equal(got, []source.SymbolTest{{Name: "__SPIN__", Defined: true}}) {
		t.Errorf("inc.spin tests %+v", got)
	}
}
