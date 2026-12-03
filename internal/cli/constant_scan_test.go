package cli_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Compile-time integer comparisons and float-literal scanning, through the
// command.
//
// Integer comparisons: PNut folds <, <=, ==, <>, >=, >, <=> with @@cmp ->
// @@cmp1 ('cmp eax,ecx' then jl / jg, a signed compare) and @@logic (true is
// $FFFFFFFF); #> and <# use 'cmp eax,ecx' with jge / jle (signed); +<, +<=,
// +> and +>= use @@cmpu (jb / ja, unsigned). No golden file folds a signed
// comparison, so the values below are read from PNut v52a's p2com.asm.
//
// Float literals: PNut's scanner makes a decimal constant a float when its
// digits are followed by '.' and a digit, or by 'E' or 'e'; get_float then
// scans it, and a failure is "Floating-point constant must be within +/-
// 3.4e+38". '1.' stays the integer 1 followed by '.', which a CON assignment
// refuses as `Expected "," or end of line`; '.5' is no constant, and the
// expression's term is refused.

// conResult is what compiling one CON block gave: the listing's constants,
// NAME to "TYPE VALUE", or the compile's error.
type conResult struct {
	symbols map[string]string
	err     string
}

var (
	reErrorText    = regexp.MustCompile(`:error:(.*)`)
	reListedSymbol = regexp.MustCompile(`TYPE:\s+(\S+)\s+VALUE:\s+([0-9A-F]{8})\s+NAME:\s+(\w+)`)
)

// compileConLines compiles a CON block of lines, and a method, with -l.
func compileConLines(t *testing.T, name string, lines []string) conResult {
	t.Helper()
	src := "CON\n  " + strings.Join(lines, "\n  ") + "\n\nPUB go()\n"
	dir := testkit.Dir(t, testkit.Files{name + ".spin2": src})
	r := testkit.Run(dir, "-l", name+".spin2")
	if r.Code != 0 {
		out := r.Stdout + r.Stderr
		if m := reErrorText.FindStringSubmatch(out); m != nil {
			return conResult{err: strings.TrimSpace(m[1])}
		}
		return conResult{err: out}
	}
	lst, err := os.ReadFile(filepath.Join(dir, name+".lst"))
	if err != nil {
		t.Fatal(err)
	}
	res := conResult{symbols: map[string]string{}}
	for _, m := range reListedSymbol.FindAllStringSubmatch(string(lst), -1) {
		res.symbols[m[3]] = m[1] + " " + m[2]
	}
	return res
}

const (
	conTrue  = "CON_INT FFFFFFFF"
	conFalse = "CON_INT 00000000"
)

var comparisons = []struct{ name, expression, want string }{
	// > (@@gt -> @@cmp1, signed)
	{"GT_M1_0", "-1 > 0", conFalse},
	{"GT_0_M1", "0 > -1", conTrue},
	{"GT_MIN_MAX", "$8000_0000 > $7FFF_FFFF", conFalse},
	{"GT_MAX_MIN", "$7FFF_FFFF > $8000_0000", conTrue},
	// >= (@@gte -> @@cmp1, signed)
	{"GTE_M1_0", "-1 >= 0", conFalse},
	{"GTE_0_M1", "0 >= -1", conTrue},
	{"GTE_MIN_MAX", "$8000_0000 >= $7FFF_FFFF", conFalse},
	{"GTE_MAX_MIN", "$7FFF_FFFF >= $8000_0000", conTrue},
	{"GTE_EQ", "-5 >= -5", conTrue},
	// < (@@lt -> @@cmp1, signed)
	{"LT_M1_0", "-1 < 0", conTrue},
	{"LT_0_M1", "0 < -1", conFalse},
	{"LT_MIN_MAX", "$8000_0000 < $7FFF_FFFF", conTrue},
	// <= (@@lte -> @@cmp1, signed)
	{"LTE_M1_0", "-1 <= 0", conTrue},
	{"LTE_0_M1", "0 <= -1", conFalse},
	{"LTE_MAX_MIN", "$7FFF_FFFF <= $8000_0000", conFalse},
	// == and <> (@@e and @@ne -> @@cmp1)
	{"E_M1_FFFFFFFF", "-1 == $FFFF_FFFF", conTrue},
	{"E_MIN_MAX", "$8000_0000 == $7FFF_FFFF", conFalse},
	{"NE_M1_0", "-1 <> 0", conTrue},
	{"NE_M1_FFFFFFFF", "-1 <> $FFFF_FFFF", conFalse},
	// <=> (@@ltegt: @@cmp, then greater gives 1)
	{"LTEGT_M1_0", "-1 <=> 0", conTrue},
	{"LTEGT_0_M1", "0 <=> -1", "CON_INT 00000001"},
	{"LTEGT_MIN_MAX", "$8000_0000 <=> $7FFF_FFFF", conTrue},
	{"LTEGT_EQ", "-3 <=> -3", conFalse},
	// #> and <# (@@fge and @@fle on integers: jge / jle, signed)
	{"FGE_M1_0", "-1 #> 0", "CON_INT 00000000"},
	{"FGE_MIN_MAX", "$8000_0000 #> $7FFF_FFFF", "CON_INT 7FFFFFFF"},
	{"FLE_M1_0", "-1 <# 0", "CON_INT FFFFFFFF"},
	{"FLE_MIN_MAX", "$8000_0000 <# $7FFF_FFFF", "CON_INT 80000000"},
	// the unsigned forms (@@cmpu: jb / ja), for contrast
	{"GTU_M1_0", "-1 +> 0", conTrue},
	{"GTEU_M1_0", "-1 +>= 0", conTrue},
	{"LTU_M1_0", "-1 +< 0", conFalse},
	{"LTEU_M1_0", "-1 +<= 0", conFalse},
}

