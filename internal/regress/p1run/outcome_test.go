package p1run

import (
	"bytes"
	"encoding/binary"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1corpus"
)

func opts(terms ...p1corpus.Term) []p1corpus.Option {
	var o []p1corpus.Option
	for _, t := range terms {
		o = append(o, p1corpus.Option{Term: t})
	}
	return o
}

// image64 is a 64-byte program image whose header says vbase 64, dbase 80.
func image64() []byte {
	p := make([]byte, 64)
	binary.LittleEndian.PutUint16(p[8:], 64)
	binary.LittleEndian.PutUint16(p[10:], 80)
	p[20] = 0x5A
	return p
}

const (
	oneBanner = "Propeller Spin/PASM Compiler 'OpenSpin' (c)2012-2018 Parallax Inc. DBA Parallax Semiconductor.\n" +
		"Version 1.00.81 Compiled on Dec  7 2026 09:15:42\n"
	oneRemoval = "Unused Method Elimination:\nNothing removed.\n--------------------------\n"
)

func goldenNames(t *testing.T, golds map[string][]byte) []string {
	t.Helper()
	return slices.Sorted(maps.Keys(golds))
}

func TestGoldensPlain(t *testing.T) {
	quiet := p1corpus.Run{Top: "top.spin", Options: opts(p1corpus.Quiet)}
	n, err := NamesOf(quiet, Focused)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("compiles", func(t *testing.T) {
		golds, err := n.Goldens(Outcome{Wrote: true, Image: image64(), Stderr: []byte("warn\n")})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := goldenNames(t, golds), []string{"top.binary.GOLD", "top.stderr.GOLD"}; !slices.Equal(got, want) {
			t.Fatalf("golds %v, want %v", got, want)
		}
		if !bytes.Equal(golds["top.binary.GOLD"], image64()) || string(golds["top.stderr.GOLD"]) != "warn\n" {
			t.Errorf("wrong bytes: %q", golds)
		}
	})
	t.Run("fails", func(t *testing.T) {
		golds, err := n.Goldens(Outcome{ExitCode: 1, Stdout: []byte("top.spin(1:1) : error : x\n")})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := goldenNames(t, golds), []string{"top.errout.GOLD"}; !slices.Equal(got, want) {
			t.Fatalf("golds %v, want %v", got, want)
		}
		if string(golds["top.errout.GOLD"]) != "top.spin(1:1) : error : x\n" {
			t.Errorf("errout %q", golds["top.errout.GOLD"])
		}
	})
	t.Run("an exit code that breaks the plain pattern is kept", func(t *testing.T) {
		golds, err := n.Goldens(Outcome{ExitCode: ExitTooManyFiles, Stdout: []byte("Too many files!\n")})
		if err != nil {
			t.Fatal(err)
		}
		if got, want := goldenNames(t, golds), []string{"top.errout.GOLD", "top.exit.GOLD"}; !slices.Equal(got, want) {
			t.Fatalf("golds %v, want %v", got, want)
		}
		if string(golds["top.exit.GOLD"]) != "254\n" || string(golds["top.errout.GOLD"]) != "Too many files!\n" {
			t.Errorf("golds %q", golds)
		}
		if _, err := n.Goldens(Outcome{ExitCode: ExitTooManyFiles, Wrote: true, Image: image64()}); err == nil {
			t.Error("a failing compile that wrote its output was accepted")
		}
	})
	for _, tc := range []struct {
		name string
		o    Outcome
		want string
	}{
		{"exit 2", Outcome{ExitCode: 2}, "exit code 0, 1 or 254"},
		{"exit 255", Outcome{ExitCode: 255}, "exit code 0, 1 or 254"},
		{"killed", Outcome{ExitCode: -1}, "exit code 0, 1 or 254"},
		{"failure that wrote", Outcome{ExitCode: 1, Wrote: true, Image: image64()}, "wrote its output"},
		{"success that printed", Outcome{Stdout: []byte("x"), Wrote: true, Image: image64()}, "must print nothing"},
		{"success that wrote nothing", Outcome{}, "must write its output image"},
	} {
		if _, err := n.Goldens(tc.o); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want an error holding %q", tc.name, err, tc.want)
		}
	}
}

