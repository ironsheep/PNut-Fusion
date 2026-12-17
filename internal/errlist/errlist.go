// Package errlist keeps the errors one compile of a program reports, for
// either chip: in the order the compile finds them, each distinct error once,
// up to the limit --max-errors sets.
//
// A compile that reports its first error alone, the default, has no
// collector. A nil *Collector hands every error straight back to its caller,
// so such a compile ends at its first error by the path it has always taken,
// and does no more work than a compile that knows nothing of this package.
//
// A compile that goes on past an error reports it to its Collector with Add,
// and goes on only when Add returns nil. Any other return is the error the
// compile ends with: the compile returns it, unchanged, as it returns any
// error. Its entry point hands what it ends with to Err, which makes the
// compile's error: nil, the single error it was given, or a *List.
package errlist

import (
	"errors"
	"slices"
	"strings"
)

// Placed is an error about a line of a file: the kind of error a Collector
// records. An error that is not Placed (a failure to read the cache, an
// error whose messages are already printed) ends the compile when it is
// reported.
type Placed interface {
	error
	// Place names the file the error is reported in, as the compile names
	// files (a document's number, a file's name), the line there, and the
	// column in the line, from 1, or 0 for an error that has none.
	Place() (file string, line, column int)
}

// ErrRecorded is the error of a part of a compile that could not finish
// because of errors its Collector holds already: an object whose child
// failed, for one. It says that part failed, and adds nothing to the list.
var ErrRecorded = errors.New("errors recorded")

// Policy is what a compile is told about the errors it reports beyond its
// first. A compile given no Policy reports its first error alone.
type Policy struct {
	// Max is the most distinct errors the compile reports, as --max-errors
	// gives it: 0 for no limit, and 1 for the first error alone, which is a
	// compile given no Policy.
	Max int
	// Report, when set, is given each error as it is recorded, in order, so
	// the errors can be printed as they are found. Without it they are read
	// from the List the compile ends with.
	Report func(error)
}

// Collector is the errors of one compile. It is used from one goroutine.
type Collector struct {
	max    int // the most errors recorded; 0 for no limit
	report func(error)
	errs   []error
	seen   map[key]struct{}
	// stopped is set once the collector has ended the compile; every error
	// after that is the compile unwinding.
	stopped bool
	more    bool  // it ended at an error past the limit
	end     error // it ended at an error it could not record
	// cascade, when set, says an error is one an error already recorded caused.
	cascade func(error) bool
}

// key is what makes two errors the same report: their place, to the column,
// and their text. A block compiled again finds its error at the same column;
// two names on one line with the same error are two errors.
type key struct {
	file         string
	line, column int
	msg          string
}

// New returns the collector of a compile given p. It is nil for no Policy
// and for a Max of 1: the compile ends at its first error.
func New(p *Policy) *Collector {
	if p == nil || p.Max == 1 {
		return nil
	}
	return &Collector{max: max(p.Max, 0), report: p.Report, seen: make(map[key]struct{})}
}

// Cascade sets how the collector knows an error that an error already recorded
// caused, which Add drops: the compile's account of the elements it could not
// read, that every error found at one is the error recorded for it. It is for
// a compile to set once, before it adds an error; a nil collector ignores it.
func (c *Collector) Cascade(is func(error) bool) {
	if c != nil {
		c.cascade = is
	}
}

// Add reports err, an error the compile can go on from, and returns nil when
// the compile is to go on; otherwise it returns the error the compile is to
// end with, which the caller returns as it would return err.
//
//   - With no collector the compile ends at err: Add returns it.
//   - Once the collector has ended the compile, every error is the compile
//     unwinding, and Add returns it as it is.
//   - ErrRecorded is already in the list: the compile goes on.
//   - An error the Cascade says an earlier error caused is dropped, and the
//     compile goes on.
//   - An error that is not Placed ends the compile there.
//   - An error with the place, to the column, and the text of one recorded is
//     the same report, made again (a block compiled twice): it is dropped,
//     and the compile goes on.
//   - An error past the limit is left out, and ends the compile: the list
//     then says there are more.
//   - Any other error is recorded, given to the Policy's Report, and the
//     compile goes on.
func (c *Collector) Add(err error) error {
	switch {
	case c == nil, c.stopped:
		return err
	case errors.Is(err, ErrRecorded):
		return nil
	case c.cascade != nil && c.cascade(err):
		return nil
	}
	p, ok := errors.AsType[Placed](err)
	if !ok {
		c.stopped, c.end = true, err
		return err
	}
	file, line, column := p.Place()
	k := key{file: file, line: line, column: column, msg: err.Error()}
	if _, dup := c.seen[k]; dup {
		return nil
	}
	if c.max > 0 && len(c.errs) == c.max {
		c.stopped, c.more = true, true
		return err
	}
	c.seen[k] = struct{}{}
	c.errs = append(c.errs, err)
	if c.report != nil {
		c.report(err)
	}
	return nil
}

// Stop reports err as Add does, and ends the compile there whatever the
// limit leaves room for: err is one past which nothing more can be found. It
// returns the error the compile is to end with.
func (c *Collector) Stop(err error) error {
	if back := c.Add(err); back != nil {
		return back
	}
	c.stopped = true
	return err
}

// Held reports whether the collector has recorded an error. A compile with no
// collector holds none: its first error ends it.
func (c *Collector) Held() bool { return c != nil && len(c.errs) > 0 }

// Err is the error a compile ends with, given err, the error its run ended
// at, or nil when it ran to its end. An err the collector has not seen (not
// the compile unwinding, and not ErrRecorded) is reported first, with Stop.
// Then:
//
//   - with no collector, it is err;
//   - with nothing recorded, it is nil, or the error that was not Placed;
//   - otherwise it is a *List of every error recorded.
func (c *Collector) Err(err error) error {
	if c == nil {
		return err
	}
	if err != nil && !c.stopped && !errors.Is(err, ErrRecorded) {
		_ = c.Stop(err)
	}
	if len(c.errs) == 0 {
		return c.end
	}
	return &List{Errs: slices.Clone(c.errs), More: c.more, Stopped: c.stopped, End: c.end}
}

// List is the error of a compile that recorded its errors: each of them, in
// the order the compile found them. A List is handled as a whole: it does not
// unwrap to the errors it holds.
type List struct {
	Errs []error
	// More is set when the compile ended at an error past the limit, which
	// it left out: there are more errors than the list holds.
	More bool
	// Stopped is set when collection ended at an error, and nothing after it
	// was looked at: an error past the limit, one nothing more can be found
	// after (Collector.Stop), the error the compile's run ended at (Err), or
	// End. It is clear when the compile went on to the end of the program
	// past every error it recorded, whatever parts of it those errors left
	// unfinished (ErrRecorded).
	Stopped bool
	// End is the error, not Placed, the compile ended at, which is reported
	// after the list, as it is reported alone; nil when there is none.
	End error
}

func (l *List) Error() string {
	texts := make([]string, 0, len(l.Errs)+1)
	for _, err := range l.Errs {
		texts = append(texts, err.Error())
	}
	if l.End != nil {
		texts = append(texts, l.End.Error())
	}
	return strings.Join(texts, "\n")
}
