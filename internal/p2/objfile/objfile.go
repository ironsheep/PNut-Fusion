// Package objfile is the codec of a Spin2 object file: the form a compiled
// object takes when a parent object links it.
//
// A file is a header of two longs, the program, a checksum byte, and the
// object's interface:
//
//	long   variable bytes of the object and its child instances
//	long   program bytes, a multiple of 4
//	...    the program: its child table, method table, code, and the
//	       programs of its children
//	byte   checksum: the whole file sums to 0 mod 256
//	...    interface entries to the end of the file
//
// An interface entry is a byte holding its kind in the upper three bits and
// its name's length in the lower five, the name, and then by kind: a long
// for a constant, the parameter and result counts for a method, or the
// definition record for a structure.
package objfile

import (
	"encoding/binary"
	"errors"
)

// Kind is the kind of an interface entry.
type Kind uint8

// The kinds of interface entry.
const (
	ConInt    Kind = 1 // an integer constant
	ConFloat  Kind = 2 // a float constant
	ConStruct Kind = 3 // a structure
	Pub       Kind = 4 // a PUB method
)

// HeaderSize is the bytes before the program.
const HeaderSize = 8

// Entry is one entry of an object's interface.
type Entry struct {
	Kind Kind
	Name string
	// Value is the constant of a ConInt or ConFloat.
	Value uint32
	// Record is the definition record of a ConStruct, which starts with its
	// own size.
	Record []byte
	// Params and Results are the counts of a Pub.
	Params, Results int
}

// File is an object file.
type File struct {
	// VarSize is the bytes of variables the object and its child instances
	// take, which its parent gives it room for.
	VarSize uint32
	// Program is the object's program part.
	Program []byte
	// Interface is what a parent can name in the object.
	Interface []Entry
}

// Encode returns the file's bytes. The program must be a whole number of
// longs.
func (f File) Encode() []byte {
	out := make([]byte, HeaderSize, HeaderSize+len(f.Program)+1+f.interfaceLen())
	binary.LittleEndian.PutUint32(out[0:], f.VarSize)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(f.Program)))
	out = append(out, f.Program...)
	checksumAt := len(out)
	out = append(out, 0)
	for _, e := range f.Interface {
		out = append(out, byte(e.Kind)<<5|byte(len(e.Name)))
		out = append(out, e.Name...)
		switch e.Kind {
		case ConStruct:
			out = append(out, e.Record...)
		case Pub:
			out = append(out, byte(e.Params), byte(e.Results))
		default:
			out = binary.LittleEndian.AppendUint32(out, e.Value)
		}
	}
	var sum byte
	for _, b := range out {
		sum -= b
	}
	out[checksumAt] = sum
	return out
}

func (f File) interfaceLen() int {
	n := 0
	for _, e := range f.Interface {
		n += 1 + len(e.Name)
		switch e.Kind {
		case ConStruct:
			n += len(e.Record)
		case Pub:
			n += 2
		default:
			n += 4
		}
	}
	return n
}

// ErrInvalid is a file that is not an object file: its checksum is not 0,
// its sizes are not whole longs or do not fit, or its interface does not
// end where the file does.
var ErrInvalid = errors.New("invalid object image")

// UnknownKindError is an interface entry of a kind no entry has.
type UnknownKindError struct {
	// Kind is the entry's kind bits, in place: the byte masked with 0xE0.
	Kind int
}

func (e *UnknownKindError) Error() string { return "unknown interface entry kind" }

// Parse reads an object file. It holds the file to what a parent requires of
// a child: a checksum of 0, a variable size and a program size that are
// whole longs, a program that fits the file, and an interface of whole
// entries that ends with the file.
func Parse(data []byte) (File, error) {
	if len(data) < HeaderSize+1 {
		return File{}, ErrInvalid
	}
	var sum byte
	for _, b := range data {
		sum += b
	}
	vsize := binary.LittleEndian.Uint32(data[0:])
	psize := binary.LittleEndian.Uint32(data[4:])
	if sum != 0 || vsize&3 != 0 || psize&3 != 0 || uint64(psize)+HeaderSize+1 > uint64(len(data)) {
		return File{}, ErrInvalid
	}
	f := File{VarSize: vsize, Program: data[HeaderSize : HeaderSize+psize]}
	rest := data[HeaderSize+psize+1:]
	for len(rest) > 0 {
		kindBits := rest[0] & 0xE0
		nameLen := int(rest[0] & 0x1F)
		rest = rest[1:]
		if nameLen > len(rest) {
			return File{}, ErrInvalid
		}
		e := Entry{Kind: Kind(kindBits >> 5), Name: string(rest[:nameLen])}
		rest = rest[nameLen:]
		var need int
		switch e.Kind {
		case ConInt, ConFloat:
			need = 4
		case Pub:
			need = 2
		case ConStruct:
			if len(rest) < 2 {
				return File{}, ErrInvalid
			}
			need = int(binary.LittleEndian.Uint16(rest))
		default:
			return File{}, &UnknownKindError{Kind: int(kindBits)}
		}
		if need > len(rest) || (e.Kind == ConStruct && need < 2) {
			return File{}, ErrInvalid
		}
		switch e.Kind {
		case ConInt, ConFloat:
			e.Value = binary.LittleEndian.Uint32(rest)
		case Pub:
			e.Params, e.Results = int(rest[0]), int(rest[1])
		case ConStruct:
			e.Record = rest[:need]
		}
		rest = rest[need:]
		f.Interface = append(f.Interface, e)
	}
	return f, nil
}
