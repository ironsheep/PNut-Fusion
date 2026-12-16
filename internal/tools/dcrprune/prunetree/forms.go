package prunetree

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	dceprune "github.com/ironsheep/PNut-Fusion/internal/dce/prune"
	p1compile "github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	p1objfile "github.com/ironsheep/PNut-Fusion/internal/p1/objfile"
	p1pfloat "github.com/ironsheep/PNut-Fusion/internal/p1/pfloat"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	p2objfile "github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
	p2pfloat "github.com/ironsheep/PNut-Fusion/internal/p2/pfloat"
)

// p2Instances is the OBJ declarations a P2 analysis recorded, as package
// dce/prune writes them.
func p2Instances(in []compile.Instance) []dceprune.Instance {
	out := make([]dceprune.Instance, len(in))
	for i, d := range in {
		out[i] = dceprune.Instance{Parent: d.Parent, Name: d.Name, File: d.File, Line: d.Line,
			Constants: p2Constants(d.Interface), Baud: d.Baud}
	}
	return out
}

// p1Instances is the same for a P1 analysis.
func p1Instances(in []p1compile.Instance) []dceprune.Instance {
	out := make([]dceprune.Instance, len(in))
	for i, d := range in {
		out[i] = dceprune.Instance{Parent: d.Parent, Name: d.Name, File: d.File, Line: d.Line,
			Constants: p1Constants(d.Interface)}
	}
	return out
}

// p2Constants is the constants and structures of a P2 object's interface, each
// with the CON lines that define it.
func p2Constants(entries []p2objfile.Entry) []dceprune.Constant {
	var out []dceprune.Constant
	for _, e := range entries {
		var source func(string, func(string) string) ([]string, error)
		switch e.Kind {
		case p2objfile.ConInt:
			source = func(name string, _ func(string) string) ([]string, error) {
				return []string{"  " + name + " = " + intLiteral(int64(e.Value))}, nil
			}
		case p2objfile.ConFloat:
			source = func(name string, _ func(string) string) ([]string, error) {
				text, err := dceprune.FloatLiteral(e.Value, func(text string) (uint32, bool) {
					bits, n, err := p2pfloat.Scan(text)
					return bits, err == nil && n == len(text)
				}, dceprune.FloatForm{Convert: "FLOAT", Mul: "*.", Sub: "-.", Div: "/."})
				if err != nil {
					return nil, err
				}
				return []string{"  " + name + " = " + text}, nil
			}
		case p2objfile.ConStruct:
			source = func(name string, fresh func(string) string) ([]string, error) {
				layout, ok := compile.ParseStructLayout(e.Record)
				if !ok {
					return nil, fmt.Errorf("a structure record that does not read")
				}
				return structSource(layout, name, fresh)
			}
		default:
			continue
		}
		out = append(out, dceprune.Constant{Name: strings.ToUpper(e.Name), Source: source})
	}
	return out
}

// p1Constants is the constants of a P1 object's interface, each with the CON
// line that defines it.
func p1Constants(in p1objfile.Interface) []dceprune.Constant {
	var out []dceprune.Constant
	for _, e := range in.Constants() {
		source := func(name string, _ func(string) string) ([]string, error) {
			if e.Kind != p1objfile.ConFloat {
				return []string{"  " + name + " = " + intLiteral(int64(e.Value))}, nil
			}
			text, err := dceprune.FloatLiteral(uint32(e.Value), p1pfloat.Parse,
				dceprune.FloatForm{Convert: "FLOAT", Mul: "*", Sub: "-", Div: "/"})
			if err != nil {
				return nil, err
			}
			return []string{"  " + name + " = " + text}, nil
		}
		out = append(out, dceprune.Constant{Name: strings.ToUpper(e.Name), Source: source})
	}
	return out
}

// intLiteral is the source text of a 32-bit value, which is the bits of v
// whether it is read as signed or not: a decimal number from 0 to 2^31-1, and a
// hexadecimal one outside it, which reads back to the same bits.
func intLiteral(v int64) string {
	if v >= 0 && v <= math.MaxInt32 {
		return strconv.FormatInt(v, 10)
	}
	return fmt.Sprintf("$%08X", uint32(v))
}

// structSource writes a P2 structure as a STRUCT line named name; a member that
// is a structure is named by a definition of its own, written before, whose
// name fresh gives.
func structSource(s compile.StructLayout, name string, fresh func(string) string) ([]string, error) {
	var out, members []string
	for i, m := range s.Members {
		end := s.Size
		if i+1 < len(s.Members) {
			end = s.Members[i+1].Offset
		}
		var typ string
		var unit uint32
		switch m.Size {
		case 0:
			typ, unit = "BYTE", 1
		case 1:
			typ, unit = "WORD", 2
		case 2:
			typ, unit = "LONG", 4
		default:
			typ, unit = fresh(name+"_S"), m.Nested.Size
			lines, err := structSource(*m.Nested, typ, fresh)
			if err != nil {
				return nil, err
			}
			out = append(out, lines...)
		}
		if unit == 0 || end <= m.Offset || (end-m.Offset)%unit != 0 {
			return nil, fmt.Errorf("member %q of the structure does not fill a whole number of its type", m.Name)
		}
		text := typ
		if m.Name != "" {
			text += " " + m.Name
			if n := (end - m.Offset) / unit; n > 1 {
				text += "[" + strconv.FormatUint(uint64(n), 10) + "]"
			}
			for _, b := range m.Bitfields {
				high := b.Low + b.Width - 1
				text += "." + b.Name + "[" + strconv.FormatUint(uint64(high), 10)
				if high != b.Low {
					text += ".." + strconv.FormatUint(uint64(b.Low), 10)
				}
				text += "]"
			}
		} else if end-m.Offset != unit {
			return nil, fmt.Errorf("the nameless member of the structure is an array")
		}
		members = append(members, text)
	}
	return append(out, "  STRUCT "+name+"("+strings.Join(members, ", ")+")"), nil
}
