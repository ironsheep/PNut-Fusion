package cli

import (
	"fmt"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
)

// targetWords is what the words that choose the target asked for.
type targetWords struct {
	forced   bool           // -p1, -p2 or --openspin was given
	target   cmdline.Target // the chip they chose, when forced
	openSpin bool           // --openspin: the rest is OpenSpin's command line
}

// takeTargetWords takes -p1, -p2 and --openspin out of args, wherever they
// stand and however often, before any option is read, so that none of them
// is ever an option's value ("-D X -p1 t.spin2" defines X and compiles for
// P1). It returns what they chose and the arguments left, in order. -p1 with
// -p2, and --openspin with -p2, are refused.
func takeTargetWords(args []string) (targetWords, []string, *cmdline.UsageError) {
	var (
		words        targetWords
		rest         []string
		sawP1, sawP2 bool
	)
	for _, a := range args {
		switch a {
		case cmdline.P1Word:
			sawP1 = true
		case cmdline.P2Word:
			sawP2 = true
		case cmdline.OpenSpinWord:
			words.openSpin = true
		default:
			rest = append(rest, a)
		}
	}
	switch {
	case words.openSpin && sawP2:
		return targetWords{}, nil, conflict(cmdline.OpenSpinWord, cmdline.P2Word)
	case sawP1 && sawP2:
		return targetWords{}, nil, conflict(cmdline.P1Word, cmdline.P2Word)
	case words.openSpin || sawP1:
		words.forced, words.target = true, cmdline.P1
	case sawP2:
		words.forced, words.target = true, cmdline.P2
	}
	return words, rest, nil
}

// conflict refuses two words that cannot be given together, as commander
// words the refusal of two conflicting options.
func conflict(a, b string) *cmdline.UsageError {
	return &cmdline.UsageError{Msg: fmt.Sprintf("option '%s' cannot be used with option '%s'", a, b)}
}

// sourceExtension is the extension of a source file for t.
func sourceExtension(t cmdline.Target) string {
	if t == cmdline.P1 {
		return ".spin"
	}
	return ".spin2"
}

// spinTarget returns the chip a file's extension, in any case, says it is
// for; ok is false for an extension of neither chip.
func spinTarget(name string) (t cmdline.Target, ok bool) {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".spin2"):
		return cmdline.P2, true
	case strings.HasSuffix(lower, ".spin"):
		return cmdline.P1, true
	}
	return cmdline.P2, false
}

// targetOfAll returns P1 when every one of the files names is a .spin file, and
// P2 otherwise.
func targetOfAll(names []string) cmdline.Target {
	for _, name := range names {
		if t, _ := spinTarget(name); t != cmdline.P1 {
			return cmdline.P2
		}
	}
	if len(names) == 0 {
		return cmdline.P2
	}
	return cmdline.P1
}

// chooseTarget decides the chip of a command line read by the unified
// option table, before anything is printed:
//
//  1. a target word decides;
//  2. else the source file's extension: .spin is P1, .spin2 is P2;
//  3. else a source named with no extension is looked for as name.spin and
//     name.spin2: the one that exists decides, and when both exist the
//     command line is refused, naming both and the words that choose;
//  4. else, when no file decides (none named, or another extension), P2.
//
// A command line with several source files, which is refused, is P1 when all of
// them are .spin files.
func (s *session) chooseTarget(words targetWords) (cmdline.Target, *cmdline.UsageError) {
	if words.forced {
		return words.target, nil
	}
	name, named, ok := chooseSource(&s.opts)
	if !ok {
		return targetOfAll(s.opts.Operands), nil
	}
	if !named || name == "" {
		return cmdline.P2, nil
	}
	if t, ok := spinTarget(name); ok {
		return t, nil
	}
	if s.paths.Ext(name) != "" {
		return cmdline.P2, nil
	}
	p1File, p2File := name+sourceExtension(cmdline.P1), name+sourceExtension(cmdline.P2)
	switch p1, p2 := s.exists(p1File), s.exists(p2File); {
	case p1 && p2:
		return cmdline.P2, &cmdline.UsageError{Msg: fmt.Sprintf(
			"[%s] could be [%s] or [%s]; give %s to compile [%s] or %s to compile [%s]",
			name, p1File, p2File, cmdline.P1Word, p1File, cmdline.P2Word, p2File)}
	case p1:
		return cmdline.P1, nil
	}
	return cmdline.P2, nil
}
