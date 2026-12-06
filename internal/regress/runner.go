package regress

import (
	"bytes"
	"errors"
	"os/exec"

	"github.com/ironsheep/PNut-Fusion/internal/p2/compile"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// Result is what one compiler invocation produced, apart from files.
type Result struct {
	ExitCode int
	Stdout   []byte
	Stderr   []byte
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
}

// Name identifies the runner in test output.
func (InProcess) Name() string { return "in-process pnut-fusion" }

// Run calls cli.Run in dir through testkit, with captured output and
// testkit's fixed clock.
func (p InProcess) Run(dir string, args []string) Result {
	r := testkit.Invocation{Dir: dir, Version: "regress", VerifyReplays: p.VerifyReplays}.Run(args...)
	return Result{ExitCode: r.Code, Stdout: []byte(r.Stdout), Stderr: []byte(r.Stderr)}
}

// External runs a compiler executable. Pointed at the reference pnut-ts it
// proves the harness itself: every suite should pass against the compiler
// that produced the goldens.
type External struct{ Path string }

// Name identifies the runner in test output.
func (e External) Name() string { return e.Path }

// Run executes the binary in dir.
func (e External) Run(dir string, args []string) Result {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(e.Path, args...)
	cmd.Dir = dir
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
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
	return Result{ExitCode: code, Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
}
