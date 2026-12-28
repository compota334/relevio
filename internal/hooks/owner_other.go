//go:build !unix

package hooks

import "io/fs"

// Windows has no owner number to compare: the folder is inside the user's own
// profile, which other accounts cannot write to.
func ownedByUser(fs.FileInfo) bool { return true }
