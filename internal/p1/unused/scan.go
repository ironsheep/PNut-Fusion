package unused

import (
	"errors"
	"slices"
	"strings"
)

// ErrUndefined reports that the scan of a program image came to a place no
// object of the image holds: a call into an entry of a child's index that is
// not an object, or an object whose header cannot be read. The bytecode of a
// compiled method never makes such a call, so the scan of a program the
// compiler made does not end with it.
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

// slot is an entry of an object's index: the offset of a method's code or of
// a child object, from the object's start. The offset is an unsigned word, as
// the interpreter reads it, so a child 32 KiB or more from its parent is
// found where it is; OpenSpin reads it as a signed short
// (UnusedMethodUtils.cpp:64-68) and loses such a child (ledger entry 7).
type slot struct{ offset int }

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
	at int // where the object starts
	// files are the files compiled to this image, without ".spin", in the
	// order the walk of the compile's tree met them: more than one where
	// distilling merged the identical images of two files.
	files []string
	// from is the first object of the compile the walk found at this image;
	// nil for none.
	from    *compiled
	methods int // how many methods it has
	subs    int // how many child instances it has
	table   []slot
	calls   [][]call // the calls of each method, in the order the scan met them
	called  []bool
	marked  int // how many of its methods are marked
}

// is reports whether the file file was compiled to the object's image.
func (o *object) is(file string) bool { return slices.Contains(o.files, file) }

// compiled is an object of the first compile, as the scan binds it to the
// image: its file, where the code of each method ends, and the child
// instances its OBJ lines declare.
type compiled struct {
	file string // without ".spin"
	// codeEnd is, for each entry of the object's method table, where the
	// method's code ends and its strings begin, from the object's start.
	codeEnd []int
	decls   []childDecl
}

// childDecl is an OBJ declaration of a compiled object: the entries of the
// index of child instances it takes, from 0, and the object compiled for its
// file.
type childDecl struct {
	first, count int
	child        *compiled
}

