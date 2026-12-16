package compile

import (
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// UsedSet is what a program keeps under dead-code removal, as the analysis of
// an Analysis compile of the same program decided it: *dce.Result is one. A
// node is named as the analysis recorded it, by its object's key and its name
// or ordinal, so the two compiles must be given the same options but for the
// Analysis and the UsedSet.
type UsedSet interface {
	// Kept reports whether the program keeps n, and ok false for a node the
	// analysis never declared.
	Kept(n dce.Node) (kept, ok bool)
}

// kept is the used set as the object compiled as key sees it. A nil *kept
// keeps everything, which is what a compile without a UsedSet does.
type kept struct {
	set UsedSet
	key dce.Key
}

// newKept is the used set of the object compiled as key, nil without a set.
func newKept(set UsedSet, key dce.Key) *kept {
	if set == nil {
		return nil
	}
	return &kept{set: set, key: key}
}

// node reports whether the set keeps n. A node the set does not know is an
// error of the compile: it is not the program the set was made for.
func (k *kept) node(n dce.Node) (bool, error) {
	keep, ok := k.set.Kept(n)
	if !ok {
		return false, fmt.Errorf("the used set does not know %s", n)
	}
	return keep, nil
}

// drops reports whether the set removes n; false for everything with no set.
func (k *kept) drops(n dce.Node) (bool, error) {
	if k == nil {
		return false, nil
	}
	keep, err := k.node(n)
	return !keep, err
}

// dropsMethod reports whether the method name is removed.
func (o *object) dropsMethod(name string) (bool, error) {
	return o.kept.drops(dce.MethodNode(o.keptKey(), name))
}

// dropsInstance reports whether the OBJ declaration name is removed. Every
// declaration of an object that is only an interface is.
func (o *object) dropsInstance(name string) (bool, error) {
	if o.interfaceOnly {
		return true, nil
	}
	return o.kept.drops(dce.InstanceNode(o.keptKey(), name))
}

// dropsVariable reports whether the variable name is removed.
func (o *object) dropsVariable(name string) (bool, error) {
	return o.kept.drops(dce.VariableNode(o.keptKey(), name))
}

// dropsRegion reports whether DAT region ordinal is removed.
func (o *object) dropsRegion(ordinal int) (bool, error) {
	return o.kept.drops(dce.DatRegionNode(o.keptKey(), ordinal))
}

func (o *object) keptKey() dce.Key {
	if o.kept == nil {
		return ""
	}
	return o.kept.key
}

// regionCursor numbers the DAT regions of one pass of the assembler over the
// object's DAT blocks: a region starts at each DAT statement, and at each ORG
// and ORGH line other than the one that opens a DAT statement, whose region
// then begins with it. The analysis and the compile that applies its result
// both number the regions by it.
type regionCursor struct {
	// count is the regions begun in the pass. open is set from a DAT statement
	// to the end of its block, and fresh until the statement's first line has
	// been assembled.
	count       int
	open, fresh bool
}

// begin starts a pass.
func (c *regionCursor) begin() { *c = regionCursor{} }

// statement notes a DAT statement, which starts a region.
func (c *regionCursor) statement() {
	c.count++
	c.open, c.fresh = true, true
}

// org notes an ORG or ORGH line and reports whether it starts a region of its
// own: it does not when it opens its DAT statement, whose region it begins.
func (c *regionCursor) org() bool {
	if !c.open || c.fresh {
		return false
	}
	c.count++
	return true
}

// line notes that a line of the statement is done.
func (c *regionCursor) line() { c.fresh = false }

// blockEnd notes that the lines of a DAT block are done.
func (c *regionCursor) blockEnd() { c.open = false }

// ordinal is the number of the region being assembled.
func (c *regionCursor) ordinal() int { return c.count - 1 }

// isOrg reports whether the line the cursor is at starts with ORG or ORGH.
func (o *object) isOrg() bool {
	t := o.cur.peekToken()
	if t.Type != spin2.TypeAsmDir {
		return false
	}
	dir := spin2.Directive(t.Value)
	return dir == spin2.DirOrg || dir == spin2.DirOrgh
}

// skipsLine reports whether the DAT line the cursor is at is in a removed
// region, and reads it past if it is: a removed region emits nothing and
// defines no label. The line's region is found as the analysis numbered it.
func (o *object) skipsLine(d *datAssembler) (bool, error) {
	if o.kept == nil || d.inline {
		return false, nil
	}
	c := o.cur
	if t := c.peek(); t == spin2.TypeEndFile || t == spin2.TypeBlock {
		return false, nil
	}
	if o.isOrg() {
		o.regions.org()
	}
	drop, err := o.dropsRegion(o.regions.ordinal())
	if err != nil || !drop {
		return false, err
	}
	for {
		if t := c.getRaw().Type; t == spin2.TypeEnd || t == spin2.TypeEndFile {
			return true, nil
		}
	}
}
