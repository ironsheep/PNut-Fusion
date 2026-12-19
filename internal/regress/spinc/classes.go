package spinc

import "slices"

// Kind is the way spinc's result for a leg differs from OpenSpin's golden
// result for it. A leg where they agree has no kind.
type Kind string

// The kinds of disagreement.
const (
	// SpincRejects: OpenSpin compiles the leg and spinc rejects it.
	SpincRejects Kind = "spinc-rejects"
	// OpenSpinRejects: OpenSpin rejects the leg and spinc compiles it.
	OpenSpinRejects Kind = "openspin-rejects"
	// ImageSameSize: both compile and the images have the same length.
	ImageSameSize Kind = "image-differs-same-size"
	// SpincLarger: both compile and spinc's image is the longer.
	SpincLarger Kind = "image-differs-spinc-larger"
	// SpincSmaller: both compile and spinc's image is the shorter.
	SpincSmaller Kind = "image-differs-spinc-smaller"
	// SpincFails: spinc exits 1 with no diagnostic and no image, whatever
	// OpenSpin did. It is never read as a rejection.
	SpincFails Kind = "spinc-fails"
)

// imageKinds are the kinds in which both compilers write an image.
var imageKinds = []Kind{ImageSameSize, SpincLarger, SpincSmaller}

// sizeKinds are the kinds in which the images differ in length. The unused
// classes show one of them each, but a leg with two of the classes shows the
// sum of their effects, which can lie either way.
var sizeKinds = []Kind{SpincLarger, SpincSmaller}

// Class is one adjudicated cause of disagreement.
type Class struct {
	Name         string
	Symptom      string // what differs, in one line
	Adjudication string // who is right, or why it does not matter
	Authority    string // what the adjudication rests on
	// Kinds are the kinds of disagreement a leg of this class can show. A leg
	// whose observed kind is none of them has not the cause the class names.
	Kinds []Kind
}

// Admits reports whether a leg of the class can show kind k.
func (c Class) Admits(k Kind) bool { return slices.Contains(c.Kinds, k) }

