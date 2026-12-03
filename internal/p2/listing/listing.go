// Package listing writes the listing of a compiled program: its symbols,
// its clock setting, its size and a dump of its bytes, as the -l option
// asks.
package listing

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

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
func Render(l Listing) []byte {
	var b strings.Builder
	for _, s := range l.Symbols {
		fmt.Fprintf(&b, "TYPE: %-17s VALUE: %08X          NAME: %s\n", typeName(s.Type), s.Value, symbolName(s))
	}
	fmt.Fprintf(&b, "\nSpin2_v%d\n\n", l.Version)
	if v, ok := ownValue(l.Symbols, "CLKMODE_"); ok {
		fmt.Fprintf(&b, "CLKMODE: %11s\n", fmt.Sprintf("$%08X", v))
	}
	if v, ok := ownValue(l.Symbols, "CLKFREQ_"); ok {
		fmt.Fprintf(&b, "CLKFREQ: %s\n", decimal(int(v)))
	}
	fmt.Fprintf(&b, "XINFREQ: %s\n", decimal(int(l.XinFreq)))
	if l.PasmMode {
		fmt.Fprintf(&b, "\n\nHub bytes: %s\n\n", decimal(len(l.Image)))
	} else {
		b.WriteString("\n")
		if l.RemovedBytes > 0 {
			fmt.Fprintf(&b, "\nRedundant OBJ bytes removed: %s\n", decimal(l.RemovedBytes))
		}
		fmt.Fprintf(&b, "\nOBJ bytes: %s\n", decimal(len(l.Image)))
		fmt.Fprintf(&b, "VAR bytes: %s\n", decimal(l.VarBytes))
		if d := l.Debug; d != nil {
			fmt.Fprintf(&b, "\nDEBUG records: %s of %d (%s%%)\n", decimal(d.Records), d.MaxRecords, percent(d.Records, d.MaxRecords))
			fmt.Fprintf(&b, "DEBUG data:    %s of %d bytes (%s%%)\n", decimal(d.Bytes), d.MaxBytes, percent(d.Bytes, d.MaxBytes))
		}
		b.WriteString("\n")
	}
	dump(&b, l.Image)
	if len(l.DebugData) > 0 {
		b.WriteString("\n\nDEBUG data\n\n")
		dump(&b, l.DebugData)
	}
	return latin1(b.String())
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

// ownValue returns the value of the object's own symbol name.
func ownValue(syms []Symbol, name string) (uint32, bool) {
	for _, s := range syms {
		if s.Instance == 0 && strings.ToUpper(s.Name) == name {
			return s.Value, true
		}
	}
	return 0, false
}

// decimal is n in groups of three digits joined by underscores, right
// aligned in 11 columns.
func decimal(n int) string {
	digits := strconv.Itoa(n)
	var g strings.Builder
	for i, c := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			g.WriteByte('_')
		}
		g.WriteRune(c)
	}
	return fmt.Sprintf("%11s", g.String())
}

// percent is 100*n/limit to one decimal place, a half rounded up, from the
// exact value of the 64-bit float quotient.
func percent(n, limit int) string {
	x := float64(n) / float64(limit) * 100
	exact := new(big.Float).SetFloat64(x).Text('f', 1100)
	whole, frac, _ := strings.Cut(exact, ".")
	units, _ := new(big.Int).SetString(whole+frac[:1], 10)
	if frac[1] >= '5' {
		units.Add(units, big.NewInt(1))
	}
	s := units.String()
	if len(s) < 2 {
		s = "0" + s
	}
	return s[:len(s)-1] + "." + s[len(s)-1:]
}

// dump writes data as lines of 16 bytes: the offset, the bytes in hex,
// and the bytes as ASCII, a dot for each byte that is not printable.
func dump(b *strings.Builder, data []byte) {
	for off := 0; off < len(data); off += 16 {
		line := data[off:min(off+16, len(data))]
		var hex, ascii strings.Builder
		for _, c := range line {
			fmt.Fprintf(&hex, "%02X ", c)
			if c >= 0x20 && c <= 0x7E {
				ascii.WriteByte(c)
			} else {
				ascii.WriteByte('.')
			}
		}
		fmt.Fprintf(b, "%05X- %-48s  '%s'\n", off, hex.String(), ascii.String())
	}
}

// latin1 is s with each character as one byte.
func latin1(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		out = append(out, byte(r))
	}
	return out
}
