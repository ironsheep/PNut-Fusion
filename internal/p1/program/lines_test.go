package program

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// linesOf compiles the program whose top file is top.spin of files, with its
// line table, and requires the table to account for the image: the first
// long and the method returns are the records of no line, each where it is.
func linesOf(t *testing.T, files map[string]string, cfg Config) *Result {
	t.Helper()
	cfg.Lines, cfg.Preprocess = true, preproc.OpenSpin(false)
	res, err := compileIn(writeFiles(t, files), "top.spin", cfg)
	if err != nil {
		t.Fatal(openSpinText(err))
	}
	l := res.Lines
	if l == nil {
		t.Fatal("no line table")
	}
	var structure []linetable.Record
	if l.Tables {
		structure = append(structure, linetable.Record{Kind: linetable.FirstLong, Size: 4, Cog: linetable.NoCog})
	}
	for _, r := range l.Records {
		if r.Kind == linetable.MethodReturn {
			structure = append(structure, r)
		}
	}
	exists := func(file, line int) bool {
		return file >= 0 && file < len(l.Sources) && line <= len(l.Sources[file].Lines)
	}
	if err := linetable.Check(l.Records, l.Code, res.Image, l.HubBase, exists, structure); err != nil {
		t.Fatalf("the table does not account for the image: %v", err)
	}
	return res
}

// sourceLines returns the records of source lines, without their offsets.
func sourceLines(l *Lines) []linetable.Record {
	var out []linetable.Record
	for _, r := range l.Records {
		if r.Kind == linetable.Source {
			r.Offset = 0
			out = append(out, r)
		}
	}
	return out
}

// A line an #include brings in is named by the included file and its line
// there, and the includer's lines after it by their own numbers, not by
// their lines in the merged text. A label alone and a RES write nothing and
// have no record. The method's entry in the method table is its PUB line's.
func TestLinesOfAnInclude(t *testing.T) {
	res := linesOf(t, map[string]string{
		"top.spin": "' top\n#include \"inc.spin\"\nPUB main\n  return 1\n",
		"inc.spin": "' inc\nDAT\nlab\n        long 7\nr       res 1\n",
	}, Config{})
	l := res.Lines
	names := make([]string, len(l.Sources))
	for i, d := range l.Sources {
		names[i] = d.Base
	}
	if !slices.Equal(names, []string{"top.spin", "inc.spin"}) {
		t.Fatalf("documents %q", names)
	}
	if got := l.Sources[1].Lines[3]; got != (source.Line{Text: "        long 7", Num: 4, File: 1}) {
		t.Errorf("inc.spin line 4 %+v", got)
	}
	line := func(file, n, size int) linetable.Record {
		return linetable.Record{File: file, Line: n, Size: size, Cog: linetable.NoCog}
	}
	long7 := line(1, 4, 4)
	long7.Cog = 0
	want := []linetable.Record{line(0, 3, 4), long7, line(0, 4, 2)}
	if got := sourceLines(l); !slices.Equal(got, want) {
		t.Errorf("source lines\n got %v\nwant %v", got, want)
	}
	if l.HubBase != 0x10 || !l.Tables || len(l.Code) != len(res.Image)-0x10 {
		t.Errorf("code of %d bytes at $%X in an image of %d", len(l.Code), l.HubBase, len(res.Image))
	}
}

// A compile that recorded no line table has an annotation with no rows and
// one section, named after the top file.
func TestAnnotationOfACompileWithNoLines(t *testing.T) {
	res, err := compileIn(writeFiles(t, map[string]string{"top.spin": "PUB main\n  return 1\n"}), "top.spin",
		Config{Preprocess: preproc.OpenSpin(false)})
	if err != nil {
		t.Fatal(openSpinText(err))
	}
	if res.Lines != nil {
		t.Fatal("a line table without Config.Lines")
	}
	a := res.Annotation()
	if len(a.Records) != 0 {
		t.Errorf("records %v, want none", a.Records)
	}
	if len(a.Sections) != 1 || !slices.Equal(a.Sections[0].Names, []string{"top.spin"}) {
		t.Errorf("sections %+v, want one named top.spin", a.Sections)
	}
}

// The annotation reads a line by the number of its file and its own, and
// names a file by its number; a file or line that is not there has no text,
// and a file that is not there is named by its number.
func TestAnnotationTextAndFileNames(t *testing.T) {
	res := linesOf(t, map[string]string{
		"top.spin": "PUB main\n  return 1\n",
	}, Config{})
	a := res.Annotation()
	last := len(res.Lines.Sources[0].Lines)
	for _, c := range []struct {
		file, line int
		text       string
		ok         bool
	}{
		{0, 1, "PUB main", true},
		{0, last, "  return 1", true},
		{0, 0, "", false},
		{0, last + 1, "", false},
		{-1, 1, "", false},
		{99, 1, "", false},
	} {
		if text, ok := a.Text(c.file, c.line); text != c.text || ok != c.ok {
			t.Errorf("Text(%d, %d) = %q, %v; want %q, %v", c.file, c.line, text, ok, c.text, c.ok)
		}
	}
	if got := a.FileName(0); got != "top.spin" {
		t.Errorf("FileName(0) = %q, want top.spin", got)
	}
	if got := a.FileName(99); got != "file 99" {
		t.Errorf("FileName(99) = %q, want file 99", got)
	}
}

// ORG $1EF puts the line after it at cog address $7BC, in bytes, and the line
// after that, three bytes on, at $7BF; a line of ORGX mode has none. A
// negative ORG is refused, so no line has a negative cog address.
func TestLinesAtCogAddresses(t *testing.T) {
	res := linesOf(t, map[string]string{
		"top.spin": "PUB main\nDAT\n        org $1EF\n        byte 1, 2, 3\n        byte 4\n        orgx\n        long 5\n",
	}, Config{})
	var cogs []int
	for _, r := range sourceLines(res.Lines) {
		cogs = append(cogs, r.Cog)
	}
	// The PUB line's entry in the method table, the bytes, which end on a
	// long, so ORGX aligns with no zeros, then the long of ORGX mode.
	want := []int{linetable.NoCog, 0x7BC, 0x7BF, linetable.NoCog}
	if !slices.Equal(cogs, want) {
		t.Errorf("cog addresses %v, want %v", cogs, want)
	}
}

// A compile of DAT blocks alone has an image of the DAT bytes alone: the
// table holds the DAT lines at their offsets in it, from hub address 0, and
// the records of the object's first long and tables are left out with the
// bytes they were.
func TestLinesOfDatBlocksAlone(t *testing.T) {
	res := linesOf(t, map[string]string{
		"top.spin": "PUB main\nDAT\n        long 1\n        byte 2\n",
	}, Config{DatOnly: true})
	l := res.Lines
	want := []linetable.Record{
		{File: 0, Line: 3, Offset: 0, Size: 4, Cog: 0},
		{File: 0, Line: 4, Offset: 4, Size: 1, Cog: 4},
	}
	if l.Tables || l.HubBase != 0 || !slices.Equal(l.Records, want) {
		t.Errorf("tables %v, hub $%X, records\n got %v\nwant %v", l.Tables, l.HubBase, l.Records, want)
	}
}
