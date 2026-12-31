package hooks

import (
	"encoding/json"
	"io"
	"slices"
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
		missing := notDelivered(folderOf(p.text("cwd"), project), session, handoff)
		left := len(base.LaunchedBy(session))
		if clocks+left > 0 {
			missing = append(missing, "Something of yours is still there: "+count(clocks, "clock", "clocks")+" and "+count(left, "process", "processes")+". Nobody will watch them: stop them. Two may stay: a job the user wants running, named in the handoff ("+base.HandOver+"), and one clock while you wait for the next session to begin.")
		}
		// Said once for each state of things: some of it may be right as it is, and
		// only the agent can know.
		told := alone.Sum(append(missing, handoff, alone.Look(project))...)
		if len(missing) > 0 && s.Seen != told {
			s.Seen = told
			if s.Save() != nil {
				return nil
			}
			return sendBack(out, "You are working alone and your handoff ("+handoff+") is written, but this session does not look put away yet. "+strings.Join(missing, " ")+" What is right as it is, leave: this is said once.")
		}
		if clocks == 0 {
			// It ended: it is no longer the one in charge.
			s.On, s.Seen = false, ""
			_ = s.Save()
		}
		return nil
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

// folderOf is where the session works, if that is a checkout of the project: it may
// have moved to a worktree of its own.
func folderOf(cwd, project string) string {
	if cwd == "" {
		return project
	}
	here, err := base.StateDir(cwd)
	if there, err2 := base.StateDir(project); err != nil || err2 != nil || here != there {
		return project
	}
	return cwd
}

// notDelivered says what is missing for the next session to find this one's last work
// and its handoff.
func notDelivered(dir, session, name string) (missing []string) {
	file := "docs/handoff/" + name
	// Two branches can hold different handoffs under one name.
	mine := func(commit string) bool {
		text, err := base.Git(dir, "show", commit+":"+file)
		return err == nil && slices.ContainsFunc(strings.Split(text, "\n"), func(line string) bool {
			return base.ResumesSession(line, session)
		})
	}
	holding := func(is func(string) bool, where string) string {
		out, _ := base.Git(dir, "log", "--format=%H", where, "--", ":(top)"+file)
		for _, commit := range base.Words(out) {
			if is(commit) {
				return commit
			}
		}
		return ""
	}
	// The line of work it stands on goes first: a merge may have put a copy elsewhere.
	commit, from := holding(mine, "HEAD"), []string{"HEAD"}
	if commit == "" {
		if commit = holding(mine, "--all"); commit == "" {
			return []string{"The handoff is not committed: commit it, and push it if the project has a remote."}
		}
		branches, _ := base.Git(dir, "for-each-ref", "--contains", commit, "--format=%(refname)", "refs/heads")
		from = base.Words(branches)
	}
	if top, err := base.Git(dir, "rev-parse", "--show-toplevel"); err == nil {
		if n := len(alone.Changed(top)); n > 0 {
			missing = append(missing, "There are uncommitted files ("+num(int64(n))+") in "+base.Printable(top)+": commit yours, and leave the ones that are not.")
		}
	}
	if me, _ := base.Git(dir, "config", "user.email"); len(from) > 0 && me != "" {
		// Merges, and what other people commit on a shared branch, are not its work.
		later, _ := base.Git(dir, append(append([]string{"log", "--no-merges", "--format=%ce"}, from...), "^"+commit)...)
		if slices.Contains(strings.Split(later, "\n"), me) {
			missing = append(missing, "There are commits after the handoff: if they are yours, bring it up to date.")
		}
	}
	if remotes, _ := base.Git(dir, "remote"); remotes != "" {
		version := func(commit string) string {
			blob, _ := base.Git(dir, "rev-parse", commit+":"+file)
			return blob
		}
		here := version(commit)
		if holding(func(sent string) bool { return version(sent) == here }, "--remotes") == "" {
			missing = append(missing, "This version of the handoff is not on the remote: push it. If there is no network, leave it.")
		}
	}
	return missing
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
