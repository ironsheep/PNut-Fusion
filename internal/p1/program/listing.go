package program

import (
	"fmt"
	"strings"

	shared "github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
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
		l.Symbols = append(l.Symbols, shared.Symbol{Type: typeName(e.Type), Value: uint32(e.Value), Name: symbolName(e.Name)})
		if xinFreq == nil && e.Type == symbols.Con && e.Name == "_XINFREQ" {
			xinFreq = &shared.Setting{Label: "XINFREQ", Value: shared.Decimal(int(uint32(e.Value)))}
		}
	}
	if xinFreq != nil {
		l.Settings = append(l.Settings, *xinFreq)
	}
	return l
}

// symbolName is the name of a symbol as the listing shows it, with each byte of
// it one character: up to the first byte that ends the name in OpenSpin's
// listing, a NUL, which ends the name in its line, or a CR or LF, which end
// the line. A DAT local label's name has bytes that count its place in the
// text, whose first can be one of these.
func symbolName(name string) string {
	if i := strings.IndexAny(name, "\x00\r\n"); i >= 0 {
		name = name[:i]
	}
	chars := make([]rune, len(name))
	for i := range len(name) {
		chars[i] = rune(name[i])
	}
	return string(chars)
}
