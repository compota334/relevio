// Command relevio is the program behind relevio's hooks and commands, one
// binary for Linux, macOS and Windows. The .sh files in hooks/ and scripts/ are
// only doors into it: they find the right build and pass their arguments on.
package main

import (
	"fmt"
	"os"

	"github.com/compota334/relevio/internal/archive"
	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/handoff"
	"github.com/compota334/relevio/internal/hooks"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: relevio <hook|open|index|trace|recap|areas|header|migrate|alone|state|welcome|settings|panel|archive|version> [arguments]")
		os.Exit(2)
	}
	name, args := os.Args[1], os.Args[2:]
	switch name {
	case "version":
		fmt.Println(base.Version)
	case "hook":
		os.Exit(hooks.Run(args))
	case "archive":
		os.Exit(archive.Run(args))
	default:
		os.Exit(handoff.Run(name, args))
	}
}
