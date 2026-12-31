package hooks

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
)

// turnEnd keeps a session that works alone from going quiet. Nothing wakes a
// session that has no task and no clock: it stays open, with its work not handed
// off, until somebody happens to look. So a turn of such a session has to end in
// one of two ways:
//   - working: something of its own is running and will wake it;
//   - put away: a handoff names it, and it left nothing running.
//
// Any other end is stopped, once per turn, and the agent is told what to do. With a
// user present it never speaks.
//
// What Claude Code sends here was seen in 2.1.316 (terminal) and 2.1.354 (desktop
// app) on 2026-12-31: background_tasks and session_crons, both empty lists when
// there is none.
func turnEnd(p payload, out io.Writer) error {
	if p.text("agent_id") != "" || !isClaude(hostOf(p)) {
		return nil
	}
	session, project := p.text("session_id"), projectDir(p.text("cwd"))
	s, err := alone.Of(project, session)
	if err != nil || !s.On {
		return nil // not a repository, or a user is there
	}
	// Already sent back once in this turn: insisting would be a loop.
	if p.text("stop_hook_active") == "true" {
		return nil
	}
	tasks, ok := list(p["background_tasks"])
	clocks, ok2 := list(p["session_crons"])
	if !ok || !ok2 {
		return nil // a Claude Code from before it said so: a guess could order a working agent to stop
	}
	if tasks > 0 {
		return nil
	}
	o := &opening{session: session, project: project}
	handoff := o.closedBy()
	left := 0
	for _, l := range base.LaunchedBySessions() {
		if l.Session == session {
			left++
		}
	}
	switch {
	case handoff != "" && clocks+left == 0:
		return nil
	case handoff != "":
		return sendBack(out, "You are working alone, your handoff ("+handoff+") is written, and something of yours is still there: "+
			count(clocks, "clock")+" and "+count(left, "process")+". Nobody will watch them. Stop them, or, if the user wants one left running, name it in the handoff ("+base.HandOver+"). If you went on working after that handoff, bring it up to date too.")
	case clocks > 0:
		now := alone.Look(project)
		same := now != "" && now == s.Seen
		s.Seen = now
		if s.Save() != nil || !same {
			return nil
		}
		return sendBack(out, "You are working alone, and since the last time your clock woke you nothing changed in the project: no commit, no file. A clock that only waits spends tokens and gets nothing done. "+whatNow(o))
	}
	return sendBack(out, "You are working alone, and this turn leaves nothing of yours running and no clock: nobody would ever wake this session. "+whatNow(o))
}

// whatNow is what a session that would go quiet can do instead.
func whatNow(o *opening) string {
	handoff := "relevio's handoff command"
	if dir := scriptsDir(); dir != "" {
		handoff = commandsDir(dir) + "/handoff.md"
	}
	return `Choose the first that is true:
1. There is work left in the plan that does not need what is missing: go on with it now, by the reversible way, and write down any question for the user.
2. What you wait for is yours and will finish (a build, a test, an agent): run it in the background, so that its end wakes you.
3. All that is left needs somebody else (the user, power, the network, a usage limit), or there is nothing left: put this session away. The user allowed it by leaving you alone, so this counts as their request: follow ` + handoff + `, with every question for them under "Pending", each with your recommendation. Leave nothing running.
If the user is in fact here, turn this off: bash "` + scriptsDir() + `/relevio-alone.sh" off`
}

func sendBack(out io.Writer, reason string) error {
	_, err := out.Write(encode(map[string]string{"decision": "block", "reason": "relevio: " + reason}, "  "))
	return err
}

// list is how many entries a list holds; ok is false when it is not a list.
func list(raw json.RawMessage) (n int, ok bool) {
	var entries []json.RawMessage
	if len(raw) == 0 || raw[0] != '[' || json.Unmarshal(raw, &entries) != nil {
		return 0, false
	}
	return len(entries), true
}

func count(n int, what string) string {
	switch {
	case n == 0:
		return "no " + what
	case n == 1:
		return "1 " + what
	case strings.HasSuffix(what, "s"):
		return num(int64(n)) + " " + what + "es"
	}
	return num(int64(n)) + " " + what + "s"
}
