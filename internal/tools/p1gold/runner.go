package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"
)

// result is what one OpenSpin invocation did, apart from files.
type result struct {
	exit   int
	stdout []byte
	stderr []byte
}

// runner runs OpenSpin with args in the working folder dir.
type runner interface {
	run(dir string, args []string) result
}

// runTimeout bounds one OpenSpin invocation; a compile that outlasts it
// reports exit code -1, which no golden can hold.
const runTimeout = 2 * time.Minute

// execRunner is the OpenSpin executable at path, run with env added to this
// process's environment.
type execRunner struct {
	path string
	env  []string
}

func (e execRunner) run(dir string, args []string) result {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, e.path, args...)
	cmd.Dir = dir
	if len(e.env) > 0 {
		cmd.Env = append(os.Environ(), e.env...)
	}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	exit := 0
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exit = exitErr.ExitCode()
			if exit < 0 {
				// Ended by a signal: the report says which, and whether it was
				// the time limit that sent it.
				stderr.WriteString("\n" + err.Error())
				if ctx.Err() != nil {
					stderr.WriteString(": " + ctx.Err().Error() + " after " + runTimeout.String())
				}
			}
		} else {
			exit = -1
			stderr.WriteString(err.Error())
		}
	}
	return result{exit: exit, stdout: stdout.Bytes(), stderr: stderr.Bytes()}
}
