package unused

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsheep/PNut-Fusion/internal/p1/program"
)

// An image that holds no object where the scan looks, or an object that no call
// can be made into, is refused with ErrUndefined.
func TestAnalyseRefusesAnImageItsTablesDoNotHold(t *testing.T) {
	// objectCalling is an object of one method, at offset 0, whose code is a
	// call of the object numbered 1, whose offset in the index is that of the
	// method itself, where no object starts.
	callingNothing := []byte{
		0x0F, 0x00, 0x02, 0x00, // size 15, one method, no child
		0x08, 0x00, 0x00, 0x00, // the method at 8
		0x06, 0x01, 0x01, 0x32, 0x32, 0x32, 0x32, // callobj 1.1
	}
	// secondMethodCalling has a method with no call, and a second whose call is
	// into the place of the first.
	secondMethodCalling := []byte{
		0x10, 0x00, 0x03, 0x00,
		0x0C, 0x00, 0x00, 0x00,
		0x0D, 0x00, 0x00, 0x00,
		0x32,
		0x06, 0x01, 0x01,
	}
	// A holds a method that calls B's, whose call is into no object.
	childCallingNothing := []byte{
		0x0F, 0x00, 0x02, 0x01,
		0x0C, 0x00, 0x00, 0x00,
		0x0F, 0x00, 0x00, 0x00,
		0x06, 0x02, 0x01,
		0x0B, 0x00, 0x02, 0x00,
		0x08, 0x00, 0x00, 0x00,
		0x06, 0x01, 0x01,
	}
	// A holds B, whose size is less than a header.
	childWithNoHeader := []byte{
		0x09, 0x00, 0x02, 0x01,
		0x08, 0x00, 0x00, 0x00,
		0x0C, 0x00, 0x00, 0x00,
		0x32, 0x00, 0x00, 0x00,
		0x03, 0x00, 0x02, 0x00,
	}
	for _, tc := range []struct {
		name   string
		img    []byte
		starts []start
	}{
		{"no bytes", nil, nil},
		{"a child with no header", childWithNoHeader, nil},
		{"an object with no method count", []byte{0x04, 0x00, 0x00, 0x00}, nil},
		{"a call into the place of a method", callingNothing, nil},
		{"a call of a child that calls into no object", childCallingNothing, nil},
		{"a method that only a cog start reaches, calling into no object", secondMethodCalling, []start{{file: "a", method: 2}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := analyse(tc.img, &compiled{file: "a"}, tc.starts); !errors.Is(err, ErrUndefined) {
				t.Errorf("analyse = %v, want ErrUndefined", err)
			}
		})
	}
}

// A call whose object or method number is out of range is skipped, and the
// bytes that follow it are read as the next opcode.
func TestScanSkipsCallsOutOfRange(t *testing.T) {
	img := []byte{
		0x11, 0x00, 0x02, 0x00,
		0x08, 0x00, 0x00, 0x00,
		0x05, 0x09, // call of method 9
		0x05, 0x01, // call of method 1
		0x06, 0x09, 0x01, // callobj of object 9
		0x05, 0x01, // call of method 1
	}
	u, err := analyse(img, &compiled{file: "a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []call{{opcode: 0x05, pub: 1, target: -1}, {opcode: 0x05, pub: 1, target: -1}}
	if got := u.objects[0].calls[0]; !slices.Equal(got, want) {
		t.Errorf("calls %v, want %v", got, want)
	}
}

// The image is read as zeros past its end, and names with no object give none.
func TestUsageLookups(t *testing.T) {
	img := []byte{0x09, 0x00, 0x02, 0x00, 0x08, 0x00, 0x00, 0x00, 0x32}
	u, err := analyse(img, &compiled{file: "a", decls: []childDecl{{first: 0, count: 0}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := image(img).u8(len(img)); got != 0 {
		t.Errorf("a byte past the end is %d", got)
	}
	if got := image(img).u8(-1); got != 0 {
		t.Errorf("a byte before the start is %d", got)
	}
	if o := u.byName("nothing"); o != nil {
		t.Errorf("byName of a file the image does not hold gave the object at %d", o.at)
	}
	u.bind(0, nil)
	u.bind(99, &compiled{file: "b"})
	if !slices.Equal(u.objects[0].files, []string{"a"}) {
		t.Errorf("files %v, want only a", u.objects[0].files)
	}
	r := &removal{use: u}
	if set := r.keep(program.Key{}, "nothing.spin"); len(set) != 0 {
		t.Errorf("keep of a file the image does not hold kept %v", set)
	}
}

// The scan of an image the compiler's objects do not describe ends the removal
// with the scan's error.
func TestNewRemovalRefusesAnImageWithNoObject(t *testing.T) {
	if _, err := newRemoval(&program.Object{Name: "top.spin"}, nil); !errors.Is(err, ErrUndefined) {
		t.Errorf("newRemoval = %v, want ErrUndefined", err)
	}
}
