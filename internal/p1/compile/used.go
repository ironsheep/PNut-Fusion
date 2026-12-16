package compile

import (
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
	"github.com/ironsheep/PNut-Fusion/internal/p1/errtext"
	"github.com/ironsheep/PNut-Fusion/internal/p1/symbols"
	"github.com/ironsheep/PNut-Fusion/internal/p1/token"
)

// UsedSet is what a program keeps under dead-code removal, as the analysis of
// an Analysis compile of the same program decided it: *dce.Result is one. A
// node is named as the analysis recorded it, by its object's key and its name
// or ordinal, so the compile that applies a set must read the same objects as
// the one that analysed.
type UsedSet interface {
	// Kept reports whether the program keeps n, and ok false for a node the
	// analysis never declared.
	Kept(n dce.Node) (kept, ok bool)
}

// Kept is a used set as the object compiled as key sees it. A nil *Kept keeps
// everything, which is what a compile without a used set does.
type Kept struct {
	set UsedSet
	key dce.Key
}

// NewKept returns the used set set as the object compiled as key sees it, nil
// for no set.
func NewKept(set UsedSet, key dce.Key) *Kept {
	if set == nil {
		return nil
	}
	return &Kept{set: set, key: key}
}

// drops reports whether the set removes n; false with no set. A node the set
// does not know is an error of the compile: it is not the program the set was
// made for.
func (k *Kept) drops(n dce.Node) (bool, error) {
	if k == nil {
		return false, nil
	}
	keep, ok := k.set.Kept(n)
	if !ok {
		return false, fmt.Errorf("the used set does not know %s", n)
	}
	return !keep, nil
}

// failUsed is the error a used set that does not fit the program gives, at the
// element the reader holds.
func (r *reader) failUsed(err error) *token.Error {
	return r.fail(errtext.Error(err.Error()))
}

// dropsMethod reports whether the used set removes the method name, in upper
// case.
func (o *Object) dropsMethod(name string) (bool, error) {
	if o.Used == nil {
		return false, nil
	}
	return o.Used.drops(dce.MethodNode(o.Used.key, name))
}

// dropsVariable reports whether the used set removes the variable name, in
// upper case.
func (o *Object) dropsVariable(name string) (bool, error) {
	if o.Used == nil {
		return false, nil
	}
	return o.Used.drops(dce.VariableNode(o.Used.key, name))
}

// dropsRegion reports whether the used set removes DAT region ordinal.
func (o *Object) dropsRegion(ordinal int) (bool, error) {
	if o.Used == nil {
		return false, nil
	}
	return o.Used.drops(dce.DatRegionNode(o.Used.key, ordinal))
}

// dropsInstance reports whether the used set removes the OBJ declaration name.
func (o *Object) dropsInstance(name string) (bool, error) {
	if o.Used == nil {
		return false, nil
	}
	return o.Used.drops(dce.InstanceNode(o.Used.key, name))
}

// regionCursor numbers the DAT regions of one pass of the assembler over the
// object's DAT blocks: a region starts at each DAT statement, and at each ORG
// and ORGX line other than the one that opens a DAT statement, whose region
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

// org notes an ORG or ORGX line and reports whether it starts a region of its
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

// ordinal is the number of the region being assembled.
func (c *regionCursor) ordinal() int { return c.count - 1 }

// isOrgLine reports whether the line that starts with the token at index i of
// the object's text holds an ORG or ORGX directive.
func (o *Object) isOrgLine(i int) bool {
	for _, t := range o.Text.Tokens[i:] {
		if t.EOF || t.Type == symbols.End {
			return false
		}
		if t.Type == symbols.AsmDir {
			if dir := t.Value & 0xFF; dir == symbols.DirOrg || dir == symbols.DirOrgx {
				return true
			}
		}
	}
	return false
}
