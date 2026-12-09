// Package objfile is the codec of a compiled Spin1 object: the form an object
// takes when its parent object links it, as OpenSpin keeps it in its object
// heap (OpenSpin d1991aa PropellerCompiler.cpp:1557-1606).
//
// A file is a header long, the program, a checksum byte, and the object's
// interface:
//
//	word   variable bytes of the object and its child instances
//	word   program bytes, a multiple of 4, kept to their low 16 bits
//	...    the program: the object's first long, its method table and object
//	       table, its DAT bytes and code, and the programs of its children
//	byte   checksum: the whole file sums to '0' mod 256
//	...    interface entries to the end of the file
//
// An interface entry is a name of upper-case letters, digits and "_", then a
// byte below 18 that ends the name and says what it names: 0 to 15, a PUB
// method with that many parameters; 16, an integer constant, and 17, a float
// constant, each followed by its long. The constants and the methods are in
// the order the object defined them: the constants of the CON blocks' first
// reading, then the PUB methods, then the constants of their second reading.
package objfile

import (
	"encoding/binary"
	"errors"
)

// Kind is the kind of an interface entry.
type Kind uint8

// The kinds of interface entry.
const (
	Pub      Kind = iota // a PUB method
	Con                  // an integer constant
	ConFloat             // a float constant
)

// Entry is one entry of an object's interface.
type Entry struct {
	Kind Kind
	// Name is the name, in upper case.
	Name string
	// Params is the parameter count of a Pub.
	Params int
	// Value is the value of a Con, or the bits of the value of a ConFloat.
	Value int32
}

// Interface is what a parent can name in an object, in the object's order.
type Interface []Entry

// Constants returns the entries of the interface that are constants, in order.
func (in Interface) Constants() Interface {
	var out Interface
	for _, e := range in {
		if e.Kind != Pub {
			out = append(out, e)
		}
	}
	return out
}

// Size is the bytes the interface takes in a file.
func (in Interface) Size() int {
	n := 0
	for _, e := range in {
		n += len(e.Name) + 1
		if e.Kind != Pub {
			n += 4
		}
	}
	return n
}

// File is an object file.
type File struct {
	// VarSize is the bytes of variables the object and its child instances
	// take, which its parent gives it room for.
	VarSize int
	// Program is the object's program part.
	Program []byte
	// Interface is what a parent can name in the object.
	Interface Interface
}

// checksum is what the bytes of a file sum to: OpenSpin's language version,
// the character '0'.
const checksum = '0'

// end values of the byte that ends an entry's name.
const (
	endCon      = 16
	endConFloat = 17
	endLimit    = 18
)

// HeaderSize is the bytes before the program.
const HeaderSize = 4

// Encode returns the file's bytes. The header keeps the low 16 bits of each
// size, as OpenSpin's does.
func (f File) Encode() []byte {
	out := make([]byte, HeaderSize, HeaderSize+len(f.Program)+1+f.Interface.Size())
	binary.LittleEndian.PutUint16(out[0:], uint16(f.VarSize))
	binary.LittleEndian.PutUint16(out[2:], uint16(len(f.Program)))
	out = append(out, f.Program...)
	sumAt := len(out)
	out = append(out, 0)
	for _, e := range f.Interface {
		out = append(out, e.Name...)
		switch e.Kind {
		case Pub:
			out = append(out, byte(e.Params))
		case Con, ConFloat:
			end := byte(endCon)
			if e.Kind == ConFloat {
				end = endConFloat
			}
			out = append(out, end)
			out = binary.LittleEndian.AppendUint32(out, uint32(e.Value))
		}
	}
	var sum byte
	for _, b := range out {
		sum += b
	}
	out[sumAt] = checksum - sum
	return out
}

// ErrInvalid is a file a parent refuses: its bytes do not sum to the
// checksum, a size in its header is not a multiple of 4, or an entry of its
// interface is not a name and an end byte.
var ErrInvalid = errors.New("invalid object file")

// Parse reads an object file as a parent reads it (OpenSpin d1991aa
// PropellerCompiler.cpp:924-1002 and 1490-1513). A file of DAT blocks alone,
// as a compile of DAT blocks alone makes, has no checksum to check.
//
// The header's program size is read as OpenSpin's interface reader reads it,
// as a signed 16-bit word: a program of 32 KiB or more reads as a negative
// size, which OpenSpin follows to memory before the file, a read whose result
// is undefined (ledger entry 9). Refusing such a file as invalid is the
// interim behaviour for that read, chosen because it is what the pinned
// OpenSpin does with the one file the corpus holds; it is not OpenSpin's
// specified behaviour. The program the parent links is the header's size,
// read unsigned.
func Parse(data []byte, datOnly bool) (File, error) {
	if len(data) < HeaderSize {
		return File{}, ErrInvalid
	}
	var sum byte
	for _, b := range data {
		sum += b
	}
	vsize := binary.LittleEndian.Uint16(data[0:])
	psize := binary.LittleEndian.Uint16(data[2:])
	if !datOnly && sum != checksum || vsize&3 != 0 || psize&3 != 0 || int16(psize) < 0 {
		return File{}, ErrInvalid
	}
	at := HeaderSize + int(psize) + 1
	if at > len(data) {
		return File{}, ErrInvalid
	}
	in, err := parseInterface(data[at:])
	if err != nil {
		return File{}, err
	}
	return File{VarSize: int(vsize), Program: data[HeaderSize : HeaderSize+int(psize)], Interface: in}, nil
}

// parseInterface reads the entries of an interface to the end of b.
func parseInterface(b []byte) (Interface, error) {
	var in Interface
	for at := 0; at < len(b); {
		start := at
		for at < len(b) && b[at] >= endLimit {
			if !wordChar(b[at]) {
				return nil, ErrInvalid
			}
			at++
		}
		if at == start || at >= len(b) {
			return nil, ErrInvalid
		}
		e := Entry{Name: string(b[start:at])}
		switch end := b[at]; {
		case end < endCon:
			e.Kind, e.Params = Pub, int(end)
			at++
		default:
			if at+5 > len(b) {
				return nil, ErrInvalid
			}
			e.Kind = Con
			if end == endConFloat {
				e.Kind = ConFloat
			}
			e.Value = int32(binary.LittleEndian.Uint32(b[at+1:]))
			at += 5
		}
		in = append(in, e)
	}
	return in, nil
}

// wordChar reports whether c may be in the name of an entry.
func wordChar(c byte) bool {
	return '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || c == '_'
}
