package cmdline

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrVersion is returned by Parse when -V or --version is read. It is
// returned at once, so an error earlier in the arguments wins over it and
// nothing after it is examined.
var ErrVersion = errors.New("version requested")

// ErrHelp is returned by Parse when -h or --help stands where an option
// could. Help is looked for once every argument has been read, so it wins
// over an unknown option anywhere in the line, but not over an error that
// stopped the reading.
var ErrHelp = errors.New("help requested")

// UsageError is a command line the option table rejects. Its message is
// the text after "error: " in the report.
type UsageError struct {
	Msg string
	// Suggestions are the long options closest to an unknown "--" option,
	// in the order they are offered; empty when none is close enough.
	Suggestions []string
}

func (e *UsageError) Error() string { return e.Msg }

// Parse reads args, which exclude the program name, against the option
// table. It returns the parsed options, or ErrVersion, ErrHelp or a
// *UsageError.
//
// Arguments are read from left to right:
//   - "--" ends the options; every later argument is an operand.
//   - An option that takes a value takes the next argument, whatever it
//     looks like ("-o -q" sets Output to "-q").
//   - A list option then goes on taking arguments up to the next one that
//     looks like an option (starts with "-" and is longer than "-").
//   - "--name=value" gives a value option its value; it is an unknown
//     option when the option takes none.
//   - "-abc" is read as "-a" followed by "-bc" when -a takes no value; a
//     value option takes the rest of the argument as its value ("-oFOO").
//     Such attached values never start a list.
//   - A repeated option replaces its value; a list option adds to it.
//   - Once an unknown option is seen, later operands are set aside with it,
//     while later known options still take effect.
//
// A missing value or a value outside the option's choices is reported at
// once, so the first such error in the line is the one reported. Unknown
// options are reported after the whole line is read, naming the first.
func Parse(args []string) (Options, error) {
	var (
		opts       Options
		unknown    []string // the first unknown option and every operand after it
		pastBad    bool     // an unknown option has been seen
		collecting *option  // a list option still taking values
	)
	queue := slices.Clone(args)

	for len(queue) > 0 {
		arg := queue[0]
		queue = queue[1:]

		if arg == "--" {
			if pastBad {
				unknown = append(unknown, arg)
				unknown = append(unknown, queue...)
			} else {
				opts.Operands = append(opts.Operands, queue...)
			}
			break
		}

		if collecting != nil && !optionLike(arg) {
			if err := collecting.take(&opts, arg); err != nil {
				return opts, err
			}
			continue
		}
		collecting = nil

		// An option named exactly.
		if opt := lookup(arg); opt != nil {
			switch {
			case opt.kind == versionKind:
				return opts, ErrVersion
			case opt.takesValue():
				if len(queue) == 0 {
					return opts, &UsageError{Msg: fmt.Sprintf("option '%s' argument missing", opt.flags())}
				}
				value := queue[0]
				queue = queue[1:]
				if err := opt.take(&opts, value); err != nil {
					return opts, err
				}
				if opt.kind == listKind {
					collecting = opt
				}
			default:
				opt.set(&opts, "")
			}
			continue
		}

		// A cluster of short options, or a short option with its value attached.
		if len(arg) > 2 && arg[0] == '-' && arg[1] != '-' {
			if opt := lookup(arg[:2]); opt != nil {
				switch {
				case opt.kind == versionKind:
					return opts, ErrVersion
				case opt.takesValue():
					if err := opt.take(&opts, arg[2:]); err != nil {
						return opts, err
					}
				default:
					opt.set(&opts, "")
					queue = slices.Insert(queue, 0, "-"+arg[2:])
				}
				continue
			}
		}

		// A long option with its value attached: --name=value.
		if name, value, ok := strings.Cut(arg, "="); ok && strings.HasPrefix(name, "--") && len(name) > 2 {
			if opt := lookup(name); opt != nil && opt.takesValue() {
				if err := opt.take(&opts, value); err != nil {
					return opts, err
				}
				continue
			}
		}

		if optionLike(arg) {
			pastBad = true
		}
		if pastBad {
			unknown = append(unknown, arg)
		} else {
			opts.Operands = append(opts.Operands, arg)
		}
	}

	if slices.ContainsFunc(unknown, helpOption().is) {
		return opts, ErrHelp
	}
	if len(unknown) > 0 {
		return opts, &UsageError{
			Msg:         fmt.Sprintf("unknown option '%s'", unknown[0]),
			Suggestions: suggest(unknown[0]),
		}
	}
	return opts, nil
}

// optionLike reports whether arg is written as an option: a "-" followed
// by at least one character.
func optionLike(arg string) bool {
	return len(arg) > 1 && arg[0] == '-'
}

// lookup returns the option that arg names exactly, or nil. Help is never
// found here: it is recognised among the unknown arguments instead.
func lookup(arg string) *option {
	for i := range table {
		if table[i].kind != helpKind && table[i].is(arg) {
			return &table[i]
		}
	}
	return nil
}

// helpOption returns the table's help row.
func helpOption() *option {
	i := slices.IndexFunc(table, func(opt option) bool { return opt.kind == helpKind })
	return &table[i]
}

// take records value for the option, refusing one outside its choices.
func (opt *option) take(o *Options, value string) error {
	if opt.choices != nil && !slices.Contains(opt.choices, value) {
		return &UsageError{Msg: fmt.Sprintf("option '%s' argument '%s' is invalid. Allowed choices are %s.",
			opt.flags(), value, strings.Join(opt.choices, ", "))}
	}
	opt.set(o, value)
	return nil
}
