package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
	"github.com/ironsheep/PNut-Fusion/internal/regress/p1run"
)

// runTimeout bounds one compile. OpenSpin finishes any OBEX program in well
// under a second; a run that takes longer is reported, not waited for.
const runTimeout = 2 * time.Minute

// compiler runs the pinned OpenSpin, alone or under strace.
type compiler struct {
	openspin string // absolute path of the OpenSpin binary
	strace   string // absolute path of strace
}

// outcome is what one run of OpenSpin did.
type outcome struct {
	exit   int
	stdout []byte
	stderr []byte
	image  []byte // the output image, when the run exited 0 and wrote it; nil otherwise
}

// equal reports whether two outcomes are byte for byte the same.
func (o outcome) equal(p outcome) bool {
	return o.exit == p.exit && bytes.Equal(o.stdout, p.stdout) && bytes.Equal(o.stderr, p.stderr) &&
		(o.image == nil) == (p.image == nil) && bytes.Equal(o.image, p.image)
}

// diff describes how p differs from o, for a report.
func (o outcome) diff(p outcome) string {
	var parts []string
	if o.exit != p.exit {
		parts = append(parts, fmt.Sprintf("exit %d against %d", o.exit, p.exit))
	}
	if !bytes.Equal(o.stdout, p.stdout) {
		parts = append(parts, fmt.Sprintf("stdout differs (%q against %q)", firstLine(o.stdout), firstLine(p.stdout)))
	}
	if !bytes.Equal(o.stderr, p.stderr) {
		parts = append(parts, "stderr differs")
	}
	if (o.image == nil) != (p.image == nil) || !bytes.Equal(o.image, p.image) {
		parts = append(parts, fmt.Sprintf("image differs (%d bytes against %d)", len(o.image), len(p.image)))
	}
	return strings.Join(parts, "; ")
}

// firstLine returns the first non-blank line of text, trimmed.
func firstLine(text []byte) string {
	for _, line := range strings.Split(string(text), "\n") {
		if s := strings.TrimSpace(line); s != "" {
			return s
		}
	}
	return ""
}

// compile carries out run in the working folder dir.
func (c compiler) compile(dir string, run p1corpus.Run) (outcome, error) {
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		return outcome{}, err
	}
	o, err := c.exec(dir, c.openspin, args)
	if err != nil {
		return outcome{}, err
	}
	return o, readImage(dir, run, &o)
}

// access is one file OpenSpin asked the system to open.
type access struct {
	path string // absolute, cleaned
	ok   bool   // the open succeeded
}

// trace carries out run in dir under strace and returns, beside the outcome,
// every file the compiler opened for reading, in order, successful or not.
// log is a file strace may write.
func (c compiler) trace(dir string, run p1corpus.Run, log string) (outcome, []access, error) {
	args, err := p1run.OpenSpinArgs(run)
	if err != nil {
		return outcome{}, nil, err
	}
	straceArgs := append([]string{"-f", "-qq", "-xx", "-o", log, "-e", "trace=openat", "--", c.openspin}, args...)
	o, err := c.exec(dir, c.strace, straceArgs)
	if err != nil {
		return outcome{}, nil, err
	}
	if err := readImage(dir, run, &o); err != nil {
		return outcome{}, nil, err
	}
	data, err := os.ReadFile(log)
	if err != nil {
		return outcome{}, nil, err
	}
	accesses, err := parseOpenat(data, dir)
	if err != nil {
		return outcome{}, nil, fmt.Errorf("strace log of %s: %w", run.Top, err)
	}
	return o, accesses, nil
}

// exec runs the program with args in dir and collects its outcome. A run that
// exits by a signal, or cannot start, is an error, never an outcome.
func (c compiler) exec(dir, program string, args []string) (outcome, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	o := outcome{stdout: stdout.Bytes(), stderr: stderr.Bytes()}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr) && exitErr.ExitCode() >= 0:
		o.exit = exitErr.ExitCode()
	default:
		return outcome{}, fmt.Errorf("%s %s in %s: %w", filepath.Base(program), strings.Join(args, " "), dir, err)
	}
	return o, nil
}

// readImage reads the image run writes when the run exited 0. OpenSpin writes
// its image only when the compile succeeds (SpinSource/openspin.cpp:427-444).
func readImage(dir string, run p1corpus.Run, o *outcome) error {
	if o.exit != 0 {
		return nil
	}
	names, err := p1run.NamesOf(run, p1run.Programs)
	if err != nil {
		return err
	}
	if names.Output == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(names.Output)))
	switch {
	case err == nil:
		o.image = data
	case errors.Is(err, os.ErrNotExist):
	default:
		return err
	}
	return nil
}

// reOpenat matches one openat line of strace -xx output: an optional pid, the
// directory argument, the path as hex escapes, the flags and the result.
var reOpenat = regexp.MustCompile(`^(?:\d+\s+)?openat\(([A-Z_]+|-?\d+), "((?:\\x[0-9a-f]{2})*)", ([A-Z_|]+)(?:, 0?\d+)?\)\s+=\s+(-?\d+)`)

// parseOpenat reads a strace -xx log and returns the opens for reading, in
// order. Relative paths are taken from dir, the run's working folder.
func parseOpenat(log []byte, dir string) ([]access, error) {
	var out []access
	sc := bufio.NewScanner(bytes.NewReader(log))
	sc.Buffer(make([]byte, 1<<16), 1<<24)
	for sc.Scan() {
		line := sc.Text()
		if !strings.Contains(line, "openat(") {
			continue
		}
		m := reOpenat.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("unexpected strace line %q", line)
		}
		if m[1] != "AT_FDCWD" {
			return nil, fmt.Errorf("openat relative to a descriptor: %q", line)
		}
		raw, err := hex.DecodeString(strings.ReplaceAll(m[2], `\x`, ""))
		if err != nil {
			return nil, err
		}
		flags := m[3]
		if strings.Contains(flags, "O_WRONLY") || strings.Contains(flags, "O_RDWR") {
			continue
		}
		result, err := strconv.Atoi(m[4])
		if err != nil {
			return nil, err
		}
		p := string(raw)
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		out = append(out, access{path: filepath.Clean(p), ok: result >= 0})
	}
	return out, sc.Err()
}

// The two messages with which OpenSpin reports a file it cannot open
// (PropellerCompiler/CompileSpin.cpp:233, :298 for an object, :342 for a DAT
// file), and the one with which it refuses a top whose name lacks ".spin"
// (SpinSource/openspin.cpp:351).
var (
	reMissingObject = regexp.MustCompile(`(?m)^(.*) : error : Can not find/open file\.\r?$`)
	reMissingDat    = regexp.MustCompile(`(?m)^Cannot find/open dat file: (.*) \r?$`)
)

const extensionRefusal = "ERROR: spinfile must have .spin extension"

// missing is a file OpenSpin reported it could not open.
type missing struct {
	name string // as OpenSpin printed it, relative to the working folder or an include folder
	dat  bool   // a DAT FILE input rather than an object
}

// missingFile returns the file a failed compile could not open, if that is why
// it failed.
func missingFile(stdout []byte) (missing, bool) {
	if m := reMissingObject.FindSubmatch(stdout); m != nil {
		return missing{name: string(m[1])}, true
	}
	if m := reMissingDat.FindSubmatch(stdout); m != nil {
		return missing{name: string(m[1]), dat: true}, true
	}
	return missing{}, false
}
