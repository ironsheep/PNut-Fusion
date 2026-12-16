// Package openspinargs reads a command line the way OpenSpin's driver reads
// it, for pnuts --openspin.
//
// The rules are OpenSpin's (OpenSpin d1991aa, SpinSource/openspin.cpp:155-424)
// and share nothing with the unified command line's:
//
//   - An argument that starts with "-" is an option named by its second
//     character alone: "-quiet" is -q, "-verbose" is -v. Anything after the
//     letter is ignored, except by the options that take a value.
//   - -I, -L, -M, -o and -D take their value attached ("-Ilib") or as the
//     next argument, whatever that argument looks like.
//   - Any other argument is the file to compile. There is one.
//   - Any mistake ends the run in the usage text, exit 1: an unknown letter,
//     -h, a lone "-", a value missing at the end, a second file, no file, an
//     -M outside 0 to MaxEepromSize, and a -D after -p.
//   - -t, -f and -s imply -q.
//   - The defines are read by a second pass over the arguments that looks at
//     -D alone (Defines), after the banner is printed.
//
// Two of OpenSpin's readings are not kept. An -M value beyond 32 bits is a
// usage error, where OpenSpin's sscanf overflows (ledger entry 33). The
// second pass passes over the value of each option that takes one, as the
// first does, so "-o -D" names the output -D; OpenSpin reads that -D again as
// a define with no value (ledger entry 36).
//
// The object cache options of the unified command line are accepted too, as
// whole words: -C, --cache, --cache-clear, --cache-verify and --cache-dir.
package openspinargs

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
)

// The EEPROM sizes, in bytes.
const (
	DefaultEepromSize = 32768
	MaxEepromSize     = 16777216
)

// ErrUsage is a command line OpenSpin's driver rejects: the run prints the
// banner and the usage text, and exits 1.
var ErrUsage = errors.New("usage")

// ExtensionError is an input file with no ".spin" in its name when no -o
// names the output (Config.Resolve): OpenSpin cannot name the output, says
// so, and then prints the usage text.
type ExtensionError struct {
	Input string
}

func (e *ExtensionError) Error() string {
	return "ERROR: spinfile must have .spin extension. You passed in: " + e.Input
}

// Cache is what the object cache options asked for.
type Cache struct {
	On     bool   // -C, --cache
	Dir    string // --cache-dir; the last one given
	Clear  bool   // --cache-clear
	Verify bool   // --cache-verify
}

// Config is a command line the driver accepted.
type Config struct {
	Input string // the file to compile, as given
	// Output is the file the image is written to: the -o value, or, once
	// Resolve has run, the input cut after the dot of its first ".spin" with
	// the image's extension.
	Output string
	// Includes are the -I and -L folders, in order.
	Includes []string
	// EepromSize is the size of an EEPROM image (-M).
	EepromSize uint32

	Binary        bool // the image is the binary, not the EEPROM image (-b; -e clears it)
	DatOnly       bool // -c: only the DAT sections
	Doc           bool // -d: the documentation
	Tree          bool // -t: the object file tree only
	FileList      bool // -f: the list of files read
	Quiet         bool // -q, or implied by -t, -f or -s
	Verbose       bool // -v
	Symbols       bool // -s: the top object's PUB and CON symbols
	Unused        bool // -u: OpenSpin's unused method elimination; here the dead-code removal
	Preprocess    bool // the preprocessor runs; -p clears it
	AltPreprocess bool // -a: the alternative preprocessor rules

	Cache Cache

	outputGiven bool // -o named the output
}

// CacheUse is how a compile uses the object cache when the cache is on.
type CacheUse uint8

const (
	// CacheServes is a compile that reads the cache and writes each object it
	// compiles.
	CacheServes CacheUse = iota
	// CacheWritesThrough is a compile under -v, -s or -d: it asks for a report
	// of the objects it compiles, so it reads none from the cache, and writes
	// each one it compiles.
	CacheWritesThrough
	// CacheUnused is a compile under -u, which compiles the program twice, or
	// -c, whose objects no program links: it neither reads the cache nor
	// writes it.
	CacheUnused
)

