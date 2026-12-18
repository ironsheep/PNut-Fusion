package errlist_test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// placed is an error at a column of a line of a file.
type placed struct {
	file         string
	line, column int
	msg          string
}

func (e *placed) Error() string                          { return e.msg }
func (e *placed) Place() (file string, line, column int) { return e.file, e.line, e.column }

// at is an error at the first column of a line.
func at(file string, line int, msg string) error { return &placed{file, line, 1, msg} }

// atColumn is an error at a column of a line.
func atColumn(file string, line, column int, msg string) error {
	return &placed{file, line, column, msg}
}

// texts are the places and texts of errs, as "file:line:text".
func texts(errs []error) []string {
	var out []string
	for _, err := range errs {
		p, ok := errors.AsType[errlist.Placed](err)
		if !ok {
			out = append(out, "?:"+err.Error())
			continue
		}
		file, line, _ := p.Place()
		out = append(out, file+":"+strconv.Itoa(line)+":"+err.Error())
	}
	return out
}

// list is the *List err must be.
func list(t *testing.T, err error) *errlist.List {
	t.Helper()
	l, ok := errors.AsType[*errlist.List](err)
	if !ok {
		t.Fatalf("error %v (%T), want a *errlist.List", err, err)
	}
	return l
}

// With no collector, which a compile given no Policy or a Max of 1 has, every
// error is handed back: the compile ends at its first error, and the error it
// ends with is that error itself, not a list.
func TestNoCollectorEndsAtTheFirstError(t *testing.T) {
	for name, p := range map[string]*errlist.Policy{"no policy": nil, "max 1": {Max: 1}} {
		c := errlist.New(p)
		if c != nil {
			t.Fatalf("%s: a collector, want none", name)
		}
		first := at("a", 3, "boom")
		if got := c.Add(first); !errors.Is(got, first) {
			t.Errorf("%s: Add returned %v, want the error itself", name, got)
		}
		if got := c.Stop(first); !errors.Is(got, first) {
			t.Errorf("%s: Stop returned %v, want the error itself", name, got)
		}
		if c.Held() {
			t.Errorf("%s: holds an error", name)
		}
		if got := c.Err(first); !errors.Is(got, first) {
			t.Errorf("%s: Err returned %v, want the error itself", name, got)
		}
		if got := c.Err(nil); got != nil {
			t.Errorf("%s: Err(nil) = %v", name, got)
		}
	}
}

// Errors are kept in the order they were found, never sorted by place, and
// each is given to Report once, as it is recorded.
func TestErrorsAreKeptInTheOrderFound(t *testing.T) {
	var reported []error
	c := errlist.New(&errlist.Policy{Max: 0, Report: func(err error) { reported = append(reported, err) }})
	for _, err := range []error{at("kid", 5, "B"), at("kid", 2, "A"), at("top", 9, "D"), at("top", 1, "C")} {
		if got := c.Add(err); got != nil {
			t.Fatalf("Add(%v) = %v, want nil: no limit", err, got)
		}
	}
	want := []string{"kid:5:B", "kid:2:A", "top:9:D", "top:1:C"}
	if got := texts(reported); !slices.Equal(got, want) {
		t.Errorf("reported %q, want %q", got, want)
	}
	l := list(t, c.Err(nil))
	if got := texts(l.Errs); !slices.Equal(got, want) {
		t.Errorf("list %q, want %q", got, want)
	}
	if l.More || l.Stopped || l.End != nil {
		t.Errorf("a compile that ran to its end: More %v, Stopped %v, End %v", l.More, l.Stopped, l.End)
	}
}

// An error with the file, line and text of one recorded is the same report
// made again, as a block compiled twice makes it: it is dropped, is not
// reported, and does not count toward the limit. An error that differs in any
// one of the three is another error.
func TestTheSameErrorIsRecordedOnce(t *testing.T) {
	n := 0
	c := errlist.New(&errlist.Policy{Max: 4, Report: func(error) { n++ }})
	for _, err := range []error{
		at("top", 4, "Expected a term"),
		at("top", 4, "Expected a term"),  // a block compiled again
		at("top", 4, "Expected a term"),  // and again
		at("top", 5, "Expected a term"),  // another line
		at("kid", 4, "Expected a term"),  // another file
		at("top", 4, "Undefined symbol"), // another text
	} {
		if got := c.Add(err); got != nil {
			t.Fatalf("Add(%v) = %v, want nil", err, got)
		}
	}
	want := []string{"top:4:Expected a term", "top:5:Expected a term", "kid:4:Expected a term", "top:4:Undefined symbol"}
	if got := texts(list(t, c.Err(nil)).Errs); !slices.Equal(got, want) {
		t.Errorf("list %q, want %q", got, want)
	}
	if n != len(want) {
		t.Errorf("reported %d times, want %d", n, len(want))
	}
}

