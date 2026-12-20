// Package cmdline defines the pnuts command line: the option table,
// the parser that reads arguments against it, and the parsed result.
//
// The parser follows the rules of the commander library (version 12.1.0)
// that the pnut-ts command line is built on, so the same arguments are
// accepted, rejected and interpreted the same way. The table is the single
// description of every option: parsing, the --help text, the suggestions
// offered for a mistyped option and the chip each option is refused on are
// all derived from it.
//
// One table serves both chips. An option means the same thing whichever
// chip a compile is for; an option one chip cannot honour is refused on that
// chip (Options.CheckFor). The words that choose the chip (TargetWords) are
// not options: the command takes them out before the table is read.
package cmdline

import (
	"fmt"
	"strconv"
	"strings"
)

// Target is the chip a compile is for. The zero value is P2, the chip a
// command line that names no Spin file compiles for.
type Target uint8

// The targets.
const (
	P2 Target = iota // the Propeller 2: Spin2 and PASM2
	P1               // the Propeller 1: Spin and PASM
)

func (t Target) String() string {
	if t == P1 {
		return "P1"
	}
	return "P2"
}

// The words that choose the target. They are taken out of the arguments
// before any option is read, wherever they stand, so none is ever the value
// of an option.
const (
	P1Word       = "-p1"        // compile for P1, whatever the file's extension
	P2Word       = "-p2"        // compile for P2, whatever the file's extension
	OpenSpinWord = "--openspin" // compile for P1, reading the rest as OpenSpin does
)

// TargetWords are the words that choose the target, in the order help lists
// them.
func TargetWords() []string { return []string{P1Word, P2Word, OpenSpinWord} }

// The formats --diagnostics accepts.
const (
	DiagnosticsPNut = "pnut" // file:line:error:message, the default
	DiagnosticsGCC  = "gcc"  // file:line:column: error: message
)

// The EEPROM sizes -M accepts, in bytes.
const (
	DefaultEepromSize = 32768
	MaxEepromSize     = 16777216
)

// Options is a parsed command line: one field per option in the table,
// holding its zero value when the option was not given.
type Options struct {
	Debug        bool   // -d, --debug
	List         bool   // -l, --list
	ListVerbose  bool   // --list-verbose
	Map          bool   // -m, --map
	Tree         bool   // -t, --tree
	Verbose      bool   // -v, --verbose
	AltBin       bool   // -a, --altbin
	Output       string // -o, --output; the last one given
	Intermediate bool   // -i, --intermediate
	Quiet        bool   // -q, --quiet
	Diagnostics  string // --diagnostics; the last one given, "" for the default
	MaxErrors    string // --max-errors; the last one given, "" for the default
	FlashFile    bool   // -F, --flashfile
	EepromSize   string // -M, --eeprom-size; the last one given
	DatOnly      bool   // --dat-only
	Obj          bool   // -O, --obj
	Doc          bool   // --doc
	Archive      bool   // --archive

	// The list options keep every value given, across repeats, in order.
	Define   []string // -D, --Define
	Undefine []string // -U, --Undefine
	Include  []string // -I, --Include

	NoPreprocess bool // --no-preprocess
	Unused       bool // -u, --unused

	Cache       bool   // -C, --cache
	CacheDir    string // --cache-dir; the last one given
	CacheClear  bool   // --cache-clear
	CacheVerify bool   // --cache-verify

	Log        []string // --log
	Regression []string // --regression
	Pass       []string // --pass

	// Operands are the arguments that are neither options nor option
	// values, in order. A list option takes every following argument that
	// does not look like an option, so a file named after one lands in its
	// values, not here.
	Operands []string
}

// kind says how the parser treats an option.
type kind uint8

const (
	flagKind    kind = iota // takes no value
	valueKind               // takes one value; a repeat replaces it
	listKind                // takes one or more values; repeats accumulate
	versionKind             // asks for the version the moment it is read
	helpKind                // listed in help and suggestions, never matched by the parser
)

