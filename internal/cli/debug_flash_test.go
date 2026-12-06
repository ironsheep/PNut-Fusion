package cli_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/flash"
	"github.com/ironsheep/PNut-Fusion/internal/testkit"
)

// readFile returns the file of the test's folder, which the test requires.
func readFile(t *testing.T, dir, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// checkFlash fails the test unless the .flash file in dir is the flash image
// the boot ROM starts: the longs of its first kilobyte sum to the value the ROM
// requires. Every flash image a test makes goes through it.
func checkFlash(t *testing.T, dir, name string) []byte {
	t.Helper()
	img := readFile(t, dir, name)
	if len(img) < flash.MinSize {
		t.Fatalf("%s is %d bytes, want at least %d", name, len(img), flash.MinSize)
	}
	var sum uint32
	for off := 0; off < flash.MinSize; off += 4 {
		sum += binary.LittleEndian.Uint32(img[off:])
	}
	if sum != flash.BootSum {
		t.Errorf("%s: the first kilobyte sums to $%08X, want $%08X", name, sum, flash.BootSum)
	}
	return img
}

// DITTO 0 repeats nothing, which leaves the longs of its body in the buffer
// past the image's end. pnut-ts sums those for the loader's check long, so
// "pnut-ts -q -F d2.spin2" gives a .flash whose first kilobyte sums to
// $F41C4F1B and not to $706F7250 (the check long, at $8C, is $EBFAA999). The
// image is the same as for the program without the block in every other byte,
// and that one sums to $706F7250, as the boot ROM requires.
func TestFlashChecksumCountsWhatDittoLeftBehind(t *testing.T) {
	const withDitto = "{Spin2_v52}\nDAT\n  org 0\n  nop\n  ditto 0\n  long $DEADBEEF[$40]\n  ditto end\n  nop\n"
	const without = "{Spin2_v52}\nDAT\n  org 0\n  nop\n  nop\n"
	dir := testkit.Dir(t, testkit.Files{"d2.spin2": withDitto, "plain.spin2": without})
	for _, name := range []string{"d2.spin2", "plain.spin2"} {
		if r := testkit.Run(dir, "-q", "-F", name); r.Code != 0 {
			t.Fatalf("%s: exit %d\n%s", name, r.Code, output(r))
		}
	}
	d2 := readFile(t, dir, "d2.flash")
	plain := checkFlash(t, dir, "plain.flash")
	if len(d2) != len(plain) {
		t.Fatalf("the flash image of the program with the DITTO block is %d bytes, want %d", len(d2), len(plain))
	}
	for at := range d2 {
		if at >= 0x8C && at < 0x90 {
			continue
		}
		if d2[at] != plain[at] {
			t.Fatalf("the flash images differ at $%X, outside the loader's check long", at)
		}
	}
	if got := binary.LittleEndian.Uint32(d2[0x8C:]); got != 0xEBFAA999 {
		t.Errorf("the check long is $%08X, want pnut-ts's $EBFAA999, which sums the stale bytes", got)
	}
	var sum uint32
	for off := 0; off < flash.MinSize; off += 4 {
		sum += binary.LittleEndian.Uint32(d2[off:])
	}
	if sum != 0xF41C4F1B {
		t.Errorf("the first kilobyte sums to $%08X, want $F41C4F1B", sum)
	}
}

// Every flash image is checked: a Spin program, a PASM one, and a DEBUG build
// of each, whose image the debugger and the DEBUG data come before.
func TestFlashImagesBoot(t *testing.T) {
	clock := "CON\n  _clkfreq = 200_000_000\n  _xtlfreq = 20_000_000\n"
	dir := testkit.Dir(t, testkit.Files{
		"spin.spin2": clock + "PUB main()\n  debug(\"x\")\n",
		"pasm.spin2": clock + "DAT\n  org\n  nop\n  debug(\"y\")\n",
	})
	for _, c := range []struct{ name, flash string }{
		{"spin.spin2", "spin.flash"}, {"pasm.spin2", "pasm.flash"},
	} {
		for _, opts := range [][]string{{"-q", "-F"}, {"-q", "-F", "-d"}} {
			r := testkit.Run(dir, append(opts, c.name)...)
			if r.Code != 0 {
				t.Fatalf("%s %v: exit %d\n%s", c.name, opts, r.Code, output(r))
			}
			img := checkFlash(t, dir, c.flash)
			bin := readFile(t, dir, strings.TrimSuffix(c.name, ".spin2")+".bin")
			if got, want := binary.LittleEndian.Uint32(img[0x80:]), uint32((len(bin)+3)/4); got != want {
				t.Errorf("%s %v: the image says its program is %d longs, want %d", c.name, opts, got, want)
			}
			if !bytes.Equal(img[0x90:0x90+len(bin)], bin) {
				t.Errorf("%s %v: the program of the flash image is not the .bin", c.name, opts)
			}
		}
	}
}

// A child's DOWNLOAD_BAUD is the parent's when the parent defines none, and so
// is its DEBUG baud: the one DOWNLOAD_BAUD global is not reset between
// objects. Measured on pnut-ts 1.55.12 with "pnut-ts -q -d parent.spin2", for
// the files below: .bin bytes $148 to $14A are 00 C2 01 (115200); with a
// child that does not define it, 80 84 1E (the default, 2,000,000).
func TestChildDownloadBaudIsTheParentsDebugBaud(t *testing.T) {
	parent := "CON\n  _clkfreq = 200_000_000\n  _xtlfreq = 20_000_000\n\nOBJ\n  c : \"child\"\n\nPUB main()\n  c.go()\n  debug(\"parent\")\n"
	for _, c := range []struct {
		name  string
		child string
		want  []byte
	}{
		{"child sets it", "CON\n  DOWNLOAD_BAUD = 115_200\n\nPUB go()\n  debug(\"child\")\n", []byte{0x00, 0xC2, 0x01}},
		{"control", "PUB go()\n  debug(\"child\")\n", []byte{0x80, 0x84, 0x1E}},
	} {
		dir := testkit.Dir(t, testkit.Files{"parent.spin2": parent, "child.spin2": c.child})
		if r := testkit.Run(dir, "-q", "-d", "parent.spin2"); r.Code != 0 {
			t.Fatalf("%s: exit %d\n%s", c.name, r.Code, output(r))
		}
		bin := readFile(t, dir, "parent.bin")
		if got := bin[0x148:0x14B]; string(got) != string(c.want) {
			t.Errorf("%s: .bin bytes $148 to $14A are % X, want % X", c.name, got, c.want)
		}
	}
}

// The errors of a DEBUG statement, as pnut-ts 1.55.12 reports them (measured
// with "pnut-ts -q -d x.spin2"), at the line of the statement.
func TestDebugStatementErrors(t *testing.T) {
	for _, c := range []struct {
		name, src, want string
	}{
		{"a string never closed", "PUB main() | x\n  debug(`never closed (x\n  x := 1\n", "x.spin2:2:error:Open string"},
		{"a bad character after a `", "PUB main() | x\n  debug(`text `* more)\n", `x.spin2:2:error:Expected "?", ".", "(", "$", "%", "#", or DEBUG command`},
		{"an odd number of pair values", "PUB main() | x\n  debug(ubin_reg_array_(x))\n", "x.spin2:2:error:Expected an even number of parameters"},
		{"a simple command with no values", "PUB main() | x\n  debug(udec_())\n", "x.spin2:2:error:Expected an expression term (m171)"},
		{"a simple pair command with no values", "PUB main() | x\n  debug(ubin_reg_array_())\n", "x.spin2:2:error:Expected an expression term (m170)"},
		{"a register past $3FF", "DAT\n  org\n  debug(udec(cell + $400))\ncell long 0\n", "x.spin2:3:error:Register parameter cannot exceed $3FF"},
		{"a mask bit of 32", "CON\n  DEBUG_MASK = 1\n\nPUB main() | x\n  debug[32](udec(x))\n", "x.spin2:5:error:DEBUG mask bit-number must be 0..31"},
		{"a mask with no DEBUG_MASK", "PUB main() | x\n  debug[3](udec(x))\n", "x.spin2:2:error:DEBUG_MASK symbol must be defined for DEBUG[0..31] usage"},
		// 251 characters make a record of 255 bytes, which fits; 252 do not.
		{"a record of 256 bytes", "PUB main()\n  debug(\"" + strings.Repeat("0", 252) + "\")\n", "x.spin2:2:error:DEBUG data is too long (m150)"},
		{"33 values", "PUB main() | x\n  debug(udec(x" + strings.Repeat(",x", 32) + "))\n", "x.spin2:2:error:DEBUG data is too long (m152)"},
	} {
		dir := testkit.Dir(t, testkit.Files{"x.spin2": c.src})
		r := testkit.Run(dir, "-q", "-d", "x.spin2")
		if r.Code != 1 || r.Stderr != c.want+"\r\n" {
			t.Errorf("%s: exit %d, stderr %q, want %q", c.name, r.Code, r.Stderr, c.want)
		}
	}
	dir := testkit.Dir(t, testkit.Files{"x.spin2": "PUB main()\n  debug(\"" + strings.Repeat("0", 251) + "\")\n"})
	if r := testkit.Run(dir, "-q", "-d", "x.spin2"); r.Code != 0 {
		t.Errorf("a record of 255 bytes: exit %d, stderr %q; want it to compile", r.Code, r.Stderr)
	}
}

// Each DEBUG setting that is defined as something but an integer constant is
// an error, as pnut-ts 1.55.12 reports it (measured with "pnut-ts -q -d
// x.spin2"). The first seven are found as the CON blocks end, at the line the
// CON passes ended at; DEBUG_COGS and DEBUG_DELAY are found as the image is
// composed, and are at the line past the last, as are errors of the image's
// size. A PUB named for a setting is not defined yet when the first seven are
// read, so is no error for them, and is one for the last two.
func TestDebugSettingsMustBeIntegerConstants(t *testing.T) {
	clock := "CON\n  _clkfreq = 200_000_000\n  _xtlfreq = 20_000_000\n"
	for _, c := range []struct {
		name, src, want string
	}{
		{"DOWNLOAD_BAUD", "CON\n  DOWNLOAD_BAUD = 1.5\n\nPUB main()\n", "x.spin2:5:error:DOWNLOAD_BAUD can only be defined as an integer constant"},
		{"DEBUG_PIN", "CON\n  DEBUG_PIN = 1.5\n\nPUB main()\n", "x.spin2:5:error:DEBUG_PIN can only be defined as an integer constant"},
		{"DEBUG_PIN_TX", "CON\n  DEBUG_PIN_TX = 1.5\n\nPUB main()\n", "x.spin2:5:error:DEBUG_PIN_TX can only be defined as an integer constant"},
		{"DEBUG_PIN_RX", "CON\n  DEBUG_PIN_RX = 1.5\n\nPUB main()\n", "x.spin2:5:error:DEBUG_PIN_RX can only be defined as an integer constant"},
		{"DEBUG_BAUD", "CON\n  DEBUG_BAUD = 1.5\n\nPUB main()\n", "x.spin2:5:error:DEBUG_BAUD can only be defined as an integer constant"},
		{"DEBUG_DISABLE", "CON\n  DEBUG_DISABLE = 1.5\n\nPUB main()\n", "x.spin2:5:error:DEBUG_DISABLE can only be defined as an integer constant"},
		{"DEBUG_MASK", "CON\n  DEBUG_MASK = 1.5\n\nPUB main()\n", "x.spin2:5:error:DEBUG_MASK can only be defined as an integer constant"},
		{"DEBUG_COGS", clock + "  DEBUG_COGS = 1.5\n\nPUB main()\n  debug(\"x\")\n", "x.spin2:8:error:DEBUG_COGS can only be defined as an integer constant"},
		{"DEBUG_DELAY", clock + "  DEBUG_DELAY = 1.5\n\nPUB main()\n  debug(\"x\")\n", "x.spin2:8:error:DEBUG_DELAY can only be defined as an integer constant"},
		{"DEBUG_COGS a method", clock + "\nPUB DEBUG_COGS()\n\nPUB main()\n  debug(\"x\")\n", "x.spin2:9:error:DEBUG_COGS can only be defined as an integer constant"},
	} {
		dir := testkit.Dir(t, testkit.Files{"x.spin2": c.src})
		r := testkit.Run(dir, "-q", "-d", "x.spin2")
		if r.Code != 1 || r.Stderr != c.want+"\r\n" {
			t.Errorf("%s: exit %d, stderr %q, want %q", c.name, r.Code, r.Stderr, c.want)
		}
	}
	// A method named for a setting the CON blocks read is not an error.
	dir := testkit.Dir(t, testkit.Files{"x.spin2": "PUB DEBUG_PIN_RX()\n\nPUB main()\n"})
	if r := testkit.Run(dir, "-q", "-d", "x.spin2"); r.Code != 0 {
		t.Errorf("a PUB named DEBUG_PIN_RX: exit %d, stderr %q; want it to compile", r.Code, r.Stderr)
	}
}
