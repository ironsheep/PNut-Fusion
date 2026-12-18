package regress

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Result is what one compiler invocation produced, apart from files.
type Result struct {
	ExitCode int
	Stdout   []byte
	Stderr   []byte
	// Built is the result of the build's P2 compile, with its line tables,
	// when the runner compiled in-process and the compile succeeded; nil
	// otherwise. BuiltP1 is the same of a P1 compile.
	Built   *compile.Result
	BuiltP1 *program.Result
}

// Runner invokes a compiler with a command line, in a working directory.
type Runner interface {
	Name() string
	Run(dir string, args []string) Result
}

// InProcess runs the Go compiler by calling cli.Run directly. This is the
// normal mode: it is fast and its execution counts toward coverage.
type InProcess struct {
	// VerifyReplays, when set, makes every compile check its replays of kept
	// block compiles against real compiles, and count them there.
	VerifyReplays *compile.ReplayCheck
	// Bare, when set, compiles as the command does: no line tables are
	// recorded, and Result.Built and Result.BuiltP1 stay nil.
	Bare bool
	// Forms makes every compile record the names and forms of the language it
	// emits (Forms of the two results). Such a compile is served nothing from a
	// cache.
	Forms bool
}

// Name identifies the runner in test output.
func (InProcess) Name() string { return "in-process pnuts" }

// Run calls cli.Run in dir through testkit, with captured output and
// testkit's fixed clock, and keeps the result of the compile.
func (p InProcess) Run(dir string, args []string) Result {
	var built *compile.Result
	var builtP1 *program.Result
	inv := testkit.Invocation{Dir: dir, Version: "regress", VerifyReplays: p.VerifyReplays, Forms: p.Forms}
	if !p.Bare {
		inv.Inspect = func(res *compile.Result) { built = res }
		inv.InspectP1 = func(res *program.Result) { builtP1 = res }
	}
	r := inv.Run(args...)
	return Result{ExitCode: r.Code, Stdout: []byte(r.Stdout), Stderr: []byte(r.Stderr), Built: built, BuiltP1: builtP1}
}

// ownPrograms are how the -V line of PNut-Fusion's binary begins, by the name
// it was started as: pnuts, or its alias pnut-fusion. They are what tells our
// binary from a reference compiler, whatever kind of Runner drives it.
var ownPrograms = []string{"pnuts v", "pnut-fusion v"}

// ownership is implemented by a Runner that knows whether it drives
// PNut-Fusion's own compiler or a reference.
type ownership interface{ IsOwn() bool }

// isOwn reports whether runner drives PNut-Fusion's compiler: the declared
// differences apply to it, the P1 area and class lists enable its runs, and its
// P1 runs are sent with --openspin first. A runner that does not say is a
// reference.
func isOwn(runner Runner) bool {
	o, ok := runner.(ownership)
	return ok && o.IsOwn()
}

// IsOwn reports true: the in-process runner is PNut-Fusion's compiler.
func (InProcess) IsOwn() bool { return true }

// Identified is a Runner whose compiler has been asked for -V.
type Identified struct {
	Runner
	// Own is true when the compiler reported itself as PNut-Fusion.
	Own bool
}

// IsOwn reports whether the compiler printed a PNut-Fusion version line.
func (i Identified) IsOwn() bool { return i.Own }

// Identify asks runner's compiler for -V and returns it marked as ours or as a
// reference by what it printed. A runner that already says which it is is
// returned as it is.
func Identify(runner Runner) Runner {
	if _, ok := runner.(ownership); ok {
		return runner
	}
	r := runner.Run("", []string{"-V"})
	line := strings.TrimSpace(string(r.Stdout))
	own := slices.ContainsFunc(ownPrograms, func(p string) bool { return strings.HasPrefix(line, p) })
	return Identified{Runner: runner, Own: r.ExitCode == 0 && own}
}

// External runs a compiler executable. Pointed at the reference pnut-ts it
// proves the harness itself: every suite should pass against the compiler
// that produced the goldens.
type External struct {
	Path string
	// Limit bounds one run; zero means RunLimit.
	Limit time.Duration
}

// RunLimit bounds one compile by an external compiler. The slowest compile
// of any corpus, pnut-ts building the oversized image of
// EXCEPT/gen_err_f_image_m491, takes about 17 seconds, so a run that reaches
// ten times that is stuck: it is killed, and its case fails by name instead
// of holding the suite until the test binary's own timeout.
const RunLimit = 3 * time.Minute

// killGrace is how long a killed compiler's output pipes may stay open, held
// by a process it started, before they are closed and the run returns.
const killGrace = 5 * time.Second

// Name identifies the runner in test output.
func (e External) Name() string { return e.Path }

// Run executes the binary in dir. A run that outlasts its limit is killed
// and returns exit code -1, which no golden holds, with the reason on
// stderr.
func (e External) Run(dir string, args []string) Result {
	limit := cmp.Or(e.Limit, RunLimit)
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, e.Path, args...)
	cmd.Dir = dir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	cmd.WaitDelay = killGrace
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else {
			code = -1
			stderr.WriteString(err.Error())
		}
	}
	if ctx.Err() != nil {
		code = -1
		fmt.Fprintf(&stderr, "\nkilled: still running after the %v limit", limit)
	}
	return Result{ExitCode: code, Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
}