// option is one row of the table.
type option struct {
	short   string   // "-d"; empty when the option has only a long form
	long    string   // "--debug"
	arg     string   // name of the value in help and errors ("name" in "<name>"); empty for a flag
	kind    kind     // how the parser treats it
	choices []string // the values allowed, in the order help lists them; nil allows any
	desc    string   // help description, before the list of choices

	// set records one value given for the option; nil for version and help.
	set func(o *Options, value string)
	// get returns the option's field: a bool, string or []string; nil for
	// version and help.
	get func(o *Options) any

	// refused names the chip the option is refused on, and why; nil when
	// both chips take it.
	refused *refusal
}

// refusal is an option one chip cannot honour: the chip, and the reason a
// refusal gives after naming the chip the option belongs to.
type refusal struct {
	on  Target
	why string
}

// refusedOn marks opt as refused on chip t, for the reason why.
func refusedOn(t Target, why string, opt option) option {
	opt.refused = &refusal{on: t, why: why}
	return opt
}

// table lists every option in the order --help shows them. It is read,
// never written.
var table = []option{
	{short: "-V", long: "--version", kind: versionKind, desc: "Output the version number"},
	refusedOn(P1, "P1 has no DEBUG",
		flagOpt("-d", "--debug", "Compile with DEBUG (P2 only)",
			func(o *Options) *bool { return &o.Debug })),
	flagOpt("-l", "--list", "Generate listing files (.lst) from compilation",
		func(o *Options) *bool { return &o.List }),
	flagOpt("", "--list-verbose", "Generate annotated listing files (.lst) from compilation (implies --list)",
		func(o *Options) *bool { return &o.ListVerbose }),
	flagOpt("-m", "--map", "Generate memory map file (.map) from compilation",
		func(o *Options) *bool { return &o.Map }),
	flagOpt("-t", "--tree", "Output the object tree of the compilation",
		func(o *Options) *bool { return &o.Tree }),
	flagOpt("-v", "--verbose", "Output verbose messages",
		func(o *Options) *bool { return &o.Verbose }),
	flagOpt("-a", "--altbin", "Use alternate .binary name vs. .bin (P1 always writes .binary)",
		func(o *Options) *bool { return &o.AltBin }),
	valueOpt("-o", "--output", "name", "Specify output filename (every output goes in its folder)",
		func(o *Options) *string { return &o.Output }),
	flagOpt("-i", "--intermediate", "Generate *__pre.spin2 (P1: *__pre.spin) after preprocessing",
		func(o *Options) *bool { return &o.Intermediate }),
	flagOpt("-q", "--quiet", "Quiet mode (suppress banner and non-error text)",
		func(o *Options) *bool { return &o.Quiet }),
	choiceOpt("--diagnostics", "format",
		"Error and warning format; gcc puts the column in the first line (default: pnut)",
		[]string{DiagnosticsPNut, DiagnosticsGCC},
		func(o *Options) *string { return &o.Diagnostics }),
	valueOpt("", "--max-errors", "n", "Report at most n errors before stopping; 0 reports them all (default: 1)",
		func(o *Options) *string { return &o.MaxErrors }),
	flagOpt("-F", "--flashfile", "Generate FLASH image file (.flash) suitable for writing to flash chip (P1: EEPROM image file (.eeprom))",
		func(o *Options) *bool { return &o.FlashFile }),
	refusedOn(P2, "a P2 image has no EEPROM size",
		valueOpt("-M", "--eeprom-size", "bytes",
			"EEPROM image size for --flashfile (P1 only; default "+strconv.Itoa(DefaultEepromSize)+", up to "+strconv.Itoa(MaxEepromSize)+")",
			func(o *Options) *string { return &o.EepromSize })),
	refusedOn(P2, "a P2 image has no DAT-only form",
		flagOpt("", "--dat-only", "Generate the DAT sections only (.dat) in place of the binary (P1 only)",
			func(o *Options) *bool { return &o.DatOnly })),
	refusedOn(P1, "no P1 object file format is defined",
		flagOpt("-O", "--obj", "Generate object files (.obj) from compilation (P2 only)",
			func(o *Options) *bool { return &o.Obj })),
	flagOpt("", "--doc", "Generate the documentation of the top object",
		func(o *Options) *bool { return &o.Doc }),
	flagOpt("", "--archive", "Generate a zip archive (.zip) of every file the compilation read",
		func(o *Options) *bool { return &o.Archive }),
	listOpt("-D", "--Define", "symbol", "Define (add) preprocessor symbol(s)", nil,
		func(o *Options) *[]string { return &o.Define }),
	refusedOn(P1, "P1 has no #pragma exportdef for it to block",
		listOpt("-U", "--Undefine", "symbol", "Undefine (remove) preprocessor symbol(s) (P2 only)", nil,
			func(o *Options) *[]string { return &o.Undefine })),
	listOpt("-I", "--Include", "dir", "Add preprocessor include directories", nil,
		func(o *Options) *[]string { return &o.Include }),
	flagOpt("", "--no-preprocess", "Compile the source as written, without preprocessing",
		func(o *Options) *bool { return &o.NoPreprocess }),
	flagOpt("-u", "--unused", "Remove unused code: methods, objects, variables and DAT",
		func(o *Options) *bool { return &o.Unused }),
	flagOpt("-C", "--cache", "Enable object compilation cache",
		func(o *Options) *bool { return &o.Cache }),
	valueOpt("", "--cache-dir", "dir", "Set object cache directory (default: .pnut-fusion-cache in current directory)",
		func(o *Options) *string { return &o.CacheDir }),
	flagOpt("", "--cache-clear", "Clear object cache before compiling",
		func(o *Options) *bool { return &o.CacheClear }),
	flagOpt("", "--cache-verify", "Prove the cache is honest: also compile without it and fail if the results differ (implies --cache)",
		func(o *Options) *bool { return &o.CacheVerify }),
	refusedOn(P1, "it traces the P2 compiler",
		listOpt("", "--log", "objectName", "objectName",
			[]string{"all", "outline", "compiler", "elementizer", "parser", "distiller", "preproc", "resolver"},
			func(o *Options) *[]string { return &o.Log })),
	refusedOn(P1, "it reports on the P2 compiler",
		listOpt("", "--regression", "testName", "testName",
			[]string{"resolver", "preproc"},
			func(o *Options) *[]string { return &o.Regression })),
	refusedOn(P1, "it stops the P2 compiler",
		listOpt("", "--pass", "passName", "Stop after passName",
			[]string{"preprocess", "elementize", "con-block"},
			func(o *Options) *[]string { return &o.Pass })),
	{short: "-h", long: "--help", kind: helpKind, desc: "display help for command"},
}

