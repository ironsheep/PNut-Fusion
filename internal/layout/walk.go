package layout

import (
	"fmt"
	"slices"
	"strings"
)

// SlotPair is an entry of an object's table of child instances, as the image
// holds it.
type SlotPair struct {
	// Code is where the child's code starts, from the object's base.
	Code int
	// Vars is where the child's variables start, from the object's own.
	Vars int
}

// Tables are the tables an object's image starts with.
type Tables struct {
	// Image is the object's image as far as its tables tell: Base, Size,
	// HeaderBytes and Methods. The walk fills in the rest.
	Image *Image
	// Slots is the object's table of child instances.
	Slots []SlotPair
}

// Facts are what a target's records say of one compiled object.
type Facts struct {
	// File names the file the object's OBJ declarations are counted under:
	// the declarations of two objects of one file are counted once.
	File string
	// Overrides are the constants the object's declaration set.
	Overrides []Override
	// VarSymbols are the object's variables, by offset.
	VarSymbols []VarSymbol
	// Declarations is the number of OBJ declarations the object makes.
	Declarations int
}

// Declared is one OBJ declaration of an object, as its records have it.
type Declared[N any] struct {
	Name string
	// First is the slot the records give the declaration's first element.
	First int
	// Count is the number of elements the declaration makes.
	Count int
	Array bool
	// Source is the name of the file the declared object is made from.
	Source string
	// Child is the declared object.
	Child N
}

// Reader is what a target gives the walk of a tree of objects: the reading of
// its image's tables and of its compiler's records. N is the target's type for
// a compiled object.
type Reader[N any] interface {
	// Tables reads the tables of the object that starts at base.
	Tables(base int, where string) (*Tables, error)
	// Open checks the records of n against the tables of its image, and returns
	// what they say of it. own is the size of the object's own variable block
	// as the image gives it, and extent the size of the block and its
	// children's.
	Open(n N, t *Tables, own, extent int, where string) (Facts, error)
	// Declaration returns the i-th OBJ declaration of n, which Open counted.
	Declaration(n N, i int, where string) (Declared[N], error)
	// Symbols reads the names of the methods and labels of n, whose tables are t.
	Symbols(n N, t *Tables, where string) (Symbols, error)
}

// Tree is a program's objects and the image they were compiled to, to walk.
type Tree[N any] struct {
	Reader Reader[N]
	// Top is the top object, made from the file named TopSource.
	Top       N
	TopSource string
	// ImageBytes is the length of the image. The variables start after it.
	ImageBytes int
	// VarBytes is the variable space of every instance together.
	VarBytes int
	// MinExtent is the least bytes of variables a child instance has: 0 for a
	// target whose instances may have none, and a long for one that reserves the
	// first long of each block.
	MinExtent int
}

// Walked is what the walk of a tree makes.
type Walked struct {
	// Images are the distinct objects of the image, numbered, by ascending
	// address.
	Images []*Image
	// Instances are the top object and everything below it, in tree order.
	Instances []*Instance
	// Declarations is the count of OBJ declarations: the names declared in each
	// distinct file, summed over the files.
	Declarations int
}

// Walk makes the instances of the tree, one for each element of each
// declaration, from the top down, and the images they run. The recorded
// declarations attach to the image's slots by expansion, and every count that
// must agree is checked: a record that disagrees with the image is an error,
// never a guess.
func (t Tree[N]) Walk() (*Walked, error) {
	w := &walker[N]{
		Tree:   t,
		tables: make(map[int]*Tables),
		nodes:  make(map[*Instance]N),
		files:  make(map[string]map[string]bool),
	}
	if _, err := w.visit(t.Top, position{path: "(top)", source: t.TopSource, top: true, varExtent: t.VarBytes}); err != nil {
		return nil, err
	}
	images := make([]*Image, 0, len(w.tables))
	for _, tables := range w.tables {
		images = append(images, tables.Image)
	}
	if err := Number(images, t.ImageBytes); err != nil {
		return nil, err
	}
	for _, img := range images {
		if err := w.describe(img); err != nil {
			return nil, err
		}
	}
	declarations := 0
	for _, names := range w.files {
		declarations += len(names)
	}
	return &Walked{Images: images, Instances: w.instances, Declarations: declarations}, nil
}

// walker holds what Walk has found while it goes down the tree.
type walker[N any] struct {
	Tree[N]
	// tables are the tables of each image read, by the image's base.
	tables    map[int]*Tables
	instances []*Instance
	// nodes are the compiled objects the instances run.
	nodes map[*Instance]N
	// files are the names the declarations of each file declare, by the file.
	files map[string]map[string]bool
}

// position is where a visit is in the tree.
type position struct {
	path string
	// source is the file the instance is made from.
	source    string
	top       bool
	slotPath  []int
	codeBase  int
	varOffset int
	varExtent int
	decl      *Declaration
}

