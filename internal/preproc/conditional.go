package preproc

// conditional is one open #ifdef or #ifndef: which of its two sides emits
// lines and which side the pass is on.
type conditional struct {
	ifEmits   bool
	elseEmits bool
	inIf      bool
	sawElse   bool
	// dead is set when no side of the conditional emits, because it opened
	// inside text that is not emitted, or because an earlier branch of it
	// was taken. Once set it stays.
	dead bool
}

// emits reports whether the side the pass is on emits lines.
func (c *conditional) emits() bool {
	switch {
	case c.dead:
		return false
	case c.inIf:
		return c.ifEmits
	}
	return c.elseEmits
}

// setCondition records which side the condition selects.
func (c *conditional) setCondition(ifSide bool) {
	c.ifEmits = ifSide
	c.elseEmits = !ifSide
}

// enterElse moves to the #else side.
func (c *conditional) enterElse() {
	c.inIf = false
	c.sawElse = true
}

// enterIf moves to the if side, for the condition of an #ifdef or an
// #elseifdef.
func (c *conditional) enterIf() { c.inIf = true }

// open reports whether the pass is inside any conditional.
func (p *pass) open() bool { return len(p.nest) > 0 }

// top returns the innermost open conditional, or nil.
func (p *pass) top() *conditional {
	if len(p.nest) == 0 {
		return nil
	}
	return p.nest[len(p.nest)-1]
}

// keeps reports whether the side of the innermost conditional the pass is on
// emits lines; false outside any conditional.
func (p *pass) keeps() bool {
	if c := p.top(); c != nil {
		return c.emits()
	}
	return false
}

// live reports whether the line being read is in text that takes effect:
// outside any conditional, or on a side that emits.
func (p *pass) live() bool { return !p.open() || p.keeps() }

// push opens a conditional, on its if side.
func (p *pass) push() *conditional {
	c := &conditional{inIf: true}
	p.nest = append(p.nest, c)
	return c
}

// pop closes the innermost conditional.
func (p *pass) pop() {
	p.nest = p.nest[:len(p.nest)-1]
}
