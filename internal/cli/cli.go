// Package cli implements the pnut-fusion command line.
//
// Run is the whole program apart from os.Exit. It touches no process-global
// state (it never changes the working directory and never reads os.Args), so
// the regression harness can call it in-process, many times, with coverage.
package cli

import (
	"fmt"
	"io"
	"time"
)

// Env holds what a single invocation reads from or writes to its host.
type Env struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Version string
	// WorkDir is the directory relative paths are resolved against.
	// Empty means the process working directory. The compiler must use
	// this rather than os.Chdir so concurrent in-process runs stay isolated.
	WorkDir string
	// Clock reports the current time: the preprocessor's __DATE__ and
	// __TIME__ and the map file's Generated: line come from it. Run never
	// reads the process clock itself; the host supplies one (time.Now in
	// the command, a fixed instant in tests).
	Clock func() time.Time
}

// Run executes one invocation with args (excluding the program name) and
// returns the process exit code.
//
// This is a Phase 1 placeholder: only --version is implemented. The full
// pnut-ts-compatible option set arrives with the P2 port.
func Run(args []string, env Env) int {
	for _, arg := range args {
		if arg == "-V" || arg == "--version" {
			_, _ = fmt.Fprintf(env.Stdout, "v%s\n", env.Version)
			return 0
		}
	}
	_, _ = fmt.Fprintln(env.Stderr, "pnut-fusion: compiler not implemented yet")
	return 1
}
