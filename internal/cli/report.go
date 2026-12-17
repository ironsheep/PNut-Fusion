package cli

import (
	"cmp"
	"io"
	"strconv"
	"strings"

	"github.com/ironsheep/PNut-Fusion/internal/cli/cmdline"
	"github.com/ironsheep/PNut-Fusion/internal/diag"
)

// reporter writes the command's messages about itself. The two kinds of
// line end differently, as pnut-ts writes them:
//
//   - Lines about the run (info, verbose and error messages) end with CRLF.
//     Info and verbose lines go to stdout, errors to stderr.
//   - A rejected command line is reported as commander reports it: the
//     error, and any suggestion, on stderr ending with LF; then on stdout a
//     CRLF, the pointer to --help ending with LF, and a CRLF.
//
// Quiet mode is not the reporter's business: the few lines -q suppresses
// are skipped by their callers.
type reporter struct {
	stdout, stderr io.Writer
	program        string // the name lines begin with; DefaultProgram when empty
	verbose        bool
	format         diag.Format // how diagnostic writes; PNut unless --diagnostics says gcc
}

// name is the program name the reporter's lines begin with.
func (r *reporter) name() string { return cmp.Or(r.program, DefaultProgram) }

// line writes "program: msg" and CRLF to w.
func (r *reporter) line(w io.Writer, msg string) {
	_, _ = io.WriteString(w, r.name()+": "+msg+"\r\n")
}

// info writes msg to stdout. It is shown with or without -q.
func (r *reporter) info(msg string) { r.line(r.stdout, msg) }

// verboseLine writes msg to stdout, marked as verbose output, when -v is on.
// An empty msg writes an empty line.
func (r *reporter) verboseLine(msg string) {
	if !r.verbose {
		return
	}
	if msg == "" {
		_, _ = io.WriteString(r.stdout, "\r\n")
		return
	}
	r.line(r.stdout, "Verbose- "+msg)
}

// enableVerbose announces verbose output and turns it on.
func (r *reporter) enableVerbose() {
	r.info("Verbose output is enabled")
	r.verbose = true
}

// error writes msg to stderr as an error.
func (r *reporter) error(msg string) { r.line(r.stderr, "ERROR- "+msg) }

// notice writes msg to stderr as a line about the run that is not an error:
// one that qualifies the diagnostics before it. It is shown with or without
// -q.
func (r *reporter) notice(msg string) { r.line(r.stderr, msg) }

// stoppedAfter is the line a compile cut off at its limit of n errors ends
// with: there are more errors than it reported.
func stoppedAfter(n int) string {
	return "Stopped after " + strconv.Itoa(n) + " errors; use --max-errors 0 to report them all"
}

// diagnostic writes a message about a source line to stderr in the format
// --diagnostics chose: its first line, then any facts it carries, each line
// ending with CRLF and carrying no program name.
func (r *reporter) diagnostic(d diag.Diagnostic) {
	_, _ = io.WriteString(r.stderr, strings.Join(d.Lines(r.format), "\r\n")+"\r\n")
}

// usageError reports a command line the option table rejected.
func (r *reporter) usageError(err *cmdline.UsageError) {
	msg := r.name() + ": error: " + err.Msg
	switch len(err.Suggestions) {
	case 0:
	case 1:
		msg += "\n(Did you mean " + err.Suggestions[0] + "?)"
	default:
		msg += "\n(Did you mean one of " + strings.Join(err.Suggestions, ", ") + "?)"
	}
	_, _ = io.WriteString(r.stderr, msg+"\n")
	_, _ = io.WriteString(r.stdout, "\r\n  (See --help for available options)\n\r\n")
}

// raw writes text to stdout unchanged: help and the argument dump, which
// carry their own LF line endings.
func (r *reporter) raw(text string) { _, _ = io.WriteString(r.stdout, text) }
