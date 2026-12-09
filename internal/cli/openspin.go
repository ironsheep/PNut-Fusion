package cli

import (
	"errors"
	"io"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/cli/openspinargs"
)

// The texts of a run under --openspin, which speaks as OpenSpin's driver
// does, in OpenSpin's two-line banner, under pnut-fusion's name.
const (
	openSpinTitle = "Propeller Spin/PASM Compiler 'pnut-fusion' (c) 2026 Iron Sheep Productions, LLC, Parallax Inc."
	openSpinUsage = programName + " " + cmdline.OpenSpinWord
)

// runOpenSpin carries out a command line given --openspin: args, the
// arguments less the words that choose the target, read as OpenSpin's driver
// reads them (package openspinargs). Its messages, their streams and its exit
// codes are the driver's. Every line ends with LF.
func runOpenSpin(args []string, env Env) int {
	out := func(s string) { _, _ = io.WriteString(env.Stdout, s) }
	banner := func() {
		out(openSpinTitle + "\n")
		out("Version " + env.Version + " Compiled on " + buildDate(env.Built) + "\n")
	}
	usage := func() int {
		banner()
		_, _ = io.WriteString(env.Stderr, openspinargs.Usage(openSpinUsage))
		return 1
	}

	cfg, err := openspinargs.Parse(args)
	if err == nil {
		err = cfg.Resolve(func(name string) bool { return existsIn(env.WorkDir, name) })
	}
	if ext, ok := errors.AsType[*openspinargs.ExtensionError](err); ok {
		out(ext.Error() + "\n")
		return usage()
	}
	if err != nil {
		return usage()
	}
	if !cfg.Quiet {
		banner()
		out("Compiling...\n" + cfg.Input + "\n")
	}
	if cfg.Preprocess {
		if _, err := openspinargs.Defines(args, cfg.AltPreprocess); err != nil {
			return usage()
		}
	}
	return p1Unavailable(env.Stderr, "\n")
}