// Classes are the adjudicated classes, in the order a baseline lists them.
// Each class's text is the adjudication of the P1 corpus work, kept here so
// the committed baseline explains itself.
var Classes = []Class{
	{
		Name:         "PI",
		Symptom:      "the constant pi is $40490FDC",
		Adjudication: "Spin Tools behaviour",
		Authority:    "arithmetic (the nearest float32 to pi is $40490FDB); SymbolEngine.cpp:285",
		Kinds:        imageKinds,
	},
	{
		Name:         "FLOATPREC",
		Symptom:      "constant float expressions are evaluated in double precision",
		Adjudication: "Spin Tools behaviour",
		Authority:    "IEEE single-precision arithmetic; ExpressionResolver.cpp:627-631, 816-843",
		Kinds:        imageKinds,
	},
	{
		Name:         "LABEL",
		Symptom:      "the size of a DAT label alone on its line",
		Adjudication: "Spin Tools behaviour, unsettled until checked against a Parallax compiler",
		Authority:    "CompileDatBlocks.cpp:740, 808, 843; OpenSpin d1991aa README.md line 4: the output differs from the original compiler's only in floating point",
		Kinds:        imageKinds,
	},
	{
		Name:         "CHARSET",
		Symptom:      "non-ASCII characters in strings",
		Adjudication: "Spin Tools behaviour",
		Authority:    "textconvert.cpp:83-103",
		Kinds:        append([]Kind{SpincRejects}, imageKinds...),
	},
	{
		Name:         "NEGCONST",
		Symptom:      "-(CONST) is folded to a constant",
		Adjudication: "legitimate difference",
		Authority:    "both encodings push the same value",
		Kinds:        imageKinds,
	},
	{
		Name:         "COMPACTVAR",
		Symptom:      "an explicit .long on a VAR is not compacted",
		Adjudication: "legitimate difference",
		Authority:    "both encodings push the same value",
		Kinds:        imageKinds,
	},
	{
		Name:         "REJ-DOCCOMMENT",
		Symptom:      "doc-comment brackets: spinc rejects programs OpenSpin compiles; OpenSpin rejects a program with two {{ and one }}",
		Adjudication: "Spin Tools behaviour: OpenSpin nests {{",
		Authority:    "Elementizer.cpp:316-372",
		Kinds:        []Kind{SpincRejects, OpenSpinRejects},
	},
	{
		Name:         "REJ-ASSIGNSPACE",
		Symptom:      "a space inside a compound assignment, as in t / =b",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin d1991aa CompileInstruction.cpp:355-368 reads the = after the operator whatever lies between",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-ATAT",
		Symptom:      "the @@ operator on a constant",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin accepts the program, and the intent of the source is plain",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-BOM",
		Symptom:      "a UTF-8 byte-order mark",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin d1991aa textconvert.cpp:198-202 recognises the byte-order mark",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-BYTEBYTE",
		Symptom:      "byte byte \"...\" on one DAT line",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin d1991aa CompileDatBlocks.cpp:141-148 takes the second byte as a size override",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-CONSTLABEL",
		Symptom:      "constant(labelB - labelA)",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin accepts the program, and the intent of the source is plain",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-DOTSPACE",
		Symptom:      "a space after the dot of obj. method",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin accepts the program, and the intent of the source is plain",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-BRACEDOT",
		Symptom:      "x{0}.byte[2]",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin accepts the program, and the intent of the source is plain",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-DUPCONST",
		Symptom:      "a constant defined twice with the same value (JETENGN2 aaedit and demo: text_colors)",
		Adjudication: "Spin Tools behaviour; OpenSpin accepts a constant defined twice when the first definition was unresolved in pass 0 and both resolve to the same value in pass 1 (CON-tests/dup_same_value_accepted), and that is kept",
		Authority:    "OpenSpin pass-0/pass-1 resolution",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-OBJNAME",
		Symptom:      "spinc cannot resolve s2.start although s2.spin defines it",
		Adjudication: "Spin Tools behaviour",
		Authority:    "the program's own source",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "OS-ENC",
		Symptom:      "OpenSpin rejects the object name enc, an entry in its instruction table",
		Adjudication: "unexplained: the OpenSpin baseline stands; unsettled until checked against a Parallax compiler",
		Authority:    "SymbolEngine.cpp:195; none independent yet",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "U-SUFFIX",
		Symptom:      "-u rejects obj#CONST of a removed child whose OBJ line ends in .spin (unused leg only)",
		Adjudication: "OpenSpin defect, entry 3 of testdata/p1/OPENSPIN-DEFECTS.md",
		Authority:    "the plain compile and spinc -u accept the program",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "U-STUB",
		Symptom:      "spinc keeps an 8-byte stub for each removed object",
		Adjudication: "legitimate difference: OpenSpin is smaller by 8 bytes per removed object",
		Authority:    "both images are runnable",
		Kinds:        sizeKinds,
	},
	{
		Name:         "U-DANGLING",
		Symptom:      "spinc -u removes a method that is still called",
		Adjudication: "Spin Tools defect: spinc -u is no size oracle",
		Authority:    "spinc -l lists CALL_SUB (-1)",
		Kinds:        sizeKinds,
	},
	{
		Name:         "U-SPINC-MORE",
		Symptom:      "spinc -u removes methods OpenSpin keeps, and no call dangles",
		Adjudication: "legitimate difference",
		Authority:    "no dangling call; OpenSpin marks cognew targets once per object, in OBJ order (entry 1 of testdata/p1/OPENSPIN-DEFECTS.md)",
		Kinds:        sizeKinds,
	},
	{
		Name:         "U-OPENSPIN-MORE",
		Symptom:      "OpenSpin -u removes methods spinc -u keeps",
		Adjudication: "legitimate difference: OpenSpin's -u recompiles without the removed methods, so every member compiling (rc 0) shows no live method was removed",
		Authority:    "OpenSpin's own second pass",
		Kinds:        sizeKinds,
	},

	// The classes of the focused cases, adjudicated on the first spinc run over
	// the committed corpus. First the checks OpenSpin makes and spinc does not.
	{
		Name:         "OS-FLOAT-INT-MIX",
		Symptom:      "an expression that mixes integer and floating-point terms or operators",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc lacks the check (OpenSpin's two messages are crossed, entry 23 of testdata/p1/OPENSPIN-DEFECTS.md, but the rejection stands)",
		Authority:    "ExpressionResolver.cpp:293, 308, 323, 353, 384, 454, 490, 533, 585",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-SPECIAL-SYMBOL-INT",
		Symptom:      "_CLKMODE, _CLKFREQ or _XINFREQ given a float, or _DEBUG given a VAR, where an integer constant is required",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc lacks the check",
		Authority:    "PropellerCompiler.cpp:1718, 1726, 1734, 1843",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-LIMIT-LANG",
		Symptom:      "a language limit: cases (the message says 64, the limit is 256, entry 17 of testdata/p1/OPENSPIN-DEFECTS.md), 16 ELSEIFs, 256 methods and objects, 15 parameters, a 256-character symbol, local-variable space (entry 12 of the same ledger)",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc has no such limit",
		Authority:    "InstructionBlockCompiler.cpp:179, 337; PropellerCompiler.cpp:527, 590, 611, 673, 809; Elementizer.cpp:456",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-LIMIT-TABLE",
		Symptom:      "a fixed compiler table overflows: the listing (List is too large), the PUB and CON list, the DAT symbols, the object distiller, the object heap, the nesting depth, the file count, the files a program's DAT blocks name",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc has no such table",
		Authority:    "Utilities.cpp:37, 608, 660; DistillObjects.cpp:27-31; CompileSpin.cpp:220-222, 380; PropellerCompiler.cpp:882; SpinSource/openspin.cpp:107",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-DAT-CALL",
		Symptom:      "the DAT CALL rules: a # operand, a DAT symbol with its _RET, long-aligned addresses in range",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc lacks the checks",
		Authority:    "CompileDatBlocks.cpp:382-420",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-DAT-ADDR",
		Symptom:      "a DAT label used as a cog address must be long-aligned and below $1F0",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc lacks the check",
		Authority:    "ExpressionResolver.cpp:546-559",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-DAT-SYNTAX",
		Symptom:      "a malformed DAT line: a missing ], a line that starts with a constant, a lone :, an effect list without commas or with a trailing comma, WR or NR on a memory instruction",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc is more permissive",
		Authority:    "CompileDatBlocks.cpp:641, 669, 676, 894; Utilities.cpp:429, 449",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-DAT-RANGE",
		Symptom:      "ORG or RES beyond $1F0, a destination above $1FF, RES in ORGX mode",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc lacks the checks",
		Authority:    "CompileDatBlocks.cpp:305, 331, 359, 470, 580",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-SIZE-OVERRIDE",
		Symptom:      "a size override that is not smaller (Spin) or not larger (DAT) than the declared size",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc lacks the check",
		Authority:    "CompileDatBlocks.cpp:148; CompileUtilities.cpp:235",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-LEX-UNTERMINATED",
		Symptom:      "an unterminated { or {{ comment, or string, at the end of a line or the file",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc accepts it",
		Authority:    "Elementizer.cpp:187-198, 231-242, 338, 342",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-LEX-NUMBER",
		Symptom:      "a literal out of range: an integer above 32 bits, a float outside +/-3.4e38",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc accepts it",
		Authority:    "Elementizer.cpp:136, 539",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-STRING-USE",
		Symptom:      "string() as a REPEAT FROM operand, and string(0)",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc accepts it",
		Authority:    "CompileExpression.cpp:220, 243",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-CONST-EXPR",
		Symptom:      "a register in a constant expression, and the square root of a negative float constant",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc accepts it",
		Authority:    "ExpressionResolver.cpp:468, 862",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-STRUCTURE",
		Symptom:      "a structure rule: no PUB, a VAR with no size, REPEAT var without FROM or TO, CASE with no cases, OTHER not last",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc is more permissive",
		Authority:    "PropellerCompiler.cpp:698, 1165; InstructionBlockCompiler.cpp:318, 374, 650, 674",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-BLOCK-COL-LINE1",
		Symptom:      "an indented block designator: two spaces on line 1, or any indent on a later line",
		Adjudication: "OpenSpin behaviour, the P1 specification (its first-column rule for a block designator; the line-1 column defect is entry 32 of testdata/p1/OPENSPIN-DEFECTS.md): spinc ignores the indent",
		Authority:    "Elementizer.cpp:620-623",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-LOCAL-SHADOW",
		Symptom:      "a local, parameter or result that reuses a CON or VAR name",
		Adjudication: "OpenSpin behaviour, the P1 specification: spinc allows the shadowing",
		Authority:    "PropellerCompiler.cpp:535, 553, 629",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-CHILD-CONST-LOCAL",
		Symptom:      "a local array sized by a child object's constant, directly or through a CON of the parent, is an undefined symbol",
		Adjudication: "OpenSpin behaviour, the P1 specification: locals are sized before the child objects are compiled (upstream issue #30)",
		Authority:    "PropellerCompiler.cpp:580",
		Kinds:        []Kind{OpenSpinRejects},
	},

	// OpenSpin defects and quirks the focused cases show.
	{
		Name:         "OS-NEGATIVE",
		Symptom:      "a negative value where none is meaningful: _STACK = -1000, a[-1], a DAT operand #-1, ORG, RES or FIT -1",
		Adjudication: "OpenSpin defect, entries 11, 13, 21 and 22 of testdata/p1/OPENSPIN-DEFECTS.md: the golden is the specification, spinc's reading the sound one",
		Authority:    "the goldens: a stack shortfall of 1073732639 longs, an image that reads b at a[-1], jmp source fields wrapped below 0",
		Kinds:        []Kind{SpincRejects, OpenSpinRejects, ImageSameSize},
	},
	{
		Name:         "OS-IMAGE-64K",
		Symptom:      "a program of 64 KiB or more: OpenSpin writes a truncated image, spinc rejects it",
		Adjudication: "OpenSpin defect, entry 8 of testdata/p1/OPENSPIN-DEFECTS.md",
		Authority:    "the binary golden is 4480 bytes for 69991 declared DAT bytes",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "OS-PP-INCOMMENT",
		Symptom:      "a { inside a string or a line comment starts a comment in OpenSpin's macro expander, which then stops expanding",
		Adjudication: "OpenSpin defect, entry 39 of testdata/p1/OPENSPIN-DEFECTS.md",
		Authority:    "preprocess.cpp:626-638, 655-658",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-PP-MACRO",
		Symptom:      "a macro whose body names a later macro is not expanded again; a macro name that starts with _ is never expanded",
		Adjudication: "OpenSpin behaviour, the P1 specification (its preprocessor defects are entry 39 of testdata/p1/OPENSPIN-DEFECTS.md): spinc expands both",
		Authority:    "preprocess.cpp:641, 643-647, 832",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "OS-U-OBJORDER",
		Symptom:      "-u rejects a valid program that depends on the order of its OBJ lines (unused leg only)",
		Adjudication: "OpenSpin defect, entry 1 of testdata/p1/OPENSPIN-DEFECTS.md",
		Authority:    "the plain compile of the same sources is a binary golden, and spinc -u compiles it",
		Kinds:        []Kind{OpenSpinRejects},
	},

	// Image differences of the focused cases.
	{
		Name:         "DATA-DOLLAR",
		Symptom:      "$ in a DAT data line of several items: OpenSpin counts the items already emitted, spinc takes the line start",
		Adjudication: "OpenSpin behaviour, the P1 specification",
		Authority:    "DAT-PASM-tests/data_label_refs: the one difference outside the checksum is the fourth item of long lab, @lab, lab + 1, $",
		Kinds:        []Kind{ImageSameSize},
	},
	{
		Name:         "ORGX-LABEL",
		Symptom:      "the cog address of a label after ORGX: OpenSpin holds it at 0, spinc counts on from the code before the ORGX",
		Adjudication: "OpenSpin behaviour, the P1 specification; Parallax's Propeller Tool v2.9.3 makes the same image",
		Authority:    "CompileDatBlocks.cpp:57-60, 377-378; OBJ-tests/lang_mixed_forms: the one difference outside the checksum is the source of mov one, #after, 0 against 5",
		Kinds:        []Kind{ImageSameSize},
	},
	{
		Name:         "BITINC",
		Symptom:      "reg[a..b]++ differs in the operator byte after the register-range prefix: OpenSpin $28, spinc $2E",
		Adjudication: "OpenSpin behaviour, the P1 specification; whether spinc's byte runs the same is not established",
		Authority:    "CompileInstruction.cpp:340-341; CompileUtilities.cpp:428",
		Kinds:        []Kind{ImageSameSize},
	},
	{
		Name:         "SCL-HIGH",
		Symptom:      "a constant ** (the upper 32 bits of the product) folds to a different value: $12345678 ** $9abcdef0, $80000000 ** 2, $0000ffff ** $0001ffff",
		Adjudication: "OpenSpin behaviour: its values there are the upper 32 bits of the unsigned product, which entry 26 of testdata/p1/OPENSPIN-DEFECTS.md corrects to the signed one where an operand has its top bit set; spinc's are neither the unsigned nor the signed ones (where OpenSpin loses the carry, the same entry, the two agree)",
		Authority:    "ExpressionResolver.cpp:824-836, and the arithmetic of each product",
		Kinds:        []Kind{ImageSameSize},
	},
	{
		Name:         "REV-WIDTH",
		Symptom:      "a constant >< reverses one bit more than it is asked to: $12345678 >< 32 folds to $3cd45890 and $12345678 >< 8 to $3c, where OpenSpin gives $1e6a2c48 and $1e; past 32 bits, $80000000 >< 40 folds to $3ff",
		Adjudication: "OpenSpin behaviour up to 32 bits; past 32, entry 54 of testdata/p1/OPENSPIN-DEFECTS.md corrects OpenSpin, and spinc's values are neither OpenSpin's nor the corrected ones",
		Authority:    "ExpressionResolver.cpp:741-749, and the bit reverse of each value",
		Kinds:        []Kind{ImageSameSize},
	},
	{
		Name:         "COGINIT-SUB",
		Symptom:      "coginit(id, method(args), @stk) is encoded in a different order, and spinc's sequence is shorter",
		Adjudication: "OpenSpin behaviour, the P1 specification; whether spinc's sequence runs the same is not established",
		Authority:    "CompileInstruction.cpp:187-199",
		Kinds:        []Kind{SpincSmaller},
	},

	// Sources of the focused cases that spinc rejects or fails on.
	{
		Name:         "REJ-NOTDAT",
		Symptom:      "NOT as an operator in a DAT data item (long NOT x)",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin's goldens compile the lines (CON-tests/con_int_fold, con_float_fold)",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-FLOATDIV0",
		Symptom:      "1.0/0.0 or 0.0/0.0 in a float constant: spinc stops with division by zero",
		Adjudication: "Spin Tools behaviour: OpenSpin folds it to an infinity or NaN",
		Authority:    "ExpressionResolver.cpp:816-843; OpenSpin's error_dbz has no raise site",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-DEVBLOCK",
		Symptom:      "a DEV block with PRECOMPILE and ARCHIVE lines",
		Adjudication: "Spin Tools behaviour: spinc does not know the block",
		Authority:    "PropellerCompiler.cpp:280-330",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-RETEFFECT",
		Symptom:      "RET with an effect (ret wz)",
		Adjudication: "Spin Tools behaviour",
		Authority:    "OpenSpin's golden compiles it; spinc compiles the same line without the effect",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-FILECONCAT",
		Symptom:      "FILE \"fi\",\"ve.\",\"bin\": spinc looks for the first piece alone",
		Adjudication: "Spin Tools behaviour: OpenSpin joins the quoted pieces",
		Authority:    "CompileDatBlocks.cpp:205-216",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-FIXED-EEPROM",
		Symptom:      "an image larger than 32 KiB built for a larger eeprom: spinc has a fixed limit and no option to change it",
		Adjudication: "legitimate difference: spinc cannot be given the size",
		Authority:    "spinc's usage screen has no eeprom-size option; CompileSpin.cpp:372",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-PP-INFO",
		Symptom:      "the #info and #warn directives",
		Adjudication: "Spin Tools behaviour: spinc does not implement them",
		Authority:    "preprocess.cpp:917-923",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-PP-INCLUDE",
		Symptom:      "the #include directive",
		Adjudication: "Spin Tools behaviour: spinc does not implement it",
		Authority:    "preprocess.cpp:933-935",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-PP-MISPLACED",
		Symptom:      "a stray #else or #endif, an unterminated #if, or #error: OpenSpin reports it and still compiles, spinc fails",
		Adjudication: "Spin Tools behaviour",
		Authority:    "preprocess.cpp:339-350, 722-729, 783-786, 909-916; the goldens are binaries",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-SPECIAL-SILENT",
		Symptom:      "_FREE as a method or _STACK as a VAR: OpenSpin rejects it with a message, spinc exits 1 after only a warning",
		Adjudication: "the outcomes agree; Spin Tools behaviour: its rejection has no diagnostic",
		Authority:    "PropellerCompiler.cpp:1652, 1660",
		Kinds:        []Kind{SpincFails},
	},
	{
		Name:         "REJ-EMPTY-CRASH",
		Symptom:      "an empty top: spinc exits 1 with a Java exception, OpenSpin cannot open it",
		Adjudication: "the outcomes agree; Spin Tools defect",
		Authority:    "CompileSpin.cpp:233, 298",
		Kinds:        []Kind{SpincFails},
	},
}

// ClassNamed returns the class with the given name.
func ClassNamed(name string) (Class, bool) {
	for _, c := range Classes {
		if c.Name == name {
			return c, true
		}
	}
	return Class{}, false
}
