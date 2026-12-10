package regress

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/linetable"
	"github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	p2listing "github.com/ironsheep/PNut-Fusion/internal/p2/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/objlayout"
	"github.com/ironsheep/PNut-Fusion/internal/source"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// The annotated listing leg runs the line-table check through the listing
// --list-verbose writes: the listing is rendered from the compile, its rows
// are read back from the text alone, and what they show must account for the
// program's code as the line table must (linetable.Check), against the same
// downloaded image and the same structure of the image's tables: each row's
// bytes, placed at its hub address, are the image's, every byte of the code
// is in exactly one line's rows, each line a row names exists, and the rows
// of no line are where the tables put them. Every source line that has a
// record must have a row, with the line's text.

// shownRecord is a record read back from the rows of an annotated listing:
// the record, at its offset in the code, the name of its line's file, the
// bytes its rows show and the text its first row shows.
type shownRecord struct {
	rec   linetable.Record
	file  string
	shown []byte
	text  string
}

// nameLine is a line of a file named by the file's name.
type nameLine struct {
	file string
	line int
}

// shownKinds are the kinds of the records of no line, by the text their rows
// show.
var shownKinds = func() map[string]linetable.Kind {
	out := map[string]linetable.Kind{}
	for k := linetable.Kind(1); !strings.HasPrefix(k.String(), "kind "); k++ {
		out["("+k.String()+")"] = k
	}
	return out
}()

// readAnnotated reads the rows of the sections of an annotated listing back
// into the records they show, at their hub addresses less hubBase. A row with
// a line number begins a record of that line, of the file the section's
// heading or the last file line names; a row whose text is a kind's begins a
// record of that kind; a row of neither goes on with the record before it,
// and must start where it ends.
func readAnnotated(text string, hubBase int) ([]shownRecord, error) {
	var out []shownRecord
	var errs []error
	file := ""
	for _, ln := range testkit.ClassifyListing(text) {
		line := ln.Text
		bad := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("listing line %d %q: %s", ln.Number+1, line, fmt.Sprintf(format, args...)))
		}
		switch ln.Kind {
		case testkit.SectionHeading:
			i := strings.LastIndex(line, "  (")
			if i < 0 || !strings.HasSuffix(line, ") ====") {
				bad("not a section heading")
				continue
			}
			file = line[len("==== "):i]
			continue
		case testkit.FileLine:
			name, ok := strings.CutSuffix(strings.TrimPrefix(line, listing.FileHeading), " ----")
			if !ok {
				bad("not a file line")
			}
			file = name
			continue
		case testkit.OtherLine:
			continue
		}
		row, err := testkit.ParseRow(line)
		if err != nil {
			bad("%v", err)
			continue
		}
		offset := row.Hub - hubBase
		switch {
		case row.Line > 0:
			out = append(out, shownRecord{
				rec:  linetable.Record{Kind: linetable.Source, Line: row.Line, Offset: offset, Size: len(row.Data), Cog: linetable.NoCog},
				file: file, shown: row.Data, text: row.Text,
			})
		case row.Text != "":
			k, ok := shownKinds[row.Text]
			if !ok {
				bad("no line number, and %q is no kind of record", row.Text)
				continue
			}
			out = append(out, shownRecord{rec: linetable.Record{Kind: k, Offset: offset, Size: len(row.Data), Cog: linetable.NoCog}, shown: row.Data, text: row.Text})
		case len(out) == 0:
			bad("goes on with no record before it")
		default:
			last := &out[len(out)-1]
			if offset != last.rec.End() {
				bad("goes on at $%05X with the record before it, which ends at $%05X", row.Hub, hubBase+last.rec.End())
			}
			last.rec.Size += len(row.Data)
			last.shown = append(last.shown, row.Data...)
		}
	}
	return out, errors.Join(errs...)
}

// knownLines holds, for each line of the documents of a compile, by the name
// of its file and its number, the texts the annotated listing may show for it.
type knownLines map[nameLine]map[string]bool

// knownTexts returns the lines of docs, each with the text a gives it as the
// listing shows it.
func knownTexts(a listing.Annotation, docs []*source.Document) knownLines {
	known := knownLines{}
	for _, d := range docs {
		if d == nil {
			continue
		}
		for _, l := range d.Lines {
			k := nameLine{a.NameOf(l.File), l.Num}
			if known[k] == nil {
				known[k] = map[string]bool{}
			}
			if t, ok := a.Text(l.File, l.Num); ok {
				known[k][listing.ShownText(t)] = true
			}
		}
	}
	return known
}

