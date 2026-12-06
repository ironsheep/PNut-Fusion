// Package mapcheck is the witness the .map file is judged against.
//
// It decodes a compiled image by the rule the Spin2 interpreter follows when
// it calls an object, reads a .map back into rows, and checks one against the
// other and against what a source was built to contain. It shares no code with
// the compiler's layout or its map writer, and the decoder never reads a .map:
// a decoder built on the writer's own machinery would share any
// misunderstanding the writer has and certify it. It uses the standard library
// alone.
//
// The authorities, in order, are the bytes the Windows PNut wrote for the same
// source, the interpreter's rule, and PNut's compiler:
//
//   - The interpreter's object-call rule: an object's method w is called by
//     reading a pair of longs at pbase + w*8, the code offset y and the
//     variable offset z, and then adding y to the code base and z to the
//     variable base, at every depth. A method call reads the long at
//     pbase + v*4; its low 20 bits are the entry, and bits 30 to 20 the
//     parameter and result counts.
//   - PNut's compiler: the object pairs are counted up to a long with bit 31
//     set; the method longs are counted while bit 31 is set; the first long
//     with bit 31 clear is the object's size, the end of its own code with its
//     children's left out. Every Spin object has a method, so the walk is
//     unambiguous. After distilling, the image is the distinct objects end to
//     end, each padded to a long. Variable offsets are handed out cumulatively
//     in slot order from the parent's, which starts at 4, the first variable
//     long being reserved.
//
// If the decoder and a golden image disagree, the decoder is wrong until a
// second path proves otherwise. It is never adjusted to agree with the
// compiler.
package mapcheck

import (
	"encoding/binary"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ImageKind tells an image of a Spin program, which has object tables, from
// one of a program of PASM alone, which is raw hub bytes.
type ImageKind int

// The kinds of image.
const (
	Spin ImageKind = iota
	Pasm
)

func (k ImageKind) String() string {
	if k == Pasm {
		return "pasm"
	}
	return "spin"
}

// RawImage is image bytes with whatever sizes their container recorded.
type RawImage struct {
	Kind ImageKind
	// Image is the object image: for Spin the code, from the start of the top
	// object's tables.
	Image []byte
	// VarSize is the variable bytes of the whole tree, when the container says;
	// VarKnown tells.
	VarSize  int
	VarKnown bool
}

// ErrFormat is a container, a listing or an .obj file, that cannot be read as
// it claims to be.
var ErrFormat = errors.New("format")

func formatError(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrFormat, fmt.Sprintf(format, args...))
}

// AlignLong rounds up to a multiple of 4.
func AlignLong(n int) int { return (n + 3) &^ 3 }

// ReadLong reads an unsigned little-endian long, or reports false when it
// lies past the end.
func ReadLong(img []byte, at int) (uint32, bool) {
	if at < 0 || at+4 > len(img) {
		return 0, false
	}
	return binary.LittleEndian.Uint32(img[at:]), true
}

var (
	lineBreak = regexp.MustCompile(`\r\n|\r|\n`)
	objBytes  = regexp.MustCompile(`^OBJ bytes:\s+([\d_]+)\s*$`)
	varBytes  = regexp.MustCompile(`^VAR bytes:\s+([\d_]+)\s*$`)
	hubBytes  = regexp.MustCompile(`^Hub bytes:\s+([\d_]+)\s*$`)
	dumpLine  = regexp.MustCompile(`^([0-9A-F]{5})-((?: [0-9A-F]{2}){1,16})(?:\s|$)`)
)

func underscored(text string) int {
	n, _ := strconv.Atoi(strings.ReplaceAll(text, "_", ""))
	return n
}

// ParseListingImage extracts the object image from the text of a listing, the
// compiler's or a Windows golden one. The image is the first hex dump run; a
// DEBUG data dump after it is not part of the image. The run must be
// contiguous from $00000 and as long as the listing's own OBJ bytes (Spin) or
// Hub bytes (PASM) summary says.
func ParseListingImage(text string) (RawImage, error) {
	var (
		data   []byte
		objLen = -1
		hubLen = -1
		varLen = -1
	)
	for _, line := range lineBreak.Split(text, -1) {
		if strings.TrimRight(line, " \t") == "DEBUG data" {
			break
		}
		if m := objBytes.FindStringSubmatch(line); m != nil {
			objLen = underscored(m[1])
			continue
		}
		if m := varBytes.FindStringSubmatch(line); m != nil {
			varLen = underscored(m[1])
			continue
		}
		if m := hubBytes.FindStringSubmatch(line); m != nil {
			hubLen = underscored(m[1])
			continue
		}
		m := dumpLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		addr, _ := strconv.ParseInt(m[1], 16, 64)
		if int(addr) != len(data) {
			return RawImage{}, formatError("listing dump not contiguous: line $%s but %d bytes read", m[1], len(data))
		}
		for _, h := range strings.Fields(m[2]) {
			b, _ := strconv.ParseUint(h, 16, 8)
			data = append(data, byte(b))
		}
	}
	var raw RawImage
	var want int
	switch {
	case objLen >= 0:
		raw.Kind, want = Spin, objLen
	case hubLen >= 0:
		raw.Kind, want = Pasm, hubLen
	default:
		return RawImage{}, formatError(`listing has neither "OBJ bytes:" nor "Hub bytes:" summary`)
	}
	if len(data) != want {
		return RawImage{}, formatError("listing dump holds %d bytes but summary says %d", len(data), want)
	}
	raw.Image = data
	if raw.Kind == Spin && varLen >= 0 {
		raw.VarSize, raw.VarKnown = varLen, true
	}
	return raw, nil
}

