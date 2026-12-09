package unused

import (
	"errors"
	"strings"
)

// ErrUndefined reports that the scan of a program image came to a place where
// OpenSpin's scan reads memory it has not set: an object no table entered, or
// a method that starts before the object. OpenSpin's result there is a crash
// or whatever the memory held, so none is reproduced.
var ErrUndefined = errors.New("unused method elimination: the call scan reached an object its tables do not hold")

// stripSpin returns name up to its first ".spin", as OpenSpin names an object
// in its tables (OpenSpin d1991aa UnusedMethodUtils.cpp:37-42).
func stripSpin(name string) string {
	if i := strings.Index(name, ".spin"); i >= 0 {
		return name[:i]
	}
	return name
}

// image is a linked program image, read as OpenSpin's scan reads it: a byte
// past its end is 0.
type image []byte

func (m image) u8(at int) int {
	if at < 0 || at >= len(m) {
		return 0
	}
	return int(m[at])
}

func (m image) u16(at int) int { return m.u8(at) | m.u8(at+1)<<8 }

// s16 reads a signed word: OpenSpin's table of an object is an array of
// signed shorts (OpenSpin d1991aa UnusedMethodUtils.cpp:64-68).
func (m image) s16(at int) int { return int(int16(m.u16(at))) }

// slot is an entry of an object's index: the offset of a method's code or of
// a child object, from the object's start, and the locals or variables beside
// it.
type slot struct{ offset, vars int }

// call is one place a method's bytecode names a method.
type call struct {
	opcode int // 0x05 call, 0x06 callobj, 0x07 callobjx
	pub    int // the method's number from 1
	// target is where the object the call names starts, or -1 for none.
	target int
}

// object is an object of the image, entered once, however many times its
// image is reached.
type object struct {
	at      int // where the object starts
	name    int // the place of its name among the compile's names, or -1
	methods int // how many methods it has
	subs    int // how many child instances it has
	table   []slot
	calls   [][]call // the calls of each method, in the order the scan met them
	called  []bool
	marked  int // how many of its methods are marked
}

// usage is what the scan of the image of one compile tells.
type usage struct {
	img     image
	names   []string // the object names, by compile index less 1, without ".spin"
	objects []*object
	// starts are the methods each object file starts in a cog of its own, as
	// (file, method number from 1), each once.
	starts []start
}

// start is a method an object starts in a cog: COGNEW or COGINIT of a Spin
// method names it.
type start struct {
	file   string
	method int
}

// analyse scans the image of the first compile of a program, as OpenSpin
// does for -u (OpenSpin d1991aa UnusedMethodUtils.cpp:940-971): it enters
// every object of the image, finds the calls of each method in its bytecode,
// marks the methods reached from the top object's first, then those of the
// cog starts. names are the files of the compile, by compile index less 1,
// each as OpenSpin names it.
//
// Its mistakes are OpenSpin's, which the goldens pin: it names an object by
// its place in the compile's tree, and that tree is not the image's when
// distilling has merged objects (so a file whose image another file's is
// identical to, or one that follows a shared child holding an array, is
// named wrongly or not at all); and it reads a call where a string's bytes
// look like one.
func analyse(img []byte, names []string, starts []start) (*usage, error) {
	u := &usage{img: img, names: make([]string, len(names)), starts: starts}
	for i, n := range names {
		u.names[i] = stripSpin(n)
	}
	index := 0
	if err := u.build(0, &index); err != nil {
		return nil, err
	}
	for _, o := range u.objects {
		if err := u.scanMethods(o); err != nil {
			return nil, err
		}
	}
	if err := u.mark(u.objects[0], 0); err != nil {
		return nil, err
	}
	for _, o := range u.objects {
		if err := u.markStarts(o); err != nil {
			return nil, err
		}
	}
	return u, nil
}

// byName returns the first object entered under name, or nil.
func (u *usage) byName(name string) *object {
	for _, o := range u.objects {
		if o.name >= 0 && u.names[o.name] == name {
			return o
		}
	}
	return nil
}

// at returns the object entered at an offset, or nil.
func (u *usage) at(offset int) *object {
	for _, o := range u.objects {
		if o.at == offset {
			return o
		}
	}
	return nil
}

