package listing

import (
	"math"
	"strconv"
)

// InfoLimit is the number of records an InfoLog holds (OpenSpin d1991aa
// PropellerCompiler.h:48).
const InfoLimit = 1000

// Kind is the kind of an Info record.
type Kind uint8

// The kinds of record an object's compile enters: its constants, its DAT
// blocks and their labels, and its methods and their parameters. The symbol
// dump shows constants, PUB methods and their parameters; the others hold a
// place in the log and are not shown.
const (
	Con Kind = iota
	ConFloat
	Dat
	DatSymbol
	Pub
	Pri
	PubParam
	PriParam
)

// Info is one record of an object's compile.
type Info struct {
	Kind Kind
	// Name is the name as the source spells it: of a constant, of a method, or,
	// for a parameter, of the parameter.
	Name string
	// Value is the value of a constant, or the bits of a float constant.
	Value int32
	// Method is the name of the method a parameter belongs to.
	Method string
	// Index is the method's place among the methods the compile keeps, for a
	// method or one of its parameters.
	Index int
	// Param is the place of a parameter among its method's, from 0.
	Param int
	// Params is the number of parameters of a method.
	Params int
}

// InfoLog is the records an object's compile enters, in the order it enters
// them. It holds InfoLimit of them: a record entered once it is full replaces
// the last (OpenSpin d1991aa Utilities.cpp:528-548).
type InfoLog struct {
	recs []Info
}

// Add enters a record.
func (l *InfoLog) Add(i Info) {
	if len(l.recs) >= InfoLimit {
		l.recs[InfoLimit-1] = i
		return
	}
	l.recs = append(l.recs, i)
}

// Len returns the number of records held.
func (l *InfoLog) Len() int { return len(l.recs) }

// Symbols returns the text OpenSpin's symbol dump prints (OpenSpin d1991aa
// CompileSpin.cpp:468-522): a line for each constant, each PUB method and each
// parameter of one, in the order they were entered.
func (l *InfoLog) Symbols() []byte {
	var out []byte
	for _, r := range l.recs {
		switch r.Kind {
		case Con:
			out = append(out, "CON, "...)
			out = append(out, shown(r.Name)...)
			out = append(out, ", "...)
			out = strconv.AppendInt(out, int64(r.Value), 10)
		case ConFloat:
			out = append(out, "CONF, "...)
			out = append(out, shown(r.Name)...)
			out = append(out, ", "...)
			out = append(out, cFloat(r.Value)...)
		case PubParam:
			out = append(out, "PARAM, "...)
			out = append(out, shown(r.Method)...)
			out = append(out, ", "...)
			out = append(out, shown(r.Name)...)
			out = append(out, ", "...)
			out = strconv.AppendInt(out, int64(r.Index), 10)
			out = append(out, ", "...)
			out = strconv.AppendInt(out, int64(r.Param), 10)
		case Pub:
			out = append(out, "PUB, "...)
			out = append(out, shown(r.Name)...)
			out = append(out, ", "...)
			out = strconv.AppendInt(out, int64(r.Index), 10)
			out = append(out, ", "...)
			out = strconv.AppendInt(out, int64(r.Params), 10)
		default:
			continue
		}
		out = append(out, '\n')
	}
	return out
}

// shown is how the dump shows a name taken from the source: as it is, or as a
// star when it is empty or 256 bytes or more.
func shown(name string) string {
	if name == "" || len(name) >= 256 {
		return "*"
	}
	return name
}

// cFloat formats the float32 whose bits are bits as C's "%f" does a float
// passed to printf: six decimals, and "nan", "inf" and their negatives in
// lower case.
func cFloat(bits int32) string {
	f := float64(math.Float32frombits(uint32(bits)))
	switch {
	case math.IsNaN(f):
		if math.Signbit(f) {
			return "-nan"
		}
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	return strconv.FormatFloat(f, 'f', 6, 64)
}
