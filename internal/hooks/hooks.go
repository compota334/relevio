// Package hooks is what the host agent runs by itself: the context meter, the
// session start and the session end.
package hooks

// Run runs one hook by name, reading the host's payload from standard input.
func Run(args []string) int { return 0 }
