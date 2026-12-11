package regress

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// checkLines is the line-table leg of a P1 run by PNut-Fusion's compiler. The
// run is compiled in-process, which the in-process runner has already done;
// for the binary, it is compiled again in-process, in the run's working
// folder, for its line table, and the image that compile writes must be the
// one the binary wrote, and start with the program's image. The table of a
// compile that succeeds must then account for the program's image
// (checkP1LineTable), whether or not the run writes it, and so must the
// annotated listing rendered from it, read back from its text
// (checkP1Annotated). A failure fails the
// run whatever the declared lists say of it. A reference compiler's run has
// no leg.
func (j *p1Judgement) checkLines(leg *lineLeg) {
	if !isOwn(j.runner) {
		return
	}
	defer leg.spend(time.Now())
	r := j.result
	if _, inProcess := j.runner.(InProcess); !inProcess {
		r = j.compileInProcess()
	}
	if r.BuiltP1 == nil {
		reason := fmt.Sprintf("%s: no compile succeeds, exit %d", j.area(), r.ExitCode)
		if r.ExitCode == 0 {
			j.fail("", "line table: the run succeeded and its compile was not seen")
		}
		leg.count(reason)
		return
	}
	leg.count("")
	// A compile of DAT blocks alone has no tables to compare with, under the
	// rule or not.
	if l := r.BuiltP1.Lines; l != nil && l.Tables && p1TablesWrapped(r.BuiltP1) {
		leg.wrap(fmt.Sprintf("%s/%s [%s]", j.area(), j.leg.c.Name, j.leg.run.ID()))
	}
	if err := checkP1LineTable(r.BuiltP1); err != nil {
		j.fail("", "line table does not account for the image:\n%v", err)
	}
	if err := checkP1Annotated(r.BuiltP1); err != nil {
		j.fail("", "annotated listing does not account for the image:\n%v", err)
	}
}

// wrappedTablesEntry is the entry of the committed ledger of OpenSpin's
// defects that p1TablesWrapped follows: an image of 64 KiB or more is cut
// short, its 16-bit fields wrapped.
const wrappedTablesEntry = 8

// p1TablesWrapped reports whether the image of a compile has tables that are
// not the reference for where its records of no line lie: those of a top
// object whose program was 0x10000 bytes or more before distilling. OpenSpin
// keeps the lengths and offsets of an object's tables, and the distiller's
// map of the objects, in 16 bits, and writes such a program all the same
// (ledger entry 8): its tables hold those lengths and offsets cut to 16 bits,
// not where its objects, methods and returns lie, and the distiller lays
// objects over each other at the wrapped offsets. Such a compile's table is
// checked on its bytes and lines in full, and its records of no line are not
// compared with the image's tables.
func p1TablesWrapped(res *program.Result) bool {
	return len(res.Top.File.Program)+res.Top.Distilled >= 0x10000
}

// area names the run's area as the leg's summary does: its folder's name
// without "-tests".
func (j *p1Judgement) area() string {
	return strings.TrimSuffix(filepath.Base(j.leg.area), "-tests")
}

// compileInProcess compiles the run again in-process, in its working folder,
// and holds the image the binary wrote, if it wrote one, to the one the
// in-process compile writes over it, which must start with the program's
// image.
func (j *p1Judgement) compileInProcess() Result {
	args, err := p1Argv(InProcess{}, j.leg.run)
	if err != nil {
		j.fail("", "line table: %v", err)
		return Result{ExitCode: -1}
	}
	out := ""
	if j.names.Output != "" {
		out = filepath.Join(j.work, filepath.FromSlash(j.names.Output))
	}
	written, wrote := readIf(out)
	r := InProcess{}.Run(j.work, args)
	if r.BuiltP1 == nil || !wrote {
		return r
	}
	again, ok := readIf(out)
	switch {
	case !ok:
		j.fail("", "line table: the binary wrote %s and the in-process compile did not", j.names.Output)
	case !bytes.Equal(again, written):
		j.fail("", "line table: the in-process compile's %s is not the binary's", j.names.Output)
	case !bytes.HasPrefix(written, r.BuiltP1.Image):
		j.fail("", "line table: %s does not start with the program's image", j.names.Output)
	}
	return r
}

// readIf reads the file at path, and reports false for no path or no file.
func readIf(path string) ([]byte, bool) {
	if path == "" {
		return nil, false
	}
	data, err := os.ReadFile(path)
	return data, err == nil
}

