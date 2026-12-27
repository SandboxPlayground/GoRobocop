// Command gorobocop runs the GoRobocop static analyzer and safe autocorrector.
package main

import (
	"os"

	"github.com/SandboxPlayground/GoRobocop/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
