package p1run

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// OutName is the file a raw run's p1corpus.OutPlaceholder stands for: a
// name relative to the run's working folder, so no staging path ever reaches
// the compiler's output.
const OutName = "harness.out"

// openSpinOption is how OpenSpin spells one neutral term.
type openSpinOption struct {
	letter string // the option letter, without its dash
	valued bool   // the term's value follows as the next argument
}

// openSpinOptions spells every neutral term as OpenSpin's option
// (SpinSource/openspin.cpp:170-313). include is written -I; OpenSpin reads
// -I and -L alike (openspin.cpp:172-173).
var openSpinOptions = map[p1corpus.Term]openSpinOption{
	p1corpus.Quiet:           {letter: "q"},
	p1corpus.Unused:          {letter: "u"},
	p1corpus.Listing:         {letter: "v"},
	p1corpus.Doc:             {letter: "d"},
	p1corpus.Tree:            {letter: "t"},
	p1corpus.Files:           {letter: "f"},
	p1corpus.Symbols:         {letter: "s"},
	p1corpus.DatOnly:         {letter: "c"},
	p1corpus.Eeprom:          {letter: "e"},
	p1corpus.Binary:          {letter: "b"},
	p1corpus.NoPreprocessor:  {letter: "p"},
	p1corpus.AltPreprocessor: {letter: "a"},
	p1corpus.EepromSize:      {letter: "M", valued: true},
	p1corpus.Define:          {letter: "D", valued: true},
	p1corpus.Include:         {letter: "I", valued: true},
}

// rawLetters is every option letter OpenSpin reads, and whether it takes a
// value: the letters of openSpinOptions, and the two no term stands for, -L
// (a second spelling of -I) and -o (the output file). Any other letter, -h
// included, ends OpenSpin in its usage text (SpinSource/openspin.cpp:307-312).
var rawLetters = func() map[string]bool {
	letters := map[string]bool{"L": true, "o": true}
	for _, spec := range openSpinOptions {
		letters[spec.letter] = spec.valued
	}
	return letters
}()

// termOfLetter maps an option letter back to the term it stands for.
var termOfLetter = func() map[string]p1corpus.Term {
	terms := map[string]p1corpus.Term{}
	for term, spec := range openSpinOptions {
		terms[spec.letter] = term
	}
	return terms
}()

// ArgTerms returns the terms OpenSpin's arguments args name, in order. A
// valued letter's value, a file name, and a letter no term stands for (-L, -o,
// or one OpenSpin does not read) give none.
func ArgTerms(args []string) []p1corpus.Term {
	var terms []p1corpus.Term
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[0] != '-' {
			continue
		}
		letter := a[1:2]
		if rawLetters[letter] && len(a) == 2 {
			i++ // the value is the next argument
		}
		if term, ok := termOfLetter[letter]; ok {
			terms = append(terms, term)
		}
	}
	return terms
}

func spelling(o p1corpus.Option) (openSpinOption, error) {
	spec, ok := openSpinOptions[o.Term]
	if !ok {
		return openSpinOption{}, fmt.Errorf("term %q has no OpenSpin option", o.Term)
	}
	return spec, nil
}

// DefaultEepromSize is OpenSpin's eeprom size when no -M is given
// (PropellerCompiler/CompileSpin.h:31).
const DefaultEepromSize = 32768

// maxEepromSize is the largest -M OpenSpin accepts; a larger one ends it in
// its usage text (SpinSource/openspin.cpp:207-212).
const maxEepromSize = 16777216

// eepromSizeOf is the eeprom size a non-raw run gives OpenSpin: DefaultEepromSize
// as each of its eeprom-size values leaves it (scanSize). It is 0 when
// OpenSpin stops in its usage text, so no eeprom image can be derived for
// the run.
func eepromSizeOf(run p1corpus.Run) int {
	size := DefaultEepromSize
	for _, v := range run.Values(p1corpus.EepromSize) {
		var ok bool
		if size, ok = scanSize(v, size); !ok {
			return 0
		}
	}
	return size
}