// checkP1LineTable requires a P1 compile's line table to account for its
// image (linetable.Check): the records' bytes, read from the image at their
// hub addresses, reproduce the code exactly, each source record names a line
// of a file the compile read, and the records of no line are where the
// image's tables put them (p1Structure), unless those tables wrapped
// (p1TablesWrapped).
func checkP1LineTable(res *program.Result) error {
	l := res.Lines
	if l == nil {
		return errors.New("the compile recorded no line table")
	}
	var structure []linetable.Record
	var err error
	if p1TablesWrapped(res) {
		structure = unplaced(l.Records)
	} else {
		structure, err = p1Structure(l)
	}
	return errors.Join(err, linetable.Check(l.Records, l.Code, res.Image, l.HubBase, linesOf(l.Sources), structure))
}

// unplaced returns the records of no line, each where it is: the structure
// that holds them to nothing but themselves.
func unplaced(records []linetable.Record) []linetable.Record {
	var out []linetable.Record
	for _, r := range records {
		if r.Kind != linetable.Source && r.Kind != linetable.Fill {
			out = append(out, r)
		}
	}
	return out
}

// p1Structure returns the records of no line that the image's tables place,
// for a table whose code holds them: the first long of each object
// (objlayout.Structure), and the return of each method. A method's code ends
// with its return and then the characters of its strings, which the tables
// do not tell apart, so its return is the one return record in the bytes
// from the method's start to the next method's, or to the end of the
// object's own bytes, and must be the one byte 0x32. A return record in no
// method's bytes is left out, so the check finds it where no table puts one.
// The error says which methods have no such return, with the records of the
// others returned.
func p1Structure(l *program.Lines) ([]linetable.Record, error) {
	if !l.Tables {
		return nil, nil
	}
	objs, err := objlayout.Objects(l.Code)
	if err != nil {
		return nil, err
	}
	out := objlayout.FirstLongs(objs)
	var returns []linetable.Record
	for _, r := range l.Records {
		if r.Kind == linetable.MethodReturn {
			returns = append(returns, r)
		}
	}
	slices.SortStableFunc(returns, func(x, y linetable.Record) int { return cmp.Compare(x.Offset, y.Offset) })
	// from is the place in returns of the first return at or after offset.
	from := func(offset int) int {
		i, _ := slices.BinarySearchFunc(returns, offset, func(r linetable.Record, offset int) int { return cmp.Compare(r.Offset, offset) })
		return i
	}
	var errs []error
	for _, o := range objs {
		starts := slices.Clone(o.Methods)
		slices.Sort(starts)
		for i, start := range starts {
			end := o.Size
			if i+1 < len(starts) {
				end = starts[i+1]
			}
			lo, hi := o.Offset+start, o.Offset+end
			found := returns[from(lo):max(from(lo), from(hi))]
			switch {
			case len(found) != 1:
				errs = append(errs, fmt.Errorf("the method at $%05X has %d return records, want 1", lo, len(found)))
			case found[0].Size != 1 || found[0].End() > len(l.Code) || l.Code[found[0].Offset] != 0x32:
				errs = append(errs, fmt.Errorf("%s of the method at $%05X is not the byte $32", found[0], lo))
			default:
				out = append(out, found[0])
			}
		}
	}
	return out, errors.Join(errs...)
}

// p1LineCase is a run of the P1 corpus: the first run of the case name, in
// the area folder area, whose top file is top.
type p1LineCase struct{ area, name, top string }