// The column is part of an error's place. A block compiled again finds its
// error at the same column, which is the same report, dropped; two names on
// one line that each fail with the same text are two errors, both kept.
func TestTheColumnTellsTwoErrorsOnALineApart(t *testing.T) {
	c := errlist.New(&errlist.Policy{})
	for _, err := range []error{
		atColumn("top", 4, 7, "Undefined symbol"),
		atColumn("top", 4, 7, "Undefined symbol"), // the block compiled again
		atColumn("top", 4, 15, "Undefined symbol"),
	} {
		if got := c.Add(err); got != nil {
			t.Fatalf("Add(%v) = %v, want nil", err, got)
		}
	}
	var columns []int
	for _, err := range list(t, c.Err(nil)).Errs {
		p, ok := errors.AsType[errlist.Placed](err)
		if !ok {
			t.Fatalf("%v (%T) is not placed", err, err)
		}
		_, _, column := p.Place()
		columns = append(columns, column)
	}
	if want := []int{7, 15}; !slices.Equal(columns, want) {
		t.Errorf("errors at columns %v, want %v", columns, want)
	}
}

// With a limit of N, the compile goes on through its Nth error and ends at the
// (N+1)th distinct one, which is left out and not reported: the list holds N,
// and says there are more. A repeat of a recorded error after the Nth is not
// the (N+1)th.
func TestTheErrorPastTheLimitEndsTheCompile(t *testing.T) {
	var reported []error
	c := errlist.New(&errlist.Policy{Max: 2, Report: func(err error) { reported = append(reported, err) }})
	if got := c.Add(at("f", 1, "one")); got != nil {
		t.Fatalf("first: %v", got)
	}
	if got := c.Add(at("f", 2, "two")); got != nil {
		t.Fatalf("second, the limit: %v, want nil: the compile goes on to find whether there are more", got)
	}
	if got := c.Add(at("f", 1, "one")); got != nil {
		t.Fatalf("a repeat at the limit: %v, want nil", got)
	}
	third := at("f", 3, "three")
	if got := c.Add(third); !errors.Is(got, third) {
		t.Fatalf("third, past the limit: %v, want the error back, ending the compile", got)
	}
	// The compile unwinds: whatever it reports now comes straight back.
	if got := c.Add(errlist.ErrRecorded); !errors.Is(got, errlist.ErrRecorded) {
		t.Errorf("unwinding: Add returned %v", got)
	}
	l := list(t, c.Err(third))
	if got, want := texts(l.Errs), []string{"f:1:one", "f:2:two"}; !slices.Equal(got, want) {
		t.Errorf("list %q, want %q", got, want)
	}
	if !l.More || !l.Stopped || l.End != nil {
		t.Errorf("More %v, Stopped %v, End %v; want more, stopped, no end", l.More, l.Stopped, l.End)
	}
	if len(reported) != 2 {
		t.Errorf("reported %q: the error past the limit must not be", texts(reported))
	}
}

// Exactly N errors under a limit of N is a whole list: nothing says there are
// more.
func TestExactlyTheLimitIsAWholeList(t *testing.T) {
	c := errlist.New(&errlist.Policy{Max: 2})
	_ = c.Add(at("f", 1, "one"))
	_ = c.Add(at("f", 2, "two"))
	if l := list(t, c.Err(nil)); l.More || len(l.Errs) != 2 {
		t.Errorf("%d errors, More %v; want 2, no more", len(l.Errs), l.More)
	}
}

