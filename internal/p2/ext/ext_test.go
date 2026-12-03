package ext

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGetEmbedsEveryImage(t *testing.T) {
	rt, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		img  image
		data []byte
	}{
		{clockSetter, rt.ClockSetter},
		{flashLoader, rt.FlashLoader},
		{debugger, rt.Debugger},
		{interpreter, rt.Interpreter},
	} {
		onDisk, err := os.ReadFile(f.img.name + ".obj")
		if err != nil {
			t.Fatal(err)
		}
		if len(f.data) == 0 || !bytes.Equal(f.data, onDisk) {
			t.Errorf("%s: embedded %d bytes, committed file %d bytes", f.img.name, len(f.data), len(onDisk))
		}
	}
}

// TestVersionsAreTheHeaders reads each versioned source's banner line apart
// from the code under test and requires the version it names.
func TestVersionsAreTheHeaders(t *testing.T) {
	rt, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct {
		file string
		got  Version
	}{
		{"Spin2_interpreter.spin2", rt.InterpreterVersion},
		{"Spin2_debugger.spin2", rt.DebuggerVersion},
	} {
		src, err := os.ReadFile(f.file)
		if err != nil {
			t.Fatal(err)
		}
		var banner string
		for line := range strings.SplitSeq(string(src), "\n") {
			if strings.Contains(line, " - v") && strings.HasPrefix(line, "'*") {
				banner = line
				break
			}
		}
		if banner == "" {
			t.Fatalf("%s: no banner line", f.file)
		}
		if !strings.Contains(banner, " - "+f.got.String()+" - ") {
			t.Errorf("%s: version %v, banner %q", f.file, f.got, banner)
		}
	}
	if rt.InterpreterVersion == 0 || rt.DebuggerVersion == 0 {
		t.Errorf("versions %v, %v", rt.InterpreterVersion, rt.DebuggerVersion)
	}
}

func TestLoadRefusesABadRuntime(t *testing.T) {
	good, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	banner := []byte("'*  Spin2 Interpreter - v55 - 2026.05.07  *\n")
	files := func(change func(fstest.MapFS)) fstest.MapFS {
		fsys := fstest.MapFS{
			"clock_setter.obj":        {Data: good.ClockSetter},
			"flash_loader.obj":        {Data: good.FlashLoader},
			"Spin2_debugger.obj":      {Data: good.Debugger},
			"Spin2_interpreter.obj":   {Data: good.Interpreter},
			"Spin2_debugger.spin2":    {Data: []byte("'*  Spin2/PASM Debugger - v51 - 2025.04.02  *\n")},
			"Spin2_interpreter.spin2": {Data: banner},
		}
		change(fsys)
		return fsys
	}

	if _, err := load(files(func(fstest.MapFS) {}), files(func(fstest.MapFS) {})); err != nil {
		t.Fatalf("a good runtime: %v", err)
	}
	for _, c := range []struct {
		name   string
		change func(fstest.MapFS)
		want   string
	}{
		{"a missing image", func(f fstest.MapFS) { delete(f, "Spin2_interpreter.obj") }, "Spin2_interpreter"},
		{"an empty image", func(f fstest.MapFS) { f["clock_setter.obj"] = &fstest.MapFile{} }, "0 bytes"},
		{"a truncated image", func(f fstest.MapFS) {
			f["flash_loader.obj"] = &fstest.MapFile{Data: good.FlashLoader[:len(good.FlashLoader)-4]}
		}, "492 bytes"},
		{"a missing source", func(f fstest.MapFS) { delete(f, "Spin2_debugger.spin2") }, "Spin2_debugger"},
		{"a source with no version", func(f fstest.MapFS) {
			f["Spin2_interpreter.spin2"] = &fstest.MapFile{Data: []byte("CON x = 1\n")}
		}, "no version"},
	} {
		fsys := files(c.change)
		_, err := load(fsys, fsys)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one naming %q", c.name, err, c.want)
		}
	}
}
