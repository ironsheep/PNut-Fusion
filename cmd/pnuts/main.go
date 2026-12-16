// Command pnuts compiles Parallax Propeller P1 (Spin/PASM) and
// P2 (Spin2/PASM2) source. It is shipped under a second name, pnut-fusion,
// and calls itself by whichever name it was started as.
//
// All behaviour lives in internal/cli so that tests can run the whole
// command in-process, which is how the regression suite gets coverage.
package main

import (
	"os"
	"runtime/debug"
	"time"

	"github.com/ironsheep/PNut-Fusion/internal/cli"
)

// version is set at release time with -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Env{
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Version: version,
		Program: cli.InvokedName(os.Args[0]),
		Built:   commitTime(),
		Clock:   time.Now,
	}))
}

// commitTime is the commit time of the source this binary was built from,
// as the Go toolchain recorded it; zero when it recorded none.
func commitTime() time.Time {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return time.Time{}
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.time" {
			t, err := time.Parse(time.RFC3339, setting.Value)
			if err == nil {
				return t
			}
		}
	}
	return time.Time{}
}
