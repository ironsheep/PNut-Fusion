package compile

// Limits of the assembler's location counter.
const (
	objSizeLimit = 0x100000   // hub addresses run below this
	cogOrgLimit  = 0x1F8 << 2 // cog addresses, in bytes, run below this
	hubCodeStart = 0x400      // hub address of the first hub byte of a Spin object's DAT
)

// location is the assembler's location counter: where the next instruction
// or datum goes, which is what $ stands for. It outlives the assembler
// passes that move it: a $ that is not in a DAT block, and not in a CON or
// OBJ block, reads it as the last pass of any object left it.
type location struct {
	hubMode bool   // ORGH: code runs from hub, and $ is the hub address
	hubOrg  uint32 // hub address, in bytes
	cogOrg  uint32 // cog address, in bytes: four times the long address
}

// dollar is the value of $: the hub address in hub mode, else the cog
// address in longs.
func (l location) dollar() uint32 {
	if l.hubMode {
		return l.hubOrg
	}
	return l.cogOrg >> 2
}

// resolveMode says what an expression with a name not yet defined gives.
type resolveMode uint8

const (
	resolveMust resolveMode = iota // the name is an error
	resolveTry                     // the expression is unresolved, and its value 0 for now
)

// wordSize is the size of a DAT datum or variable. Its value n is the
// size's power of two: 1<<n bytes.
type wordSize uint8

const (
	sizeByte wordSize = iota
	sizeWord
	sizeLong
	sizeLongRes // a long reserved by RES, which takes no image bytes
)

// datStart is where a run of the assembler begins, which each of its passes
// returns to.
type datStart struct {
	imageOffset int // image offset of the run's first byte
	asmLocal    int // the local-label scope count on entry
}

// datAssembler is one pass of the assembler over the object's DAT blocks,
// or over one inline ORG/ORGH block of a method. The assembler makes two
// passes: the first leaves names not yet defined unresolved, so that a label
// may be used before its line; the second requires every name.
type datAssembler struct {
	loc *location // the Session's counter, which this pass moves

	inline  bool        // an inline block of a method
	resolve resolveMode // resolveTry on the first pass, resolveMust on the second

	hubOrgLimit uint32 // the hub address the hub code must stay below
	cogOrgLimit uint32 // the cog address, in bytes, the cog code must stay below
	// orghOffset is the hub address less the image offset at the last
	// ORGH. A hub label used as a PASM2 operand in a Spin object is its
	// image offset plus this.
	orghOffset int

	wordSize wordSize // the size of the data on the line, and of its label
	asmLocal int      // the local-label scope count

	// inDitto is set inside a DITTO block, whose lines the assembler
	// repeats; $$ is allowed only there, and is dittoIndex, the number of
	// the repetition being assembled.
	inDitto    bool
	dittoIndex uint32
	// dittoCount is the repetitions asked for, dittoMark where the block's
	// first line is in the tokens, and dittoOffset the image offset it
	// starts at.
	dittoCount  uint32
	dittoMark   int
	dittoOffset int

	pass int // 0 for the first pass, 1 for the second

	// label is the name that starts the line being assembled, which the
	// line defines; empty when the line starts with no new name.
	label string

	// orghSymbol is set when an operand used a hub label, which LOC reads.
	orghSymbol bool

	// line is what the line being assembled has done.
	line datLineState
	// addrUnknown is set once a line of a size not known has failed: the
	// location counter is then not where the source puts it, until an ORG or
	// ORGH gives it an address.
	addrUnknown bool
}

// newDatPass starts pass 0 or 1 of the assembler over the object's DAT
// blocks. A Spin object's hub code starts at hub address $400; a PASM
// object's at its image offset.
func newDatPass(loc *location, pass int, at datStart, pasmMode bool) *datAssembler {
	d := newPass(loc, pass, at)
	loc.hubMode = true
	loc.cogOrg = 0
	d.cogOrgLimit = cogOrgLimit
	loc.hubOrg = hubCodeStart
	if pasmMode {
		loc.hubOrg = uint32(at.imageOffset)
	}
	d.orghOffset = int(loc.hubOrg) - at.imageOffset
	return d
}

// newInlinePass starts pass 0 or 1 of the assembler over an inline block of
// a method, whose cog code runs from cogOrg below cogLimit. Whether the
// block is ORG or ORGH (the hub mode) is the method compiler's to set.
func newInlinePass(loc *location, pass int, at datStart, cogOrg, cogLimit uint32) *datAssembler {
	d := newPass(loc, pass, at)
	d.inline = true
	loc.cogOrg = cogOrg
	d.cogOrgLimit = cogLimit
	loc.hubOrg = hubCodeStart
	d.orghOffset = hubCodeStart - at.imageOffset
	return d
}

// newPass is what every pass of the assembler starts from.
func newPass(loc *location, pass int, at datStart) *datAssembler {
	resolve := resolveMust
	if pass == 0 {
		resolve = resolveTry
	}
	return &datAssembler{
		loc:         loc,
		pass:        pass,
		resolve:     resolve,
		hubOrgLimit: objSizeLimit,
		wordSize:    sizeByte,
		asmLocal:    at.asmLocal,
	}
}
