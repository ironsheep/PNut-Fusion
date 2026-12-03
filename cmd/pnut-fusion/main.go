// Command pnut-fusion compiles Parallax Propeller P1 (Spin/PASM) and
// P2 (Spin2/PASM2) source.
//
// All behaviour lives in internal/cli so that tests can run the whole
// command in-process, which is how the regression suite gets coverage.
package main

import (
	"os"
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
		Clock:   time.Now,
	}))
}