// checkAnnotated reads the rows of the annotated listing text back, and
// requires them to account for the code of a, as downloaded in loaded, as a's
// line table must: linetable.Check over the records they show, whose lines
// must be lines of known, with the structure of the image's tables, which
// structure gives from those records. Each row's bytes must be loaded's at its
// hub address, each source line of a's records must have a row, and each
// line's row must show the line as known gives it.
func checkAnnotated(text []byte, a listing.Annotation, known knownLines, loaded []byte,
	structure func([]linetable.Record) ([]linetable.Record, error)) error {
	shown, err := readAnnotated(string(text), a.HubBase)
	if err != nil {
		return err
	}
	var errs []error
	ids, names := map[string]int{}, []string{}
	records := make([]linetable.Record, len(shown))
	present := map[nameLine]bool{}
	for i, s := range shown {
		r := s.rec
		if r.Kind == linetable.Source {
			id, ok := ids[s.file]
			if !ok {
				id = len(names)
				ids[s.file], names = id, append(names, s.file)
			}
			r.File = id
			k := nameLine{s.file, r.Line}
			present[k] = true
			if texts := known[k]; texts != nil && !texts[s.text] {
				errs = append(errs, fmt.Errorf("the row of line %d of %s shows %q, which is not the line", r.Line, s.file, s.text))
			}
		}
		records[i] = r
		hub := a.HubBase + r.Offset
		if hub < 0 || hub+len(s.shown) > len(loaded) || !bytes.Equal(s.shown, loaded[hub:hub+len(s.shown)]) {
			errs = append(errs, fmt.Errorf("the rows of %s show bytes the image does not hold at hub $%05X", r, hub))
		}
	}
	exists := func(file, line int) bool {
		return file >= 0 && file < len(names) && known[nameLine{names[file], line}] != nil
	}
	structural, err := structure(records)
	errs = append(errs, err, linetable.Check(records, a.Code, loaded, a.HubBase, exists, structural))
	for _, r := range a.Records {
		if r.Kind != linetable.Source {
			continue
		}
		if k := (nameLine{a.NameOf(r.File), r.Line}); !present[k] {
			errs = append(errs, fmt.Errorf("line %d of %s put bytes at $%05X and has no row", r.Line, k.file, a.HubBase+r.Offset))
			present[k] = true
		}
	}
	return errors.Join(errs...)
}

// rowLines returns the numbers, from 0, of the lines of an annotated listing
// that are rows of its sections.
func rowLines(text string) []int {
	var out []int
	for _, ln := range testkit.ClassifyListing(text) {
		if ln.Kind == testkit.RowLine {
			out = append(out, ln.Number)
		}
	}
	return out
}

// TestAnnotatedCheckFindsATamperedRow checks the leg's check: the annotated
// listing of each case, rendered from its compile, accounts for its code, and
// with any one row left out, or any one row's hub address one byte on, it
// does not. Large cases are tampered with at rows spread over the listing.
func TestAnnotatedCheckFindsATamperedRow(t *testing.T) {
	type subject struct {
		name  string
		text  []byte
		check func([]byte) error
	}
	var subjects []subject
	for _, c := range []struct{ suite, base string }{
		{"DAT-PASM", "gen_cor_dat_rcslow_autoclk"},
		{"OBJ", "spin_test14"},
	} {
		res := compileCase(t, c.suite, c.base)
		text, a := renderP2Annotated(res)
		known := knownTexts(a, res.Lines.Sources)
		subjects = append(subjects, subject{c.suite + "/" + c.base, text, func(text []byte) error {
			return checkAnnotated(text, a, known, res.Image, p2AnnotatedStructure(res))
		}})
	}
	for _, c := range p1LineCases {
		res := c.compile(t)
		text, a := renderP1Annotated(res)
		known := knownTexts(a, res.Lines.Sources)
		subjects = append(subjects, subject{c.area + "/" + c.name, text, func(text []byte) error {
			return checkAnnotated(text, a, known, res.Image, p1AnnotatedStructure(res))
		}})
	}
	const most = 200
	for _, s := range subjects {
		if err := s.check(s.text); err != nil {
			t.Fatalf("%s: the listing as rendered fails: %v", s.name, err)
		}
		lines := strings.Split(string(s.text), "\n")
		rows := rowLines(string(s.text))
		if len(rows) < 2 {
			t.Fatalf("%s: %d rows", s.name, len(rows))
		}
		step := max(1, len(rows)/most)
		for k := 0; k < len(rows); k += step {
			i := rows[k]
			dropped := strings.Join(slices.Delete(slices.Clone(lines), i, i+1), "\n")
			if err := s.check([]byte(dropped)); err == nil {
				t.Errorf("%s: with the row %q left out, the check passes", s.name, lines[i])
			}
			row, err := testkit.ParseRow(lines[i])
			if err != nil {
				t.Fatalf("%s: %v", s.name, err)
			}
			moved := slices.Clone(lines)
			hub := fmt.Sprintf("%05X", row.Hub)
			moved[i] = lines[i][:7] + fmt.Sprintf("%05X", row.Hub+1) + lines[i][7+len(hub):]
			if err := s.check([]byte(strings.Join(moved, "\n"))); err == nil {
				t.Errorf("%s: with the row %q one byte on, the check passes", s.name, lines[i])
			}
		}
	}
}

