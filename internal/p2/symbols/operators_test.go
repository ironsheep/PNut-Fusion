package symbols

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

func TestMatchOperatorLongestFirst(t *testing.T) {
	tests := []struct {
		text     string
		want     string
		wantType spin2.ElementType
		wantCode Opcode
	}{
		{"+//x", "+//", spin2.TypeOp, OcRemu},
		{"+/x", "+/", spin2.TypeOp, OcDivu},
		{"+x", "+", spin2.TypeOp, OcAdd},
		{"+", "+", spin2.TypeOp, OcAdd},
		{":=:", ":=:", spin2.TypeSwap, 0},
		{":=", ":=", spin2.TypeAssign, 0},
		{":", ":", spin2.TypeColon, 0},
		{"<=>1", "<=>", spin2.TypeOp, OcLtegt},
		{"<=.", "<=.", spin2.TypeOp, OcFlte},
		{"<=1", "<=", spin2.TypeOp, OcLte},
		{"<>.", "<>.", spin2.TypeOp, OcFne},
		{"...", "..", spin2.TypeDotdot, 0},
		{".5", ".", spin2.TypeDot, 0},
		{`\x`, `\`, spin2.TypeBack, 0},
		{"`(", "`", spin2.TypeTick, 0},
		{"!!", "!!", spin2.TypeOp, OcLognot},
		{"?", "?", spin2.TypeOp, OcTernary},
		{"??", "??", spin2.TypeRnd, 0},
	}
	for _, tt := range tests {
		got, ok := MatchOperator(tt.text)
		if !ok {
			t.Errorf("MatchOperator(%q) found nothing", tt.text)
			continue
		}
		if got.Text != tt.want || got.Type != tt.wantType || (got.Type == spin2.TypeOp && got.Code != tt.wantCode) {
			t.Errorf("MatchOperator(%q) = %q %s %d, want %q %s %d",
				tt.text, got.Text, got.Type, got.Code, tt.want, tt.wantType, tt.wantCode)
		}
	}
}

func TestMatchOperatorNone(t *testing.T) {
	for _, text := range []string{"", "{", "}", "'", `"`, "é", ";"} {
		if got, ok := MatchOperator(text); ok {
			t.Errorf("MatchOperator(%q) = %q, want no match", text, got.Text)
		}
	}
}

// TestOperatorTables checks the tables' shape: one length per table, no
// symbol twice, and a row only on the TypeOp symbols.
func TestOperatorTables(t *testing.T) {
	seen := map[string]bool{}
	for n, table := range map[int][]Operator{3: operators3, 2: operators2, 1: operators1} {
		for _, op := range table {
			if len(op.Text) != n {
				t.Errorf("%q is in the length-%d table", op.Text, n)
			}
			if seen[op.Text] {
				t.Errorf("%q appears twice", op.Text)
			}
			seen[op.Text] = true
			if op.Type != spin2.TypeOp && op.Code != 0 {
				t.Errorf("%q is %s but has opcode %d", op.Text, op.Type, op.Code)
			}
		}
	}
	if len(seen) != 9+30+24 {
		t.Errorf("%d operator symbols, the reference has 63", len(seen))
	}
}
