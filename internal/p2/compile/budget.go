package compile

import (
	"bytes"
	"crypto/sha256"
	"fmt"

	"github.com/ironsheep/PNut-Fusion/internal/p2/errtext"
)

// The buffers PNut keeps objects in each hold 24 MB at most. They grow in
// steps of a sixteenth of that as writes need room, and a write is refused
// only when it needs room beyond a buffer that has already grown to the
// limit: a single write that jumps past the limit from a smaller buffer
// grows it and is let through. The compile reproduces that, because which
// error a program too large for the buffers gets, and where, follows from it.
const (
	objLimit = 0x1800000
	objStep  = objLimit / 16
)

// buffer is the size one of PNut's object buffers has grown to.
type buffer struct {
	size int
	// full is the error a write refused at the limit gets.
	full errtext.Error
}

func newBuffer(full errtext.Error) buffer { return buffer{size: objStep, full: full} }

// reserve makes room for a write that needs the buffer to be need bytes.
func (b *buffer) reserve(need int) error {
	switch {
	case need <= b.size:
	case b.size < objLimit:
		b.size = min((need+objStep-1)/objStep*objStep, objLimit)
	default:
		return b.full
	}
	return nil
}

// store holds the program's child objects as the compile finishes them: each
// distinct object file once, back to back. PNut keeps them that way for the
// parents that name them, and the room they take is what the limit on the
// program's objects counts.
type store struct {
	buf    buffer
	offset int
	byHash map[[sha256.Size]byte][][]byte
}

func newStore() *store {
	return &store{buf: newBuffer(errtext.ChildObjectsTooLarge), byHash: make(map[[sha256.Size]byte][][]byte)}
}

// exceeds reports whether depositing file would stop the compile: a file
// that is not in the store yet, and that would end past the limit or inside
// the 63 bytes PNut keeps ahead of a write.
func (st *store) exceeds(file []byte) bool {
	for _, have := range st.byHash[sha256.Sum256(file)] {
		if bytes.Equal(have, file) {
			return false
		}
	}
	return st.offset+len(file)+62 > objLimit
}

// deposit enters the finished object file in the store, unless an identical
// one is there. A new one must fit the 24 MB the program's objects share, and
// the buffer that holds them.
func (st *store) deposit(file []byte) error {
	key := sha256.Sum256(file)
	for _, have := range st.byHash[key] {
		if bytes.Equal(have, file) {
			return nil
		}
	}
	if st.offset+len(file) > objLimit {
		return errtext.ObjectDataTooLarge
	}
	if err := st.buf.ensureFits("childImages", st.offset, len(file)); err != nil {
		return err
	}
	st.offset += len(file)
	st.byHash[key] = append(st.byHash[key], file)
	return nil
}

// ensureFits makes room for n bytes written at offset, and the 63 bytes
// PNut keeps ahead of a write. A write that still does not fit, because the
// buffer has reached the limit short of it, is an internal error that names
// the buffer.
func (b *buffer) ensureFits(name string, offset, n int) error {
	last := offset + n - 1
	if err := b.reserve(last + 63); err != nil {
		return err
	}
	if last >= b.size {
		return fmt.Errorf("cOBJ[%s] write to Offset $%05X(%d) of %d kB Won't FIT! (curr %d kB)",
			name, offset, offset, last/1024, b.size/1024)
	}
	return nil
}

// imageFull reports whether an object image of length n, written a byte at a
// time, outgrows its buffer: the byte at offset o is refused once o+64 passes
// the limit.
func imageFull(n int) error {
	if n+63 > objLimit {
		return errtext.ProgramTooLarge
	}
	return nil
}
