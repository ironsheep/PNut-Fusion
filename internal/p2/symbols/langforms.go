package symbols

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// The forms of PASM2 are what its code can be written as beyond the choice of a
// name, as far as the compiler treats the ways apart. An instruction has a form
// for each way its D is written, for each way its S is, and, if it takes
// effects, for each effect and for none. D, S and the effect are not combined,
// since the code that reads one does not look at the others. How a pointer or an
// address is encoded is the same code for every instruction that takes one, so
// those forms are of the operand (langform.Operand), once each.

// EffectNone is the form of an instruction that takes effects and has none;
// with an effect, the form is EffectForm of its name.
const EffectNone = "effect none"

// EffectForm is the form of an instruction with the named effect.
func EffectForm(name string) string { return "effect " + name }

// The ways an instruction's D and S are written.
const (
	OperandNone         = "none"
	OperandRegister     = "register"
	OperandImmediate    = "#"
	OperandLong         = "##"
	OperandRelative     = "# relative"
	OperandLongRelative = "## relative"
	OperandPointer      = "pointer"
	OperandEnd          = "@label" // the end of the block REP repeats
)

// DForm is the form of an instruction whose D is written the given way.
func DForm(way string) string { return "D " + way }

// SForm is the form of an instruction whose S is written the given way.
func SForm(way string) string { return "S " + way }

// The forms of an instruction whose operand is neither D nor S.
const (
	FormAddress = "#address" // JMP, the CALLs, CALLD and LOC
	FormValue   = "#value"   // AUGS and AUGD

	DebugAlone     = "alone"
	DebugList      = "with a list"
	DebugCondition = "under a condition" // behind the instruction that skips it
	AsmclkRC       = "of one long"
	AsmclkPLL      = "of six longs"

	// CalldEffect is CALLD with an address and an effect, which the chip has.
	CalldEffect = "#address with an effect"
)

// RetLong is the form of the condition _RET_ on an instruction with a ##
// operand, whose AUGS or AUGD is always executed.
const RetLong = "with ##"

// The operands whose encoding instructions share, as the names of the kind
// langform.Operand.
const (
	PointerOperand      = "pointer"
	RelativeOperand     = "#relative"
	LongRelativeOperand = "##relative"
	AddressOperand      = "#address"
	CalldOperand        = "CALLD-address"
	LocOperand          = "LOC-address"
	RepOperand          = "REP-@label"
	ConstantOperand     = "#constant"
	LongOperand         = "##constant"
	SelectorOperand     = "#selector"
)

