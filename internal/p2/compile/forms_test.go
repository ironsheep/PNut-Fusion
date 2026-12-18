package compile

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
	"github.com/ironsheep/PNut-Fusion/internal/langform"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
	"github.com/ironsheep/PNut-Fusion/internal/p2/symbols"
)

// Setting the write offset drops the forms at it, also when it does not move: a
// folded constant that wrote no byte is there, and is read again. A form whose
// bytes are all before the offset stays.
func TestSetOffsetDropsTheFormsThere(t *testing.T) {
	key := func(name string) langform.Key {
		return langform.Key{Chip: langform.P2, Kind: langform.Operator, Name: name}
	}
	m := objImage{forms: &langform.Record{}}
	m.put(1)
	m.emitted(key("written"))
	m.forms.Place(key("folded"), m.offset())
	m.setOffset(m.offset())
	if got, want := m.forms.Keys(), []langform.Key{key("written")}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// formLines are keys as their lines of text, without the chip.
func formLines(keys []langform.Key) []string {
	var lines []string
	for _, k := range keys {
		lines = append(lines, strings.TrimPrefix(k.String(), "p2 "))
	}
	return lines
}

// compileForms compiles src and returns the forms it emitted, without the uses
// of a name alone, and those of kinds only when any is given.
func compileForms(t *testing.T, src string, kinds ...langform.Kind) []string {
	t.Helper()
	s := NewSession()
	s.Configure(Options{Forms: true})
	res, err := s.Compile(lexV(t, spin2.MaxVersion, src))
	if err != nil {
		t.Fatalf("%v\n%s", err, src)
	}
	return formLines(slices.DeleteFunc(res.Forms, func(k langform.Key) bool {
		return k.Form == "" || len(kinds) > 0 && !slices.Contains(kinds, k.Kind)
	}))
}

// The steps of a pointer's ++ and -- are three forms, the last two of which are
// written over the assignment of the first; and a member of a structure at a
// constant offset is compiled as the structure first, and then again as the
// plain variable it is. Each is recorded as what it ends as.
func TestFormsWrittenOverInPart(t *testing.T) {
	const structs = "CON\n  STRUCT pt(x, y, a[4])\n  STRUCT large(a[20])\nVAR\n  pt p\n"
	step := func(form string) []string {
		return []string{"variable [pointer] " + symbols.Modified, "variable [pointer] " + form}
	}
	for _, tc := range []struct {
		name, src string
		holder    string // the forms looked at are of this variable
		want      []string
	}{
		{"step 1", "PUB main(^byte q) | x\n  x := q[++]\n", "[pointer]", step(symbols.StepOne)},
		{"step 2", "PUB main(^word q) | x\n  x := q[--]\n", "[pointer]", step(symbols.StepShort)},
		{"step 24", "PUB main(^pt q) | x\n  x := q[++].x\n", "[pointer]", step(symbols.StepShort)},
		{"step 80", "PUB main(^large q) | x\n  x := [++]q.a[1]\n", "[pointer]", step(symbols.StepLong)},
		{"no step", "PUB main(^large q) | x\n  x := q.a[1]\n", "[pointer]", []string{"variable [pointer] " + symbols.Read}},
		{"a member of a structure", "PUB main() | x\n  x := p.y\n", "VAR", []string{"variable VAR first 16 longs, read"}},
		{"a member's own index", "PUB main() | x\n  x := p.a[x]\n", "VAR", []string{"variable VAR offset and index, read"}},
		{"a structure", "PUB main() | x\n  p~\n", "VAR", []string{"variable VAR structure, address"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, line := range compileForms(t, structs+tc.src, langform.Variable) {
				if strings.HasPrefix(line, "variable "+tc.holder+" ") {
					got = append(got, line)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// A block replayed from a kept compile has the forms it had, so the same
// program gives the same forms with every replay checked by a real compile.
func TestFormsOfReplayedBlocks(t *testing.T) {
	long := strings.Repeat("\n    x := $1234_5678", 30)
	for _, tc := range []struct {
		src  string
		want []string // some of the forms
	}{
		{nestedBlocks, []string{"keyword REPEAT endless", "keyword IF alone", "operator ++ after, statement"}},
		{"PUB main(i, j) | x, y\n  repeat 3\n    if i\n      repeat 0\n        x++\n      debug(udec(x), y)\n" +
			"      case j\n        1: next\n        2..3: quit\n        other: repeat y from 1 to 2\n          x += y" + long, []string{
			"keyword REPEAT constant count", "keyword REPEAT constant count of 0", "keyword REPEAT variable FROM TO",
			"keyword DEBUG UDEC and its like", "keyword DEBUG value with no command",
			"keyword CASE value", "keyword CASE range", "keyword CASE with OTHER",
			"keyword NEXT leaving CASE", "keyword NEXT leaving IF", "keyword QUIT of REPEAT with a count",
			"literal branch-distance 2 bytes",
		}},
	} {
		forms := func(verify *ReplayCheck) []string {
			s, toks := debugSession(t, tc.src)
			opts := s.opts
			opts.Forms, opts.VerifyReplays = true, verify
			s.Configure(opts)
			res, err := s.Compile(toks)
			if err != nil {
				t.Fatal(err)
			}
			return formLines(res.Forms)
		}
		check := &ReplayCheck{}
		got, compiled := forms(nil), forms(check)
		if check.Checked() == 0 {
			t.Error("no block was replayed")
		}
		if !slices.Equal(got, compiled) {
			t.Errorf("replayed: %q\ncompiled: %q", got, compiled)
		}
		for _, want := range tc.want {
			if !slices.Contains(got, want) {
				t.Errorf("no %q in %q", want, got)
			}
		}
	}
}

// A statement passed over after an error leaves no form: the program has those
// of the program with the statement blank. The compile returns none, as it
// makes no program.
func TestFormsOfAFailedCompile(t *testing.T) {
	const src = "PUB main(y) | x\n  x := 1+2\n  repeat y\n    x := (4-3) + y * nosuch\n"
	for _, debug := range []string{"", "  debug(udec(5 & 3), udec(nosuch))\n"} {
		s, toks := debugSession(t, src+debug)
		s.opts.Forms = true
		s.errs = errlist.New(&errlist.Policy{})
		b, _, err := s.compileTree(toks)
		if !errors.Is(err, errlist.ErrRecorded) || b == nil {
			t.Fatalf("compileTree: %v, %v; want the object and ErrRecorded", b, err)
		}
		operators := slices.DeleteFunc(b.forms, func(k langform.Key) bool { return k.Kind != langform.Operator })
		if got, want := formLines(operators), []string{"operator +", "operator + folded integer", "operator :=", "operator := statement"}; !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", debug, got, want)
		}
	}

	s := NewSession()
	s.Configure(Options{Forms: true, Errors: &errlist.Policy{}})
	if res, err := s.Compile(lexV(t, spin2.MaxVersion, src)); err == nil || res != nil {
		t.Errorf("Compile: %v, %v; want no result and an error", res, err)
	}
}

// A DEBUG statement its mask leaves out compiles to nothing, the bit that says
// so included.
func TestFormsOfAMaskedDebug(t *testing.T) {
	for _, tc := range []struct {
		mask string
		want []string
	}{
		{"%10", []string{"operator +", "operator + folded integer", "constant CLKMODE_ no clock set, DEBUG", "constant DEBUG_MASK set",
			"keyword CON", "keyword DEBUG", "keyword DEBUG [bit]", "keyword DEBUG alone", "keyword PUB",
			"separator (", "separator )", "separator [", "separator ]", "literal decimal plain"}},
		{"%01", []string{"constant CLKMODE_ no clock set, DEBUG", "constant DEBUG_MASK set",
			"keyword CON", "keyword PUB", "separator (", "separator )"}},
	} {
		s, toks := debugSession(t, "CON\n  DEBUG_MASK = "+tc.mask+"\nPUB main()\n  debug[0+1]\n")
		s.opts.Forms = true
		res, err := s.Compile(toks)
		if err != nil {
			t.Fatal(err)
		}
		if got := formLines(res.Forms); !slices.Equal(got, tc.want) {
			t.Errorf("mask %s: got %q, want %q", tc.mask, got, tc.want)
		}
	}
}

// A compile not asked for its forms has none.
func TestFormsNotAskedFor(t *testing.T) {
	res, err := NewSession().Compile(lexV(t, spin2.MaxVersion, "PUB main() | x\n  x := 1+2\n"))
	if err != nil || res.Forms != nil {
		t.Errorf("forms %v, %v; want none", res.Forms, err)
	}
}

// A form is recorded when the image holds it: not one of an expression that was
// only tried as a constant, nor one a later pass wrote over, nor one whose
// bytes were taken back; and one that wrote no byte of its own is recorded when
// what it folded to was used.
func TestFormsEmitted(t *testing.T) {
	const add, sub, mul, choose = "operator + folded integer", "operator - folded integer", "operator * folded integer", "operator ? folded"
	mov := []string{"instruction MOV effect none", "instruction MOV D register", "instruction MOV S #"}
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"an expression that is not constant", "PUB main(y) | x\n  x := (1+2)*y\n", nil},
		{"a constant expression", "PUB main(y) | x\n  x := (1+2)*3\n", []string{add, mul}},
		{"an index that adds to an address", "PUB main(y) | x\n  x := byte[@x][1+2]\n", []string{add}},
		{"an index of a local", "PUB main(y) | x[8]\n  x[1+2] := y\n", []string{add}},
		{"the value ? : chose", "PUB main(y) | x\n  x := 1 ? 2+3 : 5-4\n", []string{add, choose}},
		{"the other value ? : chose", "PUB main(y) | x\n  x := 0 ? 2+3 : 5-4\n", []string{sub, choose}},
		{"blocks compiled in several passes", "PUB main(y) | x\n  repeat y\n    x := 5-1\n    if x\n      x := 1+1\n", []string{add, sub}},
		{"a CASE range, read out of sequence", "PUB main(y) | x\n  case y\n    1+2..5: x := 1\n    other: x := 2\n", []string{add}},
		{"a CON value", "CON\n  A = B + 1\n  B = 4\nPUB main()\n", []string{add}},
		{"a CON value of a PASM-only object", "CON\n  A = 1+2\nDAT\n  long A\n", []string{add}},
		{"a CON float", "CON\n  A = 1.5 - 1.0\nPUB main()\n", []string{"operator - folded float"}},
		{"a VAR count", "VAR long a[2+3]\nPUB main()\n", []string{add}},
		{"a local's count", "PUB main() | a[2+3]\n", []string{add}},
		{"a DAT name defined after its use", "DAT\n  org\n  mov 0,#A+1\nCON\n  A = 2\n", append([]string{add}, mov...)},
		{"DITTO 0", "DAT\n  org\n  ditto 0\n  mov 0,#1+2\n  ditto end\n", nil},
		{"DITTO 2", "DAT\n  org\n  ditto 2\n  mov 0,#1+2\n  ditto end\n", append([]string{add}, mov...)},
		{"three instructions", "DAT\n  org\n  add 1,##2 wc\n  if_z mov 0,#1\n  djnz 3,#$\n", slices.Concat(mov, []string{
			"instruction ADD effect WC", "instruction ADD D register", "instruction ADD S ##",
			"instruction DJNZ D register", "instruction DJNZ S # relative",
		})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Of the operators, only what is folded is looked at.
			got := slices.DeleteFunc(compileForms(t, tc.src, langform.Operator, langform.Instruction), func(line string) bool {
				return strings.HasPrefix(line, "operator ") && !strings.Contains(line, " folded")
			})
			slices.Sort(got)
			want := slices.Sorted(slices.Values(tc.want))
			if !slices.Equal(got, want) {
				t.Errorf("got %q\nwant %q", got, want)
			}
		})
	}
}
