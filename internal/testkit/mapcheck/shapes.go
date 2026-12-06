package mapcheck

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A shape is a program built to have a known tree of objects: the shapes in
// testdata/p2/MAP-tests/shapes each carry an <shape>.expected.json written from
// how the program was constructed. It names the object tree as declared (names,
// element counts, overrides), which declarations must share one compiled image,
// the VAR offsets that follow from the declared sizes, and DAT markers: LONGs
// with a magic value that can be found in the image's bytes.

// Override is a constant an OBJ line sets, in the order the file lists them.
type Override struct {
	Name string
	Bits uint32
}

// Overrides is an object's overrides. JSON has no order for an object's keys,
// and the order a declaration wrote them in is what a map prints, so they are
// read in the order the file gives them.
type Overrides []Override

// UnmarshalJSON reads an object of name: number pairs in file order. The numbers
// are 32-bit patterns, written signed or unsigned.
func (o *Overrides) UnmarshalJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return fmt.Errorf("mapcheck: overrides is not an object")
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var n json.Number
		if err := dec.Decode(&n); err != nil {
			return err
		}
		v, err := n.Int64()
		if err != nil {
			return err
		}
		*o = append(*o, Override{Name: key.(string), Bits: uint32(v)})
	}
	return nil
}

// MarshalJSON writes the overrides as an object, in order.
func (o Overrides) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, v := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(v.Name)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "%s:%d", key, v.Bits)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Format is the Overrides cell a map prints for them: NAME=VALUE joined by
// commas, with integers in signed decimal, or - for none.
func (o Overrides) Format() string {
	if len(o) == 0 {
		return "-"
	}
	items := make([]string, len(o))
	for i, v := range o {
		items[i] = fmt.Sprintf("%s=%d", v.Name, int32(v.Bits))
	}
	return strings.Join(items, ",")
}

// ExpectedVar is a VAR variable a shape declares.
type ExpectedVar struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Count  int    `json:"count"`
	Offset int    `json:"offset"`
	Size   int    `json:"size"`
}

// Marker is a DAT LONG with a magic value, which can be found in the image.
type Marker struct {
	Name string `json:"name"`
	// Value is a hex string such as 0xB0500001.
	Value string `json:"value"`
	// Offset is the exact place in the image, for PASM shapes.
	Offset int `json:"offset"`
}

// Bits is the marker's value.
func (m Marker) Bits() uint32 {
	var v uint32
	_, _ = fmt.Sscanf(m.Value, "0x%x", &v)
	return v
}

// ExpectedObj is an OBJ declaration of a shape.
type ExpectedObj struct {
	Name  string        `json:"name"`
	Count int           `json:"count"`
	Node  *ExpectedNode `json:"node"`
}

// ExpectedNode is an object of a shape.
type ExpectedNode struct {
	Source    string    `json:"source"`
	Overrides Overrides `json:"overrides"`
	// Image names the compiled image: declarations with one label must share
	// an image, and only they.
	Image string        `json:"image"`
	Var   []ExpectedVar `json:"var"`
	// VarOwnSize is the object's own VAR bytes: 4 reserved and the declared,
	// padded to a long.
	VarOwnSize int `json:"varOwnSize"`
	// VarTotal is the VAR bytes of the whole subtree.
	VarTotal int           `json:"varTotal"`
	Dat      []Marker      `json:"dat"`
	Objs     []ExpectedObj `json:"objs"`
}

// Shape is one shape's expectations.
type Shape struct {
	Name string `json:"shape"`
	Top  string `json:"top"`
	// Files is every source file the compile needs.
	Files []string `json:"files"`
	// Kind is spin or pasm.
	Kind string `json:"kind"`
	// CompileError, when set, is text the compile's failure must contain.
	CompileError *string       `json:"compileError"`
	Note         string        `json:"note"`
	Tree         *ExpectedNode `json:"tree"`
	ImageLength  int           `json:"imageLength"`
	Dat          []Marker      `json:"dat"`
}

// Pasm reports whether the shape is a program of PASM alone.
func (s *Shape) Pasm() bool { return s.Kind == "pasm" }

// Clone returns a copy of the shape that shares nothing with it, so that a
// test can corrupt the copy.
func (s *Shape) Clone() *Shape {
	data, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	var c Shape
	if err := json.Unmarshal(data, &c); err != nil {
		panic(err)
	}
	return &c
}

