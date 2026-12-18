package symbols

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// NameKind is the kind of language element a built-in name or an operator
// symbol of type typ is, and false for a type no built-in has.
func NameKind(typ spin2.ElementType) (langform.Kind, bool) {
	switch typ {
	case spin2.TypeLeft, spin2.TypeRight, spin2.TypeLeftb, spin2.TypeRightb, spin2.TypeComma, spin2.TypeEqual,
		spin2.TypePound, spin2.TypeColon, spin2.TypeDot, spin2.TypeDotdot, spin2.TypeTick:
		return langform.Separator, true
	case spin2.TypeAsmInst:
		return langform.Instruction, true
	case spin2.TypeAsmCond:
		return langform.Condition, true
	case spin2.TypeAsmEffect, spin2.TypeAsmEffect2:
		return langform.Effect, true
	case spin2.TypeAsmDir:
		return langform.Directive, true
	case spin2.TypeRegister:
		return langform.Register, true
	case spin2.TypeHubLong, spin2.TypeVarLong, spin2.TypeSend, spin2.TypeRecv:
		return langform.Variable, true
	case spin2.TypeConInt, spin2.TypeConFloat:
		return langform.Constant, true
	case spin2.TypeDebugCmd:
		return langform.DebugCommand, true
	case spin2.TypeOp, spin2.TypeAssign, spin2.TypeSwap, spin2.TypeInc, spin2.TypeDec, spin2.TypeRnd,
		spin2.TypeTil, spin2.TypeTiltil, spin2.TypeAt, spin2.TypeAtat, spin2.TypeUpat, spin2.TypeBack:
		return langform.Operator, true
	case spin2.TypeIFlex, spin2.TypeILook, spin2.TypeICogspin, spin2.TypeITaskspin,
		spin2.TypeFloat, spin2.TypeRound, spin2.TypeTrunc, spin2.TypeSizeof, spin2.TypeOffsetof,
		spin2.TypeConstr, spin2.TypeConlstr:
		return langform.Method, true
	case spin2.TypeBlock, spin2.TypeStruct, spin2.TypeFile, spin2.TypeSize, spin2.TypeSizeFit, spin2.TypeFvar,
		spin2.TypeField, spin2.TypeReg, spin2.TypeUnder, spin2.TypeDebug, spin2.TypeAsmEnd,
		spin2.TypeIf, spin2.TypeIfnot, spin2.TypeElseif, spin2.TypeElseifnot, spin2.TypeElse,
		spin2.TypeCase, spin2.TypeCaseFast, spin2.TypeOther,
		spin2.TypeRepeat, spin2.TypeWhile, spin2.TypeUntil, spin2.TypeFrom, spin2.TypeTo, spin2.TypeStep, spin2.TypeWith,
		spin2.TypeINextQuit, spin2.TypeIReturn, spin2.TypeIAbort:
		return langform.Keyword, true
	}
	return 0, false
}

// InstructionFor is the instruction table row a built-in name of type typ and
// value v stands for where a PASM2 line has its instruction, if it stands for
// one. Besides the instruction names, some operators (ROR, ENCOD, NOT, ...),
// some built-in methods (COGINIT, WRPIN, ...) and DEBUG do.
func InstructionFor(typ spin2.ElementType, v uint32) (AsmInfo, bool) {
	var (
		ac Asmcode
		ok bool
	)
	switch typ {
	case spin2.TypeAsmInst:
		return UnpackAsm(v), true
	case spin2.TypeOp:
		op := UnpackOp(v)
		if ac, ok = operatorInstructions[op.Op]; !ok && !op.Alias {
			ac, ok = nameOperatorInstructions[op.Op]
		}
	case spin2.TypeIFlex:
		ac, ok = flexInstructions[UnpackFlex(v).ByteCode]
	case spin2.TypeDebug:
		ac, ok = AcDebug, true
	}
	if !ok {
		return AsmInfo{}, false
	}
	return ac.Info(), true
}

