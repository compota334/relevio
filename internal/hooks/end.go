package hooks

import (
	"io"
	"os/exec"
)

// sessionEnd archives the session that is closing. Claude Code does not wait for
// SessionEnd hooks (they share about 1.5 s), so this only launches the archive
// script, which detaches itself, waits for the transcript to stop changing and
// answers everything else: off, not set up, an id that is not a session id. It
// prints nothing, since nobody reads this event's output: a background run
// reports through the archive's status file, which the next session start reads.
func sessionEnd(p payload, _ io.Writer) error {
	transcript := p.text("transcript_path")
	file := archiveScript(hostOf(p), transcript, scriptsDir())
	if file == "" {
		return nil
	}
	_ = exec.Command("bash", file, "sync", "--session", p.text("session_id"),
		"--transcript", transcript, "--wait-stable", "--detach").Run()
	return nil
}
