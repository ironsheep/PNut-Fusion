package symbols

import (
	"slices"

	"github.com/ironsheep/PNut-Fusion/internal/langform"
)

// NameKind is the kind of language element the built-in name e is, and false
// for a symbol that is no built-in's. An instruction of both Spin and PASM is
// the method it is in Spin, and AND and OR are the operators.
func NameKind(e Entry) (langform.Kind, bool) {
	switch e.Type {
	case Left, Right, LeftB, RightB, Comma, Equal, Pound, Colon, Dot, DotDot:
		return langform.Separator, true
	case Unary, Binary, Back, At, AtAt, Til, TilTil, Rnd, Inc, Dec, Assign:
		return langform.Operator, true
	case Float, Round, Trunc, ConExp, ConStr, Look, Reboot, CogID, CogNew, CogInit, AlwaysReturns, MayReturn, NoReturn:
		return langform.Method, true
	case Block, Size, Spr, Precompile, Archive, File, If, IfNot, ElseIf, ElseIfNot, Else, Case, Other,
		Repeat, While, Until, From, To, Step, NextQuit, AbortReturn:
		return langform.Keyword, true
	case ClkMode, ClkFreq, ChipVer, LocLong:
		return langform.Variable, true
	case AsmDir:
		if e.Value == DirNop {
			return langform.Instruction, true
		}
		return langform.Directive, true
	case AsmCond:
		return langform.Condition, true
	case AsmInst:
		return langform.Instruction, true
	case AsmEffect:
		return langform.Effect, true
	case Reg:
		return langform.Register, true
	case Con, ConFloat:
		return langform.Constant, true
	}
	return 0, false
}

// LanguageNames are the names of the language: a key, with no form, for every
// built-in name, in order. A name with two roles, as WAITCNT is a method and an
// instruction, has a key for each. A compile that records forms records these
// same keys for the names its code uses.
func LanguageNames() []langform.Key { return languageNames(builtins[:]) }

func languageNames(names []Entry) []langform.Key {
	var keys []langform.Key
	for _, e := range names {
		kind, ok := NameKind(e)
		if !ok {
			continue
		}
		key := langform.Key{Chip: langform.P1, Kind: kind, Name: e.Name}
		keys = append(keys, key)
		if e.HasAsm() {
			key.Kind = langform.Instruction
			keys = append(keys, key)
		}
	}
	slices.SortFunc(keys, langform.Compare)
	return keys
}

// SameCondition is the other names of the condition with the given name, in
// order: an instruction with any of them is the same instruction. It is nil for
// a name that is no condition.
func SameCondition(name string) []string {
	cond, ok := Builtin(name)
	if !ok || cond.Type != AsmCond {
		return nil
	}
	var same []string
	for _, e := range builtins {
		if e.Name != cond.Name && e.Type == AsmCond && e.Value == cond.Value {
			same = append(same, e.Name)
		}
	}
	slices.Sort(same)
	return same
}
