package compile_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// wantFailure requires the compile of the tree, whose top is top.spin2, to
// end with the error text at the line of the file.
func wantFailure(t *testing.T, fs files, text errtext.Error, file string, line int) {
	t.Helper()
	b := compileTree(t, fs, "top.spin2")
	if b.err == nil {
		t.Fatalf("compiled; want %q", text)
	}
	gotFile, gotLine := b.where()
	if b.err.Error() != string(text) || gotFile != file || gotLine != line {
		t.Errorf("error %q at %s:%d, want %q at %s:%d", b.err, gotFile, gotLine, text, file, line)
	}
}

// requireSameObject requires two trees to compile to the same object file.
func requireSameObject(t *testing.T, what string, a, b files, top string) {
	t.Helper()
	got, want := mustCompile(t, a, top).Object(), mustCompile(t, b, top).Object()
	if !bytes.Equal(got, want) {
		t.Errorf("%s: the object files differ", what)
	}
}

// A child's ORGH limit does not reach its parent's check of its
// variables. Earlier PNut-TS releases refused the parent with m601; PNut-TS
// 1.55.13 compiles it.
func TestChildOrghLimitDoesNotLimitItsParentsVariables(t *testing.T) {
	mustCompile(t, files{
		"top.spin2": "OBJ\n  c : \"c\"\nVAR\n  long arr[600]\nPUB main()\n  c.go()\n",
		"c.spin2":   "PUB go()\nDAT\n  orgh $400,$800\n  long 0\n",
	}, "top.spin2")
}

// A child's ORGH limit does not shrink the variable space of its parent
// either: variables that end one long below the $100000 limit pass the m601
// check, and the later check of the whole program is what refuses them.
//
// Measured on pnut-ts 1.55.13: "top.spin2:7:error:Program requirement exceeds
// 512KB hub RAM by 531632 bytes", with no m601.
func TestVariablesBelowTheLimitPastAChildOrghLimitAreRefusedByTheHubCheck(t *testing.T) {
	b := compileTree(t, files{
		"top.spin2": "OBJ\n  c : \"c\"\nVAR\n  long b[$3FFFE]\nPUB main()\n  c.go()\n",
		"c.spin2":   "PUB go()\nDAT\n  orgh $400,$404\n  long 0\n",
	}, "top.spin2")
	if _, ok := errors.AsType[*compile.Error](b.err); !ok || b.err.Error() != "Program requirement exceeds 512KB hub RAM by 531632 bytes" {
		t.Errorf("error %v, want the hub RAM check's error of 531632 bytes", b.err)
	}
	if file, line := b.where(); file != "top.spin2" || line != 7 {
		t.Errorf("error at %s:%d, want top.spin2:7", file, line)
	}
}

// #symbol takes a DAT label as a register when the label is in the cog's
// register range, up to register $3FF.
//
// Measured on pnut-ts 1.55.13: a label at ORG $3FF compiles.
func TestHashSymbolOfTheLastCogRegisterCompiles(t *testing.T) {
	mustCompile(t, files{
		"top.spin2": "PUB main() | x\n  x := #topsym\nDAT\n  org $3FF\ntopsym long 0\n",
	}, "top.spin2")
}

// An object has at most 1024 child instances. pnut-ts 1.55.13 takes the
// 1024th and rejects the 1025th.
func TestInstanceLimit(t *testing.T) {
	declare := func(last int) files {
		return files{
			"top.spin2": "OBJ\n  a[255] : \"x\"\n  b[255] : \"x\"\n  c[255] : \"x\"\n  d[255] : \"x\"\n" +
				fmt.Sprintf("  e[%d] : \"x\"\nPUB main()\n  return\n", last),
			"x.spin2": "PUB go()\n  return\n",
		}
	}
	mustCompile(t, declare(4), "top.spin2") // the 1,024th instance
	wantFailure(t, declare(5), errtext.ObjectInstancesLimit, "top.spin2", 6)
}