// tablesAt returns the tables of the image whose code starts at base, reading
// them the first time they are asked for.
func (w *walker[N]) tablesAt(base int, where string) (*Tables, error) {
	if t, ok := w.tables[base]; ok {
		return t, nil
	}
	t, err := w.Reader.Tables(base, where)
	if err != nil {
		return nil, err
	}
	w.tables[base] = t
	return t, nil
}

// visit makes the instance of n at where, and the instances below it.
func (w *walker[N]) visit(n N, at position) (*Instance, error) {
	t, err := w.tablesAt(at.codeBase, at.path)
	if err != nil {
		return nil, err
	}
	own := at.varExtent
	if len(t.Slots) > 0 {
		own = t.Slots[0].Vars
	}
	facts, err := w.Reader.Open(n, t, own, at.varExtent, at.path)
	if err != nil {
		return nil, err
	}
	inst := &Instance{
		Path:        at.path,
		SlotPath:    at.slotPath,
		Depth:       len(at.slotPath),
		Declaration: at.decl,
		Source:      at.source,
		Overrides:   facts.Overrides,
		Image:       t.Image,
		CodeBase:    at.codeBase,
		VarBase:     w.ImageBytes + at.varOffset,
		VarOffset:   at.varOffset,
		VarBytes:    own,
		VarExtent:   at.varExtent,
		VarSymbols:  facts.VarSymbols,
	}
	w.nodes[inst] = n
	w.instances = append(w.instances, inst)
	t.Image.Users = append(t.Image.Users, inst)
	names := w.files[facts.File]
	if names == nil {
		names = make(map[string]bool)
		w.files[facts.File] = names
	}

	extentKind := "a multiple of 4"
	if w.MinExtent > 0 {
		extentKind = "a positive multiple of 4"
	}
	for index := range facts.Declarations {
		decl, err := w.Reader.Declaration(n, index, at.path)
		if err != nil {
			return nil, err
		}
		names[decl.Name] = true
		if decl.First != len(inst.Children) {
			return nil, Fail(at.path, "OBJ %s starts at slot %d but its declarations place it at slot %d", decl.Name, decl.First, len(inst.Children))
		}
		if decl.Count < 1 {
			return nil, Fail(at.path, "OBJ %s has element count %d", decl.Name, decl.Count)
		}
		for element := range decl.Count {
			name := decl.Name
			if decl.Array {
				name = fmt.Sprintf("%s[%d]", decl.Name, element)
			}
			path := at.path + "." + name
			if at.top {
				path = name
			}
			slot := decl.First + element
			pair := t.Slots[slot]
			next := at.varExtent
			if slot+1 < len(t.Slots) {
				next = t.Slots[slot+1].Vars
			}
			extent := next - pair.Vars
			if extent < w.MinExtent || extent%4 != 0 {
				return nil, Fail(path, "VAR extent %d is not %s", extent, extentKind)
			}
			kid, err := w.visit(decl.Child, position{
				path:      path,
				source:    decl.Source,
				slotPath:  append(slices.Clone(at.slotPath), slot),
				codeBase:  at.codeBase + pair.Code,
				varOffset: at.varOffset + pair.Vars,
				varExtent: extent,
				decl: &Declaration{
					Name: decl.Name, Position: index, FirstSlot: decl.First,
					Elements: decl.Count, Array: decl.Array, Element: element,
				},
			})
			if err != nil {
				return nil, err
			}
			inst.Children = append(inst.Children, kid)
		}
	}
	return inst, nil
}

// describe fills in what an image's users say about it: where they came from,
// what they call their slots and the names they gave its bytes.
func (w *walker[N]) describe(img *Image) error {
	where := fmt.Sprintf("image #%d", img.Number)
	t := w.tables[img.Base]
	img.Sources = Distinct(img.Users, func(u *Instance) string { return u.Source })
	for i, pair := range t.Slots {
		names := Distinct(img.Users, func(u *Instance) string {
			p := u.Children[i].Path
			return p[strings.LastIndex(p, ".")+1:]
		})
		target, ok := w.tables[img.Base+pair.Code]
		if !ok {
			return Fail(where, "slot %d points at %s, where no image is recorded", i, Hex(img.Base+pair.Code))
		}
		img.Slots = append(img.Slots, Slot{Index: i, CodeOffset: pair.Code, VarOffset: pair.Vars, Image: target.Image, Names: names})
	}
	for _, u := range img.Users {
		syms, err := w.Reader.Symbols(w.nodes[u], t, fmt.Sprintf("%s (%s)", where, u.Path))
		if err != nil {
			return err
		}
		img.AddVariant(u, syms)
	}
	img.MergeVariants()
	return nil
}
