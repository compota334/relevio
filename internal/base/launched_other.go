//go:build !linux

package base

// LaunchedBySessions is not known here: these systems do not show the environment
// of a running process in a way relevio can rely on.
func LaunchedBySessions() (list []Launched, known bool) { return nil, false }