// ParseObjFile extracts the object image from the bytes of an .obj file. The
// kind must be said: an .obj of a PASM program has no header, and no test of
// its bytes tells it from a Spin one with certainty. For Spin the header, its
// alignment and the checksum of the whole file are checked.
func ParseObjFile(file []byte, kind ImageKind) (RawImage, error) {
	if kind == Pasm {
		return RawImage{Kind: Pasm, Image: slices.Clone(file)}, nil
	}
	if len(file) < 9 {
		return RawImage{}, formatError(".obj too short for a Spin header (%d bytes)", len(file))
	}
	varSize := int(binary.LittleEndian.Uint32(file))
	length := int(binary.LittleEndian.Uint32(file[4:]))
	if varSize%4 != 0 || length%4 != 0 {
		return RawImage{}, formatError(".obj header not long-aligned: vsize=%d psize=%d", varSize, length)
	}
	if 8+length+1 > len(file) {
		return RawImage{}, formatError(".obj psize %d + header + checksum exceeds file length %d", length, len(file))
	}
	var sum byte
	for _, b := range file {
		sum += b
	}
	if sum != 0 {
		return RawImage{}, formatError(".obj checksum fails: bytes sum to $%x mod 256, expected 0", sum)
	}
	return RawImage{Kind: Spin, Image: slices.Clone(file[8 : 8+length]), VarSize: varSize, VarKnown: true}, nil
}

// Method is one long of an object's method table.
type Method struct {
	// Index is the method's place in the object, 0 for the first PUB.
	Index int
	// Offset is the entry relative to the object's code base: the low 20 bits.
	Offset int
	// Entry is the absolute address of the entry.
	Entry int
	// Params and Results are the counts in bits 30 to 24 and 23 to 20.
	Params, Results int
}

// SlotPair is a child slot as stored: the child's code and variable offsets
// relative to the object that holds the slot.
type SlotPair struct{ CodeOffset, VarOffset int }

// ObjectImage is one distinct compiled object, identified by its code base.
type ObjectImage struct {
	Base    int
	Slots   []SlotPair
	Methods []Method
	// Size is the object's size long: the end of its own code, children left
	// out.
	Size int
	// HeaderBytes is slots*8 + methods*4 + 4.
	HeaderBytes int
	// InstancePaths holds every instance that resolves to this code base.
	InstancePaths [][]int
}

// Instance is one place in the tree: the slots taken to reach it, and where the
// interpreter would put it.
type Instance struct {
	// Path is the slot indices from the top; empty is the top itself.
	Path     []int
	CodeBase int
	// VarBase is absolute, from the start of the image; the top's is the length
	// of the image rounded up to a long.
	VarBase int
	// VarOffset is VarBase from the top's.
	VarOffset int
	// VarExtent is the variable bytes the instance and everything below it own,
	// bounded by the next sibling's offset or the parent's extent. It is -1
	// when the total is unknown.
	VarExtent int
	// OwnVar is the instance's own bytes: the first child's variable offset, or
	// its extent when it has no children. It is -1 when unknown.
	OwnVar int
}

// Program is a decoded image.
type Program struct {
	Kind        ImageKind
	ImageLength int
	// TopVarBase is the image length rounded up to a long.
	TopVarBase int
	VarSize    int
	VarKnown   bool
	// Instances are in depth-first pre-order, the top first. Spin only.
	Instances []Instance
	// Images are the distinct objects by ascending code base. Spin only.
	Images []ObjectImage
	// Problems is every inconsistency the decode found. Empty means the decode
	// is self-consistent.
	Problems []string
}

const (
	bit31    = 0x80000000
	maxDepth = 64
)

func hex(v int) string { return fmt.Sprintf("$%05X", v) }

func pathName(path []int) string {
	if len(path) == 0 {
		return "<top>"
	}
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = strconv.Itoa(p)
	}
	return strings.Join(parts, ".")
}