// given reports whether the option holds something other than its zero
// value in o.
func (opt *option) given(o *Options) bool {
	if opt.get == nil {
		return false
	}
	switch v := opt.get(o).(type) {
	case bool:
		return v
	case string:
		return v != ""
	case []string:
		return len(v) > 0
	}
	return false
}

// CheckFor returns the first option given in o, in table order, that a
// compile for t cannot honour, as the error that refuses it: it names the
// chip the option belongs to and why. It also refuses an EEPROM size that is
// not a decimal number of bytes up to MaxEepromSize, and an error count that
// is not a decimal number. It returns nil when t takes every option given.
func (o *Options) CheckFor(t Target) *UsageError {
	for i := range table {
		opt := &table[i]
		if r := opt.refused; r != nil && r.on == t && opt.given(o) {
			other := P1
			if t == P1 {
				other = P2
			}
			return &UsageError{Msg: fmt.Sprintf("option '%s' is for %s only: %s", opt.flags(), other, r.why)}
		}
	}
	if t == P1 && o.EepromSize != "" {
		if _, ok := ParseEepromSize(o.EepromSize); !ok {
			return &UsageError{Msg: fmt.Sprintf("option '%s' argument '%s' is invalid. Allowed sizes are 0 to %d bytes.",
				lookup("-M").flags(), o.EepromSize, MaxEepromSize)}
		}
	}
	if o.MaxErrors != "" {
		if _, ok := ParseMaxErrors(o.MaxErrors); !ok {
			return &UsageError{Msg: fmt.Sprintf("option '%s' argument '%s' is invalid. Allowed counts are 0 (no limit) and up.",
				lookup("--max-errors").flags(), o.MaxErrors)}
		}
	}
	return nil
}

// DefaultMaxErrors is the error count a compile reports with no --max-errors:
// its first error.
const DefaultMaxErrors = 1

// ParseMaxErrors reads a --max-errors value: decimal digits only, a count
// that fits an int.
func ParseMaxErrors(s string) (int, bool) { return parseCount(s) }

