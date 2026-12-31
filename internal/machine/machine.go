// Package machine reads how the computer is doing (power, heat, load, memory and
// disk), for the agent that works on it. What cannot be read is left out: a value
// is never guessed, and never shown as zero.
package machine

import (
	"fmt"
	"strings"
	"time"
)

// Reading is one look at the computer. A field that could not be read is -1.
type Reading struct {
	Plugged int // 1 plugged in, 0 on battery
	Battery int // percent
	Celsius int // the processor
	// Waited is the share of the last minute in which some program was ready to
	// run and had no processor, in percent. A temperature jumps in seconds; this
	// does not.
	Waited int
	// Stalled is the same for programs held up because memory was short.
	Stalled int
	// Slowed counts the milliseconds, since the computer started, in which the
	// processor slowed itself down because of heat.
	Slowed            int64
	MemFree, MemTotal int64 // bytes
	DiskFree          int64 // bytes, where the project is
}

func unread() Reading {
	return Reading{Plugged: -1, Battery: -1, Celsius: -1, Waited: -1, Stalled: -1, Slowed: -1, MemFree: -1, MemTotal: -1, DiskFree: -1}
}

// From these shares of a minute on, the line says so.
const (
	busy     = 25
	veryBusy = 60
)

// Line is the reading in one line, or "" when nothing could be read.
func (r Reading) Line() string {
	var parts []string
	add := func(format string, args ...any) { parts = append(parts, fmt.Sprintf(format, args...)) }
	switch {
	case r.Battery >= 0 && r.Plugged == 1:
		add("plugged in, battery %d%%", r.Battery)
	case r.Battery >= 0 && r.Plugged == 0:
		add("ON BATTERY, %d%% left", r.Battery)
	case r.Battery >= 0:
		add("battery %d%%", r.Battery)
	}
	load := ""
	switch {
	case r.Waited >= veryBusy:
		load = "very busy"
	case r.Waited >= busy:
		load = "busy"
	case r.Waited >= 0:
		load = "not busy"
	}
	switch {
	case r.Celsius >= 0 && load != "":
		add("processor %d C, %s", r.Celsius, load)
	case r.Celsius >= 0:
		add("processor %d C", r.Celsius)
	case load != "":
		add("processor %s", load)
	}
	if r.MemFree >= 0 && r.MemTotal > 0 {
		add("%s of %s GB of memory free", gb(r.MemFree), gb(r.MemTotal))
	}
	if r.DiskFree >= 0 {
		add("%s GB of disk free", gb(r.DiskFree))
	}
	if len(parts) == 0 {
		return ""
	}
	return "COMPUTER: " + strings.Join(parts, "; ") + "."
}

// gb rounds down, so that it never promises room there is not.
func gb(bytes int64) string {
	const one = 1_000_000_000
	if bytes < 10*one {
		return fmt.Sprintf("%d.%d", bytes/one, bytes%one/(one/10))
	}
	return fmt.Sprint(bytes / one)
}

// RestartedSince says whether the computer started after that moment. It is false
// when either time is not known.
func RestartedSince(t time.Time) bool { return !t.IsZero() && t.Before(started()) }
