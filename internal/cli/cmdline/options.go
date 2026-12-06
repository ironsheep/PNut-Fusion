// Package cmdline defines the pnut-fusion command line: the option table,
// the parser that reads arguments against it, and the parsed result.
//
// The parser follows the rules of the commander library (version 12.1.0)
// that the pnut-ts command line is built on, so the same arguments are
// accepted, rejected and interpreted the same way. The table is the single
// description of every option: parsing, the --help text and the
// suggestions offered for a mistyped option are all derived from it.
package cmdline

import "strings"

// Options is a parsed command line: one field per option in the table,
// holding its zero value when the option was not given.
type Options struct {
	Debug        bool   // -d, --debug
	List         bool   // -l, --list
	Map          bool   // -m, --map
	Verbose      bool   // -v, --verbose
	AltBin       bool   // -a, --altbin
	Output       string // -o, --output; the last one given
	Intermediate bool   // -i, --intermediate
	Quiet        bool   // -q, --quiet
	FlashFile    bool   // -F, --flashfile
	Obj          bool   // -O, --obj

	// The list options keep every value given, across repeats, in order.
	Define   []string // -D, --Define
	Undefine []string // -U, --Undefine
	Include  []string // -I, --Include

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
}

// table lists every option in the order --help shows them. It is read,
// never written.
var table = []option{
	{short: "-V", long: "--version", kind: versionKind, desc: "Output the version number"},
	flagOpt("-d", "--debug", "Compile with DEBUG",
		func(o *Options) *bool { return &o.Debug }),
	flagOpt("-l", "--list", "Generate listing files (.lst) from compilation",
		func(o *Options) *bool { return &o.List }),
	flagOpt("-m", "--map", "Generate memory map file (.map) from compilation",
		func(o *Options) *bool { return &o.Map }),
	flagOpt("-v", "--verbose", "Output verbose messages",
		func(o *Options) *bool { return &o.Verbose }),
	flagOpt("-a", "--altbin", "Use alternate .binary name vs. .bin",
		func(o *Options) *bool { return &o.AltBin }),
	valueOpt("-o", "--output", "name", "Specify output file basename",
		func(o *Options) *string { return &o.Output }),
	flagOpt("-i", "--intermediate", "Generate *__pre.spin2 after preprocessing",
		func(o *Options) *bool { return &o.Intermediate }),
	flagOpt("-q", "--quiet", "Quiet mode (suppress banner and non-error text)",
		func(o *Options) *bool { return &o.Quiet }),
	flagOpt("-F", "--flashfile", "Generate FLASH image file (.flash) suitable for writing to flash chip",
		func(o *Options) *bool { return &o.FlashFile }),
	flagOpt("-O", "--obj", "Generate object files (.obj) from compilation",
		func(o *Options) *bool { return &o.Obj }),
	listOpt("-D", "--Define", "symbol", "Define (add) preprocessor symbol(s)", nil,
		func(o *Options) *[]string { return &o.Define }),
	listOpt("-U", "--Undefine", "symbol", "Undefine (remove) preprocessor symbol(s)", nil,
		func(o *Options) *[]string { return &o.Undefine }),
	listOpt("-I", "--Include", "dir", "Add preprocessor include directories", nil,
		func(o *Options) *[]string { return &o.Include }),
	flagOpt("-C", "--cache", "Enable object compilation cache",
		func(o *Options) *bool { return &o.Cache }),
	valueOpt("", "--cache-dir", "dir", "Set object cache directory (default: .pnut-fusion-cache in current directory)",
		func(o *Options) *string { return &o.CacheDir }),
	flagOpt("", "--cache-clear", "Clear object cache before compiling",
		func(o *Options) *bool { return &o.CacheClear }),
	flagOpt("", "--cache-verify", "Prove the cache is honest: also compile without it and fail if the results differ (implies --cache)",
		func(o *Options) *bool { return &o.CacheVerify }),
	listOpt("", "--log", "objectName", "objectName",
		[]string{"all", "outline", "compiler", "elementizer", "parser", "distiller", "preproc", "resolver"},
		func(o *Options) *[]string { return &o.Log }),
	listOpt("", "--regression", "testName", "testName",
		[]string{"resolver", "preproc"},
		func(o *Options) *[]string { return &o.Regression }),
	listOpt("", "--pass", "passName", "Stop after passName",
		[]string{"preprocess", "elementize", "con-block"},
		func(o *Options) *[]string { return &o.Pass }),
	{short: "-h", long: "--help", kind: helpKind, desc: "display help for command"},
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
		if opt.get == nil {
			continue
		}
		v := opt.get(o)
		switch v := v.(type) {
		case bool:
			if !v {
				continue
			}
		case string:
			if v == "" {
				continue
			}
		case []string:
			if len(v) == 0 {
				continue
			}
		}
		fields = append(fields, Field{Key: opt.key(), Value: v})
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