// The forms of those operands.
const (
	InCog = "in cog code"
	InHub = "in hub code"

	Lowest9  = "-256 longs"
	Highest9 = "255 longs"

	RelativeInCog   = "relative in cog code"
	RelativeInHub   = "relative in hub code"
	AbsoluteFromCog = "absolute from cog code"
	AbsoluteFromHub = "absolute from hub code"
	AbsoluteForced  = `absolute with \`
	HubLabelLow     = "hub label below $400"

	NearInCog    = "near in cog code"
	NearInHub    = "near in hub code"
	FarInCog     = "far in cog code"
	FarInHub     = "far in hub code"
	FarUnaligned = "far in hub code, not a whole number of longs"

	RepShortest = "0 instructions"
	RepLongest  = "511 instructions"

	ConstantHighest   = "$1FF"
	ConstantHighestPt = "$FF of an instruction that takes a pointer"
	LongBoth          = "D and S both"

	PointerB         = "PTRB"
	PointerIndexLow  = "PTRx[-32]"
	PointerIndexHigh = "PTRx[31]"
	PointerStepHigh  = "update by [16]"
)

// The ways a pointer's index is written.
const (
	PointerPlain     = ""
	PointerIndex     = "[index]"
	PointerLongIndex = "[##index]"
)

// PointerUpdates are the ways a pointer is written before its index, each at the
// index of its isa.PtrForm. Each with each way of the index is a form.
var PointerUpdates = [...]string{"PTRx", "++PTRx", "--PTRx", "PTRx++", "PTRx--"}

// The forms of the assembler's directives, and of the data of a DAT block.
const (
	OrgAlone   = "DAT, no operand"
	OrgAddress = "DAT, address"
	OrgLUT     = "DAT, address in the LUT"
	OrgLimit   = "DAT, address and limit"
	OrghFill   = "DAT, filled up to the address"

	InlineAlone   = "inline, no operand"
	InlineAddress = "inline, address"
	InlineLimit   = "inline, address and limit"

	DittoRepeated = "repeated"
	DittoZero     = "count 0"
	DittoIndex    = "$$"

	AlignPadded = "with padding"

	DataValue    = "DAT, value"
	DataNone     = "DAT, no value"
	DataOverride = "DAT, size of one value"
	DataCount    = "DAT, repeat count"
	DataString   = "DAT, string"
	DataFloat    = "DAT, float"
	DataLowest   = "DAT, lowest value"
	DataHighest  = "DAT, highest value"
	DataStruct   = "DAT, symbol"
)

// FvarForm is the form of an FVAR or FVARS value that takes n bytes, which is 1
// to 4.
func FvarForm(n int) string {
	return [...]string{1: "DAT, 1 byte", 2: "DAT, 2 bytes", 3: "DAT, 3 bytes", 4: "DAT, 4 bytes"}[n]
}

// effects are the effects an instruction takes, with "" for none where it may
// have none. They are nil for an instruction that takes none.
func (a AsmInfo) effects() []string {
	switch a.Operand {
	case spin2.OperandBitx, spin2.OperandPinop:
		return []string{"", "WCZ"}
	case spin2.OperandTestb, spin2.OperandTestp:
		return []string{"WC", "WZ", "ANDC", "ANDZ", "ORC", "ORZ", "XORC", "XORZ"}
	case spin2.OperandGetbrk:
		return []string{"WC", "WZ", "WCZ"}
	case spin2.OperandJmp, spin2.OperandCall, spin2.OperandCalld:
		// With a register; with an address they take none.
		return []string{"", "WC", "WZ", "WCZ"}
	}
	switch a.CZ {
	case 0b01:
		return []string{"", "WZ"}
	case 0b10:
		return []string{"", "WC"}
	case 0b11:
		return []string{"", "WC", "WZ", "WCZ"}
	}
	return nil
}

// TakesEffects reports whether the instruction can have an effect.
func (a AsmInfo) TakesEffects() bool { return a.effects() != nil }

// operandForms are the forms of the instructions of each operand class by their
// operands. A class with no operand has none, nor have the MODCZ kind, whose
// operands are constants with names.
var operandForms = [...][]string{
	spin2.OperandDs:       {DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandBitx:     {DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandTestb:    {DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDu:       {DForm(OperandRegister), SForm(OperandNone), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDuii:     {DForm(OperandRegister), SForm(OperandNone), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDuiz:     {DForm(OperandRegister), SForm(OperandNone), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDs3set:   {DForm(OperandNone), DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDs2set:   {DForm(OperandNone), DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDs1set:   {DForm(OperandNone), DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDs3get:   {DForm(OperandRegister), SForm(OperandNone), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDs2get:   {DForm(OperandRegister), SForm(OperandNone), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDs1get:   {DForm(OperandRegister), SForm(OperandNone), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandDsj:      {DForm(OperandRegister), SForm(OperandRegister), SForm(OperandRelative), SForm(OperandLongRelative)},
	spin2.OperandLs:       {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandLsj:      {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong), SForm(OperandRegister), SForm(OperandRelative), SForm(OperandLongRelative)},
	spin2.OperandDsp:      {DForm(OperandRegister), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong), SForm(OperandPointer)},
	spin2.OperandLsp:      {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong), SForm(OperandPointer)},
	spin2.OperandRep:      {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong), DForm(OperandEnd), SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandJmp:      {DForm(OperandRegister), FormAddress},
	spin2.OperandCall:     {DForm(OperandRegister), FormAddress},
	spin2.OperandCalld:    {DForm(OperandRegister), SForm(OperandRegister), FormAddress, CalldEffect},
	spin2.OperandJpoll:    {SForm(OperandRegister), SForm(OperandRelative), SForm(OperandLongRelative)},
	spin2.OperandLoc:      {DForm(OperandRegister), FormAddress},
	spin2.OperandAug:      {FormValue},
	spin2.OperandD:        {DForm(OperandRegister)},
	spin2.OperandDe:       {DForm(OperandNone), DForm(OperandRegister)},
	spin2.OperandL:        {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong)},
	spin2.OperandCz:       nil,
	spin2.OperandPollwait: nil,
	spin2.OperandGetbrk:   {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong)},
	spin2.OperandPinop:    {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong)},
	spin2.OperandTestp:    {DForm(OperandRegister), DForm(OperandImmediate), DForm(OperandLong)},
	spin2.OperandPushpop:  {DForm(OperandRegister)}, // and those of pushForms
	spin2.OperandXlat:     nil,
	spin2.OperandAkpin:    {SForm(OperandRegister), SForm(OperandImmediate), SForm(OperandLong)},
	spin2.OperandAsmclk:   {AsmclkRC, AsmclkPLL},
	spin2.OperandNop:      nil,
	spin2.OperandDebug:    {DebugAlone, DebugList, DebugCondition},
}

// pushForms are the forms PUSHA and PUSHB have and POPA and POPB have not.
var pushForms = []string{DForm(OperandImmediate), DForm(OperandLong)}

// forms are the forms of the instruction.
func (a AsmInfo) forms() []string {
	forms := slices.Clone(operandForms[a.Operand])
	if a.Operand == spin2.OperandPushpop && (a == AcPusha.Info() || a == AcPushb.Info()) {
		forms = append(forms, pushForms...)
	}
	for _, e := range a.effects() {
		if e == "" {
			forms = append(forms, EffectNone)
		} else {
			forms = append(forms, EffectForm(e))
		}
	}
	return forms
}

// nameForms are forms of one name.
type nameForms struct {
	kind  langform.Kind
	name  string
	forms []string
}

// sharedForms are the forms of PASM2 that are of no one instruction.
var sharedForms = []nameForms{
	{langform.Condition, "_RET_", []string{RetLong}},

	{langform.Operand, PointerOperand, append(pointerForms(), PointerB, PointerIndexLow, PointerIndexHigh, PointerStepHigh)},
	{langform.Operand, RelativeOperand, []string{InCog, InHub, Lowest9, Highest9}},
	{langform.Operand, LongRelativeOperand, []string{InCog, InHub}},
	{langform.Operand, AddressOperand, []string{RelativeInCog, RelativeInHub, AbsoluteFromCog, AbsoluteFromHub, AbsoluteForced}},
	{langform.Operand, CalldOperand, []string{NearInCog, NearInHub, Lowest9, Highest9, FarInCog, FarInHub, FarUnaligned,
		AbsoluteFromCog, AbsoluteFromHub, AbsoluteForced}},
	{langform.Operand, LocOperand, []string{RelativeInCog, RelativeInHub, AbsoluteFromCog, AbsoluteFromHub, AbsoluteForced, HubLabelLow}},
	{langform.Operand, RepOperand, []string{InCog, InHub, RepShortest, RepLongest}},
	{langform.Operand, ConstantOperand, []string{ConstantHighest, ConstantHighestPt}},
	{langform.Operand, LongOperand, []string{LongBoth}},
	{langform.Operand, SelectorOperand, []string{"#1", "#3", "#7"}},

	{langform.Directive, "ORG", []string{OrgAlone, OrgAddress, OrgLUT, OrgLimit, InlineAlone, InlineAddress, InlineLimit}},
	{langform.Directive, "ORGH", []string{OrgAlone, OrgAddress, OrgLimit, OrghFill, InlineAlone}},
	{langform.Directive, "FIT", []string{InCog, InHub}},
	{langform.Directive, "DITTO", []string{DittoRepeated, DittoZero, DittoIndex}},
	{langform.Directive, "ALIGNW", []string{AlignPadded}},
	{langform.Directive, "ALIGNL", []string{AlignPadded}},

	{langform.Keyword, "BYTE", []string{DataValue, DataNone, DataOverride, DataCount, DataString}},
	{langform.Keyword, "WORD", []string{DataValue, DataNone, DataOverride, DataCount, DataString}},
	{langform.Keyword, "LONG", []string{DataValue, DataNone, DataOverride, DataCount, DataString, DataFloat}},
	{langform.Keyword, "BYTEFIT", []string{DataValue, DataNone, DataCount, DataString, DataLowest, DataHighest}},
	{langform.Keyword, "WORDFIT", []string{DataValue, DataNone, DataCount, DataString, DataLowest, DataHighest}},
	{langform.Keyword, "FVAR", []string{FvarForm(1), FvarForm(2), FvarForm(3), FvarForm(4)}},
	{langform.Keyword, "FVARS", []string{FvarForm(1), FvarForm(2), FvarForm(3), FvarForm(4)}},
	{langform.Keyword, "STRUCT", []string{DataStruct}},
}

func pointerForms() []string {
	var forms []string
	for _, update := range PointerUpdates {
		for _, index := range []string{PointerPlain, PointerIndex, PointerLongIndex} {
			forms = append(forms, update+index)
		}
	}
	return forms
}

// LanguageForms are the forms of the language: a key for every form a compile
// that records forms can record, in order.
func LanguageForms() []langform.Key {
	var keys []langform.Key
	add := func(kind langform.Kind, name string, forms []string) {
		for _, form := range forms {
			keys = append(keys, langform.Key{Chip: langform.P2, Kind: kind, Name: name, Form: form})
		}
	}
	for name, b := range builtins {
		if info, ok := InstructionFor(b.Type, b.Value); ok {
			add(langform.Instruction, name, info.forms())
		}
	}
	for _, s := range slices.Concat(sharedForms, spinForms, operatorForms(), variableForms(), literalForms(),
		statementForms(), declarationForms()) {
		add(s.kind, s.name, s.forms)
	}
	slices.SortFunc(keys, langform.Compare)
	return keys
}
