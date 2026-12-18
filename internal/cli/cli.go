// Package cli implements the pnuts command line.
//
// Run is the whole program apart from os.Exit. It touches no process-global
// state (it never changes the working directory and never reads os.Args or
// the environment), so the regression harness can call it in-process, many
// times, with coverage.
package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/diag"
	p1compile "github.com/ironsheep/PNut-Fusion/internal/p1/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/p2/spin2"
)

// DefaultProgram is the name the command calls itself when its host does not
// say what it was invoked as.
const DefaultProgram = "pnuts"

// InvokedName is the name a command started as arg0 calls itself: the last
// element of the path, less a trailing ".exe" in any case. An empty arg0 gives
// DefaultProgram.
func InvokedName(arg0 string) string {
	name := filepath.Base(arg0)
	if len(name) > len(".exe") && strings.EqualFold(name[len(name)-len(".exe"):], ".exe") {
		name = name[:len(name)-len(".exe")]
	}
	if name == "." || name == string(filepath.Separator) {
		return DefaultProgram
	}
	return name
}

// Env holds what a single invocation reads from or writes to its host.
type Env struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Version string
	// Program is the name the command was invoked as (see InvokedName). It
	// prefixes every line the command writes about itself, and heads the
	// version line, the help and the banner. Empty means DefaultProgram.
	Program string
	// Built is when the source the binary was built from was committed;
	// the banner shows its date. Zero when the build carries no version
	// control information.
	Built time.Time
	// WorkDir is the directory relative paths are resolved against.
	// Empty means the process working directory. The compiler must use
	// this rather than os.Chdir so concurrent in-process runs stay isolated.
	WorkDir string
	// Clock reports the current time: the preprocessor's __DATE__ and
	// __TIME__ and the map file's Generated: line come from it. Run never
	// reads the process clock itself; the host supplies one (time.Now in
	// the command, a fixed instant in tests).
	Clock func() time.Time
	// VerifyReplays, when set, makes every compile check its replays of kept
	// block compiles against real compiles, and count them there. Tests set
	// it; the command does not.
	VerifyReplays *compile.ReplayCheck
	// Inspect, when set, makes every compile record its line tables, and is
	// given the result of each P2 build that compiles, before its outputs are
	// written. Tests set it to read what no output shows; the command does
	// not.
	Inspect func(*compile.Result)
	// InspectP1, when set, makes every P1 compile record its line tables, and
	// is given the result of each P1 compile that succeeds, before its
	// outputs are written. Tests set it; the command does not.
	InspectP1 func(*program.Result)
	// Forms makes every compile record the forms of the language it emits,
	// which the results Inspect and InspectP1 are given report (Result.Forms).
	// The object cache then serves nothing. Tests set it; the command does not.
	Forms bool
	// Analysis, when set, is given what the P2 build's compile names, for
	// dead-code removal (compile.Options.Analysis), its positions named as
	// the diagnostics name files when it names none itself. Tests set it; the
	// command does not.
	Analysis *compile.Analysis
	// AnalysisP1, when set, is given what a P1 build's compile names, for
	// dead-code removal (program.Config.Analysis), on either command line;
	// a build under -u, which compiles twice, is given none. Tests set it;
	// the command does not.
	AnalysisP1 *p1compile.Analysis
}

// program is the name env's command calls itself.
func (e Env) program() string { return cmp.Or(e.Program, DefaultProgram) }

// Run executes one invocation with args (excluding the program name) and
// returns the process exit code: 0 for success, 1 for any failure.
//
// The words that choose the target are taken out first (takeTargetWords).
// Under --openspin the rest is OpenSpin's command line (runOpenSpin).
// Otherwise a request for the version or for help is answered at once, and
// a command line the option table rejects is reported. Then the target is
// chosen (chooseTarget), and an option that target cannot honour is refused.
// The arguments are acted on in the order pnut-ts acts on them (see
// session), and when the build fails every output it may have left is
// removed, unless the build only failed to archive what it wrote.
func Run(args []string, env Env) int {
	report := &reporter{stdout: env.Stdout, stderr: env.Stderr, program: env.program()}
	words, rest, conflict := takeTargetWords(args)
	if conflict != nil {
		report.usageError(conflict)
		return 1
	}
	if words.openSpin {
		return runOpenSpin(rest, env)
	}
	opts, err := cmdline.Parse(rest)
	var usage *cmdline.UsageError
	switch {
	case errors.Is(err, cmdline.ErrVersion):
		report.raw(fmt.Sprintf("%s v%s (Spin2 v%d–v%d)\n",
			env.program(), env.Version, spin2.MinVersion, spin2.MaxVersion))
		return 0
	case errors.Is(err, cmdline.ErrHelp):
		report.raw(cmdline.Help(env.program(), env.Version))
		return 0
	case errors.As(err, &usage):
		report.usageError(usage)
		return 1
	case err != nil:
		report.usageError(&cmdline.UsageError{Msg: err.Error()})
		return 1
	}

	// A version flag anywhere in the arguments, even where it was read as
	// an option's value or an operand, ends the run quietly.
	if slices.Contains(rest, "-V") || slices.Contains(rest, "--version") {
		return 0
	}

	if opts.Diagnostics == cmdline.DiagnosticsGCC {
		report.format = diag.GCC
	}
	s := newSession(args, opts, env, report)
	target, refused := s.chooseTarget(words)
	if refused == nil {
		refused = opts.CheckFor(target)
	}
	if refused != nil {
		report.usageError(refused)
		return 1
	}
	s.target, s.forced = target, words.forced
	code := s.run()
	if code != 0 && !s.keepOutputs {
		s.removeOutputs()
	}
	return code
}
