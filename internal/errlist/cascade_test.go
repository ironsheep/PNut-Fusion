package errlist_test

import (
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/errlist"
)

// An error the Cascade says another caused is dropped: the compile goes on, the
// list does not hold it, and it does not count against the limit.
func TestACascadedErrorIsDropped(t *testing.T) {
	c := errlist.New(&errlist.Policy{Max: 2})
	c.Cascade(func(err error) bool { return err.Error() == "cascade" })
	for _, err := range []error{at("a", 1, "first"), at("a", 2, "cascade"), at("a", 3, "second"), at("a", 4, "cascade")} {
		if end := c.Add(err); end != nil {
			t.Fatalf("Add(%v) ended the compile with %v", err, end)
		}
	}
	got := texts(list(t, c.Err(nil)).Errs)
	if want := []string{"a:1:first", "a:3:second"}; !slices.Equal(got, want) {
		t.Errorf("errors %v, want %v", got, want)
	}
	if end := c.Add(at("a", 5, "third")); end == nil || !list(t, c.Err(end)).More {
		t.Errorf("the third error did not end the compile at the limit: %v", end)
	}
}

// A nil collector, a compile that ends at its first error, ignores a Cascade
// and hands every error back.
func TestTheCascadeOfANilCollectorIsIgnored(t *testing.T) {
	var c *errlist.Collector
	c.Cascade(func(error) bool { return true })
	if end := c.Add(at("a", 1, "first")); end == nil {
		t.Error("a nil collector dropped an error")
	}
}
