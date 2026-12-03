package compile

import (
	"errors"
	"strings"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// A buffer grows by a sixteenth of the limit as a write needs, and refuses a
// write only once it has grown to the limit. The write that takes it to the
// limit is let through, however far past the limit it needs room.
func TestBufferGrowsInStepsAndRefusesAtTheLimit(t *testing.T) {
	b := newBuffer(errtext.ProgramTooLarge)
	if b.size != 0x180000 {
		t.Fatalf("a new buffer holds %#x, want %#x", b.size, 0x180000)
	}
	for _, tc := range []struct {
		need, size int
	}{
		{0x180000, 0x180000},
		{0x180001, 0x300000},
		{0x600000, 0x600000},
		{0x1700001, 0x1800000},
	} {
		if err := b.reserve(tc.need); err != nil || b.size != tc.size {
			t.Errorf("reserve(%#x): size %#x, %v; want %#x", tc.need, b.size, err, tc.size)
		}
	}
	if err := b.reserve(0x1800000); err != nil {
		t.Errorf("a write that fills the buffer: %v", err)
	}
	if err := b.reserve(0x1800001); !errors.Is(err, errtext.ProgramTooLarge) {
		t.Errorf("a write past the limit: %v, want %q", err, errtext.ProgramTooLarge)
	}

	jump := newBuffer(errtext.ProgramTooLarge)
	if err := jump.reserve(0x3000000); err != nil || jump.size != objLimit {
		t.Errorf("one write far past the limit: size %#x, %v; it takes the buffer to the limit and is let through", jump.size, err)
	}
	if err := jump.reserve(0x3000000); !errors.Is(err, errtext.ProgramTooLarge) {
		t.Errorf("the next such write: %v, want %q", err, errtext.ProgramTooLarge)
	}
}

// A write that is let through to a buffer at the limit, and still does not
// fit, is an internal error that names the buffer.
func TestEnsureFitsReportsAWriteThatCannotFit(t *testing.T) {
	b := newBuffer(errtext.ChildObjectsTooLarge)
	err := b.ensureFits("GlbObjData", objLimit-10, 100)
	if err == nil || !strings.HasPrefix(err.Error(), "cOBJ[GlbObjData] write to Offset $17FFFF6(25165814) of ") ||
		!strings.HasSuffix(err.Error(), " kB Won't FIT! (curr 24576 kB)") {
		t.Errorf("error %v", err)
	}
	if err := b.ensureFits("GlbObjData", 0, 100); err != nil {
		t.Errorf("a write at the start: %v", err)
	}
}

// An object image written byte by byte is refused when a byte's offset and
// the 64 PNut keeps ahead of it pass the limit.
func TestImageFullAtTheLimit(t *testing.T) {
	if err := imageFull(objLimit - 63); err != nil {
		t.Errorf("an image of %d bytes: %v", objLimit-63, err)
	}
	if err := imageFull(objLimit - 62); !errors.Is(err, errtext.ProgramTooLarge) {
		t.Errorf("an image of %d bytes: %v, want %q", objLimit-62, err, errtext.ProgramTooLarge)
	}
}

// filled is a file of n bytes, each b.
func filled(n int, b byte) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}

// The store keeps each distinct object file once. A file that takes the total
// past the limit is m691; one that fits the limit, but not the 62 bytes PNut
// keeps ahead of a write into a buffer already at the limit, is m490.
func TestStoreLimits(t *testing.T) {
	st := newStore()
	first := filled(objLimit-100, 1)
	if err := st.deposit(first); err != nil {
		t.Fatalf("the first file: %v", err)
	}
	if err := st.deposit(first); err != nil {
		t.Errorf("the same file again: %v", err)
	}
	if st.offset != len(first) {
		t.Errorf("the store holds %d bytes, want %d: a file already there is not kept again", st.offset, len(first))
	}
	if err := st.deposit(filled(101, 2)); !errors.Is(err, errtext.ObjectDataTooLarge) {
		t.Errorf("a file that passes the limit: %v, want %q", err, errtext.ObjectDataTooLarge)
	}
	if err := st.deposit(filled(40, 3)); !errors.Is(err, errtext.ChildObjectsTooLarge) {
		t.Errorf("a file that ends 60 bytes short of the limit: %v, want %q", err, errtext.ChildObjectsTooLarge)
	}
	if err := st.deposit(filled(30, 4)); err != nil {
		t.Errorf("a file that ends 70 bytes short of the limit: %v", err)
	}
}