// decodeHeader decodes the tables of the object at base. It returns false,
// with a problem noted, when the tables run off the image.
func decodeHeader(img []byte, base int, problems *[]string) (ObjectImage, bool) {
	obj := ObjectImage{Base: base}
	at := base
	for {
		first, ok := ReadLong(img, at)
		if !ok {
			*problems = append(*problems, fmt.Sprintf("object %s: slot table runs past image end", hex(base)))
			return obj, false
		}
		if first&bit31 != 0 {
			break
		}
		second, ok := ReadLong(img, at+4)
		if !ok {
			*problems = append(*problems, fmt.Sprintf("object %s: slot pair at %s runs past image end", hex(base), hex(at)))
			return obj, false
		}
		obj.Slots = append(obj.Slots, SlotPair{CodeOffset: int(first), VarOffset: int(second)})
		at += 8
	}
	for {
		raw, ok := ReadLong(img, at)
		if !ok {
			*problems = append(*problems, fmt.Sprintf("object %s: method table runs past image end", hex(base)))
			return obj, false
		}
		at += 4
		if raw&bit31 == 0 {
			obj.Size = int(raw)
			break
		}
		offset := int(raw & 0xFFFFF)
		obj.Methods = append(obj.Methods, Method{
			Index: len(obj.Methods), Offset: offset, Entry: base + offset,
			Params: int(raw >> 24 & 0x7F), Results: int(raw >> 20 & 0x0F),
		})
	}
	obj.HeaderBytes = at - base
	return obj, true
}

// Decode decodes a raw image by the interpreter's rule. It never fails for
// inconsistent content: every inconsistency is a problem of the result, so a
// corrupted image is reported and not half decoded in silence.
func Decode(raw RawImage) *Program {
	img := raw.Image
	p := &Program{
		Kind:        raw.Kind,
		ImageLength: len(img),
		TopVarBase:  AlignLong(len(img)),
		VarSize:     raw.VarSize,
		VarKnown:    raw.VarKnown,
	}
	if raw.Kind == Pasm {
		return p
	}
	if len(img)%4 != 0 {
		p.Problems = append(p.Problems, fmt.Sprintf("image length %d is not long-aligned", len(img)))
	}
	byBase := make(map[int]*ObjectImage)

	var visit func(path []int, codeBase, varOffset, varExtent int)
	visit = func(path []int, codeBase, varOffset, varExtent int) {
		if len(path) > maxDepth {
			p.Problems = append(p.Problems, fmt.Sprintf("instance %s: nesting exceeds %d (cyclic slot offsets?)", pathName(path), maxDepth))
			return
		}
		obj := byBase[codeBase]
		if obj == nil {
			decoded, ok := decodeHeader(img, codeBase, &p.Problems)
			if !ok {
				return
			}
			obj = &decoded
			byBase[codeBase] = obj
		}
		obj.InstancePaths = append(obj.InstancePaths, path)
		own := varExtent
		if len(obj.Slots) > 0 {
			own = obj.Slots[0].VarOffset
		}
		p.Instances = append(p.Instances, Instance{
			Path: path, CodeBase: codeBase, VarBase: p.TopVarBase + varOffset,
			VarOffset: varOffset, VarExtent: varExtent, OwnVar: own,
		})
		for slot, pair := range obj.Slots {
			child := append(slices.Clone(path), slot)
			if pair.CodeOffset == 0 || codeBase+pair.CodeOffset >= len(img) {
				p.Problems = append(p.Problems, fmt.Sprintf("instance %s: code offset %s from %s is outside the image",
					pathName(child), hex(pair.CodeOffset), hex(codeBase)))
				continue
			}
			if pair.CodeOffset%4 != 0 || pair.VarOffset%4 != 0 {
				p.Problems = append(p.Problems, fmt.Sprintf("instance %s: slot offsets not long-aligned (code %s, var %s)",
					pathName(child), hex(pair.CodeOffset), hex(pair.VarOffset)))
			}
			next := varExtent
			if slot+1 < len(obj.Slots) {
				next = obj.Slots[slot+1].VarOffset
			}
			extent := -1
			if next >= 0 {
				extent = next - pair.VarOffset
			}
			visit(child, codeBase+pair.CodeOffset, varOffset+pair.VarOffset, extent)
		}
	}
	extent := -1
	if raw.VarKnown {
		extent = raw.VarSize
	}
	visit(nil, 0, 0, extent)
	for _, obj := range byBase {
		p.Images = append(p.Images, *obj)
	}
	slices.SortFunc(p.Images, func(a, b ObjectImage) int { return a.Base - b.Base })
	p.Problems = append(p.Problems, p.consistency()...)
	return p
}

