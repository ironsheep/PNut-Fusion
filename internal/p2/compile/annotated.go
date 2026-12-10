package compile

import (
	"strconv"
	"strings"
	"sync"

	shared "github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// Annotation is what the annotated listing shows of the program's code: its
// line table, the images of its memory layout, in the map's order, and the
// lines and names of the files the records name. A line's text is the line as
// its file was written. doc finds a document the compile's own do not, the
// file of an #include, and reports false for one it does not know either;
// such a file, or every one with a nil doc, is named by its ID, and its lines
// are shown as the preprocessor passed them on. A program whose layout cannot
// be read is one section, named after the top object's file.
func (r *Result) Annotation(doc func(file int) (*source.Document, bool)) shared.Annotation {
	a := shared.Annotation{Code: r.Record.Image, HubBase: r.Record.HubBase}
	var docs []*source.Document
	if r.Lines != nil {
		a.Records, docs = r.Lines.Records, r.Lines.Sources
	}
	lay, _ := r.Layout() // nil when the layout cannot be read
	top := ""
	if r.Record.Top != nil {
		top = r.Record.Top.Source
	}
	a.Sections = shared.SectionsOf(lay, top, len(a.Code))
	byID := map[int]*source.Document{}
	for _, d := range docs {
		if d != nil {
			byID[d.ID] = d
		}
	}
	find := func(file int) *source.Document {
		if d, ok := byID[file]; ok {
			return d
		}
		if doc != nil {
			if d, ok := doc(file); ok {
				return d
			}
		}
		return nil
	}
	texts := sync.OnceValue(func() map[fileLine]lineText { return lineTexts(docs) })
	a.Text = func(file, line int) (string, bool) {
		if d := find(file); d != nil && line >= 1 && line <= len(d.Written) {
			return d.Written[line-1], true
		}
		t, ok := texts()[fileLine{file, line}]
		return t.as(), ok
	}
	a.FileName = func(file int) string {
		if d := find(file); d != nil {
			return d.Base
		}
		return "file " + strconv.Itoa(file)
	}
	return a
}

// fileLine is a line of a file: the file's document ID and the line's number.
type fileLine struct{ file, line int }

// lineText is the first text the documents hold for a line, and whether they
// hold more than one.
type lineText struct {
	first    string
	repeated bool
}

// as is the line as written. A document holds a line the preprocessor changed
// twice: what the author wrote, as a comment, then what it became, so the first
// of two is the line as written, less the comment's mark.
func (t lineText) as() string {
	if t.repeated {
		return strings.TrimPrefix(t.first, "' ")
	}
	return t.first
}

// lineTexts returns the text of each line of a file the documents hold, the
// first in document order, each document once.
func lineTexts(docs []*source.Document) map[fileLine]lineText {
	seen := map[int]bool{}
	out := map[fileLine]lineText{}
	for _, d := range docs {
		if d == nil || seen[d.ID] {
			continue
		}
		seen[d.ID] = true
		for _, l := range d.Lines {
			k := fileLine{l.File, l.Num}
			t, ok := out[k]
			if !ok {
				t.first = l.Text
			}
			t.repeated = ok
			out[k] = t
		}
	}
	return out
}
