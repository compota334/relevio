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
	// Already sent back once in this turn: insisting would be a loop.
	if p.text("agent_id") != "" || p.text("stop_hook_active") == "true" {
		return nil
	}
	tasks, ok := list(p["background_tasks"])
	clocks, ok2 := list(p["session_crons"])
	// A Claude Code from before it said so: a guess could order a working agent to stop.
	if !ok || !ok2 || tasks > 0 {
		return nil
	}
	session, project := p.text("session_id"), projectDir(p.text("cwd"))
	s, on := workingAlone(hostOf(p), project, session)
	if !on {
		return nil
	}
	if handoff := closedBy(project, session); handoff != "" {
		var missing []string
		if why := notDelivered(project, handoff); why != "" {
			missing = append(missing, why)
		}
		if left := len(base.LaunchedBy(session)); clocks+left > 0 {
			missing = append(missing, "Something of yours is still there: "+count(clocks, "clock", "clocks")+" and "+count(left, "process", "processes")+". Nobody will watch them: stop them, or, if the user wants one left running, name it in the handoff ("+base.HandOver+"). Only a clock that waits for the next session to begin may stay.")
		}
		if len(missing) == 0 {
			return nil
		}
		return sendBack(out, "You are working alone and your handoff ("+handoff+") is written, but this session is not put away yet. "+strings.Join(missing, " "))
	}
	if clocks == 0 {
		return sendBack(out, "You are working alone, and this turn leaves nothing of yours running and no clock: nobody would ever wake this session. "+whatNow())
	}
	now := alone.Look(project)
	same := now != "" && now == s.Seen
	s.Seen = now
	if s.Save() != nil || !same {
		return nil
	}
	return sendBack(out, "You are working alone, and since the last time your clock woke you nothing changed in the project: no commit, no file. A clock that only waits spends tokens and gets nothing done. "+whatNow())
}

// notDelivered says what a handoff lacks for the next session to find it and to be
// able to trust it, or "".
func notDelivered(project, name string) string {
	commit, err := base.Git(project, "log", "--all", "-1", "--format=%H", "--", "docs/handoff/"+name)
	if err != nil {
		return ""
	}
	if commit == "" {
		return "The handoff is not committed: commit it, and push it if the project has a remote."
	}
	tips, _ := base.Git(project, "for-each-ref", "--contains", commit, "--format=%(objectname) %(refname)", "refs/heads", "refs/remotes")
	// The local branch says whether work went on: its copy on the remote may only be
	// behind.
	last, local, sent := false, false, false
	for line := range strings.Lines(tips) {
		tip, ref, _ := strings.Cut(strings.TrimSpace(line), " ")
		if strings.HasPrefix(ref, "refs/remotes/") {
			sent = true
			continue
		}
		local = true
		last = last || tip == commit
	}
	if local && !last {
		return "There are commits after it: if they are yours, bring it up to date, and commit and push it."
	}
	if remotes, _ := base.Git(project, "remote"); remotes != "" && !sent {
		return "It is not on the remote: push it. If there is no network, leave it and say so in the handoff."
	}
	return ""
}

// workingAlone says whether the user left this session by itself. Only Claude Code
// tells what a session has running, so the mode exists only there.
func workingAlone(host, project, session string) (alone.State, bool) {
	if !isClaude(host) {
		return alone.State{}, false
	}
	s, err := alone.Of(project, session)
	return s, err == nil && s.On
}

// whatNow is what a session that would go quiet can do instead.
func whatNow() string {
	handoff := "relevio's handoff command"
	if dir := scriptsDir(); dir != "" {
		handoff = commandsDir(dir) + "/handoff.md"
	}
	return `Choose the first that is true:
1. There is work left in the plan that does not need what is missing: go on with it now, by the reversible way, and write down any question for the user.
2. What you wait for is yours and will finish (a build, a test, an agent): run it in the background, so that its end wakes you.
3. All that is left needs somebody else (the user, power, the network, a usage limit), or there is nothing left: put this session away. The user allowed it by leaving you alone, so this counts as their request: follow ` + handoff + `, with every question for them under "Pending", each with your recommendation. Its last step gives commands to a user who is not there: in place of it, follow what 'relevio-alone.sh close' prints.
If the user is in fact here, turn this off: bash "` + scriptsDir() + `/relevio-alone.sh" off`
}

func sendBack(out io.Writer, reason string) error {
	_, err := out.Write(encode(map[string]string{"decision": "block", "reason": "relevio: " + reason}, "  "))
	return err
}

// list is how many entries a list holds; ok is false when it is not a list.
func list(raw json.RawMessage) (n int, ok bool) {
	var entries []json.RawMessage
	if json.Unmarshal(raw, &entries) != nil || entries == nil {
		return 0, false
	}
	return len(entries), true
}

func count(n int, one, many string) string {
	switch n {
	case 0:
		return "no " + many
	case 1:
		return "1 " + one
	}
	return num(int64(n)) + " " + many
}