// scanSize returns the eeprom size OpenSpin holds after reading the -M value
// s when it held size, as it reads it with sscanf's %d
// (SpinSource/openspin.cpp:206-212): blanks, an optional sign, then decimal
// digits, with anything after them ignored; a value with no digits leaves
// size as it was. The size is unsigned (PropellerCompiler/CompileSpin.h), so
// a negative value is above maxEepromSize. It reports false when OpenSpin
// stops in its usage text, the value being above maxEepromSize, or when the
// value has more digits than an int of OpenSpin's holds, where sscanf's
// result is not defined.
func scanSize(s string, size int) (int, bool) {
	s = strings.TrimLeft(s, " \t\n\v\f\r")
	negative := strings.HasPrefix(s, "-")
	if negative || strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	switch {
	case end == 0:
		return size, true
	case end > 9:
		return 0, false
	}
	n, _ := strconv.Atoi(s[:end])
	if n > maxEepromSize || negative && n != 0 {
		return 0, false
	}
	return n, true
}

// rawImage reads a raw run's arguments as OpenSpin's option loop does
// (SpinSource/openspin.cpp:165-333), for the options that decide the image
// it writes: -c (bDATonly, :279-281) wins over the rest (:343-373);
// otherwise the later of -b and -e decides (bBinary, :275-277 and :287-289;
// true by default, PropellerCompiler/CompileSpin.h); -M sets the eeprom size
// (:191-213, read by scanSize). -I, -L, -M, -o and -D take their value
// attached or as the next argument (:172-230, :240-258); -D after -p is a
// usage error (:259-264), as is an unknown letter or a bare dash (:307-312),
// a second file name (:317-322), a missing value or no file name (:327-333).
//
// ok is false when the arguments do not decide the image: they end OpenSpin
// in its usage text, so it writes nothing, or -M's value is one whose effect
// scanSize does not decide. Such a run's image is judged whole.
func rawImage(args []string) (format Format, size int, ok bool) {
	binary, datOnly, preprocessor, infile := true, false, true, false
	size = DefaultEepromSize
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			if infile {
				return "", 0, false
			}
			infile = true
			continue
		}
		var letter string
		if len(a) > 1 {
			letter = a[1:2]
		}
		valued, known := rawLetters[letter]
		if !known || letter == openSpinOptions[p1corpus.Define].letter && !preprocessor {
			return "", 0, false
		}
		if valued {
			val := a[2:]
			if val == "" {
				i++
				if i >= len(args) {
					return "", 0, false
				}
				val = args[i]
			}
			if letter == openSpinOptions[p1corpus.EepromSize].letter {
				var valid bool
				if size, valid = scanSize(val, size); !valid {
					return "", 0, false
				}
			}
			continue
		}
		switch letter {
		case openSpinOptions[p1corpus.NoPreprocessor].letter:
			preprocessor = false
		case openSpinOptions[p1corpus.Binary].letter:
			binary = true
		case openSpinOptions[p1corpus.Eeprom].letter:
			binary = false
		case openSpinOptions[p1corpus.DatOnly].letter:
			datOnly = true
		}
	}
	switch {
	case !infile:
		return "", 0, false
	case datOnly:
		return FormatDat, 0, true
	case binary:
		return FormatBinary, 0, true
	default:
		return FormatEeprom, size, true
	}
}

// OpenSpinArgs returns the arguments that make OpenSpin carry out run, in
// the run's working folder: each option in manifest order, a valued one as
// its letter followed by its value, then the top file. A raw run's
// arguments are its own, with OutName for the output placeholder.
func OpenSpinArgs(run p1corpus.Run) ([]string, error) {
	if run.Raw {
		return run.Argv(OutName), nil
	}
	args := make([]string, 0, 2*len(run.Options)+1)
	for _, o := range run.Options {
		spec, err := spelling(o)
		if err != nil {
			return nil, err
		}
		args = append(args, "-"+spec.letter)
		if spec.valued {
			args = append(args, o.Value)
		}
	}
	return append(args, run.Top), nil
}