// parseCount reads a count an option gives: decimal digits only, no sign,
// fitting an int.
func parseCount(s string) (int, bool) {
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// ErrorLimit is the most errors a compile reports, as --max-errors asks: 0
// for no limit, and DefaultMaxErrors when no --max-errors is given. The count
// must have passed CheckFor.
func (o *Options) ErrorLimit() int {
	if n, ok := ParseMaxErrors(o.MaxErrors); ok {
		return n
	}
	return DefaultMaxErrors
}

// ParseEepromSize reads an -M value: decimal digits only, at most
// MaxEepromSize.
func ParseEepromSize(s string) (int, bool) {
	if len(s) > len(strconv.Itoa(MaxEepromSize)) {
		return 0, false
	}
	n, ok := parseCount(s)
	if !ok || n > MaxEepromSize {
		return 0, false
	}
	return n, true
}

// EepromBytes is the EEPROM image size the options ask for:
// DefaultEepromSize when no -M is given. The size must have passed CheckFor.
func (o *Options) EepromBytes() int {
	if n, ok := ParseEepromSize(o.EepromSize); ok {
		return n
	}
	return DefaultEepromSize
}

func flagOpt(short, long, desc string, field func(*Options) *bool) option {
	return option{short: short, long: long, kind: flagKind, desc: desc,
		set: func(o *Options, _ string) { *field(o) = true },
		get: func(o *Options) any { return *field(o) }}
}

func valueOpt(short, long, arg, desc string, field func(*Options) *string) option {
	return option{short: short, long: long, arg: arg, kind: valueKind, desc: desc,
		set: func(o *Options, v string) { *field(o) = v },
		get: func(o *Options) any { return *field(o) }}
}

// choiceOpt is a long-only option that takes one value from choices; a
// repeat replaces it.
func choiceOpt(long, arg, desc string, choices []string, field func(*Options) *string) option {
	opt := valueOpt("", long, arg, desc, field)
	opt.choices = choices
	return opt
}

func listOpt(short, long, arg, desc string, choices []string, field func(*Options) *[]string) option {
	return option{short: short, long: long, arg: arg, kind: listKind, choices: choices, desc: desc,
		set: func(o *Options, v string) { *field(o) = append(*field(o), v) },
		get: func(o *Options) any { return *field(o) }}
}

// Field is one option's value in a parsed command line.
type Field struct {
	// Key is the name commander gives the option's value: its long name
	// without the leading "--", in camel case ("cacheDir").
	Key string
	// Value is a bool, a string or a []string.
	Value any
}

// Fields returns the options that hold something other than their zero
// value, in table order.
func (o *Options) Fields() []Field {
	var fields []Field
	for i := range table {
		opt := &table[i]
		if opt.given(o) {
			fields = append(fields, Field{Key: opt.key(), Value: opt.get(o)})
		}
	}
	return fields
}

// key is the option's long name without "--", each "-x" made "X".
func (opt *option) key() string {
	parts := strings.Split(strings.TrimPrefix(opt.long, "--"), "-")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// takesValue reports whether the option consumes a value.
func (opt *option) takesValue() bool {
	return opt.kind == valueKind || opt.kind == listKind
}

// flags is the option's term as help and error messages show it:
// "-o, --output <name>", "--cache-dir <dir>", "-D, --Define <symbol...>".
func (opt *option) flags() string {
	var b strings.Builder
	if opt.short != "" {
		b.WriteString(opt.short)
		b.WriteString(", ")
	}
	b.WriteString(opt.long)
	switch opt.kind {
	case valueKind:
		b.WriteString(" <" + opt.arg + ">")
	case listKind:
		b.WriteString(" <" + opt.arg + "...>")
	}
	return b.String()
}

// Terms returns every option's term as help shows it ("-o, --output <name>",
// "--cache-dir <dir>"), in table order. Its length is the number of options.
func Terms() []string {
	terms := make([]string, len(table))
	for i := range table {
		terms[i] = table[i].flags()
	}
	return terms
}

// is reports whether arg names the option exactly, by its short or its
// long form.
func (opt *option) is(arg string) bool {
	return (opt.short != "" && arg == opt.short) || arg == opt.long
}
