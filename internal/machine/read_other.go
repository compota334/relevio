//go:build !linux

package machine

import "time"

// Read is empty here for now: neither macOS nor Windows has been tried.
func Read(string) Reading { return unread() }

// started is not known here for now.
func started() time.Time { return time.Time{} }
