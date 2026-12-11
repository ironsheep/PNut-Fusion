// Package listing writes the listing of a compiled P2 program: its symbols,
// its clock setting, its size and a dump of its bytes, as the -l option
// asks. It gives the shared renderer (internal/listing) the P2 names and
// settings.
package listing

import (
	"fmt"
	"strconv"

	"github.com/ironsheep/PNut-Fusion/internal/jsstr"
	shared "github.com/ironsheep/PNut-Fusion/internal/listing"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// Symbol is a symbol of the top object, as the listing shows it.
type Symbol struct {
	Type  spin2.ElementType
	Value uint32
	Name  string
	// Instance is 0 for the object's own symbol, and n+1 for a symbol it
	// reaches through its child object n.
	Instance int
}

// Listing is what the listing reports.
type Listing struct {
	// Symbols are the top object's symbols, in the order they were
	// defined.
	Symbols []Symbol
	// Version is the language version the top object selects.
	Version int
	// XinFreq is the crystal or clock input frequency the clock setting
	// gives.
	XinFreq uint32
	// PasmMode is set for a program of DAT blocks only, whose image is
	// counted as hub bytes rather than object and variable bytes.
	PasmMode bool
	// Image is the bytes the listing dumps: the hub image of a PASM-only
	// program, the top object's bytes otherwise.
	Image []byte
	// RemovedBytes is the size of the duplicate child objects the linker
	// removed.
	RemovedBytes int
	// VarBytes is the size of the top object's variables.
	VarBytes int
	// Debug is the use of the DEBUG tables, for a build with DEBUG
	// enabled; nil otherwise.
	Debug *DebugUse
	// DebugData is the DEBUG data the listing dumps after the image.
	DebugData []byte
}

// DebugUse is how much of their limits the DEBUG records and data use.
type DebugUse struct {
	Records, MaxRecords int
	Bytes, MaxBytes     int
}

// typeNames are the listing's names of the symbol types.
var typeNames = map[spin2.ElementType]string{
	spin2.TypeConInt:       "CON_INT",
	spin2.TypeConFloat:     "CON_FLOAT",
	spin2.TypeConStruct:    "CON_STRUCT",
	spin2.TypeRegister:     "REGISTER",
	spin2.TypeLocByte:      "LOC_BYTE",
	spin2.TypeLocWord:      "LOC_WORD",
	spin2.TypeLocLong:      "LOC_LONG",
	spin2.TypeLocStruct:    "LOC_STRUCT",
	spin2.TypeLocBytePtr:   "LOC_BYTE_PTR",
	spin2.TypeLocWordPtr:   "LOC_WORD_PTR",
	spin2.TypeLocLongPtr:   "LOC_LONG_PTR",
	spin2.TypeLocStructPtr: "LOC_STRUCT_PTR",
	spin2.TypeVarByte:      "VAR_BYTE",
	spin2.TypeVarWord:      "VAR_WORD",
	spin2.TypeVarLong:      "VAR_LONG",
	spin2.TypeVarStruct:    "VAR_STRUCT",
	spin2.TypeVarBytePtr:   "VAR_BYTE_PTR",
	spin2.TypeVarWordPtr:   "VAR_WORD_PTR",
	spin2.TypeVarLongPtr:   "VAR_LONG_PTR",
	spin2.TypeVarStructPtr: "VAR_STRUCT_PTR",
	spin2.TypeDatByte:      "DAT_BYTE",
	spin2.TypeDatWord:      "DAT_WORD",
	spin2.TypeDatLong:      "DAT_LONG",
	spin2.TypeDatStruct:    "DAT_STRUCT",
	spin2.TypeDatLongRes:   "DAT_LONG_RES",
	spin2.TypeHubByte:      "HUB_BYTE",
	spin2.TypeHubWord:      "HUB_WORD",
	spin2.TypeHubLong:      "HUB_LONG",
	spin2.TypeObj:          "OBJ",
	spin2.TypeObjPub:       "OBJ_PUB",
	spin2.TypeObjConInt:    "OBJ_CON_INT",
	spin2.TypeObjConFloat:  "OBJ_CON_FLOAT",
	spin2.TypeObjConStruct: "OBJ_CON_STRUCT",
	spin2.TypeMethod:       "METHOD",
}

// typeName is the listing's name of a symbol type. A type the listing has
// no name for is shown by number.
func typeName(t spin2.ElementType) string {
	if name, ok := typeNames[t]; ok {
		return name
	}
	return "?? " + strconv.Itoa(int(t)) + " ??"
}

// Render returns the listing file's bytes. Each character of a name is one
// byte: a child object's instance above 32 is written as the byte of that
// value.
func Render(l Listing) []byte { return shared.Render(l.toShared()) }

// RenderAnnotated returns the bytes of the annotated listing (--list-verbose),
// which shows the facts and symbols of l and, as a tells it, what each line of
// the source became (shared.RenderAnnotated).
func RenderAnnotated(l Listing, a shared.Annotation) []byte {
	return shared.RenderAnnotated(l.toShared(), a)
}

// toShared is the listing as the shared renderer takes it: the P2 names and
// settings.
func (l Listing) toShared() shared.Listing {
	out := shared.Listing{
		Symbols:      make([]shared.Symbol, len(l.Symbols)),
		Heading:      fmt.Sprintf("Spin2_v%d", l.Version),
		PasmMode:     l.PasmMode,
		Image:        l.Image,
		RemovedBytes: l.RemovedBytes,
		VarBytes:     l.VarBytes,
		DebugData:    l.DebugData,
	}
	for i, s := range l.Symbols {
		out.Symbols[i] = shared.Symbol{Type: typeName(s.Type), Value: s.Value, Name: symbolName(s)}
	}
	if v, ok := ownValue(l.Symbols, "CLKMODE_"); ok {
		out.Settings = append(out.Settings, shared.Setting{Label: "CLKMODE", Value: shared.Hex(v)})
	}
	if v, ok := ownValue(l.Symbols, "CLKFREQ_"); ok {
		out.Settings = append(out.Settings, shared.Setting{Label: "CLKFREQ", Value: shared.Decimal(int(v))})
	}
	out.Settings = append(out.Settings, shared.Setting{Label: "XINFREQ", Value: shared.Decimal(int(l.XinFreq))})
	if d := l.Debug; d != nil {
		out.Debug = &shared.DebugUse{Records: d.Records, MaxRecords: d.MaxRecords, Bytes: d.Bytes, MaxBytes: d.MaxBytes}
	}
	return out
}

// symbolName is a symbol's name with its instance: ",XX" in hex for
// instances 1 to 32, the instance's byte above.
func symbolName(s Symbol) string {
	switch {
	case s.Instance <= 0:
		return s.Name
	case s.Instance <= 32:
		return fmt.Sprintf("%s,%02X", s.Name, s.Instance)
	}
	return s.Name + string(rune(s.Instance))
}

// OwnSymbol returns the object's own symbol name, written in any case: the one
// of instance 0, which is not a member of an object it holds.
func OwnSymbol(syms []Symbol, name string) (Symbol, bool) {
	name = jsstr.ToUpper(name)
	for _, s := range syms {
		if s.Instance == 0 && jsstr.ToUpper(s.Name) == name {
			return s, true
		}
	}
	return Symbol{}, false
}

// ownValue returns the value of the object's own symbol name.
func ownValue(syms []Symbol, name string) (uint32, bool) {
	s, ok := OwnSymbol(syms, name)
	return s.Value, ok
}
