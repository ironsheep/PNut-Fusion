package program

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"

	"github.com/ironsheep/PNut-Fusion/internal/p1/preproc"
)

// Key is an object's compile key: its identity, which the inputs that decide
// its bytes make. Two objects of a compile with the same key compile to the
// same bytes, whatever files they came from, and two with different keys are
// two objects, though their bytes may be the same.
//
// The inputs are the object's text as the compiler reads it, after
// preprocessing; the defines in force when its preprocess began, which are
// what the defines of its own text and its #includes start from; the brace
// comment it began inside; and the options of the compile that change an
// object's bytes, which for P1 is whether it compiles DAT blocks alone. Within
// one compile these decide the object's children too: the files an OBJ line
// names are searched for by name alone, and the defines a child starts with
// follow from its parent's.
//
// A key is what a used set is keyed by, and what the object cache's key is
// built from. The cache adds what a later compile can change: the keys of the
// children and the bytes of the files its FILE lines include, and the
// methods it keeps when a removal is on.
type Key [sha256.Size]byte

// String is the key in hex.
func (k Key) String() string { return hex.EncodeToString(k[:]) }

// keyVersion names the form of the key's inputs, so that a key made from
// another form is another key.
const keyVersion = "pnut-fusion p1 object key 1"

// newKey returns the key of an object whose text, as the compiler reads it,
// is text, whose preprocess began in the state in, compiled with datOnly set
// for a compile of DAT blocks alone.
func newKey(text []byte, in preproc.State, datOnly bool) Key {
	h := sha256.New()
	field(h, []byte(keyVersion))
	field(h, text)
	defs := in.Defs.All()
	count(h, len(defs))
	for _, d := range defs {
		field(h, []byte(d.Name))
		field(h, []byte(d.Value))
	}
	count(h, in.InComment)
	flag := byte(0)
	if datOnly {
		flag = 1
	}
	h.Write([]byte{flag})
	var k Key
	h.Sum(k[:0])
	return k
}

// field writes b to h after its length, so that no two lists of fields write
// the same bytes.
func field(h hash.Hash, b []byte) {
	count(h, len(b))
	h.Write(b)
}

// count writes n to h.
func count(h hash.Hash, n int) {
	h.Write(binary.AppendVarint(nil, int64(n)))
}