// CacheUse reports how a compile under cfg uses the object cache: -u and -c
// use none, -v, -s and -d write through, and every other compile is served.
func (cfg *Config) CacheUse() CacheUse {
	switch {
	case cfg.Unused, cfg.DatOnly:
		return CacheUnused
	case cfg.Verbose, cfg.Symbols, cfg.Doc:
		return CacheWritesThrough
	}
	return CacheServes
}

// Parse reads args, which exclude the program name and --openspin, as the
// driver's first pass does. It returns ErrUsage for a command line the driver
// rejects. The files are settled by Resolve.
func Parse(args []string) (Config, error) {
	cfg := Config{EepromSize: DefaultEepromSize, Binary: true, Preprocess: true}
	inputGiven, outputGiven := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if cfg.Cache.take(args, &i) {
			if i >= len(args) {
				return Config{}, ErrUsage
			}
			continue
		}
		if !strings.HasPrefix(a, "-") {
			if inputGiven {
				return Config{}, ErrUsage
			}
			cfg.Input, inputGiven = a, true
			continue
		}
		var letter byte
		if len(a) > 1 {
			letter = a[1]
		}
		switch letter {
		case 'I', 'L', 'M', 'o', 'D':
			if letter == 'D' && !cfg.Preprocess {
				return Config{}, ErrUsage
			}
			value, ok := valueOf(args, &i)
			if !ok {
				return Config{}, ErrUsage
			}
			switch letter {
			case 'I', 'L':
				cfg.Includes = append(cfg.Includes, value)
			case 'M':
				if size, ok := scanDecimal(value); ok {
					if size < 0 || size > MaxEepromSize {
						return Config{}, ErrUsage
					}
					cfg.EepromSize = uint32(size)
				}
			case 'o':
				cfg.Output, outputGiven = value, true
			}
		case 'p':
			cfg.Preprocess = false
		case 'a':
			cfg.AltPreprocess = true
		case 't':
			cfg.Tree = true
		case 'f':
			cfg.FileList = true
		case 'b':
			cfg.Binary = true
		case 'c':
			cfg.DatOnly = true
		case 'd':
			cfg.Doc = true
		case 'e':
			cfg.Binary = false
		case 'q':
			cfg.Quiet = true
		case 'v':
			cfg.Verbose = true
		case 's':
			cfg.Symbols = true
		case 'u':
			cfg.Unused = true
		default:
			return Config{}, ErrUsage
		}
	}
	if !inputGiven {
		return Config{}, ErrUsage
	}
	if cfg.Tree || cfg.FileList || cfg.Symbols {
		cfg.Quiet = true
	}
	cfg.outputGiven = outputGiven
	return cfg, nil
}

// Resolve settles the input and output files of a command line Parse
// accepted. An input named with no extension that does not exist is the
// .spin file of that name when there is one, as on the unified command line;
// exists tells whether a file exists. With no -o, the output is the input cut
// after the dot of its first ".spin", with the image's extension; an input
// with no ".spin" is an *ExtensionError.
func (cfg *Config) Resolve(exists func(name string) bool) error {
	if filepath.Ext(cfg.Input) == "" && !exists(cfg.Input) && exists(cfg.Input+".spin") {
		cfg.Input += ".spin"
	}
	if cfg.outputGiven {
		return nil
	}
	cut := strings.Index(cfg.Input, ".spin")
	if cut < 0 {
		return &ExtensionError{Input: cfg.Input}
	}
	cfg.Output = cfg.Input[:cut+1] + cfg.imageExtension()
	return nil
}

// imageExtension is the extension of the image the options choose: the DAT
// sections win over the rest, then the binary or the EEPROM image.
func (cfg *Config) imageExtension() string {
	switch {
	case cfg.DatOnly:
		return "dat"
	case cfg.Binary:
		return "binary"
	}
	return "eeprom"
}

