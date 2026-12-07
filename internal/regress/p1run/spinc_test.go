package p1run

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

// spincRun parses a run of a case that holds a top at its root and one in sub/.
func spincRun(t *testing.T, text string) p1corpus.Run {
	t.Helper()
	return parseRun(t, text, "top.spin", "sub/top.spin")
}

func TestSpincArgs(t *testing.T) {
	for _, tc := range []struct {
		run  string
		want []string
	}{
		{"top.spin quiet", []string{"-b", "-o", "top", "top.spin"}},
		{"top.spin quiet unused", []string{"-b", "-u", "-o", "top", "top.spin"}},
		{"top.spin quiet binary unused", []string{"-b", "-u", "-o", "top", "top.spin"}},
		{"top.spin quiet unused include=../lib2 include=../lib",
			[]string{"-b", "-u", "-L", "../lib2", "-L", "../lib", "-o", "top", "top.spin"}},
		{"top.spin quiet define=FAST", []string{"-b", "-D", "FAST", "-o", "top", "top.spin"}},
		{"top.spin quiet eeprom-size=65536", []string{"-b", "-o", "top", "top.spin"}},
		{"sub/top.spin quiet unused", []string{"-b", "-u", "-o", "sub/top", "sub/top.spin"}},
		{"dir=sub top.spin quiet unused", []string{"-b", "-u", "-o", "top", "top.spin"}},
	} {
		got, err := SpincArgs(spincRun(t, tc.run))
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, %v; want %q", tc.run, got, err, tc.want)
		}
	}
}

// TestSpincArgsOutputIsTheNameOpenSpinWrites requires the file spinc writes
// for the stem SpincArgs gives (the stem and ".binary") to be the output
// file of the run's golden names.
func TestSpincArgsOutputIsTheNameOpenSpinWrites(t *testing.T) {
	for _, text := range []string{"top.spin quiet", "sub/top.spin quiet unused", "dir=sub top.spin quiet unused"} {
		run := spincRun(t, text)
		args, err := SpincArgs(run)
		if err != nil {
			t.Fatal(err)
		}
		names, err := NamesOf(run, Focused)
		if err != nil {
			t.Fatal(err)
		}
		stem := args[slices.Index(args, "-o")+1]
		if stem+".binary" != names.Output {
			t.Errorf("%s: spinc writes %s.binary, OpenSpin writes %s", text, stem, names.Output)
		}
	}
}

func TestSpincLegAndTop(t *testing.T) {
	for _, tc := range []struct {
		run, leg, top string
	}{
		{"top.spin quiet", "default", "PROGRAMS/c/top.spin"},
		{"top.spin quiet unused", "unused", "PROGRAMS/c/top.spin"},
		{"top.spin quiet unused include=../lib include=../lib2", "unused", "PROGRAMS/c/top.spin"},
		{"top.spin quiet define=X", "default define=X", "PROGRAMS/c/top.spin"},
		{"top.spin quiet unused eeprom-size=65536", "unused eeprom-size=65536", "PROGRAMS/c/top.spin"},
		{"sub/top.spin quiet unused", "unused", "PROGRAMS/c/sub/top.spin"},
		{"dir=sub top.spin quiet unused", "unused dir=sub", "PROGRAMS/c/sub/top.spin"},
	} {
		run := spincRun(t, tc.run)
		if got := SpincLeg(run); got != tc.leg {
			t.Errorf("%s: leg %q, want %q", tc.run, got, tc.leg)
		}
		if got := SpincTop("PROGRAMS", "c", run); got != tc.top {
			t.Errorf("%s: top %q, want %q", tc.run, got, tc.top)
		}
	}
}

func TestSpincArgsRefusesWhatSpincCannotDo(t *testing.T) {
	for _, text := range []string{
		"top.spin unused listing",
		"top.spin quiet eeprom",
		"top.spin quiet tree",
		"top.spin quiet symbols",
		"top.spin quiet dat-only",
		"top.spin quiet no-preprocessor",
		"top.spin quiet alt-preprocessor",
		"raw: -q -o {out} top.spin",
	} {
		run := spincRun(t, text)
		if _, err := SpincArgs(run); !errors.Is(err, ErrNoSpincEquivalent) {
			t.Errorf("%s: error %v, want ErrNoSpincEquivalent", text, err)
		}
		if SpincComparable(run) {
			t.Errorf("%s: comparable", text)
		}
	}
	if !SpincComparable(spincRun(t, "top.spin quiet unused")) {
		t.Error("a quiet unused compile is not comparable")
	}
	if _, err := SpincArgs(p1corpus.Run{Top: "top.Spin", Options: []p1corpus.Option{{Term: p1corpus.Quiet}}}); !errors.Is(err, ErrNoSpincEquivalent) {
		t.Errorf("a top with no .spin: error %v, want ErrNoSpincEquivalent", err)
	}
}
