// Package handoff is everything that reads handoffs: the opening, the index, the
// trace, the header of a new one and the conversion of old ones.
//
// The design rule is to fail out loud: a malformed handoff stops the run naming
// the file and the field. Nothing is guessed, nothing is skipped in silence, and
// no output file is touched until every header has been read.
package handoff

import (
	"bufio"
	"embed"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/compota334/relevio/internal/base"
)

//go:embed text
var texts embed.FS

// text is one of the long texts relevio prints, whatever line endings the
// checkout it was built from had.
func text(name string) string {
	b, err := texts.ReadFile("text/" + name)
	if err != nil {
		panic(err) // the file is part of the program
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

var commands = map[string]func(out *bufio.Writer, args []string) error{
	"open": runOpen, "index": runIndex, "trace": runTrace,
	"areas": runAreas, "header": runHeader, "migrate": runMigrate,
}

var (
	errHelp = errors.New("help")
	// errReported ends a run whose problems were already printed one by one.
	errReported = errors.New("reported")
)

// refusals are handoffs that stop the run, one line each.
type refusals []string

func (r refusals) Error() string { return strings.Join(r, "\n") }

// Run runs one command by name and returns its exit code.
func Run(name string, args []string) int {
	run, known := commands[name]
	if !known {
		fmt.Fprintf(os.Stderr, "ERROR: unknown command: %s\n", printable(name))
		return 2
	}
	out := bufio.NewWriter(os.Stdout)
	err := run(out, args)
	if errors.Is(err, errHelp) {
		out.WriteString(text("usage-" + name + ".txt"))
		err = nil
	}
	if flushed := out.Flush(); err == nil && flushed != nil {
		err = flushed
	}
	var bad refusals
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errReported):
	case errors.As(err, &bad):
		for _, line := range bad {
			fmt.Fprintln(os.Stderr, "ERROR: "+line)
		}
	default:
		fmt.Fprintln(os.Stderr, "ERROR: "+err.Error())
	}
	return 2
}

// each runs do(0) ... do(n-1) side by side, a few at a time, and returns the
// first error by position, so that the same trouble always reads the same.
func each(n int, do func(i int) error) error {
	errs := make([]error, n)
	slots := make(chan struct{}, max(4, runtime.NumCPU()))
	var wg sync.WaitGroup
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			errs[i] = do(i)
			<-slots
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// printable keeps the user's own words readable in a message, without anything
// in them that could hide text or break the line.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if base.Hidden(r) || r < 0x20 || r == 0x7F {
			return '?'
		}
		return r
	}, s)
}