// nameOf returns the place among the names of the object the compile
// numbered index, from 1, or -1.
func (u *usage) nameOf(index int) int {
	if index >= 1 && index <= len(u.names) {
		return index - 1
	}
	return -1
}

// enter makes the object at offset at, reading its header and index.
func (u *usage) enter(at, name int) (*object, error) {
	methods := u.img.u8(at+2) - 1
	if methods < 0 || at < 0 || at >= len(u.img) {
		return nil, ErrUndefined
	}
	o := &object{at: at, name: name, methods: methods, subs: u.img.u8(at + 3)}
	o.table = make([]slot, o.methods+o.subs)
	for i := range o.table {
		o.table[i] = slot{offset: u.img.s16(at + 4 + 4*i), vars: u.img.s16(at + 6 + 4*i)}
	}
	o.calls = make([][]call, o.methods)
	o.called = make([]bool, o.methods)
	u.objects = append(u.objects, o)
	return o, nil
}

// build enters the object at offset at and the objects it holds, in the order
// of its index (BuildTables), numbering them as the compile numbered its
// tree. An object already entered is not entered again, but its tree is
// counted again (AdvanceCompileIndex), which is where the numbers drift from
// the compile's. A child whose offset reads negative as a signed word is not
// entered.
func (u *usage) build(at int, index *int) error {
	if u.at(at) != nil {
		return u.advance(at, index)
	}
	*index++
	// An object's own bytes hold at least its header, so a child's offset from
	// it, which is no less, is always forward.
	next := u.img.u16(at)
	if next < 4 {
		return ErrUndefined
	}
	o, err := u.enter(at, u.nameOf(*index))
	if err != nil {
		return err
	}
	for i, s := range o.table {
		if s.offset < next {
			continue
		}
		// The offset of every instance of one file is the same.
		if repeats(o.table[:i], s.offset) {
			continue
		}
		if err := u.build(at+s.offset, index); err != nil {
			return err
		}
	}
	return nil
}

// repeats reports whether an entry of slots has offset offset.
func repeats(slots []slot, offset int) bool {
	for _, s := range slots {
		if s.offset == offset {
			return true
		}
	}
	return false
}

// advance counts the objects in the tree of the object entered at offset at:
// it, and each entry of its index that is an object, instances included.
func (u *usage) advance(at int, index *int) error {
	*index++
	o := u.at(at)
	if o == nil {
		return ErrUndefined
	}
	next := u.img.u16(at)
	for _, s := range o.table {
		if s.offset >= next {
			if err := u.advance(at+s.offset, index); err != nil {
				return err
			}
		}
	}
	return nil
}

// scanMethods finds the calls of each method of o. A method's bytes run to
// the start of the next, and the last's to the end of the object's own bytes.
func (u *usage) scanMethods(o *object) error {
	for i := range o.methods {
		start := o.table[i].offset
		if start < 0 {
			return ErrUndefined
		}
		end := u.img.u16(o.at)
		if i < o.methods-1 {
			end = o.table[i+1].offset
		}
		p := o.at + start
		for n := 0; n < end-start; {
			n += u.scanOpcode(o, i, p+n)
		}
	}
	return nil
}

// scanOpcode returns the length of the opcode at p, and notes the call it
// makes, if it does, in method of o. It reads a string's bytes as opcodes, as
// OpenSpin's scan does (UnusedMethodUtils.cpp:418-866).
func (u *usage) scanOpcode(o *object, method, p int) int {
	switch op := u.img.u8(p); {
	case op < 0x40:
		return u.scanLower(o, method, p, op)
	case op < 0xe0:
		return u.scanMemory(p, op)
	default:
		return 1
	}
}

// signedLen is the length of a signed offset at p, one byte or two.
func (u *usage) signedLen(p int) int {
	if u.img.u8(p) < 0x80 {
		return 1
	}
	return 2
}

// unsignedLen is the length of an unsigned offset at p.
func (u *usage) unsignedLen(p int) int {
	if u.img.u8(p)&0x80 != 0 {
		return 2
	}
	return 1
}