// Integer comparisons fold as PNut folds them: signed by @@cmp1, unsigned
// by @@cmpu.
func TestConstantComparisons(t *testing.T) {
	lines := make([]string, len(comparisons))
	for i, c := range comparisons {
		lines[i] = c.name + " = " + c.expression
	}
	res := compileConLines(t, "compare", lines)
	t.Run("fixture compiles", func(t *testing.T) {
		if res.err != "" {
			t.Fatalf("error %q", res.err)
		}
	})
	for _, c := range comparisons {
		t.Run(c.expression, func(t *testing.T) {
			if got := res.symbols[c.name]; got != c.want {
				t.Errorf("%s = %q, want %q", c.name, got, c.want)
			}
		})
	}
}

const floatRange = "error Floating-point constant must be within +/- 3.4e+38"

var literalForms = []struct{ form, want string }{
	{"1e5", "CON_FLOAT 47C35000"},     // 'E' after digits: a float without a '.'
	{"1.5E5", "CON_FLOAT 48127C00"},   // upper-case 'E'
	{"1.5e+5", "CON_FLOAT 48127C00"},  // a signed exponent
	{"1e-6", "CON_FLOAT 358637BD"},    // contest2.lst.GOLD MICRO
	{"1_0e6", "CON_FLOAT 4B189680"},   // contest2.lst.GOLD MARKED
	{"1_000.0", "CON_FLOAT 447A0000"}, // underscores in the digits
	{"1.5_", "CON_FLOAT 3FC00000"},    // a trailing '_' is part of the constant
	{"1.5e5_", "CON_FLOAT 48127C00"},  // a trailing '_' after the exponent's digits
	{"1.5e", floatRange},              // get_float: no exponent digit
	{"1e", floatRange},
	{"1.5e+", floatRange},
	{"1.5e-", floatRange},
	{"1e+_5", floatRange}, // the exponent's first character must be a digit
	{"1ex", floatRange},   // 'E' always commits to a float
	{"1e39", floatRange},  // a base-10 exponent over 38
	// the integer 1, then '.'
	{"1.", `error Expected "," or end of line`},
	// '.' not followed by a digit
	{"1._5", `error Expected "," or end of line`},
	// get_float stops at the second '.'
	{"1.5.3", `error Expected "," or end of line`},
	// no constant
	{".5", `error Expected a constant, unary operator, or "("`},
}

// Float literals scan as PNut scans them.
func TestFloatLiteralForms(t *testing.T) {
	for i, c := range literalForms {
		t.Run("X = "+c.form, func(t *testing.T) {
			res := compileConLines(t, "form_"+string(rune('a'+i)), []string{"X = " + c.form})
			got := "error " + res.err
			if res.err == "" {
				got = res.symbols["X"]
				if got == "" {
					got = "<no X>"
				}
			}
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}
