package base

import "time"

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
