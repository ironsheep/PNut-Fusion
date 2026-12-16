package dce_test

import (
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/dce"
)

// A kind or reason with no name is shown by its number, so a message about one
// still says which it was.
func TestUnnamedKindAndReasonShowTheirNumber(t *testing.T) {
	if got := dce.Kind(250).String(); got != "kind 250" {
		t.Errorf("Kind(250) = %q, want %q", got, "kind 250")
	}
	if got := dce.Reason(250).String(); got != "reason 250" {
		t.Errorf("Reason(250) = %q, want %q", got, "reason 250")
	}
	if got := dce.Method.String(); got != "method" {
		t.Errorf("Method = %q, want %q", got, "method")
	}
}
