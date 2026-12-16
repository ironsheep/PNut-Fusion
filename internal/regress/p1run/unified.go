package p1run

import (
	"bytes"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// unifiedSwitch is how the unified command line asks for what one neutral
// term asks OpenSpin for.
type unifiedSwitch struct {
	word   string // the switch; "" when the term is dropped
	valued bool   // the term's value follows as the next argument
}

// unifiedSwitches translates the neutral terms to the unified command line.
// -d is dropped, since its document is not compared; -b is dropped, since it
// changes nothing that the unified run writes. -f, -s and -a have no unified
// form: their runs are not carried out on the unified command line.
var unifiedSwitches = map[p1corpus.Term]unifiedSwitch{
	p1corpus.Quiet:          {word: "-q"},
	p1corpus.Unused:         {word: "-u"},
	p1corpus.Listing:        {word: "-l"},
	p1corpus.Doc:            {},
	p1corpus.Tree:           {word: "--tree"},
	p1corpus.DatOnly:        {word: "--dat-only"},
	p1corpus.Eeprom:         {word: "-F"},
	p1corpus.Binary:         {},
	p1corpus.NoPreprocessor: {word: "--no-preprocess"},
	p1corpus.EepromSize:     {word: "-M", valued: true},
	p1corpus.Define:         {word: "-D", valued: true},
	p1corpus.Include:        {word: "-I", valued: true},
}

// UnifiedArgs returns the arguments that carry out run on the unified
// command line, in the run's working folder: the top first, then each option
// in manifest order as its unified switch, a valued one followed by its value.
// The top goes first because -D and -I take every word after them up to the
// next option. A raw run's arguments are translated word by word
// (UnifiedRawArgs). A term with no unified form is an error.
func UnifiedArgs(run p1corpus.Run) ([]string, error) {
	if run.Raw {
		return UnifiedRawArgs(run.Argv(OutName)), nil
	}
	args := []string{run.Top}
	for _, o := range run.Options {
		sw, ok := unifiedSwitches[o.Term]
		if !ok {
			return nil, fmt.Errorf("term %q has no unified switch", o.Term)
		}
		if sw.word == "" {
			continue
		}
		args = append(args, sw.word)
		if sw.valued {
			args = append(args, o.Value)
		}
	}
	return args, nil
}

// UnifiedRawArgs translates OpenSpin's arguments to the unified command line,
// word by word, reading them as OpenSpin does: an option is its letter, and a
// valued one (-I, -L, -M, -o, -D) takes the rest of its word or the next
// word. -L becomes -I and -o stays -o. The file names come first; a letter
// with no unified form, or no term, is kept as written, so the unified
// command line rejects what OpenSpin's rejects.
func UnifiedRawArgs(args []string) []string {
	var files, options []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[0] != '-' {
			if a == "-" {
				options = append(options, a)
			} else {
				files = append(files, a)
			}
			continue
		}
		letter := a[1:2]
		word := a
		if sw, ok := rawSwitch(letter); ok {
			if sw.word == "" {
				continue // a dropped letter takes no value
			}
			word = sw.word
		}
		options = append(options, word)
		if !rawLetters[letter] {
			continue // takes no value
		}
		if value := a[2:]; value != "" {
			options = append(options, value)
		} else if i+1 < len(args) {
			i++
			options = append(options, args[i])
		}
	}
	return append(files, options...)
}

// rawSwitch is the unified switch of OpenSpin's option letter: that of the
// term it stands for, -I for -L, and -o for -o. ok is false for a letter with
// no unified form.
func rawSwitch(letter string) (unifiedSwitch, bool) {
	switch letter {
	case "o":
		return unifiedSwitch{word: "-o", valued: true}, true
	case "L":
		return unifiedSwitches[p1corpus.Include], true
	}
	term, ok := termOfLetter[letter]
	if !ok {
		return unifiedSwitch{}, false
	}
	sw, ok := unifiedSwitches[term]
	return sw, ok
}

// UnifiedOutputs are the files a unified P1 run of top writes: the image
// (.binary, or .dat for --dat-only) and, with -F, the EEPROM image, each a
// slash path relative to the run's working folder. -o names the image
// instead, relative to the top's folder.
func UnifiedOutputs(top string, datOnly bool, output string) (image, eeprom string) {
	stem := strings.TrimSuffix(top, path.Ext(top))
	image = stem + ".binary"
	if datOnly {
		image = stem + ".dat"
	}
	if output != "" {
		image = output
		if !path.IsAbs(output) {
			image = path.Join(path.Dir(top), output)
		}
	}
	return image, stem + ".eeprom"
}

// ownUsageLines open PNut-Fusion's usage text under --openspin, which names
// the program as it is invoked, by either of its two names; openSpinUsageLine
// opens OpenSpin's.
var ownUsageLines = []string{"usage: pnuts --openspin\n", "usage: pnut-fusion --openspin\n"}

const openSpinUsageLine = "usage: openspin\n"

// OwnStderr is PNut-Fusion's stderr under --openspin as OpenSpin would have
// written it: the usage text names the program, and every other byte is the
// same. It is applied before PNut-Fusion's stderr is compared with a golden.
func OwnStderr(stderr []byte) []byte {
	lines := bytes.SplitAfter(stderr, []byte("\n"))
	for i, line := range lines {
		if slices.Contains(ownUsageLines, string(line)) {
			lines[i] = []byte(openSpinUsageLine)
		}
	}
	return bytes.Join(lines, nil)
}