// An error that is not Placed ends the compile where it is met: it is not
// recorded, and the list carries it as its End. Alone, it is the compile's
// error as it is.
func TestAnErrorWithNoPlaceEndsTheCompile(t *testing.T) {
	cache := errors.New("cache folder unreadable")
	c := errlist.New(&errlist.Policy{})
	_ = c.Add(at("f", 1, "one"))
	if got := c.Add(cache); !errors.Is(got, cache) {
		t.Fatalf("Add returned %v, want the error back", got)
	}
	if got := c.Add(at("f", 2, "two")); got == nil {
		t.Errorf("an error after the end was recorded")
	}
	l := list(t, c.Err(cache))
	if got, want := texts(l.Errs), []string{"f:1:one"}; !slices.Equal(got, want) || !errors.Is(l.End, cache) || !l.Stopped || l.More {
		t.Errorf("list %q, End %v, Stopped %v, More %v", got, l.End, l.Stopped, l.More)
	}

	c = errlist.New(&errlist.Policy{})
	if got := c.Err(cache); !errors.Is(got, cache) {
		t.Errorf("alone: Err returned %v, want the error as it is", got)
	}
}

// The text of a list is its errors, one to a line, then the error the compile
// ended at.
func TestAListTextEndsWithTheEndError(t *testing.T) {
	cache := errors.New("cache folder unreadable")
	c := errlist.New(&errlist.Policy{})
	_ = c.Add(at("f", 1, "one"))
	_ = c.Add(cache)
	l := list(t, c.Err(cache))
	if got, want := l.Error(), "one\ncache folder unreadable"; got != want {
		t.Errorf("list text %q, want %q", got, want)
	}
}

// Stop records an error past which nothing can be found, and ends the compile
// whatever room the limit leaves; at the limit it is the error past it.
func TestStopEndsTheCompileAtABarrier(t *testing.T) {
	c := errlist.New(&errlist.Policy{})
	barrier := at("f", 7, "Unterminated comment")
	if got := c.Stop(barrier); !errors.Is(got, barrier) {
		t.Fatalf("Stop returned %v, want the error back", got)
	}
	if got := c.Add(at("f", 9, "later")); got == nil {
		t.Errorf("an error after the barrier was recorded")
	}
	l := list(t, c.Err(barrier))
	if got, want := texts(l.Errs), []string{"f:7:Unterminated comment"}; !slices.Equal(got, want) || !l.Stopped || l.More {
		t.Errorf("list %q, Stopped %v, More %v; want the barrier, stopped, no more", got, l.Stopped, l.More)
	}

	c = errlist.New(&errlist.Policy{Max: 2})
	_ = c.Add(at("f", 1, "one"))
	_ = c.Add(at("f", 2, "two"))
	_ = c.Stop(barrier)
	if l := list(t, c.Err(barrier)); len(l.Errs) != 2 || !l.More {
		t.Errorf("a barrier past the limit: %q, More %v; want two and more", texts(l.Errs), l.More)
	}
}

// ErrRecorded, the failure of a part whose errors are held, adds nothing and
// does not stop the compile; Held tells a compile that it has errors.
func TestRecordedAddsNothing(t *testing.T) {
	c := errlist.New(&errlist.Policy{})
	if c.Held() {
		t.Errorf("a new collector holds an error")
	}
	_ = c.Add(at("kid", 2, "one"))
	if !c.Held() {
		t.Errorf("Held is false with an error recorded")
	}
	if got := c.Add(errlist.ErrRecorded); got != nil {
		t.Errorf("Add(ErrRecorded) = %v, want nil", got)
	}
	_ = c.Add(at("kid2", 3, "two"))
	l := list(t, c.Err(errlist.ErrRecorded))
	if got, want := texts(l.Errs), []string{"kid:2:one", "kid2:3:two"}; !slices.Equal(got, want) || l.Stopped {
		t.Errorf("list %q, Stopped %v; want both, not stopped", got, l.Stopped)
	}
}

// An error the compile ends with that the collector has not seen, such as one
// from a step that does not report to it, joins the list last.
func TestTheErrorTheCompileEndsWithJoinsTheList(t *testing.T) {
	var reported int
	c := errlist.New(&errlist.Policy{Report: func(error) { reported++ }})
	_ = c.Add(at("kid", 2, "one"))
	l := list(t, c.Err(at("top", 4, "two")))
	if got, want := texts(l.Errs), []string{"kid:2:one", "top:4:two"}; !slices.Equal(got, want) || reported != 2 {
		t.Errorf("list %q, reported %d; want both, each reported", got, reported)
	}
	if got, want := l.Error(), "one\ntwo"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