// operatorInstructions are the operators of Spin2 that are also PASM2
// instructions, whichever way they are spelt.
var operatorInstructions = map[spin2.Op]Asmcode{
	spin2.OpAbs: AcAbs, spin2.OpEncod: AcEncod, spin2.OpDecod: AcDecod,
	spin2.OpBmask: AcBmask, spin2.OpOnes: AcOnes, spin2.OpQlog: AcQlog,
	spin2.OpQexp: AcQexp, spin2.OpSar: AcSar, spin2.OpRor: AcRor,
	spin2.OpRol: AcRol, spin2.OpRev: AcRev, spin2.OpZerox: AcZerox,
	spin2.OpSignx: AcSignx, spin2.OpSca: AcSca, spin2.OpScas: AcScas,
}

// nameOperatorInstructions are the operators that are instructions only
// when written as names (NOT, AND, XOR, OR), not as symbols (!!, &&, ^^, ||).
var nameOperatorInstructions = map[spin2.Op]Asmcode{
	spin2.OpLognot: AcNot, spin2.OpLogand: AcAnd,
	spin2.OpLogxor: AcXor, spin2.OpLogor: AcOr,
}

// flexInstructions are the built-in methods of Spin2 that are also PASM2
// instructions.
var flexInstructions = map[spin2.ByteCode]Asmcode{
	spin2.BcMovbyts: AcMovbyts, spin2.BcHubset: AcHubset, spin2.BcCoginit: AcCoginit,
	spin2.BcCogstop: AcCogstop, spin2.BcCogid: AcCogid, spin2.BcGetrnd: AcGetrnd,
	spin2.BcGetct: AcGetct, spin2.BcWrpin: AcWrpin, spin2.BcWxpin: AcWxpin,
	spin2.BcWypin: AcWypin, spin2.BcAkpin: AcAkpin, spin2.BcRdpin: AcRdpin,
	spin2.BcRqpin: AcRqpin, spin2.BcLocknew: AcLocknew, spin2.BcLockret: AcLockret,
	spin2.BcLocktry: AcLocktry, spin2.BcLockrel: AcLockrel, spin2.BcCogatn: AcCogatn,
	spin2.BcPollatn: AcPollatn, spin2.BcWaitatn: AcWaitatn, spin2.BcCall: AcCall,
}

// LanguageNames are the names of the language: a key, with no form, for every
// built-in name of every version and every operator symbol, in order. A name
// with two roles, as COGINIT is a method and an instruction, has a key for
// each. A compile that records forms records these same keys for the names its
// code uses.
func LanguageNames() []langform.Key {
	return languageNames(builtins, slices.Concat(operators3, operators2, operators1))
}

func languageNames(names map[string]Builtin, operators []Operator) []langform.Key {
	var keys []langform.Key
	for name, b := range names {
		keys = appendRoles(keys, name, b.Type, b.Value)
	}
	for _, op := range operators {
		keys = appendRoles(keys, op.Text, op.Type, op.Code.Value())
	}
	slices.SortFunc(keys, langform.Compare)
	return keys
}

// appendRoles appends the key of each role of a name, whose type has a kind as
// every built-in's has.
func appendRoles(keys []langform.Key, name string, typ spin2.ElementType, v uint32) []langform.Key {
	kind, _ := NameKind(typ)
	key := langform.Key{Chip: langform.P2, Kind: kind, Name: name}
	keys = append(keys, key)
	if _, ok := InstructionFor(typ, v); ok && kind != langform.Instruction {
		key.Kind = langform.Instruction
		keys = append(keys, key)
	}
	if typ == spin2.TypeIf || typ == spin2.TypeIfnot {
		key.Kind = langform.DebugCommand
		keys = append(keys, key)
	}
	return keys
}

// SameCondition is the other names of the condition with the given name, in
// order: an instruction with any of them is the same instruction. It is nil for
// a name that is no condition.
func SameCondition(name string) []string {
	cond, ok := builtins[name]
	if !ok || cond.Type != spin2.TypeAsmCond {
		return nil
	}
	var same []string
	for other, b := range builtins {
		if other != name && b.Type == cond.Type && b.Value == cond.Value {
			same = append(same, other)
		}
	}
	slices.Sort(same)
	return same
}