// usage is what the scan of the image of one compile tells.
type usage struct {
	img     image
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
// cog starts. top is the compile's top object, whose tree names the objects
// of the image.
//
// OpenSpin's mistakes are not kept (ledger entries 1 and 4 to 7):
//   - each object is named by the files the compile's tree places at it
//     (bind), not by a count of OpenSpin's that drifts from the tree where
//     distilling has merged images, so two files with one image, and an
//     object after a shared child holding an array, keep their names;
//   - a child's offset is unsigned, so a child 32 KiB or more away is found;
//   - a method's strings are not scanned, so their bytes never read as a call;
//   - the cog starts are marked until no more are found, so a method started
//     only by an object that comes before the one starting it in the image is
//     marked too, whatever the order of the OBJ lines.
func analyse(img []byte, top *compiled, starts []start) (*usage, error) {
	u := &usage{img: img, starts: starts}
	if err := u.build(0); err != nil {
		return nil, err
	}
	u.bind(0, top)
	for _, o := range u.objects {
		u.scanMethods(o)
	}
	if err := u.mark(u.objects[0], 0); err != nil {
		return nil, err
	}
	if err := u.markStarts(); err != nil {
		return nil, err
	}
	return u, nil
}

// byName returns the first object entered that the file name was compiled
// to, or nil.
func (u *usage) byName(name string) *object {
	for _, o := range u.objects {
		if o.is(name) {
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

// enter makes the object at offset at, reading its header and index.
func (u *usage) enter(at int) (*object, error) {
	methods := u.img.u8(at+2) - 1
	if methods < 0 || at < 0 || at >= len(u.img) {
		return nil, ErrUndefined
	}
	o := &object{at: at, methods: methods, subs: u.img.u8(at + 3)}
	o.table = make([]slot, o.methods+o.subs)
	for i := range o.table {
		o.table[i] = slot{offset: u.img.u16(at + 4 + 4*i)}
	}
	o.calls = make([][]call, o.methods)
	o.called = make([]bool, o.methods)
	u.objects = append(u.objects, o)
	return o, nil
}

// build enters the object at offset at and the objects it holds, in the order
// of its index (BuildTables). An object already entered is not entered again.
func (u *usage) build(at int) error {
	if u.at(at) != nil {
		return nil
	}
	// An object's own bytes hold at least its header, so a child's offset from
	// it, which is no less, is always forward.
	next := u.img.u16(at)
	if next < 4 {
		return ErrUndefined
	}
	o, err := u.enter(at)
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
		if err := u.build(at + s.offset); err != nil {
			return err
		}
	}
	return nil
}

// bind names the object of the image at offset at by the file of c, the
// object of the compile placed there, and then each of c's children by its
// own, at the offset the first entry of its declaration holds in the index.
// A file compiled for several parents is met once for each, so an image
// reached from two places, or holding two files, gets each file once.
func (u *usage) bind(at int, c *compiled) {
	o := u.at(at)
	if o == nil || c == nil {
		return
	}
	if !o.is(c.file) {
		o.files = append(o.files, c.file)
	}
	if o.from == nil {
		o.from = c
	}
	for _, d := range c.decls {
		entry := o.methods + d.first
		if d.count == 0 || entry >= len(o.table) {
			continue
		}
		u.bind(at+o.table[entry].offset, d.child)
	}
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

// scanMethods finds the calls of each method of o. A method's bytes run to
// the start of the next, and the last's to the end of the object's own bytes;
// its code ends where its strings begin, which the compile of the object
// records, and the scan stops there: a string's bytes are characters, which
// OpenSpin's scan reads as opcodes (UnusedMethodUtils.cpp:418-866), so that a
// string can read as a call (ledger entry 4).
func (u *usage) scanMethods(o *object) {
	for i := range o.methods {
		start := o.table[i].offset
		end := u.img.u16(o.at)
		if i < o.methods-1 {
			end = o.table[i+1].offset
		}
		if c := o.from; c != nil && i < len(c.codeEnd) && c.codeEnd[i] >= start && c.codeEnd[i] < end {
			end = c.codeEnd[i]
		}
		p := o.at + start
		for n := 0; n < end-start; {
			n += u.scanOpcode(o, i, p+n)
		}
	}
}

// scanOpcode returns the length of the opcode at p, and notes the call it
// makes, if it does, in method of o (UnusedMethodUtils.cpp:418-866).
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
// object call whose numbers are out of range is skipped
// (UnusedMethodUtils.cpp:617-677).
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
		c.target = o.at + o.table[objnum-1].offset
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

// markStarts marks the methods each object's file starts in a cog, if the
// object has a marked method: an object with none is never run, so it starts
// nothing. The objects are taken in the image's order, as OpenSpin takes them,
// and taken again while a pass marks a method: OpenSpin takes them once, so a
// method started only by an object that comes before the one it is started
// from in that order is marked too late for its own starts to count (ledger
// entry 1). The granularity is OpenSpin's: an object with any method marked
// starts every method its file starts.
func (u *usage) markStarts() error {
	for {
		before := u.markedMethods()
		for _, o := range u.objects {
			if err := u.markStartsOf(o); err != nil {
				return err
			}
		}
		if u.markedMethods() == before {
			return nil
		}
	}
}

// markStartsOf marks the methods the files of o start in a cog, if o has a
// marked method.
func (u *usage) markStartsOf(o *object) error {
	if o.marked == 0 {
		return nil
	}
	for _, s := range u.starts {
		if o.is(s.file) {
			if err := u.mark(o, s.method-1); err != nil {
				return err
			}
		}
	}
	return nil
}

// markedMethods counts the methods marked in every object.
func (u *usage) markedMethods() int {
	n := 0
	for _, o := range u.objects {
		n += o.marked
	}
	return n
}
