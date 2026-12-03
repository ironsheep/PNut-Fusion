package symbols

import "github.com/ironsheep/PNut-Fusion/internal/p2/spin2"

// Operator is a punctuation symbol of Spin2: an operator, a bracket or a
// separator.
type Operator struct {
	Text string
	Type spin2.ElementType
	// Code is the operator table row of a TypeOp symbol. Other symbols
	// have none, and their Code is unused.
	Code Opcode
}

// The operator symbols by length. MatchOperator tries the longest first.
var (
	operators3 = []Operator{
		{":=:", spin2.TypeSwap, 0},
		{"+//", spin2.TypeOp, OcRemu},
		{"+<=", spin2.TypeOp, OcLteu},
		{"+>=", spin2.TypeOp, OcGteu},
		{"<=>", spin2.TypeOp, OcLtegt},
		{"<>.", spin2.TypeOp, OcFne},
		{"==.", spin2.TypeOp, OcFe},
		{"<=.", spin2.TypeOp, OcFlte},
		{">=.", spin2.TypeOp, OcFgte},
	}
	operators2 = []Operator{
		{":=", spin2.TypeAssign, 0},
		{"@@", spin2.TypeAtat, 0},
		{"^@", spin2.TypeUpat, 0},
		{"..", spin2.TypeDotdot, 0},
		{"~~", spin2.TypeTiltil, 0},
		{"++", spin2.TypeInc, 0},
		{"--", spin2.TypeDec, 0},
		{"??", spin2.TypeRnd, 0},
		{">>", spin2.TypeOp, OcShr},
		{"<<", spin2.TypeOp, OcShl},
		{"+/", spin2.TypeOp, OcDivu},
		{"//", spin2.TypeOp, OcRem},
		{"#>", spin2.TypeOp, OcFge},
		{"<#", spin2.TypeOp, OcFle},
		{"+<", spin2.TypeOp, OcLtu},
		{"<=", spin2.TypeOp, OcLte},
		{"==", spin2.TypeOp, OcE},
		{"<>", spin2.TypeOp, OcNe},
		{">=", spin2.TypeOp, OcGte},
		{"+>", spin2.TypeOp, OcGtu},
		{"!!", spin2.TypeOp, OcLognot},
		{"&&", spin2.TypeOp, OcLogand},
		{"^^", spin2.TypeOp, OcLogxor},
		{"||", spin2.TypeOp, OcLogor},
		{"<.", spin2.TypeOp, OcFlt},
		{">.", spin2.TypeOp, OcFgt},
		{"+.", spin2.TypeOp, OcFadd},
		{"-.", spin2.TypeOp, OcFsub},
		{"*.", spin2.TypeOp, OcFmul},
		{"/.", spin2.TypeOp, OcFdiv},
	}
	operators1 = []Operator{
		{"(", spin2.TypeLeft, 0},
		{")", spin2.TypeRight, 0},
		{"[", spin2.TypeLeftb, 0},
		{"]", spin2.TypeRightb, 0},
		{",", spin2.TypeComma, 0},
		{"=", spin2.TypeEqual, 0},
		{"#", spin2.TypePound, 0},
		{":", spin2.TypeColon, 0},
		{`\`, spin2.TypeBack, 0},
		{".", spin2.TypeDot, 0},
		{"@", spin2.TypeAt, 0},
		{"~", spin2.TypeTil, 0},
		{"`", spin2.TypeTick, 0},
		{"!", spin2.TypeOp, OcBitnot},
		{"&", spin2.TypeOp, OcBitand},
		{"^", spin2.TypeOp, OcBitxor},
		{"|", spin2.TypeOp, OcBitor},
		{"*", spin2.TypeOp, OcMul},
		{"/", spin2.TypeOp, OcDiv},
		{"+", spin2.TypeOp, OcAdd},
		{"-", spin2.TypeOp, OcSub},
		{"<", spin2.TypeOp, OcLt},
		{">", spin2.TypeOp, OcGt},
		{"?", spin2.TypeOp, OcTernary},
	}
)

// MatchOperator returns the operator symbol text starts with. Of the
// symbols that fit, the longest wins, so "+//" is one symbol and "+/x"
// starts with "+/".
func MatchOperator(text string) (Operator, bool) {
	for _, table := range [...][]Operator{operators3, operators2, operators1} {
		n := len(table[0].Text)
		if len(text) < n {
			continue
		}
		for _, op := range table {
			if op.Text == text[:n] {
				return op, true
			}
		}
	}
	return Operator{}, false
}