// LoadShapes reads every <shape>.expected.json in dir, in shape-name order.
func LoadShapes(dir string) ([]*Shape, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.expected.json"))
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var shapes []*Shape
	for _, name := range names {
		data, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var s Shape
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		shapes = append(shapes, &s)
	}
	return shapes, nil
}

// ShapeInstance is one instance of a shape: the slot path the interpreter
// would take, and its declaration.
type ShapeInstance struct {
	Path []int
	// Name is the dotted declared name, such as TOP2.INNER[1].L[0]; empty for
	// the top.
	Name string
	Node *ExpectedNode
}

// Instances flattens the declared tree into slot paths: the OBJ declarations in
// order, the elements of an array one after another.
func (s *Shape) Instances() []ShapeInstance { return s.Tree.instances() }

func (n *ExpectedNode) instances() []ShapeInstance {
	var out []ShapeInstance
	var walk func(node *ExpectedNode, path []int, name string)
	walk = func(node *ExpectedNode, path []int, name string) {
		out = append(out, ShapeInstance{Path: path, Name: name, Node: node})
		slot := 0
		for _, obj := range node.Objs {
			for element := range obj.Count {
				elementName := obj.Name
				if obj.Count > 1 {
					elementName = fmt.Sprintf("%s[%d]", obj.Name, element)
				}
				if name != "" {
					elementName = name + "." + elementName
				}
				walk(obj.Node, append(slices.Clone(path), slot), elementName)
				slot++
			}
		}
	}
	walk(n, nil, "")
	return out
}

// CheckArithmetic checks a shape's expectations against the rule they claim:
// VAR offsets follow the declared sizes, with no padding between variables.
func (s *Shape) CheckArithmetic() []string {
	var problems []string
	for _, in := range s.Instances() {
		label := in.Name
		if label == "" {
			label = "<top>"
		}
		offset := 4
		for _, v := range in.Node.Var {
			if v.Offset != offset {
				problems = append(problems, fmt.Sprintf("%s: VAR %s offset %d, packing rule gives %d", label, v.Name, v.Offset, offset))
			}
			offset += v.Size
		}
		if AlignLong(offset) != in.Node.VarOwnSize {
			problems = append(problems, fmt.Sprintf("%s: varOwnSize %d, packing rule gives %d", label, in.Node.VarOwnSize, AlignLong(offset)))
		}
		total := in.Node.VarOwnSize
		for _, o := range in.Node.Objs {
			total += o.Count * o.Node.VarTotal
		}
		if total != in.Node.VarTotal {
			problems = append(problems, fmt.Sprintf("%s: varTotal %d, sum gives %d", label, in.Node.VarTotal, total))
		}
	}
	return problems
}

