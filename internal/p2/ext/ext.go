// Package ext holds the Parallax runtime images every program is built
// with: the Spin2 interpreter that runs a program's bytecode, the debugger
// a DEBUG build starts under, the clock setter that sets the clock before a
// PASM-only program runs, and the loader a flash image starts from.
//
// Each image is an object file of one of the .spin2 sources in this
// directory, compiled by PNut, and is embedded as it was built. The sources
// are Parallax Inc.'s, unchanged, each with its own header. The images are
// not built by this module's build: a test compiles each source and requires
// the image back.
package ext

import (
	"embed"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"sync"
)

//go:embed clock_setter.obj flash_loader.obj Spin2_debugger.obj Spin2_interpreter.obj
var images embed.FS

//go:embed clock_setter.spin2 flash_loader.spin2 Spin2_debugger.spin2 Spin2_interpreter.spin2
var sources embed.FS

// Version is the version a runtime source names in its header.
type Version int

// String returns the version as the header writes it: v55.
func (v Version) String() string { return "v" + strconv.Itoa(int(v)) }

// Runtime is the set of embedded images. The images are shared: they are
// read, never written. A caller that patches an image patches a copy.
type Runtime struct {
	ClockSetter []byte
	FlashLoader []byte
	Debugger    []byte
	Interpreter []byte

	// DebuggerVersion and InterpreterVersion are the versions in the
	// headers of the sources the images were compiled from. The clock
	// setter and the flash loader are not versioned.
	DebuggerVersion    Version
	InterpreterVersion Version
}

// image is one embedded runtime file: its name, the length the compiler's
// patch sites are written for, and, for a versioned one, the header it
// names its version in.
type image struct {
	name      string
	length    int
	versioned bool
}

// The images. The lengths are those of the objects the compiler's patch
// offsets are written for; adopting another release of the runtime changes
// them together with the offsets.
var (
	clockSetter = image{name: "clock_setter", length: 64}
	flashLoader = image{name: "flash_loader", length: 496}
	debugger    = image{name: "Spin2_debugger", length: 2932, versioned: true}
	interpreter = image{name: "Spin2_interpreter", length: 6280, versioned: true}
)

// fileReader is the part of embed.FS that load reads files through.
type fileReader interface {
	ReadFile(name string) ([]byte, error)
}

// load is the Runtime of the images in objects and the sources beside them.
func load(objects, sources fileReader) (*Runtime, error) {
	var rt Runtime
	for _, f := range []struct {
		img  image
		data *[]byte
		ver  *Version
	}{
		{clockSetter, &rt.ClockSetter, nil},
		{flashLoader, &rt.FlashLoader, nil},
		{debugger, &rt.Debugger, &rt.DebuggerVersion},
		{interpreter, &rt.Interpreter, &rt.InterpreterVersion},
	} {
		data, err := objects.ReadFile(f.img.name + ".obj")
		if err != nil {
			return nil, fmt.Errorf("runtime image %s: %w", f.img.name, err)
		}
		if len(data) != f.img.length {
			return nil, fmt.Errorf("runtime image %s is %d bytes, want %d", f.img.name, len(data), f.img.length)
		}
		*f.data = data
		if !f.img.versioned {
			continue
		}
		src, err := sources.ReadFile(f.img.name + ".spin2")
		if err != nil {
			return nil, fmt.Errorf("runtime source %s: %w", f.img.name, err)
		}
		v, err := headerVersion(src)
		if err != nil {
			return nil, fmt.Errorf("runtime source %s: %w", f.img.name, err)
		}
		*f.ver = v
	}
	return &rt, nil
}

// reHeader is the version line of a source's banner:
//
//	'*  Spin2 Interpreter - v55 - 2026.05.07  *
var reHeader = regexp.MustCompile(`(?m)^'\*.* - v(\d+) - \d{4}\.\d{2}\.\d{2}\s*\*`)

// headerVersion returns the version src's banner names.
func headerVersion(src []byte) (Version, error) {
	m := reHeader.FindSubmatch(src)
	if m == nil {
		return 0, errors.New("no version in its header")
	}
	n, err := strconv.Atoi(string(m[1]))
	if err != nil {
		return 0, err
	}
	return Version(n), nil
}

var embedded = sync.OnceValues(func() (*Runtime, error) { return load(images, sources) })

// Get returns the embedded runtime. It fails when an image is missing or is
// not the image the compiler's patch sites are written for, and never
// returns an empty image.
func Get() (*Runtime, error) { return embedded() }