func TestGoldensReport(t *testing.T) {
	listing := p1corpus.Run{Top: "top.spin", Options: opts(p1corpus.Listing)}
	n, err := NamesOf(listing, Focused)
	if err != nil {
		t.Fatal(err)
	}
	golds, err := n.Goldens(Outcome{Stdout: []byte(oneBanner + "Done.\n"), Wrote: true, Image: image64()})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"top.loud.v.binary.GOLD": string(image64()),
		"top.loud.v.exit.GOLD":   "0\n",
		"top.loud.v.stdout.GOLD": "Done.\n",
	}
	if len(golds) != len(want) {
		t.Fatalf("golds %v, want %d files", goldenNames(t, golds), len(want))
	}
	for name, content := range want {
		if string(golds[name]) != content {
			t.Errorf("%s = %q, want %q", name, golds[name], content)
		}
	}
	// a banner alone leaves no stdout golden; a failing tree run keeps its exit.
	tree := p1corpus.Run{Top: "top.spin", Options: opts(p1corpus.Quiet, p1corpus.Tree)}
	tn, _ := NamesOf(tree, Focused)
	golds, err = tn.Goldens(Outcome{ExitCode: 1, Stdout: []byte("top.spin\n"), Stderr: []byte("e\n")})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := goldenNames(t, golds), []string{tn.Exit, tn.Stderr, tn.Stdout}; !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("tree golds %v, want %v", got, want)
	}
	if string(golds[tn.Exit]) != "1\n" {
		t.Errorf("exit golden %q", golds[tn.Exit])
	}
}

func TestGoldensRemovalLeg(t *testing.T) {
	leg := p1corpus.Run{Top: "top.spin", Options: opts(p1corpus.Unused, p1corpus.Listing)}
	n, err := NamesOf(leg, Programs)
	if err != nil {
		t.Fatal(err)
	}
	if n.Removed != "top.u.removed.GOLD" || n.Stdout != "" {
		t.Fatalf("names %+v", n)
	}
	t.Run("block kept alone", func(t *testing.T) {
		golds, err := n.Goldens(Outcome{Stdout: []byte(oneBanner + "Done.\n" + oneRemoval + "Program size is 40 bytes\n"), Wrote: true, Image: image64()})
		if err != nil {
			t.Fatal(err)
		}
		if string(golds[n.Removed]) != oneRemoval {
			t.Errorf("removed golden %q", golds[n.Removed])
		}
		if _, ok := golds[n.Stdout]; ok || golds[n.Image] == nil || golds[n.Exit] == nil {
			t.Errorf("golds %v", goldenNames(t, golds))
		}
	})
	t.Run("failing compile has no block and no removal golden", func(t *testing.T) {
		golds, err := n.Goldens(Outcome{ExitCode: 1, Stdout: []byte(oneBanner + "x.spin : error : y\n")})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := golds[n.Removed]; ok {
			t.Error("a removal golden for a failing compile")
		}
	})
	for _, tc := range []struct {
		name, stdout, want string
	}{
		{"success without a block", oneBanner + "Done.\n", "must print a removal block"},
		{"success with a block that does not parse", "Unused Method Elimination:\nsurprise\n--------------------------\n", "the removal block is malformed"},
	} {
		_, err := n.Goldens(Outcome{Stdout: []byte(tc.stdout), Wrote: true, Image: image64()})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want an error holding %q", tc.name, err, tc.want)
		}
	}
}