// CheckImage compares a decoded Spin image with a shape's expectations and
// returns every disagreement; none means the image matches the tree the shape
// was constructed to have.
func (s *Shape) CheckImage(raw RawImage, p *Program) []string {
	if s.Tree == nil {
		return []string{"shape has no tree to check"}
	}
	var problems []string
	expected := s.Instances()
	if len(p.Instances) != len(expected) {
		problems = append(problems, fmt.Sprintf("instance count: decoded %d, expected %d", len(p.Instances), len(expected)))
	}
	if p.VarSize != s.Tree.VarTotal {
		problems = append(problems, fmt.Sprintf("total VAR bytes: image says %d, expected %d", p.VarSize, s.Tree.VarTotal))
	}

	baseOfLabel := make(map[string]int)
	labelOfBase := make(map[int]string)
	for _, e := range expected {
		label := e.Name
		if label == "" {
			label = "<top>"
		}
		in, ok := p.InstanceAt(e.Path)
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: no instance at slot path [%s]", label, pathName(e.Path)))
			continue
		}
		var obj *ObjectImage
		for i := range p.Images {
			if p.Images[i].Base == in.CodeBase {
				obj = &p.Images[i]
			}
		}
		slots := 0
		for _, o := range e.Node.Objs {
			slots += o.Count
		}
		if obj != nil && len(obj.Slots) != slots {
			problems = append(problems, fmt.Sprintf("%s: %d slots decoded, %d declared", label, len(obj.Slots), slots))
		}
		if in.OwnVar != e.Node.VarOwnSize {
			problems = append(problems, fmt.Sprintf("%s: own VAR size decoded %d, expected %d", label, in.OwnVar, e.Node.VarOwnSize))
		}
		if in.VarExtent != e.Node.VarTotal {
			problems = append(problems, fmt.Sprintf("%s: VAR extent decoded %d, expected %d", label, in.VarExtent, e.Node.VarTotal))
		}
		if known, ok := baseOfLabel[e.Node.Image]; !ok {
			baseOfLabel[e.Node.Image] = in.CodeBase
		} else if known != in.CodeBase {
			problems = append(problems, fmt.Sprintf("%s: image %s expected shared, but at %s and %s", label, e.Node.Image, hex(in.CodeBase), hex(known)))
		}
		if known, ok := labelOfBase[in.CodeBase]; !ok {
			labelOfBase[in.CodeBase] = e.Node.Image
		} else if known != e.Node.Image {
			problems = append(problems, fmt.Sprintf("%s: images %s and %s expected distinct, but both at %s", label, known, e.Node.Image, hex(in.CodeBase)))
		}
	}
	if len(p.Images) != len(baseOfLabel) {
		problems = append(problems, fmt.Sprintf("distinct images: decoded %d, expected %d", len(p.Images), len(baseOfLabel)))
	}

	// Each DAT marker value occurs once inside every distinct image that
	// declares it, and nowhere else.
	labelsByValue := make(map[uint32][]string)
	var valueOrder []uint32
	for _, e := range expected {
		for _, m := range e.Node.Dat {
			v := m.Bits()
			if _, ok := labelsByValue[v]; !ok {
				valueOrder = append(valueOrder, v)
			}
			if !slices.Contains(labelsByValue[v], e.Node.Image) {
				labelsByValue[v] = append(labelsByValue[v], e.Node.Image)
			}
		}
	}
	for _, v := range valueOrder {
		labels := labelsByValue[v]
		hits := FindLong(raw.Image, v)
		name := fmt.Sprintf("0x%08X", v)
		if len(hits) == 0 {
			problems = append(problems, fmt.Sprintf("marker %s: MISSING from image (expected in %s)", name, strings.Join(labels, ", ")))
			continue
		}
		if len(hits) != len(labels) {
			hexes := make([]string, len(hits))
			for i, h := range hits {
				hexes[i] = hex(h)
			}
			problems = append(problems, fmt.Sprintf("marker %s: %d occurrence(s) at %s, expected %d (%s)",
				name, len(hits), strings.Join(hexes, ", "), len(labels), strings.Join(labels, ", ")))
		}
		for _, label := range labels {
			base, ok := baseOfLabel[label]
			if !ok {
				continue
			}
			var region *ObjectImage
			for i := range p.Images {
				if p.Images[i].Base == base {
					region = &p.Images[i]
				}
			}
			if region == nil {
				continue
			}
			inside := 0
			for _, h := range hits {
				if h >= region.Base+region.HeaderBytes && h+4 <= region.Base+region.Size {
					inside++
				}
			}
			if inside != 1 {
				problems = append(problems, fmt.Sprintf("marker %s: %d occurrence(s) inside %s code region %s+%d, expected 1",
					name, inside, label, hex(region.Base), region.Size))
			}
		}
		for _, h := range hits {
			owner := "none"
			if region, ok := p.RegionContaining(h); ok {
				if l, ok := labelOfBase[region.Base]; ok {
					owner = l
				}
			}
			if !slices.Contains(labels, owner) {
				problems = append(problems, fmt.Sprintf("marker %s: stray occurrence at %s (region %s)", name, hex(h), owner))
			}
		}
	}
	return problems
}

// CheckPasm compares a PASM image with a shape's expectations: its exact
// length and the exact offsets of its markers.
func (s *Shape) CheckPasm(raw RawImage) []string {
	var problems []string
	if raw.Kind != Pasm {
		problems = append(problems, fmt.Sprintf("image kind %s, expected pasm", raw.Kind))
	}
	if s.ImageLength != 0 && len(raw.Image) != s.ImageLength {
		problems = append(problems, fmt.Sprintf("image length %d, expected %d", len(raw.Image), s.ImageLength))
	}
	for _, m := range s.Dat {
		hits := FindLong(raw.Image, m.Bits())
		if len(hits) != 1 || hits[0] != m.Offset {
			hexes := make([]string, len(hits))
			for i, h := range hits {
				hexes[i] = hex(h)
			}
			problems = append(problems, fmt.Sprintf("marker %s %s: found at [%s], expected exactly %s",
				m.Name, m.Value, strings.Join(hexes, ", "), hex(m.Offset)))
		}
	}
	return problems
}
