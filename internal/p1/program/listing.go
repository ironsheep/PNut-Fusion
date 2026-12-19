package program

import (
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/layout"
	shared "github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/source"
)

// typeNames are the listing's names of the symbol types an object adds to its
// table, which are the user symbols (OpenSpin d1991aa SymbolEngine.h:18-105).
var typeNames = map[symbols.Type]string{
	symbols.Con:         "CON_INT",
	symbols.ConFloat:    "CON_FLOAT",
	symbols.VarByte:     "VAR_BYTE",
	symbols.VarWord:     "VAR_WORD",
	symbols.VarLong:     "VAR_LONG",
	symbols.DatByte:     "DAT_BYTE",
	symbols.DatWord:     "DAT_WORD",
	symbols.DatLong:     "DAT_LONG",
	symbols.DatLongRes:  "DAT_LONG_RES",
	symbols.LocByte:     "LOC_BYTE",
	symbols.LocWord:     "LOC_WORD",
	symbols.LocLong:     "LOC_LONG",
	symbols.Obj:         "OBJ",
	symbols.ObjPub:      "OBJ_PUB",
	symbols.ObjCon:      "OBJ_CON_INT",
	symbols.ObjConFloat: "OBJ_CON_FLOAT",
	symbols.Sub:         "METHOD",
}

// typeName is the listing's name of a symbol type; a type it has no name for
// is shown by number.
func typeName(t symbols.Type) string {
	if name, ok := typeNames[t]; ok {
		return name
	}
	return fmt.Sprintf("?? %d ??", t)
}

// Listing returns the listing of the program: the top object's symbols, the
// clock the program starts with, the bytes distilling removed from the top
// object, the size of its object file and of its variables, and a dump of the
// object file. The bytes distilling removed are the ones the compile's own
// listing counts as longs. A compile of DAT blocks alone (Config.DatOnly) has no
// clock and no listing, and its Listing says nothing true.
func (r *Result) Listing() shared.Listing {
	top := r.Top
	l := shared.Listing{
		Heading: "Spin1",
		Settings: []shared.Setting{
			{Label: "CLKMODE", Value: shared.Hex(uint32(top.Clock.ClkMode))},
			{Label: "CLKFREQ", Value: shared.Decimal(int(uint32(top.Clock.ClkFreq)))},
		},
		Image:        top.Bytes,
		RemovedBytes: top.Distilled,
		VarBytes:     top.File.VarSize,
	}
	var xinFreq *shared.Setting
	for _, e := range top.Report.Symbols {
		l.Symbols = append(l.Symbols, shared.Symbol{Type: typeName(e.Type), Value: uint32(e.Value), Name: symbolName(e)})
		if xinFreq == nil && e.Type == symbols.Con && e.Name == "_XINFREQ" {
			xinFreq = &shared.Setting{Label: "XINFREQ", Value: shared.Decimal(int(uint32(e.Value)))}
		}
	}
	if xinFreq != nil {
		l.Settings = append(l.Settings, *xinFreq)
	}
	return l
}

// Annotation is what the annotated listing shows of the program's code: its
// line table (Result.Lines), the images of its memory layout, in the map's
// order, and the lines and names of the files the compile read. A compile
// that recorded no line table shows no rows. A program whose layout cannot be
// read, and a compile of DAT blocks alone, are one section, named after the
// top file.
func (r *Result) Annotation() shared.Annotation {
	l := r.Lines
	if l == nil {
		l = &Lines{}
	}
	a := shared.Annotation{Records: l.Records, Code: l.Code, HubBase: l.HubBase}
	var lay *layout.Layout
	if l.Tables {
		if got, err := r.Layout(); err == nil {
			lay = got
		}
	}
	a.Sections = shared.SectionsOf(lay, r.Top.Name, len(l.Code))
	docs := l.Sources
	doc := func(file int) *source.Document {
		if file < 0 || file >= len(docs) {
			return nil
		}
		return docs[file]
	}
	a.Text = func(file, line int) (string, bool) {
		d := doc(file)
		if d == nil || line < 1 || line > len(d.Lines) {
			return "", false
		}
		return d.Lines[line-1].Text, true
	}
	a.FileName = func(file int) string {
		if d := doc(file); d != nil {
			return d.Base
		}
		return fmt.Sprintf("file %d", file)
	}
	return a
}

// symbolName is the name of a symbol as the listing shows it. The table keeps
// two kinds of name with bytes that no text can show, and the listing writes
// those as numbers: a child object's method or constant as START,01, where 01
// is the child's number in hexadecimal, from 1, and a DAT local label as
// LOOP'0001, where 0001 is the number of its scope in decimal, from 0.
func symbolName(e symbols.Entry) string {
	switch e.Type {
	case symbols.ObjPub, symbols.ObjCon, symbols.ObjConFloat:
		name, file := symbols.SplitObjectName(e.Name)
		return fmt.Sprintf("%s,%02X", name, file+1)
	}
	if name, scope, ok := symbols.SplitLocalLabel(e.Name); ok {
		return fmt.Sprintf("%s'%04d", name, scope)
	}
	return e.Name
}