func TestGoldensEeprom(t *testing.T) {
	run := p1corpus.Run{Top: "top.spin", Options: opts(p1corpus.Quiet, p1corpus.Eeprom)}
	n, err := NamesOf(run, Focused)
	if err != nil {
		t.Fatal(err)
	}
	eeprom, err := DeriveEeprom(image64(), DefaultEepromSize)
	if err != nil {
		t.Fatal(err)
	}
	golds, err := n.Goldens(Outcome{Wrote: true, Image: eeprom})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(golds[n.Image], image64()) {
		t.Errorf("an eeprom golden holds %d bytes, want the %d-byte program part", len(golds[n.Image]), len(image64()))
	}
	if n.Image != "top.e.binary.GOLD" {
		t.Errorf("image name %s", n.Image)
	}
	short, _ := DeriveEeprom(image64(), 4096)
	if _, err := n.Goldens(Outcome{Wrote: true, Image: short}); err == nil || !strings.Contains(err.Error(), "eeprom size") {
		t.Errorf("an eeprom of the wrong size: %v", err)
	}
	broken := bytes.Clone(eeprom)
	broken[len(broken)-1] = 1
	if _, err := n.Goldens(Outcome{Wrote: true, Image: broken}); err == nil {
		t.Error("an eeprom that breaks the rule was accepted")
	}
}

func TestCheckDerivedEepromCompile(t *testing.T) {
	warn := []byte("child.spin:3: warning: w\n")
	for _, tc := range []struct {
		name  string
		plain []byte
		o     Outcome
		ok    bool
	}{
		{"silent", nil, Outcome{}, true},
		{"the same messages as the default compile", warn, Outcome{Stderr: warn}, true},
		{"a failing compile", nil, Outcome{ExitCode: 1}, false},
		{"output on stdout", nil, Outcome{Stdout: []byte("x")}, false},
		{"a message the default compile did not write", nil, Outcome{Stderr: warn}, false},
		{"a message missing", warn, Outcome{}, false},
		{"another message", warn, Outcome{Stderr: []byte("other\n")}, false},
	} {
		if err := CheckDerivedEepromCompile(tc.plain, tc.o); (err == nil) != tc.ok {
			t.Errorf("%s: %v, want ok=%t", tc.name, err, tc.ok)
		}
	}
}

func TestDefaultCompile(t *testing.T) {
	for _, tc := range []struct {
		name  string
		run   p1corpus.Run
		extra []p1corpus.Term
		want  bool
	}{
		{"quiet", p1corpus.Run{Top: "t.spin", Options: opts(p1corpus.Quiet)}, nil, true},
		{"binary and include", p1corpus.Run{Top: "t.spin", Options: append(opts(p1corpus.Quiet, p1corpus.Binary), p1corpus.Option{Term: p1corpus.Include, Value: "x"})}, nil, true},
		{"loud", p1corpus.Run{Top: "t.spin"}, nil, false},
		{"eeprom", p1corpus.Run{Top: "t.spin", Options: opts(p1corpus.Quiet, p1corpus.Eeprom)}, nil, false},
		{"unused", p1corpus.Run{Top: "t.spin", Options: opts(p1corpus.Quiet, p1corpus.Unused)}, nil, false},
		{"unused allowed", p1corpus.Run{Top: "t.spin", Options: opts(p1corpus.Quiet, p1corpus.Unused)}, []p1corpus.Term{p1corpus.Unused}, true},
		{"raw", p1corpus.Run{Raw: true, RawArgs: []string{"-q"}}, nil, false},
	} {
		if got := DefaultCompile(tc.run, tc.extra...); got != tc.want {
			t.Errorf("%s: %t, want %t", tc.name, got, tc.want)
		}
	}
	run := p1corpus.Run{Top: "t.spin", Options: opts(p1corpus.Quiet)}
	e, ok := DerivedEepromRun(run)
	if !ok || !e.Has(p1corpus.Eeprom) || len(run.Options) != 1 {
		t.Errorf("DerivedEepromRun: %+v, %t (the run's options must not change: %v)", e, ok, run.Options)
	}
	if _, ok := DerivedEepromRun(p1corpus.Run{Top: "t.spin"}); ok {
		t.Error("a loud run has a derived eeprom run")
	}
}
