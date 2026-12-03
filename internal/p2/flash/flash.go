// Package flash makes the flash image of a program: the image a P2 boots from
// flash memory, which is the flash loader followed by the program as it is
// downloaded.
//
// The boot ROM reads the first kilobyte of the flash and starts it only if
// its longs sum to a fixed value. The loader is made to sum to it by a check
// long, which Pack sets from the program that follows the loader, so the sum
// holds whatever the program is.
package flash

import (
	"encoding/binary"
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/p2/ext"
)

// The part of the loader's object that goes in the image, and where in it the
// sums and the program's size are.
const (
	loaderStart = 0x160
	loaderEnd   = 0x1F0
	loaderSize  = loaderEnd - loaderStart

	appLongs  = loaderSize - 0x10 // the program's size in longs, twice
	appLongs2 = loaderSize - 0x0C
	appSum    = loaderSize - 0x08 // minus the sum of the program's longs
	loaderSum = loaderSize - 0x04 // minus the sum of the first kilobyte
)

const (
	// MinSize is the size of the smallest flash image, which holds the whole
	// of the first kilobyte the boot ROM checks.
	MinSize = 0x400
	// BootSum is what the longs of the first MinSize bytes of a flash image
	// add up to, modulo 2^32, for the boot ROM to start it.
	BootSum = 0x706F7250
)

// Pack returns the flash image of the program image, with the embedded flash
// loader. The program is padded to a long. The image is at least MinSize
// bytes, and the bytes of it beyond the program are zero, as the check
// long counts them.
func Pack(image []byte) ([]byte, error) {
	rt, err := ext.Get()
	if err != nil {
		return nil, err
	}
	return pack(rt.FlashLoader, image)
}

func pack(loader, image []byte) ([]byte, error) {
	if len(loader) < loaderEnd {
		return nil, fmt.Errorf("the flash loader image is %d bytes, but its code ends at byte %d", len(loader), loaderEnd)
	}
	padded := (len(image) + 3) &^ 3
	out := make([]byte, max(loaderSize+padded, MinSize))
	copy(out, loader[loaderStart:loaderEnd])
	copy(out[loaderSize:], image)

	longs := uint32(padded >> 2)
	put := func(at int, v uint32) { binary.LittleEndian.PutUint32(out[at:], v) }
	put(appLongs, longs)
	put(appLongs2, longs)
	put(appSum, -sum(out[loaderSize:loaderSize+padded]))
	// The check long counts the first kilobyte as the file has it, which is
	// zero past the program's end.
	put(loaderSum, -sum(out[:MinSize]))
	return out, nil
}

// sum is the sum, modulo 2^32, of the longs of b, a whole number of them.
func sum(b []byte) uint32 {
	var s uint32
	for i := 0; i+4 <= len(b); i += 4 {
		s += binary.LittleEndian.Uint32(b[i:])
	}
	return s
}
