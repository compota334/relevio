package base

import (
	"regexp"
	"time"
)

// HandOver is what a handoff says of a job left running on purpose, for the next
// session to take it over. Every message that asks for it uses these words.
const HandOver = "what it does, its process number, how to check on it, how to stop it and when it is over"

// Launched is a process that an agent's session started and that is still running.
// Its arguments are left out on purpose: they can hold a password or an API key,
// and what relevio prints ends in a conversation or in a committed handoff.
type Launched struct {
	PID     int
	Names   []string // the programs of its tree, such as bash and python3
	Folder  string
	Age     time.Duration
	Session string
}

// SessionID is the form of a session's id, checked before it becomes a file name.
var SessionID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// PersonAt says whether a session of Claude Code was opened by a person, from its
// CLAUDE_CODE_ENTRYPOINT: the terminal, the VS Code extension or the desktop app, of
// the values its documentation lists (monitoring-usage, app.entrypoint, read
// 2027-01-01). The others are programs, and so is one that is not known.
func PersonAt(entrypoint string) bool {
	switch entrypoint {
	case "cli", "claude-vscode", "claude-desktop":
		return true
	}
	return false
}
