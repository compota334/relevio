package hooks

import (
	"io"

	"github.com/compota334/relevio/internal/archive"
)

// sessionEnd archives the session that is closing. Claude Code does not wait for
// SessionEnd hooks (they share about 1.5 s), so this only launches the archive,
// which waits by itself for the transcript to stop changing. It prints nothing,
// since nobody reads this event's output: a background run reports through the
// archive's status file, which the next session start reads.
func sessionEnd(p payload, _ io.Writer) error {
	transcript := p.text("transcript_path")
	if !archives(hostOf(p), transcript) {
		return nil
	}
	return archive.SessionEnd(p.text("session_id"), transcript)
}
