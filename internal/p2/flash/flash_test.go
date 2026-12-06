package flash

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/ext"
)

func long(b []byte, at int) uint32 { return binary.LittleEndian.Uint32(b[at:]) }

// checkBootSum fails the test unless the first kilobyte of the flash image
// sums to what the boot ROM requires.
func checkBootSum(t *testing.T, name string, img []byte) {
	t.Helper()
	if len(img) < MinSize {
		t.Errorf("%s: flash image of %d bytes, want at least %d", name, len(img), MinSize)
		return
	}
	if got := sum(img[:MinSize]); got != BootSum {
		t.Errorf("%s: the first kilobyte sums to $%08X, want $%08X", name, got, BootSum)
	}
}

// The image of the program of seven bytes of FLASH-tests/gen_cor_flash_tiny_image
// is the golden file of that test: 1024 bytes, both counts of the program's
// longs 2, and its check long $FFFCFDFF.
func TestTinyImage(t *testing.T) {
	rt, err := ext.Get()
	if err != nil {
		t.Fatal(err)
	}
	app := []byte{0, 0, 0, 0, 1, 2, 3}
	img, err := Pack(app, nil)
	if err != nil {
		t.Fatal(err)
	}
	golden, err := os.ReadFile("../../../testdata/p2/FLASH-tests/gen_cor_flash_tiny_image.flash.GOLD")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img, golden) {
		t.Errorf("the image of %d bytes is not the golden file of %d bytes", len(img), len(golden))
	}
	if long(img, 0x80) != 2 || long(img, 0x84) != 2 || long(img, 0x88) != 0xFFFCFDFF {
		t.Errorf("longs at 0x80, 0x84, 0x88 are $%X, $%X, $%08X; want $2, $2, $FFFCFDFF", long(img, 0x80), long(img, 0x84), long(img, 0x88))
	}
	if !bytes.Equal(img[:0x80], rt.FlashLoader[0x160:0x1E0]) {
		t.Error("the loader's code is not the flash loader's")
	}
	checkBootSum(t, "tiny image", img)
}

// Whatever the program is, the loader sums with it to the boot ROM's value,
// and the program's own check long makes its longs sum to zero.
func TestBootSumHoldsForEveryLength(t *testing.T) {
	for _, n := range []int{0, 1, 3, 4, 7, 0x370, 0x36F, 0x371, 0x400, 5000, 70000} {
		app := make([]byte, n)
		for i := range app {
			app[i] = byte(i*7 + 3)
		}
		img, err := Pack(app, nil)
		if err != nil {
			t.Fatal(err)
		}
		checkBootSum(t, fmt.Sprintf("program of %d bytes", n), img)
		padded := (n + 3) &^ 3
		if want := max(0x90+padded, MinSize); len(img) != want {
			t.Errorf("%d bytes: image of %d bytes, want %d", n, len(img), want)
		}
		if got := long(img, 0x88) + sum(img[0x90:0x90+padded]); got != 0 {
			t.Errorf("%d bytes: the program and its check long sum to $%08X, want 0", n, got)
		}
		if long(img, 0x80) != uint32(padded/4) || long(img, 0x84) != uint32(padded/4) {
			t.Errorf("%d bytes: program longs %d and %d, want %d", n, long(img, 0x80), long(img, 0x84), padded/4)
		}
	}
}

// Bytes the program's buffer holds past its end are counted by the check long
// where they lie in the first kilobyte, and are zero in the image. The image
// of a program built with a rewound DITTO is the golden file of
// FLASH-tests/gen_flash_ditto_rewound: its check long is not the one that
// would make the first kilobyte of the file sum to BootSum.
func TestLeftoverBytesPastTheProgramAreCountedThenCleared(t *testing.T) {
	app := []byte{0, 0, 0, 0, 1, 2, 3, 4}
	leftover := bytes.Repeat([]byte{0xEF, 0xBE, 0xAD, 0xDE}, 0x100)
	img, err := Pack(app, leftover)
	if err != nil {
		t.Fatal(err)
	}
	clean, err := Pack(app, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(img[:0x88], clean[:0x88]) || !bytes.Equal(img[0x90:0x90+len(app)], clean[0x90:0x90+len(app)]) {
		t.Error("the loader and the program differ with bytes left past the program")
	}
	if !bytes.Equal(img[0x90+len(app):], make([]byte, MinSize-0x90-len(app))) {
		t.Error("the bytes past the program are not zero in the image")
	}
	// Past the program's new end the buffer is as it was at the same places:
	// the leftover byte i is the buffer's byte len(app)+i.
	var counted uint32
	for at := 0x90 + len(app); at < MinSize; at += 4 {
		counted += long(leftover, at-len(app))
	}
	if got, want := long(img, 0x8C), long(clean, 0x8C)-counted; got != want {
		t.Errorf("the check long of the loader is $%08X, want $%08X", got, want)
	}
	if sum(img[:MinSize]) == BootSum {
		t.Error("the first kilobyte sums to the boot value, so the leftover bytes were not counted")
	}
}

func TestPackRefusesAShortLoader(t *testing.T) {
	if img, err := pack(make([]byte, 0x100), []byte{1}, nil); err == nil || img != nil {
		t.Errorf("a loader of 256 bytes gave %d bytes and %v", len(img), err)
	}
}