// An object's id is unsigned, so a member of any of the 255 OBJ files can
// be referenced. Earlier PNut-TS releases could not reference the 129th and
// later; PNut-TS 1.55.13 references them all.
func TestMembersOfTheLastObjectFilesCanBeReferenced(t *testing.T) {
	const child = "CON\n  V = 7\nPUB p() : r\n  r := 1\n"
	top := func(body string) files {
		return files{
			"top.spin2": "OBJ\n" + numbered("  o%d : \"c\"\n", 1, 255) + "PUB main() | x\n" + body,
			"c.spin2":   child,
		}
	}
	mustCompile(t, top("  x := o129.p()\n  x := o254.p()\n  x := o255.p()\n  o128.p()\n"), "top.spin2")
	requireSameObject(t, "o129.V is 7", top("  x := o129.V\n"), top("  x := 7\n"), "top.spin2")
	requireSameObject(t, "o255.V is 7", top("  x := o255.V\n"), top("  x := 7\n"), "top.spin2")
	// The 256th OBJ line is one file too many.
	fs := top("  return\n")
	fs["top.spin2"] = strings.Replace(fs["top.spin2"], "PUB main", "  o256 : \"c\"\nPUB main", 1)
	wantFailure(t, fs, errtext.ObjectFilesLimit, "top.spin2", 257)
}

// The id of a child object is part of the name of its members, and is
// not folded with the name: o96.K is not o64.K. Earlier PNut-TS releases gave
// both the constant 64; PNut-TS 1.55.13 gives 96 and 64.
func TestMembersOfDistinctObjectsAreDistinct(t *testing.T) {
	fs := func(body string) files {
		out := files{"top.spin2": "OBJ\n" + numbered("  o%d : \"c%[1]d\"\n", 0, 100) + "PUB main() | x\n" + body}
		for i := range 100 {
			out[fmt.Sprintf("c%d.spin2", i)] = fmt.Sprintf("CON\n  K = %d\nPUB p()\n  return\n", i)
		}
		return out
	}
	requireSameObject(t, "o96.K is 96", fs("  x := o96.K\n"), fs("  x := 96\n"), "top.spin2")
	requireSameObject(t, "o64.K is 64", fs("  x := o64.K\n"), fs("  x := 64\n"), "top.spin2")
	got96, got64 := mustCompile(t, fs("  x := o96.K\n"), "top.spin2").Object(), mustCompile(t, fs("  x := o64.K\n"), "top.spin2").Object()
	if bytes.Equal(got96, got64) {
		t.Errorf("o96.K and o64.K compile to the same object file")
	}
}

// Aliases: PNut keeps a member of child n under its name followed by the
// character n+1, in the one table every name is in, and compares byte for
// byte. So o64.GO000, whose key is GO000A, is the user's GO000a when that was
// entered first, and no member; and o86.PIN, whose key is PINW, is the
// built-in PINW. Each is "Expected an object constant, structure, or method"
// (measured on pnut-ts 1.55.13). The same members, with no name that spells
// their keys, are found.
func TestMemberKeyThatSpellsAnotherNameFindsThatName(t *testing.T) {
	children := func(count int, member string) files {
		out := files{}
		for i := range count {
			out[fmt.Sprintf("c%d.spin2", i)] = fmt.Sprintf("CON\n  K = %d\n  %s = %d\nPUB p()\n  return\n", i, member, i)
		}
		return out
	}
	top := func(count int, con string) files {
		out := children(count, "GO000")
		out["top.spin2"] = "OBJ\n" + numbered("  o%d : \"c%[1]d\"\n", 0, count) + "CON\n" + con + "PUB main()\n  return\n"
		return out
	}
	// The user's GO000a is entered before the members of the children.
	const alias = "  GO000a = 7\n  U1 = GO000a\n  R64 = o64.K\n"
	mustCompile(t, top(65, alias), "top.spin2")
	mustCompile(t, top(65, "  R2 = o64.GO000\n"), "top.spin2")
	wantFailure(t, top(65, alias+"  R2 = o64.GO000\n"), errtext.ExpectedObjectMember, "top.spin2", 1+65+1+4)

	builtin := func(count int, con string) files {
		out := children(count, "PIN")
		out["top.spin2"] = "OBJ\n" + numbered("  o%d : \"c%[1]d\"\n", 0, count) + "CON\n" + con + "PUB main()\n  return\n"
		return out
	}
	mustCompile(t, builtin(87, "  R85 = o85.PIN\n"), "top.spin2")
	wantFailure(t, builtin(87, "  R86 = o86.PIN\n"), errtext.ExpectedObjectMember, "top.spin2", 1+87+1+1)
}