// consistency is the structural invariants of a Spin image, each of them
// traceable to PNut or the interpreter.
func (p *Program) consistency() []string {
	var problems []string
	for _, obj := range p.Images {
		where := "object " + hex(obj.Base)
		if obj.Base%4 != 0 {
			problems = append(problems, where+": code base not long-aligned")
		}
		if len(obj.Methods) == 0 {
			problems = append(problems, where+": no method longs (every Spin object has at least one PUB)")
		}
		if obj.Size < obj.HeaderBytes || obj.Base+obj.Size > p.ImageLength {
			problems = append(problems, fmt.Sprintf("%s: size %d outside [header %d, image end]", where, obj.Size, obj.HeaderBytes))
		}
		previous := -1
		for _, m := range obj.Methods {
			if m.Offset < obj.HeaderBytes || m.Offset >= obj.Size {
				problems = append(problems, fmt.Sprintf("%s: method %d entry offset %s outside code [%s, %s)",
					where, m.Index, hex(m.Offset), hex(obj.HeaderBytes), hex(obj.Size)))
			}
			if m.Offset <= previous {
				problems = append(problems, fmt.Sprintf("%s: method %d entry %s not after method %d", where, m.Index, hex(m.Offset), m.Index-1))
			}
			previous = m.Offset
		}
	}
	// The distinct objects, each padded to a long, tile the image.
	next := 0
	for _, obj := range p.Images {
		if obj.Base != next {
			problems = append(problems, fmt.Sprintf("regions do not tile: object at %s, expected next region at %s", hex(obj.Base), hex(next)))
		}
		next = obj.Base + AlignLong(obj.Size)
	}
	if len(p.Images) > 0 && next != p.ImageLength {
		problems = append(problems, fmt.Sprintf("regions do not tile: last region ends at %s, image length %s", hex(next), hex(p.ImageLength)))
	}
	// Variable offsets are cumulative in slot order, from 4.
	for _, in := range p.Instances {
		var kids []Instance
		for _, other := range p.Instances {
			if len(other.Path) == len(in.Path)+1 && slices.Equal(other.Path[:len(in.Path)], in.Path) {
				kids = append(kids, other)
			}
		}
		floor := in.VarOffset + 4
		for _, k := range kids {
			if k.VarOffset < floor {
				problems = append(problems, fmt.Sprintf("instance %s: VAR offset %s below %s (overlaps parent or previous sibling)",
					pathName(k.Path), hex(k.VarOffset), hex(floor)))
			}
			floor = k.VarOffset + 4
		}
		if in.VarExtent < 0 {
			continue
		}
		if in.VarExtent < 4 || in.VarExtent%4 != 0 {
			problems = append(problems, fmt.Sprintf("instance %s: VAR extent %d not a positive multiple of 4", pathName(in.Path), in.VarExtent))
		}
		if len(kids) > 0 {
			last := kids[len(kids)-1]
			if last.VarOffset+4 > in.VarOffset+in.VarExtent {
				problems = append(problems, fmt.Sprintf("instance %s: VAR offset past the parent's VAR extent", pathName(last.Path)))
			}
		}
	}
	return problems
}

// RegionContaining finds the object whose own bytes hold address.
func (p *Program) RegionContaining(address int) (ObjectImage, bool) {
	for _, obj := range p.Images {
		if address >= obj.Base && address < obj.Base+obj.Size {
			return obj, true
		}
	}
	return ObjectImage{}, false
}

// InstanceAt finds the instance at a slot path.
func (p *Program) InstanceAt(path []int) (Instance, bool) {
	for _, in := range p.Instances {
		if slices.Equal(in.Path, path) {
			return in, true
		}
	}
	return Instance{}, false
}

// FindLong returns every byte offset at which want occurs as a little-endian
// long. All alignments are searched: a DAT LONG follows BYTEs with no padding.
func FindLong(img []byte, want uint32) []int {
	var at []int
	for i := 0; i+4 <= len(img); i++ {
		if binary.LittleEndian.Uint32(img[i:]) == want {
			at = append(at, i)
		}
	}
	return at
}

// Describe is a summary of a decode, for the message of a failed test.
func (p *Program) Describe() string {
	var b strings.Builder
	fmt.Fprintf(&b, "kind=%s image=%d topVarBase=%s varSize=%d", p.Kind, p.ImageLength, hex(p.TopVarBase), p.VarSize)
	for _, in := range p.Instances {
		var obj *ObjectImage
		for i := range p.Images {
			if p.Images[i].Base == in.CodeBase {
				obj = &p.Images[i]
			}
		}
		fmt.Fprintf(&b, "\n  %-12s code=%s var=%s extent=%d own=%d", pathName(in.Path), hex(in.CodeBase), hex(in.VarBase), in.VarExtent, in.OwnVar)
		if obj != nil {
			fmt.Fprintf(&b, " slots=%d methods=%d size=%d", len(obj.Slots), len(obj.Methods), obj.Size)
		}
	}
	for _, problem := range p.Problems {
		b.WriteString("\n  PROBLEM: " + problem)
	}
	return b.String()
}
