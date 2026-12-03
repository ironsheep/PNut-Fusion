package objfile_test

import (
	"encoding/binary"
	"errors"
	"reflect"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p2/objfile"
)

func sample() objfile.File {
	return objfile.File{
		VarSize: 12,
		Program: []byte{0x08, 0, 0, 0, 0, 0, 0, 0x80, 1, 2, 3, 4},
		Interface: []objfile.Entry{
			{Kind: objfile.ConInt, Name: "K", Value: 0xFFFFFFFF},
			{Kind: objfile.ConFloat, Name: "PI", Value: 0x40490FDB},
			{Kind: objfile.ConStruct, Name: "PT", Record: []byte{8, 0, 4, 0, 0, 0, 0, 0}},
			{Kind: objfile.Pub, Name: "GO", Params: 2, Results: 1},
		},
	}
}

func TestEncodeLaysTheFileOut(t *testing.T) {
	got := sample().Encode()
	// header, program, checksum, then the entries: kind and length in one
	// byte, the name, and the entry's data
	want := []byte{12, 0, 0, 0, 12, 0, 0, 0}
	want = append(want, sample().Program...)
	checksum := len(want)
	want = append(want, 0)
	want = append(want, 1<<5|1, 'K', 0xFF, 0xFF, 0xFF, 0xFF)
	want = append(want, 2<<5|2, 'P', 'I', 0xDB, 0x0F, 0x49, 0x40)
	want = append(want, 3<<5|2, 'P', 'T', 8, 0, 4, 0, 0, 0, 0, 0)
	want = append(want, 4<<5|2, 'G', 'O', 2, 1)
	var sum byte
	for _, b := range want {
		sum -= b
	}
	want[checksum] = sum
	if !reflect.DeepEqual(got, want) {
		t.Errorf("file\n got % x\nwant % x", got, want)
	}
	var total byte
	for _, b := range got {
		total += b
	}
	if total != 0 {
		t.Errorf("the file sums to %d, want 0", total)
	}
}

func TestParseReadsWhatEncodeWrote(t *testing.T) {
	got, err := objfile.Parse(sample().Encode())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, sample()) {
		t.Errorf("parsed %+v, want %+v", got, sample())
	}
}

func TestParseRefusesWhatIsNotAnObjectFile(t *testing.T) {
	good := sample().Encode()
	flip := func(at int) []byte { b := append([]byte(nil), good...); b[at] ^= 1; return b }
	withSizes := func(v, p uint32) []byte {
		b := append([]byte(nil), good...)
		binary.LittleEndian.PutUint32(b[0:], v)
		binary.LittleEndian.PutUint32(b[4:], p)
		return b
	}
	// A file whose checksum is made 0 again after a change, so that only the
	// change is wrong.
	fix := func(b []byte) []byte {
		b[8+12] = 0
		var sum byte
		for _, c := range b {
			sum -= c
		}
		b[8+12] = sum
		return b
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"shorter than its header", good[:8]},
		{"a checksum that is not 0", flip(len(good) - 1)},
		{"variable size not a long", fix(withSizes(13, 12))},
		{"program size not a long", fix(withSizes(12, 10))},
		{"program longer than the file", fix(withSizes(12, 4000))},
		{"interface cut inside a name", fix(good[:8+12+1+1])},
		{"interface cut inside a constant", fix(good[:8+12+1+3])},
		{"a structure record longer than the file", fix(append(append([]byte(nil), good[:8+12+1]...), 3<<5|1, 'S', 200, 0))},
	} {
		if _, err := objfile.Parse(tc.data); !errors.Is(err, objfile.ErrInvalid) {
			t.Errorf("%s: error %v, want ErrInvalid", tc.name, err)
		}
	}
	// An entry of a kind there is none of is told apart, with the kind bits
	// of its byte.
	bad := fix(append(append([]byte(nil), good[:8+12+1]...), 7<<5|1, 'X'))
	var unknown *objfile.UnknownKindError
	if _, err := objfile.Parse(bad); !errors.As(err, &unknown) || unknown.Kind != 7<<5 {
		t.Errorf("an entry of kind 7: error %v, want an UnknownKindError of %d", err, 7<<5)
	}
}