// A structure's id is unsigned in the value that packs it with an
// offset, so structures 2047, 2048 and 4095 can be used. An object's own
// definitions reach only some 2300 before its interface is full, so the ids
// above are the ones its children's structures take: two children of 2048
// give the parent ids 0 to 4095. Earlier PNut-TS releases could not use 2048
// and above; pnut-ts 1.55.13 compiles this program to the same bytes.
func TestStructuresAboveTwoThousandAreUsable(t *testing.T) {
	child := func(prefix string) string {
		return "{Spin2_v53}\nCON\n" + numbered("  STRUCT "+prefix+"%d(LONG a, LONG b)\n", 0, 2048) + "PUB go()\n  return\n"
	}
	mustCompile(t, files{
		"top.spin2": "{Spin2_v53}\nOBJ\n  x : \"cx\"\n  y : \"cy\"\nVAR\n  x.a2047 g1\n  y.b0 g2\n  y.b2047 g3\n" +
			"PUB main()\n  g1.b := 5\n  g2.b := 5\n  g3.b := 5\n",
		"cx.spin2": child("a"),
		"cy.spin2": child("b"),
	}, "top.spin2")
}

// The parent takes the structures of its children as its own, so two children
// of 2047 and the parent's two reach 4096, and the next structure is one too
// many, reported at its own line.
//
// Measured on pnut-ts 1.55.13: "over.spin2:8:error:Limit of 4096 data structure
// definitions exceeded (m622)", line 8 being the third structure of the
// parent.
func TestThe4097thStructureIsOverTheLimit(t *testing.T) {
	child := func(prefix string) string {
		return "{Spin2_v55}\nCON\n" + numbered("  STRUCT "+prefix+"%04d(BYTE z)\n", 0, 2047) + "PUB go()\n  return\n"
	}
	wantFailure(t, files{
		"top.spin2": "{Spin2_v55}\nOBJ\n  ca : \"ca\"\n  cb : \"cb\"\nCON\n" +
			"  STRUCT s(LONG a, LONG b)\n  STRUCT t(LONG a, WORD b, BYTE c)\n  STRUCT x0(LONG a)\n" +
			"VAR\n  s gv\nPUB main()\n  gv.b := 5\n",
		"ca.spin2": child("fa"),
		"cb.spin2": child("fb"),
	}, errtext.StructLimit, "top.spin2", 8)
}

// A child's structure is a structure of its parent's: it has a size, members
// at their offsets, and can type a variable. Measured on pnut-ts 1.55.13,
// this parent compiles to the same bytes with SIZEOF(c.pt) as with 9, the
// structure's size, written for SIZEOF.
func TestChildStructureUsedByItsParent(t *testing.T) {
	child := "{Spin2_v53}\nCON\n  STRUCT pt(LONG x, WORD y, BYTE z[3])\nPUB go()\n  return\n"
	top := func(body string) files {
		return files{
			"top.spin2":   "{Spin2_v53}\nOBJ\n  c : \"child\"\nVAR\n  c.pt p\nPUB main() | n\n" + body,
			"child.spin2": child,
		}
	}
	body := "  p.y := 3\n  p.z[2] := 4\n"
	requireSameObject(t, "SIZEOF", top("  n := SIZEOF(c.pt)\n"+body), top("  n := 9\n"+body), "top.spin2")
}

// An object file is the file that is found for its name, not an
// included file of the same name in another folder. pnut-ts 1.55.13 takes
// the object c.spin2, not the included a/c.spin2.
func TestObjectIsNotAnIncludedFileOfTheSameName(t *testing.T) {
	fs := func(use string) files {
		return files{
			"z.spin2":   "#include \"a/c.spin2\"\nOBJ\n  o : \"c\"\nPUB main() | v\n  v := " + use + "\n",
			"c.spin2":   "CON\n  K = 5\nPUB p()\n  return\n",
			"a/c.spin2": "PUB incfn()\n  return\n",
		}
	}
	requireSameObject(t, "o.K is 5", fs("o.K"), fs("5"), "z.spin2")
}

