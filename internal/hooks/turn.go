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
// off, until somebody happens to look. So a turn of such a session has to end with
// a clock that will wake it, whatever else it has running: an answer that an API error
// cuts never gets to this hook, and only a clock that was already there goes on after
// it. Or it ends after 'relevio-alone.sh end', which checks that its work was put
// away. It does not try to tell that from here:
// which files and commits are the session's own, only the agent knows.
//
// A session whose time is up is told once to put its work away, and is pushed no more.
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
	tasks, ok := list(p["background_tasks"])
	clocks, ok2 := list(p["session_crons"])
	// A Claude Code from before it said so: a guess could order a working agent to stop.
	if !ok || !ok2 {
		return nil
	}
	// Already sent back once in this turn: insisting would be a loop.
	again := p.text("stop_hook_active") == "true"
	if again && tasks+clocks > 0 {
		return nil
	}
	project := projectDir(p.text("cwd"))
	s, err := alone.Of(project, p.text("session_id"))
	switch {
	case err != nil || s.Mode == alone.Off:
		return nil
	case s.Mode == alone.Ended:
		// Its last turn. From the next one on, it is the user who writes.
		if s.LastTurn() != nil || tasks+clocks == 0 {
			return nil
		}
		return sendBack(out, "You put your work away, and something of yours is still there: "+count(tasks, "background task", "background tasks")+" and "+count(clocks, "clock", "clocks")+". Stop them, except a job the user wants running that the handoff names ("+base.HandOver+").")
	case again:
		return nil
	case s.Mode == alone.Stopped:
		if tasks+clocks == 0 {
			return nil
		}
		return sendBack(out, strings.TrimPrefix(strings.TrimSpace(s.Text("stopped")), "relevio: "))
	case s.Mode == alone.Over:
		// Once. After that only a clock, which would wake it again for nothing.
		m, safe := openMarks(s.Session)
		if first := !safe || m.once(overMark(s)); !first && clocks == 0 {
			return nil
		}
		return sendBack(out, strings.TrimSpace(s.Text("over")))
	case tasks > 0 && clocks > 0:
		return nil
	case tasks > 0:
		return sendBack(out, "You are working alone, and only what you left running would wake you. If the network drops or a usage limit cuts your answer, nothing brings you back. Set a clock that repeats, as a second way to wake up, and end your turn. Stop it when you put this session away.")
	case clocks == 0:
		return sendBack(out, "You are working alone, and this turn leaves nothing of yours running and no clock: nobody would ever wake this session. "+whatNow())
	}
	now := alone.Look(project)
	same := now != "" && now == s.Seen
	s.Seen = now
	if s.Save() != nil || !same {
		return nil
	}
	return sendBack(out, "You are working alone, and since the last time your clock woke you nothing changed in the project: no commit, no file. A clock that only waits spends tokens and gets nothing done. If you wait for a session you started and it has not begun by now, leave it proposed for the user and end. Otherwise: "+whatNow())
}

// workingAlone says whether the user left this session by itself, also when its time
// is up and it has still to put its work away. Only Claude Code tells what a session
// has running, so the mode exists only there.
func workingAlone(host, project, session string) bool {
	return closeAlone(host, project, session) != ""
}

// closeAlone is how a session that works alone ends, or "" for one that does not.
func closeAlone(host, project, session string) string {
	if !isClaude(host) {
		return ""
	}
	s, err := alone.Of(project, session)
	if err != nil || !s.Working() {
		return ""
	}
	return strings.TrimSpace(s.Close())
}

// overMark is the mark that the agent was told that its time is up.
func overMark(s alone.State) string { return "alone-over-" + num(s.Until) }

// cut ends the turn of a session that the user stopped from a terminal. It does not
// depend on the agent obeying: the host stops calling the model, and the text stays in
// the conversation for when it goes on (code.claude.com/docs/en/hooks, 2027-01-01).
func cut(out io.Writer, s alone.State) error {
	_, err := out.Write(encode(map[string]any{"continue": false, "stopReason": strings.TrimSpace(s.Text("stopped"))}, "  "))
	return err
}

// newlyAlone tells the user, once and with no agent in between, that the mode is on:
// text that somebody planted may have asked for it.
func newlyAlone(m marks, s alone.State) string {
	if s.Mode != alone.On || !m.once("alone-"+num(s.Since)) {
		return ""
	}
	stop := ""
	if dir := scriptsDir(); dir != "" {
		stop = ` To stop it from a terminal, in the project's folder: bash "` + dir + `/relevio-alone.sh" stop`
	}
	return "relevio: this session works alone until " + s.Limit() + ". If you did not ask for that, say so here." + stop
}

// handoffGuide is where the whole close is explained.
func handoffGuide() string {
	if dir := scriptsDir(); dir != "" {
		return commandsDir(dir) + "/handoff.md"
	}
	return "relevio's handoff command"
}

// whatNow is what a session that would go quiet can do instead.
func whatNow() string {
	return `If relevio already told you to close this session because its window is nearly full, only 3 is true. Otherwise choose the first that is true:
1. There is work left in the plan that does not need what is missing: go on with it now, by the reversible way, and write down any question for the user.
2. What you wait for is yours and will finish (a build, a test, an agent): run it in the background, so that its end wakes you, and set a clock that repeats, in case the network drops. If it is a session that you started and it is still working, look at it, keep the clock and end your turn.
3. All that is left needs somebody else (the user, power, the network, a usage limit), or there is nothing left: put this session away. The user allowed it by leaving you alone, so this counts as their request: follow ` + handoffGuide() + `, with every question for them under "Pending", each with your recommendation. Its last step gives commands to a user who is not there: in place of it, follow what 'relevio-alone.sh close' prints.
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
