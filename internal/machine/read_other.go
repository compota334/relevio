//go:build !linux

package machine

// Read is empty here for now: neither macOS nor Windows has been tried.
func Read(string) Reading { return unread() }
