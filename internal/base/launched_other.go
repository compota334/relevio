//go:build !linux

package base

// LaunchedBySessions is always empty here: these systems do not show the environment
// of a running process in a way relevio can rely on.
func LaunchedBySessions() []Launched { return nil }