// scanLower is scanOpcode for the opcodes below 0x40.
func (u *usage) scanLower(o *object, method, p, op int) int {
	switch {
	case op == 0x04, op >= 0x08 && op <= 0x0b, op == 0x0d, op == 0x0e:
		// jmp, tjz, djnz, jz, jnz, casevalue, caserange
		return 1 + u.signedLen(p+1)
	case op >= 0x05 && op <= 0x07:
		return u.scanCall(o, method, p, op)
	case op >= 0x24 && op <= 0x26:
		// ldregx, stregx, exregx
		return 1 + u.scanRegister(p+1, (op&3)<<5)
	case op == 0x37:
		return 2
	case op >= 0x38 && op <= 0x3b:
		// ldbi, ldwi, ldmi, ldli: the operand's bytes follow
		return op - 0x36
	case op >= 0x3d && op <= 0x3f:
		// ldregbit, ldregbits, ldreg and their stores and executes
		return 2 + u.scanRegister(p+2, u.img.u8(p+1))
	}
	return 1
}

// scanCall notes the call at p, opcode op, and returns its length. A call or
// object call whose numbers are out of range is skipped, which is how the
// scan passes over a string's bytes when it can (UnusedMethodUtils.cpp:617-677).
func (u *usage) scanCall(o *object, method, p, op int) int {
	objnum, n := 0, 1
	if op > 0x05 {
		objnum = u.img.u8(p + 1)
		n = 2
		if objnum > o.methods+o.subs {
			return n + 1
		}
	}
	pub := u.img.u8(p + n)
	n++
	if objnum == 0 && pub > o.methods {
		return n
	}
	c := call{opcode: op, pub: pub, target: -1}
	if objnum > 0 {
		// The offset is stored as an unsigned short, so a child offset that
		// reads negative in the index still names where the child is.
		c.target = o.at + o.table[objnum-1].offset&0xFFFF
	}
	o.calls[method] = append(o.calls[method], c)
	return n
}

// scanMemory returns the length of the memory opcode at p (0x40 to 0xdf).
func (u *usage) scanMemory(p, op int) int {
	n := 1
	if op >= 0x80 && (op&0x0c)>>2 != 0 {
		n += u.unsignedLen(p + n)
	}
	if op&3 == 2 {
		// the opcode of a read-modify-write follows
		extra := u.img.u8(p + n)
		n++
		n += u.scanExtra(p+n, extra)
	}
	return n
}

// scanRegister returns the length of what follows a register opcode whose
// operand is operand: the extra opcode of an execute.
func (u *usage) scanRegister(p, operand int) int {
	if (operand>>5)&3 != 2 {
		return 0
	}
	return 1 + u.scanExtra(p+1, u.img.u8(p))
}

// scanExtra returns the length of what follows the extra opcode op: a math
// operator's byte, or a repeat's offset.
func (u *usage) scanExtra(p, op int) int {
	op &= 0x7f
	switch {
	case op >= 0x40 && op < 0x60:
		if u.img.u8(p) < 0xe0 {
			return 0
		}
		return 1
	case op&0x7e == 0x00:
		return 0
	case op&0x7a == 0x02:
		return u.signedLen(p)
	}
	return 0
}

// mark marks the method of o numbered method from 0 and every method it
// calls. A method number outside the object's methods is not marked: OpenSpin
// reads the memory beside its table.
func (u *usage) mark(o *object, method int) error {
	if method < 0 || method >= o.methods || o.called[method] {
		return nil
	}
	o.called[method] = true
	o.marked++
	for _, c := range o.calls[method] {
		callee := o
		if c.opcode != 0x05 {
			if callee = u.at(c.target); callee == nil {
				return ErrUndefined
			}
		}
		if err := u.mark(callee, c.pub-1); err != nil {
			return err
		}
	}
	return nil
}

// markStarts marks the methods the file of o starts in a cog, if o has a
// marked method: an object with none is never run, so it starts nothing. The
// objects are taken once each, in the image's order, so a method started only
// by an object that comes before the one it is started from in that order is
// marked too late for its own starts to count.
func (u *usage) markStarts(o *object) error {
	if o.name < 0 {
		return nil
	}
	for _, s := range u.starts {
		if s.file == u.names[o.name] && o.marked > 0 {
			if err := u.mark(o, s.method-1); err != nil {
				return err
			}
		}
	}
	return nil
}