// compile compiles the run in-process, in a staged copy, and returns the
// result of its compile.
func (lc p1LineCase) compile(t *testing.T) *program.Result {
	t.Helper()
	area := filepath.Join(p1CorpusRoot(t), lc.area)
	m, err := p1corpus.Load(area)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(m.Cases, func(c p1corpus.Case) bool { return c.Name == lc.name })
	if i < 0 {
		t.Fatalf("%s/%s: no such case", lc.area, lc.name)
	}
	c := m.Cases[i]
	k := slices.IndexFunc(c.Runs, func(r p1corpus.Run) bool { return r.Top == lc.top })
	if k < 0 {
		t.Fatalf("%s/%s: no run of %s", lc.area, lc.name, lc.top)
	}
	work, err := p1run.Stage(area, m, c, c.Runs[k], t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	args, err := p1Argv(InProcess{}, c.Runs[k])
	if err != nil {
		t.Fatal(err)
	}
	r := InProcess{}.Run(work, args)
	if r.BuiltP1 == nil || r.BuiltP1.Lines == nil {
		t.Fatalf("%s/%s: no line table (exit %d)\n%s%s", lc.area, lc.name, r.ExitCode, r.Stdout, r.Stderr)
	}
	return r.BuiltP1
}

// p1LineCases are the P1 runs the check of the check compiles: DAT and cog
// PASM alone, a program with methods and a child, and one whose distiller
// removed a duplicate child.
var p1LineCases = []p1LineCase{
	{"DAT-PASM-tests", "dat_directives", "top.spin"},
	{"PROGRAMS", "Txx_-_Fast_Serial_Transmitter_for_PASM_and_Spin", "txxdemo.spin"},
	{"PROGRAMS", "GPS_Float_Lite_Demo", "GPS_Float_Lite_Demo.spin"},
}

// A child's lines are placed in its parent's table where its program is
// linked, the duplicate copies the distiller removes go with their bytes, and
// the bytes linking patched are read from the final image: the table of a
// case whose distiller removed bytes accounts for its image, and holds the
// lines of a file other than the top object's.
func TestP1LineTableOfALinkedDistilledChild(t *testing.T) {
	c := p1LineCases[2]
	res := c.compile(t)
	if res.Distilled == 0 {
		t.Fatalf("%s/%s: the distiller removed nothing", c.area, c.name)
	}
	if err := checkP1LineTable(res); err != nil {
		t.Fatal(err)
	}
	top := res.Lines.Sources[0].ID
	if !slices.ContainsFunc(res.Lines.Records, func(r linetable.Record) bool {
		return r.Kind == linetable.Source && r.File != top
	}) {
		t.Error("no record of a child's line")
	}
}

// A run whose program was 0x10000 bytes or more before distilling is checked
// without the image's tables, which do not place its records, and its check
// keeps the rest of its strength: with any one record left out, or any one
// record's offset one byte on, it fails. A program of less is never left to
// that rule: not the 30,000-byte control of the same defect, not a program
// one byte short of 0x10000 with its distilled bytes counted, nor any of the
// runs the check of the check compiles.
func TestP1WrappedTablesKeepTheBytesAndLinesCheck(t *testing.T) {
	wrapped := p1LineCase{"CLI-tests", "own_size_over_64k_truncated", "top.spin"}
	res := wrapped.compile(t)
	if !p1TablesWrapped(res) {
		t.Fatalf("%s: a program of %d bytes, %d distilled, is not under the rule", wrapped.name, len(res.Top.File.Program), res.Top.Distilled)
	}
	if _, err := p1Structure(res.Lines); err == nil {
		t.Errorf("%s: the image's tables place its records; the rule is not needed", wrapped.name)
	}
	if err := checkP1LineTable(res); err != nil {
		t.Fatalf("%s: the whole table fails: %v", wrapped.name, err)
	}
	requireRecordsMatter(t, wrapped.name, &res.Lines.Records, true, func() error { return checkP1LineTable(res) })

	control := p1LineCase{"CLI-tests", "own_size_under_64k_control", "top.spin"}
	for _, c := range append([]p1LineCase{control}, p1LineCases...) {
		if res := c.compile(t); p1TablesWrapped(res) {
			t.Errorf("%s/%s: a program of %d bytes, %d distilled, is under the rule", c.area, c.name, len(res.Top.File.Program), res.Top.Distilled)
		}
	}
	short := &program.Result{Top: &program.Object{File: objfile.File{Program: make([]byte, 0xFFF0)}, Distilled: 0xF}}
	if p1TablesWrapped(short) {
		t.Error("a program of 0xFFFF bytes before distilling is under the rule")
	}
	short.Top.Distilled++
	if !p1TablesWrapped(short) {
		t.Error("a program of 0x10000 bytes before distilling is not under the rule")
	}
}

// TestP1LineCheckFindsAnOmittedRecord checks the P1 leg's check: each case,
// compiled in-process, accounts for its image, and with any one record left
// out, or any one record's offset one byte on, it does not.
func TestP1LineCheckFindsAnOmittedRecord(t *testing.T) {
	for _, c := range p1LineCases {
		res := c.compile(t)
		recs := res.Lines.Records
		if err := checkP1LineTable(res); err != nil {
			t.Fatalf("%s/%s: the whole table fails: %v", c.area, c.name, err)
		}
		if len(recs) < 2 {
			t.Fatalf("%s/%s: %d line records", c.area, c.name, len(recs))
		}
		requireRecordsMatter(t, c.area+"/"+c.name, &res.Lines.Records, true, func() error { return checkP1LineTable(res) })
	}
}
