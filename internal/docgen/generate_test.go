package docgen_test

import (
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/docgen"
	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	p1token "github.com/ironsheep/PNut-Fusion/internal/p1/token"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// docCase is a source under testdata and its expected document, under
// testdata/docgen, whose facts were checked against the reference compiler
// (README.md there).
type docCase struct {
	source   string // the source, under testdata
	expected string // the expected document, under testdata/docgen
	// build is the compile the document's facts come from.
	build build
}

// build is a compile of a case's source by the command: the source in a
// folder with beside and the files of its own folder named in with, args
// before its name.
type build struct {
	args   []string
	beside testkit.Files
	with   []string
}

// childStub is the object docgen_con_test.spin2 declares and never calls,
// which its folder does not hold.
var childStub = testkit.Files{"some_utils.spin2": "PUB start()\n"}

var docCases = []docCase{
	{source: "docgen/ext/docgen_con_test.spin2", expected: "ext/docgen_con_test.txt.expected", build: build{beside: childStub}},
	{source: "docgen/ext/micro_sd_fat32_fs.spin2", expected: "ext/micro_sd_fat32_fs.txt.expected"},
	{source: "p1/PROGRAMS/lib/FullDuplexSerial.spin", expected: "p1/FullDuplexSerial.txt.expected"},
	{source: "p1/PROGRAMS/lib/Simple_Numbers.spin", expected: "p1/Simple_Numbers.txt.expected"},
	{source: "p1/PROGRAMS/lib/Basic_I2C_Driver.spin", expected: "p1/Basic_I2C_Driver.txt.expected"},
	{source: "p1/PROGRAMS/lib/fsrw.spin", expected: "p1/fsrw.txt.expected", build: build{with: []string{"safe_spi.spin"}}},
	{source: "docgen/p1/docgen_modes.spin", expected: "p1/docgen_modes.txt.expected"},
	{source: "docgen/p1/docgen_line_one_directive.spin", expected: "p1/docgen_line_one_directive.txt.expected"},
	{source: "docgen/p1/docgen_values.spin", expected: "p1/docgen_values.txt.expected"},
	{source: "docgen/p1/docgen_comments.spin", expected: "p1/docgen_comments.txt.expected"},
	{source: "docgen/p2/docgen_comments.spin2", expected: "p2/docgen_comments.txt.expected"},
	{source: "docgen/p1/docgen_after_close.spin", expected: "p1/docgen_after_close.txt.expected"},
	{source: "docgen/p2/docgen_after_close.spin2", expected: "p2/docgen_after_close.txt.expected"},
	{source: "docgen/p2/docgen_motor.spin2", expected: "p2/docgen_motor.txt.expected"},
	{source: "docgen/p2/docgen_sensors.spin2", expected: "p2/docgen_sensors.txt.expected"},
	{source: "docgen/p2/docgen_packets.spin2", expected: "p2/docgen_packets.txt.expected"},
	{source: "docgen/p2/docgen_display.spin2", expected: "p2/docgen_display.txt.expected"},
	{source: "docgen/p2/docgen_palette.spin2", expected: "p2/docgen_palette.txt.expected"},
	{source: "docgen/p2/docgen_starts.spin2", expected: "p2/docgen_starts.txt.expected"},
	{source: "docgen/p2/docgen_values.spin2", expected: "p2/docgen_values.txt.expected"},
	{source: "docgen/p2/docgen_motor.spin2", expected: "defined/docgen_motor.txt.expected",
		build: build{args: []string{"-D", "MOTOR_DEBUG"}}},
	{source: "docgen/defined/docgen_target.spin2", expected: "defined/docgen_target.txt.expected"},
	{source: "docgen/edge/edge_no_doc.spin2", expected: "edge/edge_no_doc.txt.expected"},
	{source: "docgen/edge/edge_con_unmarked.spin2", expected: "edge/edge_con_unmarked.txt.expected"},
	{source: "docgen/edge/edge_wrap_101.spin2", expected: "edge/edge_wrap_101.txt.expected"},
	{source: "docgen/diff/diff_crlf.spin2", expected: "diff/diff_crlf.txt.expected"},
	{source: "docgen/diff/diff_pri_stop.spin2", expected: "diff/diff_pri_stop.txt.expected"},
}

func readCorpus(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(testkit.Corpus(t, rel))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// generate is the document of the source at rel, under testdata, named as
// the command names it, stating facts.
func generate(t *testing.T, rel string, facts docgen.Facts) string {
	t.Helper()
	text := source.DecodeUnicode(readCorpus(t, rel))
	base := path.Base(rel)
	return string(docgen.Generate(strings.TrimSuffix(base, path.Ext(base)), text, facts))
}

// compiled is what the command's compile of the source at rel, under
// testdata, as b says, found for the document: the facts the command gives
// docgen. A source that does not compile fails the test.
func compiled(t *testing.T, rel string, b build) docgen.Facts {
	t.Helper()
	dir := testkit.Dir(t, b.beside)
	files := testkit.Files{path.Base(rel): string(readCorpus(t, rel))}
	for _, name := range b.with {
		files[name] = string(readCorpus(t, path.Join(path.Dir(rel), name)))
	}
	testkit.Write(t, dir, files)
	var facts *docgen.Facts
	r := testkit.Invocation{
		Dir: dir,
		Inspect: func(res *compile.Result) {
			facts = &docgen.Facts{Version: res.RequiredVersion(), Constant: res.Constant, StructSize: res.StructSize,
				Lines: res.Activity(), Code: preproc.Code, After: preproc.AfterComment}
		},
		InspectP1: func(res *program.Result) {
			facts = &docgen.Facts{Constant: res.Constant, Lines: res.Top.Activity, Code: p1token.Code,
				After: p1token.AfterComment}
		},
	}.Run(append(slices.Clone(b.args), "--doc", path.Base(rel))...)
	if r.Code != 0 || facts == nil {
		t.Fatalf("compiling %s: exit %d\n%s", rel, r.Code, r.Stderr)
	}
	return *facts
}

// Each document is the expected one, with its facts from our compiler. Every
// line ends with LF, whatever the source's line endings.
func TestExpectedDocuments(t *testing.T) {
	for _, c := range docCases {
		t.Run(c.expected, func(t *testing.T) {
			got := generate(t, c.source, compiled(t, c.source, c.build))
			if strings.Contains(got, "\r") {
				t.Fatal("the document holds a carriage return")
			}
			want := string(readCorpus(t, "docgen/"+c.expected))
			if got != want {
				t.Errorf("document differs from the expected one at line %d\n got: %q\nwant: %q", firstDiff(got, want)+1,
					lineAt(got, firstDiff(got, want)), lineAt(want, firstDiff(got, want)))
			}
		})
	}
}

// Every fact an expected document states from the compile is the reference
// compiler's (README.md in testdata/docgen): each enumerated value, from the symbol table of
// pnut-ts -l for a Spin2 source and of OpenSpin -v for a Spin source; each
// structure's size, from pnut-ts -l of the source with a DAT label before and
// after "BYTE 0[SIZEOF(name)]"; and the Spin2 version, from the version line
// of pnut-ts -l, stated when above v41. Our compiler gives each the same.
func TestFactsAreTheReferences(t *testing.T) {
	for _, c := range []struct {
		source  string
		build   build
		version int
		values  map[string]int32
		sizes   map[string]int
	}{
		{source: "docgen/ext/docgen_con_test.spin2", build: build{beside: childStub}, version: 46,
			values: map[string]int32{"MODE_NONE": 0, "MODE_RAW": 1, "MODE_FULL": 2},
			sizes:  map[string]int{"point_t": 8, "color_t": 4, "pixel_t": 12}},
		{source: "docgen/ext/micro_sd_fat32_fs.spin2", version: 47, sizes: map[string]int{"cid_t": 16, "scr_t": 8}},
		{source: "docgen/p2/docgen_motor.spin2", version: 46,
			values: map[string]int32{"STOPPED": 0, "RUNNING": 1, "HOMING": 2, "FAULTED": 3},
			sizes:  map[string]int{"motor_cfg": 12, "motor_state": 20}},
		{source: "docgen/p2/docgen_motor.spin2", build: build{args: []string{"-D", "MOTOR_DEBUG"}}, version: 46,
			values: map[string]int32{"STOPPED": 0, "RUNNING": 1, "HOMING": 2, "FAULTED": 3},
			sizes:  map[string]int{"motor_cfg": 12, "motor_state": 20}},
		{source: "docgen/p2/docgen_sensors.spin2", version: 50,
			values: map[string]int32{"KIND_TEMP": 1, "KIND_HUMIDITY": 3, "KIND_PRESSURE": 5},
			sizes:  map[string]int{"reading": 12}},
		{source: "docgen/p2/docgen_packets.spin2", version: 47,
			sizes: map[string]int{"wire_hdr": 8, "header": 4, "body": 34, "packet": 46, "trailer": 4, "ring": 192}},
		{source: "docgen/p2/docgen_display.spin2", version: 51, sizes: map[string]int{"point": 4, "rect": 8}},
		{source: "docgen/p2/docgen_palette.spin2", values: map[string]int32{
			"RED": 0, "GREEN": 1, "BLUE": 2, "CYAN": 3, "MAGENTA": 4, "YELLOW": 5,
			"REG_CTRL": 0x10, "REG_STATUS": 0x14, "REG_DATA": 0x18,
			"LEVEL_LOW2": -2, "LEVEL_LOW1": -1, "LEVEL_ZERO": 0,
			"SLOT_A": 0, "SLOT_B": 2, "SLOT_C": 3, "REG_SPARE": 4,
		}},
		{source: "docgen/p2/docgen_starts.spin2", version: 45, values: map[string]int32{
			"BARE_A": 0, "BARE_B": 1, "BARE_C": 2, "NAMED_A": 7, "NAMED_B": 8, "NAMED_C": 9,
			"EXPR_A": 5, "EXPR_B": 6, "EXPR_C": 7, "BIN_A": 5, "BIN_B": 6, "QUAT_A": 6, "QUAT_B": 7,
			"F_A": 0, "F_B": 1, "F_C": 20, "DEC_A": 0, "AFTER_A": 4, "AFTER_B": 5,
			"PAST_LIMIT": 6, "SPARE": 7, "LAST": 9,
		}},
		{source: "docgen/defined/docgen_target.spin2"},
		{source: "docgen/edge/edge_no_doc.spin2"},
		{source: "docgen/edge/edge_con_unmarked.spin2", version: 45},
		{source: "docgen/edge/edge_wrap_101.spin2"},
		{source: "docgen/diff/diff_crlf.spin2", version: 46},
		{source: "docgen/diff/diff_pri_stop.spin2"},
		{source: "docgen/p2/docgen_values.spin2", values: map[string]int32{"QUOTE_CHAR": 0x27, "WIDTH": 4, "HEIGHT": 3, "AREA": 12}},
		{source: "docgen/p1/docgen_modes.spin", values: map[string]int32{
			"MODE_IDLE": 0, "MODE_RX": 1, "MODE_TX": 3, "MODE_SPARE": 4, "PORT_A": 0x10, "PORT_B": 0x11,
		}},
		{source: "docgen/p1/docgen_line_one_directive.spin", values: map[string]int32{"SHOWN": 10, "KEPT": 1}},
		{source: "docgen/p1/docgen_values.spin", values: map[string]int32{"QUOTE_CHAR": 0x27, "WIDTH": 4, "HEIGHT": 3}},
		{source: "docgen/p2/docgen_comments.spin2", values: map[string]int32{"BRACE_CHAR": 0x7B, "AFTER_BRACE": 5}},
		{source: "docgen/p1/docgen_comments.spin", values: map[string]int32{"BRACE_CHAR": 0x7B, "AFTER_BRACE": 5}},
		{source: "docgen/p2/docgen_after_close.spin2", values: map[string]int32{"AFTER_CLOSE": 9, "AFTER_DOC": 10, "AFTER_NESTED": 11}},
		{source: "docgen/p1/docgen_after_close.spin", values: map[string]int32{"AFTER_CLOSE": 9, "AFTER_DOC": 10, "AFTER_NESTED": 11}},
	} {
		t.Run(strings.Join(append(slices.Clone(c.build.args), c.source), " "), func(t *testing.T) {
			facts := compiled(t, c.source, c.build)
			if facts.Version != c.version {
				t.Errorf("version %d, want %d", facts.Version, c.version)
			}
			for name, want := range c.values {
				if got, ok := facts.Constant(strings.ToLower(name)); !ok || got != want {
					t.Errorf("%s = %d (found %v), want %d", name, got, ok, want)
				}
			}
			for name, want := range c.sizes {
				if got, ok := facts.StructSize(strings.ToUpper(name)); !ok || got != want {
					t.Errorf("sizeof(%s) = %d (found %v), want %d", name, got, ok, want)
				}
			}
		})
	}
}

func firstDiff(a, b string) int {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range min(len(al), len(bl)) {
		if al[i] != bl[i] {
			return i
		}
	}
	return min(len(al), len(bl))
}

func lineAt(s string, i int) string {
	lines := strings.Split(s, "\n")
	if i < len(lines) {
		return lines[i]
	}
	return "(end)"
}

// -D MOTOR_DEBUG brings in the method under #ifdef MOTOR_DEBUG, as it does in
// the compile.
func TestDefineFollowsTheCompile(t *testing.T) {
	rel := "docgen/p2/docgen_motor.spin2"
	with := generate(t, rel, compiled(t, rel, build{args: []string{"-D", "MOTOR_DEBUG"}}))
	without := generate(t, rel, compiled(t, rel, build{}))
	if !strings.Contains(with, "PUB debugDump()") || strings.Contains(without, "PUB debugDump()") {
		t.Error("-D MOTOR_DEBUG does not bring in the method under #ifdef MOTOR_DEBUG")
	}
}

// A directive on the first line of a Spin source is done, as on any other
// line: "#define LIMIT 10" there defines LIMIT, so the #ifdef after it keeps
// its branch and the #ifndef drops its own. The compile records line 1 as not
// active and the tests of LIMIT, and the document reads the file as the
// compile does.
func TestLineOneFollowsTheCompile(t *testing.T) {
	rel := "docgen/p1/docgen_line_one_directive.spin"
	facts := compiled(t, rel, build{})
	want := []source.SymbolTest{{Name: "LIMIT", Defined: true}, {Name: "LIMIT", Defined: true}}
	if facts.Lines.LineActive(1) || !slices.Equal(facts.Lines.Tests, want) {
		t.Errorf("line 1: active %v, tests %+v", facts.Lines.LineActive(1), facts.Lines.Tests)
	}
	if got := generate(t, rel, facts); !strings.Contains(got, "  KEPT  =     1") || strings.Contains(got, "DROPPED") ||
		!strings.Contains(got, "(Active features: LIMIT)") {
		t.Errorf("the document does not read the file as the compile does:\n%s", got)
	}
}

// A method inside a block comment is no method: inside a { } comment that
// nests another, inside a {{ }} comment that holds a brace, or inside an
// indented { } comment. The public methods the document lists are the ones in
// the symbol table of pnut-ts -l and of openspin -v, and the record the
// compile keeps says which lines begin inside which comment.
func TestBlockCommentsAreTheCompilers(t *testing.T) {
	want := []source.BlockComment{
		8:  {},
		9:  {Kind: source.PlainComment, Depth: 1},
		10: {Kind: source.PlainComment, Depth: 1},
		11: {},
		13: {Kind: source.DocComment, Depth: 1},
		14: {Kind: source.DocComment, Depth: 1},
		15: {},
		20: {Kind: source.PlainComment, Depth: 1},
		21: {Kind: source.PlainComment, Depth: 1},
		22: {},
	}
	for _, c := range []struct{ rel, first, second string }{
		{"docgen/p2/docgen_comments.spin2", "PUB shown_one()", "PUB shown_two()"},
		{"docgen/p1/docgen_comments.spin", "PUB shown_one", "PUB shown_two"},
	} {
		t.Run(c.rel, func(t *testing.T) {
			facts := compiled(t, c.rel, build{})
			for n, b := range want {
				if n > 0 && facts.Lines.CommentAt(n) != b {
					t.Errorf("line %d begins inside %+v, want %+v", n, facts.Lines.CommentAt(n), b)
				}
			}
			got := generate(t, c.rel, facts)
			methods := "── Public Methods ──────────────────────────────────────────────\n\n" + c.first + "\n" + c.second + "\n\n"
			// The {{ }} comment above the first PUB is part of the top comments.
			_, body, _ := strings.Cut(got, "Object \"docgen_comments\" Interface:")
			if !strings.Contains(body, methods) || strings.Contains(body, "_hidden") {
				t.Errorf("the methods are not the compiler's:\n%s", got)
			}
		})
	}
}

// A line that begins inside a block comment holds code after the comment
// closes on it: AFTER_CLOSE after a { } comment, AFTER_DOC after a {{ }}
// comment and AFTER_NESTED after a { } comment that nests another. Each is a
// constant in the symbol table of pnut-ts -l and of openspin -v, and the
// document lists each with its value and its comment.
func TestCodeAfterACommentCloses(t *testing.T) {
	for _, rel := range []string{"docgen/p2/docgen_after_close.spin2", "docgen/p1/docgen_after_close.spin"} {
		t.Run(rel, func(t *testing.T) {
			got := generate(t, rel, compiled(t, rel, build{}))
			for _, want := range []string{
				"  AFTER_CLOSE, AFTER_DOC, AFTER_NESTED\n",
				"  AFTER_CLOSE  =  9    a constant after the close\n",
				"  AFTER_DOC    = 10    a constant after a doc comment\n",
				"  AFTER_NESTED = 11    a constant after a nested comment\n",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("the document does not hold %q:\n%s", want, got)
				}
			}
		})
	}
}

// Compiled as written, every line of the source is active and no symbol is
// tested, on both chips, and the document is the one of the source
// preprocessed, which holds no directive.
func TestNoPreprocessEveryLineIsActive(t *testing.T) {
	for _, rel := range []string{"docgen/p2/docgen_starts.spin2", "docgen/p1/docgen_modes.spin"} {
		t.Run(rel, func(t *testing.T) {
			facts := compiled(t, rel, build{args: []string{"--no-preprocess"}})
			n := len(jsstr.SplitLines(source.DecodeUnicode(readCorpus(t, rel))))
			for i := 1; i <= n; i++ {
				if !facts.Lines.LineActive(i) {
					t.Errorf("line %d is not active", i)
				}
			}
			if len(facts.Lines.Tests) != 0 {
				t.Errorf("tests %+v under --no-preprocess", facts.Lines.Tests)
			}
			got := generate(t, rel, facts)
			if want := generate(t, rel, compiled(t, rel, build{})); got != want {
				t.Errorf("the document under --no-preprocess differs:\n%s", got)
			}
		})
	}
}
