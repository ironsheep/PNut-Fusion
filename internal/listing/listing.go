// Package listing writes the listing of a compiled program, for either
// Propeller: its symbols, a heading and its clock settings, its sizes and a
// dump of its bytes, as the -l option asks; and the annotated listing that
// --list-verbose asks for, which shows each source line beside the bytes it
// put in the image.
//
// The package knows the shape of the listing and nothing of a language. A
// target gives the text it shows in each place: the name of each symbol's type,
// the heading that names the language, and the clock settings, which differ
// from one chip to the other.
package listing

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Symbol is a symbol of the top object, as the listing shows it.
type Symbol struct {
	// Type is the name of the symbol's type.
	Type string
	// Value is the symbol's value, shown as eight hexadecimal digits.
	Value uint32
	// Name is the symbol's name. Each character is written as one byte: a
	// character above U+00FF is cut to its low byte.
	Name string
}

// Setting is one line of the listing's clock settings: a label and its value,
// already formatted (Decimal and Hex format one).
type Setting struct {
	Label, Value string
}

// Listing is what the listing reports.
type Listing struct {
	// Symbols are the top object's symbols, in the order they were defined.
	Symbols []Symbol
	// Heading names the language and its version.
	Heading string
	// Settings are the clock settings, in the order the listing shows them.
	Settings []Setting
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

// Render returns the listing file's bytes. Each character of a name is one
// byte.
func Render(l Listing) []byte {
	var b strings.Builder
	writeSymbols(&b, l.Symbols)
	fmt.Fprintf(&b, "\n%s\n\n", l.Heading)
	for _, s := range l.Settings {
		fmt.Fprintf(&b, "%s: %s\n", s.Label, s.Value)
	}
	if l.PasmMode {
		fmt.Fprintf(&b, "\n\nHub bytes: %s\n\n", Decimal(len(l.Image)))
	} else {
		b.WriteString("\n")
		if l.RemovedBytes > 0 {
			fmt.Fprintf(&b, "\nRedundant OBJ bytes removed: %s\n", Decimal(l.RemovedBytes))
		}
		fmt.Fprintf(&b, "\nOBJ bytes: %s\n", Decimal(len(l.Image)))
		fmt.Fprintf(&b, "VAR bytes: %s\n", Decimal(l.VarBytes))
		if d := l.Debug; d != nil {
			fmt.Fprintf(&b, "\nDEBUG records: %s of %d (%s%%)\n", Decimal(d.Records), d.MaxRecords, percent(d.Records, d.MaxRecords))
			fmt.Fprintf(&b, "DEBUG data:    %s of %d bytes (%s%%)\n", Decimal(d.Bytes), d.MaxBytes, percent(d.Bytes, d.MaxBytes))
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

// writeSymbols writes the line of each symbol, in order.
func writeSymbols(b *strings.Builder, syms []Symbol) {
	for _, s := range syms {
		fmt.Fprintf(b, "TYPE: %-17s VALUE: %08X          NAME: %s\n", s.Type, s.Value, s.Name)
	}
}

// Decimal is n in groups of three digits joined by underscores, right
// aligned in 11 columns. It is for a count or an unsigned value: a negative n
// would have an underscore after its sign.
func Decimal(n int) string {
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

// Hex is v as a dollar sign and eight hexadecimal digits, right aligned in 11
// columns.
func Hex(v uint32) string {
	return fmt.Sprintf("%11s", fmt.Sprintf("$%08X", v))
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