// valueOf returns the value of the option at args[*i]: the rest of the
// argument after its letter, or else the next argument, which it moves *i
// past. It reports false when there is neither.
func valueOf(args []string, i *int) (string, bool) {
	if rest := args[*i][2:]; rest != "" {
		return rest, true
	}
	*i++
	if *i >= len(args) {
		return "", false
	}
	return args[*i], true
}

// take records the cache option at args[*i] and reports whether there was
// one. --cache-dir with no value moves *i past the end of args.
func (c *Cache) take(args []string, i *int) bool {
	switch a := args[*i]; {
	case a == "-C" || a == "--cache":
		c.On = true
	case a == "--cache-clear":
		c.Clear = true
	case a == "--cache-verify":
		c.Verify = true
	case a == "--cache-dir":
		*i++
		if *i < len(args) {
			c.Dir = args[*i]
		}
	case strings.HasPrefix(a, "--cache-dir="):
		c.Dir = strings.TrimPrefix(a, "--cache-dir=")
	default:
		return false
	}
	return true
}

// scanDecimal reads s as sscanf's %d reads it: blanks, an optional sign and
// decimal digits, anything after them ignored. It returns the number, which
// saturates at the limits of an int64, and false when s has no digits, which
// leaves the size as it was. OpenSpin stores the number in an unsigned 32-bit
// size, so a number beyond 32 bits keeps its low bits alone.
func scanDecimal(s string) (int64, bool) {
	s = strings.TrimLeft(s, " \t\n\v\f\r")
	negative := strings.HasPrefix(s, "-")
	if negative || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	var n uint64
	saturated := false
	for _, c := range s[:end] {
		d := uint64(c - '0')
		if n > (math.MaxUint64-d)/10 {
			saturated = true
			break
		}
		n = n*10 + d
	}
	switch {
	case negative && (saturated || n > 1<<63):
		return math.MinInt64, true
	case negative:
		return -int64(n), true
	case saturated || n > math.MaxInt64:
		return math.MaxInt64, true
	}
	return int64(n), true
}

// Define is a symbol -D defines, with its value.
type Define struct {
	Name, Value string
}

// Defines reads args a second time, as the driver does once the banner is
// out, for the -D options. It passes over the value of every option that takes
// one as Parse does, so a word an earlier option took as its value ("-o -DX")
// is that option's value and not a define. Each symbol has the value "1", or
// none under the alternative rules. A -D at the end with no value is ErrUsage.
func Defines(args []string, alt bool) ([]Define, error) {
	value := "1"
	if alt {
		value = ""
	}
	var defines []Define
	for i := 0; i < len(args); i++ {
		var c Cache
		if c.take(args, &i) {
			continue
		}
		a := args[i]
		if len(a) < 2 || a[0] != '-' {
			continue
		}
		switch a[1] {
		case 'I', 'L', 'M', 'o':
			valueOf(args, &i)
		case 'D':
			name, ok := valueOf(args, &i)
			if !ok {
				return nil, ErrUsage
			}
			defines = append(defines, Define{Name: name, Value: value})
		}
	}
	return defines, nil
}

// Usage is the usage text, for the command invoked as program.
func Usage(program string) string {
	return "usage: " + program + `
         [ -h ]                 display this help
         [ -L or -I <path> ]    add a directory to the include path
         [ -o <path> ]          output filename
         [ -b ]                 output binary file format
         [ -e ]                 output eeprom file format
         [ -c ]                 output only DAT sections
         [ -d ]                 dump out doc mode
         [ -t ]                 output just the object file tree
         [ -f ]                 output a list of filenames for use in archiving
         [ -q ]                 quiet mode (suppress banner and non-error text)
         [ -v ]                 verbose output
         [ -p ]                 disable the preprocessor
         [ -a ]                 use alternative preprocessor rules
         [ -D <define> ]        add a define
         [ -M <size> ]          size of eeprom (up to 16777216 bytes)
         [ -s ]                 dump PUB & CON symbol information for top object
         [ -u ]                 enable unused method elimination
         <name.spin>            spin file to compile

`
}
