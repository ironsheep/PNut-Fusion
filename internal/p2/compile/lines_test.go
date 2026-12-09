package compile

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// compileLines compiles a source with its lines recorded, and requires the
// line table to account for the program's code (linetable.Check): every byte
// in one record, each where the downloaded image holds it, and the records of
// no line where the code's own tables put them.
func compileLines(t *testing.T, src string) (*Session, *Result) {
	t.Helper()
	s := NewSession()
	s.Configure(Options{Lines: true})
	res, err := s.Compile(lexV(t, spin2.MaxVersion, src))
	if err != nil {
		t.Fatal(err)
	}
	if res.Lines == nil {
		t.Fatal("a compile that records lines reports none")
	}
	var structure []linetable.Record
	if res.Lines.Spin {
		if structure, err = objlayout.Structure(res.Record.Image); err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Count(src, "\n") + 1
	exists := func(file, line int) bool { return file == testFile && line >= 1 && line <= lines }
	if err := linetable.Check(res.Lines.Records, res.Record.Image, res.Image, res.Record.HubBase, exists, structure); err != nil {
		t.Errorf("the line table does not account for the code:\n%v", err)
	}
	return s, res
}

// linesOf compiles a PASM-only source with its lines recorded, and returns
// its line records.
func linesOf(t *testing.T, src string) []linetable.Record {
	t.Helper()
	_, res := compileLines(t, src)
	return res.Lines.Records
}

// sourceLines are the numbers of the lines that have a record.
func sourceLines(recs []linetable.Record) []int {
	var out []int
	for _, r := range recs {
		if r.Kind == linetable.Source && !slices.Contains(out, r.Line) {
			out = append(out, r.Line)
		}
	}
	slices.Sort(out)
	return out
}

// rec is the record of a line of the test file.
func rec(line, offset, size, cog int) linetable.Record {
	return linetable.Record{File: testFile, Line: line, Offset: offset, Size: size, Cog: cog}
}

// Each DAT line is entered once, from the assembler's last pass, with the
// bytes it put in the image and the cog address it starts at. A line that
// puts nothing there, a label or a RES, has no record, and a RES moves the
// cog address of the line after it.
func TestDatLines(t *testing.T) {
	const no = linetable.NoCog
	for _, c := range []struct {
		name string
		src  string
		want []linetable.Record
	}{
		{"hub data", "DAT\n  byte 1, 2, 3\n  word 4\n", []linetable.Record{rec(2, 0, 3, no), rec(3, 3, 2, no)}},
		{"a label alone", "DAT\nfirst\n  long 1\nsecond\n  byte 2\n", []linetable.Record{rec(3, 0, 4, no), rec(5, 4, 1, no)}},
		{"a res", "DAT\n  org\n  nop\nbuf res 2\n  nop\n", []linetable.Record{rec(3, 0, 4, 0), rec(5, 4, 4, 12)}},
		{"cog padding before an instruction", "DAT\n  org\n  byte 1\n  nop\n", []linetable.Record{rec(3, 0, 1, 0), rec(4, 1, 7, 1)}},
		{"alignment and ORGH fill", "DAT\n  byte 1\n  alignl\n  org\n  nop\n  orgh $10\n  byte 2\n",
			[]linetable.Record{rec(2, 0, 1, no), rec(3, 1, 3, no), rec(5, 4, 4, 0), rec(6, 8, 8, no), rec(7, 16, 1, no)}},
		{"a DITTO block", "DAT\n  ditto 3\n  byte $$\n  ditto end\n  byte 9\n",
			[]linetable.Record{rec(3, 0, 1, no), rec(3, 1, 1, no), rec(3, 2, 1, no), rec(5, 3, 1, no)}},
		{"DITTO 0, set back", "DAT\n  ditto 0\n  byte 1, 2\n  ditto end\n  byte 9\n", []linetable.Record{rec(5, 0, 1, no)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := linesOf(t, c.src); !slices.Equal(got, c.want) {
				t.Errorf("records\n%v\nwant\n%v", got, c.want)
			}
		})
	}
}

// Every line of a method that writes bytes has a record of its own: the
// method's line, its statements, and the lines of the flow-control blocks
// that are not statements, ELSEIF, ELSE, a CASE's and a CASE_FAST's cases,
// OTHER, and the WHILE or UNTIL that closes a REPEAT. A line of a block on the
// line of its case has a record too.
func TestMethodLines(t *testing.T) {
	for _, c := range []struct {
		name string
		src  string
		want []int
	}{
		{"ELSEIF and ELSE", "PUB main() | a\n  if a == 1\n    a := 2\n  elseif a == 3\n    a := 4\n  else\n    a := 5\n",
			[]int{1, 2, 3, 4, 5, 6, 7}},
		{"ELSEIFNOT", "PUB main() | a\n  ifnot a\n    a := 2\n  elseifnot a == 3\n    a := 4\n", []int{1, 2, 3, 4, 5}},
		{"CASE and OTHER", "PUB main() | a\n  case a\n    1: a := 2\n    2..3:\n      a := 4\n    other:\n      a := 5\n",
			[]int{1, 2, 3, 4, 5, 6, 7}},
		{"CASE with no OTHER", "PUB main() | a\n  case a\n    1, 4:\n      a := 2\n    2:\n      a := 3\n", []int{1, 2, 3, 4, 5, 6}},
		{"CASE_FAST and OTHER", "PUB main() | a\n  case_fast a\n    1:\n      a := 2\n    2:\n      a := 3\n    other:\n      a := 5\n",
			[]int{1, 2, 3, 4, 5, 6, 7, 8}},
		// The REPEAT line writes nothing: the branch back is the closing line's.
		{"REPEAT closed by WHILE", "PUB main() | a\n  repeat\n    a++\n  while a < 10\n", []int{1, 3, 4}},
		{"REPEAT closed by UNTIL", "PUB main() | a\n  repeat\n    a++\n  until a > 10\n", []int{1, 3, 4}},
		{"REPEAT with a count", "PUB main() | a\n  repeat a\n    a++\n", []int{1, 2, 3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, res := compileLines(t, c.src)
			if got := sourceLines(res.Lines.Records); !slices.Equal(got, c.want) {
				t.Errorf("lines with records %v, want %v\n%v", got, c.want, res.Lines.Records)
			}
		})
	}
}

// A method whose blocks take passes to settle, the jump over a long block
// growing as the block is laid out, keeps the records of its last pass: the
// line inside the block has its bytes where the last pass put them.
func TestRelaxedMethodLines(t *testing.T) {
	var src strings.Builder
	src.WriteString("PUB main() | a\n  if a\n")
	for range 40 {
		src.WriteString("    a := $12345678\n")
	}
	src.WriteString("  a := 1\n")
	s, res := compileLines(t, src.String())
	if s.blockCompiles != 1 {
		t.Fatalf("%d blocks compiled until stable, want 1", s.blockCompiles)
	}
	if got := sourceLines(res.Lines.Records); len(got) != 43 {
		t.Errorf("lines with records %v, want 1 to 43", got)
	}
}

// A block compiled again in the same state is replayed from the compile kept
// of it, and its line records are recorded again where its bytes are put.
func TestReplayedBlockLines(t *testing.T) {
	src := "PUB main() | a\n  repeat\n    if a > 1\n      a := 2\n    else\n      a := 3\n  a := 4\n"
	s, res := compileLines(t, src)
	// The REPEAT's body starts where it does on every pass, so the IF in it is
	// compiled on the first and replayed on the second, which ends where the
	// first did.
	if s.blockCompiles != 2 {
		t.Fatalf("%d blocks compiled until stable, want 2: the inner IF was not replayed", s.blockCompiles)
	}
	if got, want := sourceLines(res.Lines.Records), []int{1, 2, 3, 4, 5, 6, 7}; !slices.Equal(got, want) {
		t.Errorf("lines with records %v, want %v", got, want)
	}
}

// Replaying a block's records keeps the compile with the line table the same
// as one that compiles the block again.
func TestReplayedRecordsAreVerified(t *testing.T) {
	src := "PUB main() | a\n  repeat 3\n    if a > 1\n      a := 2\n    a++\n"
	s := NewSession()
	check := &ReplayCheck{}
	s.Configure(Options{Lines: true, VerifyReplays: check})
	if _, err := s.Compile(lexV(t, spin2.MaxVersion, src)); err != nil {
		t.Fatal(err)
	}
	if check.Checked() == 0 {
		t.Error("no replay was checked")
	}
}

// The structure of an object, which no line writes, is recorded as its kind:
// the long that ends the method table, and each method's closing return.
func TestStructureRecords(t *testing.T) {
	_, res := compileLines(t, "PUB a()\n  a()\nPRI b()\n")
	var kinds []string
	for _, r := range res.Lines.Records {
		if r.Kind != linetable.Source {
			kinds = append(kinds, fmt.Sprintf("%s@%d", r.Kind, r.Offset))
		}
	}
	// Two method longs, then the table's end; a's code is its locals byte,
	// the call (three bytes) and its return; b's its locals byte and return.
	want := []string{"method table end@8", "method return@16", "method return@18", "fill@19"}
	if !slices.Equal(kinds, want) {
		t.Errorf("records of no line %v, want %v\n%v", kinds, want, res.Lines.Records)
	}
}

// A compile that is not asked to record lines reports none.
func TestNoLinesUnlessAsked(t *testing.T) {
	s := NewSession()
	res, err := s.Compile(lexV(t, spin2.MaxVersion, "DAT\n  byte 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if res.Lines != nil {
		t.Errorf("lines %v recorded unasked", res.Lines.Records)
	}
}