// Texts of OBJ lines, each measured on pnut-ts 1.55.13 with the same source.
func TestObjectLineErrors(t *testing.T) {
	x := "PUB go()\n  return\n"
	for _, tc := range []struct {
		name string
		top  string
		text errtext.Error
		line int
	}{
		{"count 0", "OBJ\n  a[0] : \"x\"\nPUB main()\n  return\n", errtext.ObjectCountRange, 2},
		{"count 256", "OBJ\n  a[256] : \"x\"\nPUB main()\n  return\n", errtext.ObjectCountRange, 2},
		{"no name", "OBJ\n  5\nPUB main()\n  return\n", errtext.ExpectedUniqueObjectName, 2},
		{"missing file", "OBJ\n  a : \"missing\"\nPUB main()\n  return\n", errtext.CannotFind("missing.spin2"), 2},
		{"17 overrides", "OBJ\n  a : \"x\" | " + strings.TrimSuffix(numbered("P%[1]d=%[1]d, ", 1, 17), ", ") + "\nPUB main()\n  return\n", errtext.ObjectParamsLimit, 2},
		{"no such member", "OBJ\n  c : \"x\"\nPUB main() | v\n  v := c.nothing\n", errtext.ExpectedObjectMember, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantFailure(t, files{"top.spin2": tc.top, "x.spin2": x}, tc.text, "top.spin2", tc.line)
		})
	}
}

// m603: the variables of an object and of its child instances must fit the
// variable space. The error is at the end of the parent's file.
func TestChildVariablesOverflowTheParents(t *testing.T) {
	wantFailure(t, files{
		"top.spin2": "OBJ\n  a[2] : \"c\"\nPUB main()\n  return\n",
		"c.spin2":   "VAR\n  byte b[$F0000]\nPUB go()\n  return\n",
	}, errtext.ObjectVarSpace, "top.spin2", 5)
}

// m490: a parent takes a copy of each of its declared children, even those
// that are the same file, and the copies must fit the 24 MB buffer they are
// kept in. The error is at the end of the parent's file. Measured on pnut-ts
// 1.55.13 with this tree: "top.spin2:31:error:Child Object exceeds 24576KB
// (m490)".
func TestParentCopiesOfItsChildrenOverflow(t *testing.T) {
	big := "DAT\n  byte 6\n  byte 0[$F0000]\nPUB go()\n  return\n"
	top := func(copies int) files {
		return files{
			"top.spin2": "OBJ\n" + numbered("  o%d : \"big\"\n", 0, copies) + "PUB main()\n  return\n",
			"big.spin2": big,
		}
	}
	wantFailure(t, top(27), errtext.ChildObjectsTooLarge, "top.spin2", 31)
	// 25 copies are accepted by the linker, and the program then fails the
	// check of the 512 KB of hub RAM, which pnut-ts 1.55.13 fails the same way.
	b := compileTree(t, top(25), "top.spin2")
	if _, ok := errors.AsType[*compile.Error](b.err); !ok || !strings.Contains(b.err.Error(), "exceeds 512KB hub RAM") {
		t.Errorf("25 copies: %v, want the hub RAM check's error", b.err)
	}
}

// A PASM file is not an object, and an error in a child is reported in the
// child's file.
func TestChildFileErrors(t *testing.T) {
	wantFailure(t, files{
		"top.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
		"c.spin2":   "DAT\n  org\n  nop\n",
	}, errtext.PasmObject("c.spin2"), "c.spin2", 4)
	wantFailure(t, files{
		"top.spin2": "OBJ\n  c : \"c\"\nPUB main()\n  c.go()\n",
		"c.spin2":   "PUB go()\n  nothing()\n",
	}, errtext.ExpectedInstructionOrVariable, "c.spin2", 2)
}
