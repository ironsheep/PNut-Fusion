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
// the committed baseline explains itself without the working records.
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
		Adjudication: "Spin Tools behaviour, provisional on U1",
		Authority:    "CompileDatBlocks.cpp:740, 808, 843; README :4",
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
		Symptom:      "doc-comment brackets: spinc rejects 32 programs OpenSpin compiles; OpenSpin rejects two (MD5.spin, CommandParser.spin) with two {{ and one }}",
		Adjudication: "Spin Tools behaviour: OpenSpin nests {{",
		Authority:    "Elementizer.cpp:316-372",
		Kinds:        []Kind{SpincRejects, OpenSpinRejects},
	},
	{
		Name:         "REJ-ASSIGNSPACE",
		Symptom:      "a space inside a compound assignment, as in t / =b",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-ATAT",
		Symptom:      "the @@ operator on a constant",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-BOM",
		Symptom:      "a UTF-8 byte-order mark",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-BYTEBYTE",
		Symptom:      "byte byte \"...\" on one DAT line",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-CONSTLABEL",
		Symptom:      "constant(labelB - labelA)",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-DOTSPACE",
		Symptom:      "a space after the dot of obj. method",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-BRACEDOT",
		Symptom:      "x{0}.byte[2]",
		Adjudication: "Spin Tools behaviour",
		Authority:    "p1-spinc-disagreements.md section 2",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-DUPCONST",
		Symptom:      "a constant defined twice with the same value (JETENGN2 aaedit and demo: text_colors)",
		Adjudication: "Spin Tools behaviour; OpenSpin's acceptance is quirk Q2 of openspin-R4-compile-passes.md, kept",
		Authority:    "OpenSpin pass-0/pass-1 resolution",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "REJ-OBJNAME",
		Symptom:      "spinc cannot resolve s2.start although s2.spin defines it (WALTR_r01)",
		Adjudication: "Spin Tools behaviour",
		Authority:    "the program's own source",
		Kinds:        []Kind{SpincRejects},
	},
	{
		Name:         "OS-ENC",
		Symptom:      "OpenSpin rejects the object name enc, an entry in its instruction table (encoder-test)",
		Adjudication: "unexplained: the OpenSpin baseline stands; the Propeller Tool settles it (U1, U8)",
		Authority:    "SymbolEngine.cpp:195; none independent yet",
		Kinds:        []Kind{OpenSpinRejects},
	},
	{
		Name:         "U-SUFFIX",
		Symptom:      "-u rejects obj#CONST of a removed child whose OBJ line ends in .spin (unused leg only)",
		Adjudication: "OpenSpin defect, ledger entry 3",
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
		Authority:    "no dangling call; OpenSpin keeps cognew targets per object (F23)",
		Kinds:        sizeKinds,
	},
	{
		Name:         "U-OPENSPIN-MORE",
		Symptom:      "OpenSpin -u removes methods spinc -u keeps",
		Adjudication: "legitimate difference: OpenSpin's -u recompiles without the removed methods, so every member compiling (rc 0) shows no live method was removed",
		Authority:    "OpenSpin's own second pass",
		Kinds:        sizeKinds,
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