// renderP2Annotated renders the annotated listing of a P2 compile as the
// command writes it, but for the files of #includes, which the command names
// by name and which here are named by their IDs.
func renderP2Annotated(res *compile.Result) ([]byte, listing.Annotation) {
	l := res.Listing
	if res.Lines != nil && len(res.Lines.Sources) > 0 && res.Lines.Sources[0] != nil {
		l.Version = res.Lines.Sources[0].Version
	}
	a := res.Annotation(nil)
	return p2listing.RenderAnnotated(l, a), a
}

// checkP2Annotated is the annotated listing leg of a P2 compile
// (checkAnnotated), with the structure checkLineTable holds the records to.
func checkP2Annotated(res *compile.Result) error {
	if res.Lines == nil {
		return errors.New("the compile recorded no line table")
	}
	text, a := renderP2Annotated(res)
	return checkAnnotated(text, a, knownTexts(a, res.Lines.Sources), res.Image, p2AnnotatedStructure(res))
}

// p2AnnotatedStructure is the structure a P2 compile's annotated listing is
// held to: that of the image's tables for a Spin program, none for PASM alone.
func p2AnnotatedStructure(res *compile.Result) func([]linetable.Record) ([]linetable.Record, error) {
	return func([]linetable.Record) ([]linetable.Record, error) {
		if !res.Lines.Spin {
			return nil, nil
		}
		return objlayout.Structure(res.Record.Image)
	}
}

// renderP1Annotated renders the annotated listing of a P1 compile as the
// command writes it. A compile of DAT blocks alone, which the command writes
// no listing for, has only its heading for facts.
func renderP1Annotated(res *program.Result) ([]byte, listing.Annotation) {
	facts := listing.Listing{Heading: "Spin1"}
	if res.Lines != nil && res.Lines.Tables && res.Top.Report != nil {
		facts = res.Listing()
	}
	a := res.Annotation()
	return listing.RenderAnnotated(facts, a), a
}

// checkP1Annotated is the annotated listing leg of a P1 compile
// (checkAnnotated), with the structure checkP1LineTable holds the records to,
// read with the records the listing shows.
func checkP1Annotated(res *program.Result) error {
	l := res.Lines
	if l == nil {
		return errors.New("the compile recorded no line table")
	}
	text, a := renderP1Annotated(res)
	return checkAnnotated(text, a, knownTexts(a, l.Sources), res.Image, p1AnnotatedStructure(res))
}

// p1AnnotatedStructure is the structure a P1 compile's annotated listing is
// held to, read with the records the listing shows: that of the image's tables
// (p1Structure), or only the records of no line themselves where those tables
// wrapped (p1TablesWrapped).
func p1AnnotatedStructure(res *program.Result) func([]linetable.Record) ([]linetable.Record, error) {
	return func(records []linetable.Record) ([]linetable.Record, error) {
		if p1TablesWrapped(res) {
			return unplaced(records), nil
		}
		shown := *res.Lines
		shown.Records = records
		return p1Structure(&shown)
	}
}
