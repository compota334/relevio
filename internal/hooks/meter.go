package hooks

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/compota334/relevio/internal/alone"
	"github.com/compota334/relevio/internal/base"
	"github.com/compota334/relevio/internal/machine"
)

// The context meter. The model cannot see how full its own window is: after
// every tool call this reads it and tells the agent, once per band.
//
// DESIGN RULE (anti-anticipation): every instruction travels WITH the event that
// triggers it, never before. The checkpoints are a bare number with no talk of
// closing (even "this is not a close signal" plants the idea); the soft message
// describes the best moment of the session without asking for the handoff; the
// hard one carries the whole close-out, because it is the first time the agent
// needs it. Agents that learned the close-out early were seen closing at 60%.
//
// With a known window it speaks at every 10% up to 60, at the two close-out
// marks (70 and 80, or CLAUDE_CONTEXT_WARN) and at 85, 90, 95 and 99. With an
// unknown one it reports the count at every 100k tokens and leaves the
// judgement to the agent. A host it cannot read at all is said out loud, once:
// an agent must not wait for reports that cannot come.
type meter struct {
	out      io.Writer
	marks    marks
	host     string
	kickoff  string
	index    string // the command that rebuilds the index
	header   string // the command that prints a handoff's header
	project  string
	session  string
	reported bool // the message is a context report, which carries the line about the computer
	stop     bool // it is the STOP at 99%: nothing may dilute it

	used    int64
	model   string
	version string // of Claude Code, "" when it does not say
	limit   int64  // the window percentages are measured against, 0 when unknown
	// markedAgainst is the window the marks belong to when it is not limit.
	markedAgainst int64
	// estimated: limit is only where a summary is expected, so nothing may stop for it.
	estimated bool
	// note rides on the first message of this call, whatever it is, and goes
	// alone if there is none: its mark is already spent, so it would be lost.
	note string
	// toUser is shown to the user by the host, beside what the agent gets.
	toUser string
}

func contextWarn(p payload, out io.Writer) error {
	by := alone.State{Mode: alone.Off}
	if isClaude(hostOf(p)) {
		by = alone.Glance(projectDir(p.text("cwd")), p.text("session_id"))
	}
	if by.Mode == alone.Stopped {
		return cut(out, by) // its subagents too: each one stops itself
	}
	// A SUBAGENT's tool calls run this too, with the main session's id and
	// transcript. Speaking here would hand it the main agent's notice and spend
	// the mark. agent_id marks one; agent_type does not, a main session opened
	// with --agent carries it too (Claude Code 2.1.316 and 2.1.354).
	if p.text("agent_id") != "" {
		return nil
	}
	session := p.text("session_id")
	if session == "" && p != nil {
		session = "nosession"
	}
	m := &meter{out: out, host: hostOf(p)}
	m.kickoff = kickoffOf(m.host)
	m.index = "relevio-index.sh (NOT FOUND beside relevio's hooks: report that, and do not assume the install is out of date)"
	m.header = "relevio-header.sh (NOT FOUND beside relevio's hooks)"
	if dir := scriptsDir(); dir != "" {
		m.index = `bash "` + dir + `/relevio-index.sh"`
		m.header = `bash "` + dir + `/relevio-header.sh"`
	}
	m.project, m.session = projectDir(p.text("cwd")), session
	var safe bool
	if m.marks, safe = openMarks(session); !safe {
		// With no safe mark it cannot be said only once, so it is said each time.
		return m.say("relevio: its private marker directory (" + m.marks.dir + ") is missing, is a symlink, or belongs to another user, so context-window reporting is OFF until it is fixed. Tell the user.")
	}
	m.toUser = newlyAlone(m.marks, by)
	if by.Mode == alone.Over && m.marks.once(overMark(by)) {
		// Here too, because one turn can last for hours.
		return m.say(strings.TrimSpace(by.Text("over")))
	}
	if by, why, at := alone.Led(session); why != "" && isClaude(m.host) && m.marks.once("led-"+why+"-"+by+"-"+num(at)) {
		return m.say(ledText(by, why))
	}
	message := m.unreadable(p, session)
	if message == "" && m.used > 0 {
		message = m.report(p)
	}
	return m.say(m.withComputer(message))
}

// ledText is for a session that one left alone may have opened, when that one has to stop.
func ledText(by, why string) string {
	what := "the user STOPPED, from a terminal, session " + by
	if why == "over" {
		what = "the time that the user gave ended for session " + by
	}
	return "relevio: " + what + ", which may have opened this one. If what you are doing came from that session, it is for you too: begin nothing new, bring what you have to a point that can be left, commit it, cancel your clocks, background tasks and agents, write your handoff if there is work left, and end your turn. If the user is in this conversation, go on with them, and first run relevio-alone.sh off."
}

// withComputer adds how the computer is doing: one line in every context report,
// and at any other moment only what just changed for the worse. RELEVIO_COMPUTER=off
// turns it off.
func (m *meter) withComputer(message string) string {
	if m.stop || os.Getenv("RELEVIO_COMPUTER") == "off" {
		return message
	}
	low, ok := int64(machine.LowBattery), true
	if set := os.Getenv("RELEVIO_BATTERY_LOW"); set != "" {
		if low, ok = wholeNumber(set); !ok || low > 100 {
			low = machine.LowBattery
			message = joined(message, m.onceSaid("battery-config", `relevio: RELEVIO_BATTERY_LOW is invalid ("`+set+`"). Expected a percentage such as 20, which is used until it is fixed; tell the user.`), "\n")
		}
	}
	look := sync.OnceValue(func() machine.Reading { return machine.Read(m.project) })
	news := machine.Watch(m.marks.file("computer"), time.Now(), int(low), look)
	if m.reported && message != "" {
		message = joined(message, look().Line(), "\n")
	}
	return joined(message, news, "\n")
}

// joined puts two texts together, with nothing between them when one is empty.
func joined(a, b, between string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + between + b
}

// say hands over a message and the pending note, or nothing when there is neither.
func (m *meter) say(message string) error {
	if message = joined(m.note, message, "\n\n"); message == "" && m.toUser == "" {
		return nil
	}
	return sayBoth(m.out, "PostToolUse", message, m.toUser)
}

// unreadable reads the usage, the model and its window, and returns the notice to give when
// this host can never be read. A count that is only not there yet leaves used
// at 0 and says nothing: the next tool call tries again.
func (m *meter) unreadable(p payload, session string) string {
	transcript := p.text("transcript_path")
	switch {
	case m.host == zcode:
		db := zcodeDB()
		if !isFile(db) {
			return m.off("this is a ZCode session, but ZCode's usage database is not where relevio expects it (" + db + "), so context-window usage cannot be measured. Point RELEVIO_ZCODE_DB at the db.sqlite to fix it.")
		}
		if _, err := exec.LookPath("python3"); err != nil {
			return m.off("this is a ZCode session, but python3 is not available, and relevio needs it to read ZCode's usage database, so context-window usage cannot be measured.")
		}
		used, err := zcodeUsage(db, session)
		if err != nil {
			return m.off("this is a ZCode session, but reading ZCode's usage database failed (" + db + "), so context-window usage cannot be measured.")
		}
		m.used, m.model = used, zcodeModel(p.text("model"))
		m.limit = zcodeWindowOf(m.model)
	case transcript != "":
		// A path that leads to no file, or to one that cannot be read now, is
		// a passing state, not a foreign host.
		if isFile(transcript) {
			if m.host == codex {
				m.used, m.limit, _ = codexUsage(transcript)
			} else {
				m.used, m.model, m.version, _ = lastAnswer(transcript)
				m.limit = windowOf(m.model)
			}
		}
	default:
		// Devin, for one, loads .claude/ hooks but sends no transcript.
		return m.off("this host agent sends no transcript path in its hook payloads, so relevio cannot measure context-window usage here.")
	}
	return ""
}

// off is the one notice of a host that cannot be read. It carries the handoff
// pointer itself, since no later band will ever come to bring it.
func (m *meter) off(why string) string {
	if !m.marks.once("foreign") {
		return ""
	}
	return "relevio: " + why + " Usage reporting is OFF for this whole session: no token counts and no percentage warnings will arrive, and silence tells you NOTHING about the window. Never guess or invent a usage figure. You know your own model and window: use that knowledge to decide when to wrap up the session with a handoff (write it in docs/handoff/, regenerate the index with " + m.index + ", commit and push, then a fresh session), and keep the user informed of where things stand."
}

// onceSaid is the message the first time a mark is asked for, and nothing after.
func (m *meter) onceSaid(mark, message string) string {
	if !m.marks.once(mark) {
		return ""
	}
	return message
}

// report is what to say about a usage that was read, or nothing.
func (m *meter) report(p payload) string {
	explicit := os.Getenv("CLAUDE_CONTEXT_LIMIT")
	if explicit != "" {
		var ok bool
		if m.limit, ok = wholeNumber(explicit); !ok || explicit[0] == '0' {
			return m.onceSaid("config", "relevio: CLAUDE_CONTEXT_LIMIT is invalid: it must be a whole number of tokens, such as 1000000. Context warnings are DISABLED until it is fixed; tell the user.")
		}
	}
	if isClaude(m.host) {
		m.compactionNote(projectDir(p.text("cwd")))
	}
	m.debug(p.text("model"))
	used := num(m.used)
	if m.limit == 0 {
		// The first report comes even below the first 100k mark: an agent with no
		// number rations its work for fear of the window. It is told to leave the
		// ending to the user: when it was asked to decide, sessions ended at half
		// a window.
		m.reported = true
		return m.onceSaid("k"+num(m.used/100_000), "CONTEXT: "+used+` tokens of your context window used so far. relevio does not recognize this session's model, so it cannot compute a percentage of the context window, and it will not guess one (a wrong guess would either fire false alarms or stay silent past the real ceiling); it reports this running count on your first tool call and then at every 100k mark. You know your own window size, so read the count against it. If it tells you the window is nearly full, say so to the user in one line and let them decide what happens next: ending the session is still not your call. To get percentages instead, set "env": {"CLAUDE_CONTEXT_LIMIT": "<tokens>"} in .claude/settings.local.json.`)
	}

	warn := os.Getenv("CLAUDE_CONTEXT_WARN")
	if warn == "" {
		warn = "70,80"
	}
	softText, _, _ := strings.Cut(warn, ",")
	hardText := warn[strings.LastIndex(warn, ",")+1:]
	soft, okSoft := wholeNumber(softText)
	hard, okHard := wholeNumber(hardText)
	if !okSoft || !okHard || soft >= hard {
		return m.onceSaid("config", `relevio: CLAUDE_CONTEXT_WARN is invalid ("`+warn+`"). Expected two increasing percentages like "70,80". Context warnings are DISABLED until it is fixed; tell the user.`)
	}

	// More used than the window holds proves the window wrong, even one that was
	// set by hand: correct it and say so instead of crying STOP. Not on Codex, which
	// writes its own size down and keeps a margin above it.
	if m.used > m.limit && m.host != codex {
		if m.used > 1_000_000 {
			return m.onceSaid("config", "relevio: measured usage ("+used+" tokens) exceeds even a 1M window. The context math is broken in this environment; warnings are DISABLED for this session. Tell the user.")
		}
		if m.marks.once("limitfix") {
			wrong := ""
			if explicit != "" {
				wrong = " (your explicit CLAUDE_CONTEXT_LIMIT=" + explicit + " looks wrong)"
			}
			return "relevio: measured usage (" + used + " tokens) exceeds the assumed context window of " + num(m.limit) + " tokens, which is impossible in a real window; this session clearly runs a 1M-token window" + wrong + `. Percentages now use 1,000,000 for this session. Tell the user to make it permanent with "env": {"CLAUDE_CONTEXT_LIMIT": "1000000"} in .claude/settings.local.json.`
		}
		m.limit = 1_000_000
	}
	pct := m.used * 100 / m.limit

	// Mark every band crossed and speak only the last one not said yet. A mark
	// belongs to the window it was measured against: when the model or the
	// window changes in the middle of a session, the marks spent on the old one
	// must not silence the new one's, the handoff request above all.
	against := m.markedAgainst
	if against == 0 {
		against = m.limit
	}
	top, closing := "", false
	for _, band := range []struct {
		name  string
		level int64
	}{
		{"i10", 10}, {"i20", 20}, {"i30", 30}, {"i40", 40}, {"i50", 50}, {"i60", 60},
		{"soft", soft}, {"hard", hard}, {"g85", 85}, {"g90", 90}, {"g95", 95}, {"g99", 99},
	} {
		if m.estimated && (band.name == "g95" || band.name == "g99") {
			continue
		}
		if pct >= band.level && m.marks.once(band.name+"-"+num(against)) {
			top = band.name
			closing = closing || band.name == "hard"
		}
	}
	// Below the first band there is nothing to report, except once: the session
	// start promises a real number on the first tool call.
	if top == "" && pct < 10 && m.marks.once("i0") {
		top = "i0"
	}
	// One big step can jump over the mark that says how to close. Nobody else would say it to
	// a session that works alone: it gets that text first, however full it is, and after
	// that no band may tell it to talk to a user who is not there.
	late := slices.Contains([]string{"g85", "g90", "g95", "g99"}, top)
	switch alone := late && closeAlone(m.host, m.project, m.session) != ""; {
	case alone && closing:
		top = "hard"
	case alone:
		top = "alone"
	case closing && (top == "g90" || top == "g95"):
		top = "g85" // the one that asks for the handoff
	}
	return m.band(top, pct, softText, hardText)
}

const leftOn = "which goes first under pending in the handoff, for the next session to take over: " + base.HandOver + "."

// keepClock: an orchestrator stopped its clock before the next one had the control, and
// for a while nobody was looking at the sessions it led.
const keepClock = "If sessions that you lead go on, the clock that watches them stops last, once another session has the control or, with nobody to pass it to, at the very end."

// closeAgents comes before any handoff: at the 80% mark and after a compaction.
const closeAgents = `Close your agents first: the ones still running, since one that already finished needs nothing. Tell each to save its work and stop its own background tasks; one that works in THIS session's folder commits nothing, it tells you which files it changed and you commit them with your own work. Then check it yourself: in a folder of its own, nothing uncommitted, and nothing unpushed if the project has a remote. Only then stop it. When none is left, stop this session's own timers (wake-ups, loops, scheduled prompts) and background tasks, except a job the user wants left running, ` + leftOn + ` ` + keepClock + ` If an agent will not save or stop, tell the user which one and what is at risk; if nobody is there to answer, write the handoff anyway, with that agent and the risk first under pending. Never give the close-out commands while an agent is running.`

func (m *meter) band(name string, pct int64, soft, hard string) string {
	free := num(max(m.limit-m.used, 0))
	count := num(pct) + "% of your context window used: " + num(m.used) + " of " + num(m.limit) + " tokens, "
	still := "CONTEXT: " + count + free + " still free"
	m.reported, m.stop = true, name == "g99"
	switch name {
	case "":
		return ""
	case "i0":
		return still + ". This is your first report; the next one arrives when you cross 10%, and silence until then means you have not. Status update, no action needed."
	case "soft":
		return still + "; you passed the " + soft + "% mark. You are in the sweet spot of the session: a full session's worth of hard-won understanding is loaded in your context, AND a large share of the window (" + free + ` tokens) is still free. That combination is at its peak right now, so put it to work:
- Focus on finishing and polishing what is already in progress, committing completed items as you go.
- New requests from the user are welcome at any size: the user decides what is worth starting, and the token count above tells you how much room there is; size your approach to it.
- Begin thinking about what you would hand off to the next session: what was done, what is pending, and any reasoning or understanding built up this session that would be hard to reconstruct from scratch (approaches you ruled out, subtle couplings you found, why the obvious fix does not work).
Nothing needs to be written down yet: a later message will tell you when to write the handoff, with complete instructions. Until then, keep working.`
	case "hard":
		return still + "; you passed the " + hard + "% mark. Time to close the session, and " + free + ` tokens is enough room to do it well: no rushing, no skipped steps.
1. ` + closeAgents + `
2. Bring the work in progress to a coherent, safe stopping point at full quality (do not abandon anything mid-change). Start nothing new after this.
3. Then write the handoff, while this session's understanding is still fully loaded. Commit the finished work first, then start docs/handoff/YYYY-MM-DD_<short-title>.md with the output of '` + m.header + ` <session-id>' (the id is on relevio's "SESSION ID" line): it computes Date, Dev, Branch, Commits, Areas and Resume, and you fill in only Session, Topics and Summary. Never type those six fields by hand or copy them from an earlier handoff. Below the header it prints five headings and "Detail". The next session is shown those five whole, so fill them first: where it stands; pending, in priority order; what the user decided, quoted; what not to try again and WHY (approaches you ruled out, why the obvious fix does not work: the next session can re-read files cheaply, but cannot cheaply re-derive your conclusions); what was not verified. Under Detail goes the rest: what was done (cite the commit hashes) and the lessons learned (only real problems that took several attempts to solve; never invent one). Then run ` + m.index + `: it rebuilds the library index (generated, never hand-edited) and names the file and field if a header is malformed.
4. Run the project's checks (type-check, linter, tests: see CLAUDE.md), then commit everything, work and handoff included, and push.
5. ` + m.goodbye()
	case "alone":
		return still + ". The window is nearly full and the user is away: do no new work. Finish putting this session away, and nothing else: the handoff if it is not written, short and now, and then what 'relevio-alone.sh close' says, with the one clock that it asks for."
	case "g85":
		return still + ". If any agent is still running, close it before anything else: have it save its work and stop its background tasks (in THIS session's folder it commits nothing: you commit the files it names), check that a folder of its own has nothing uncommitted or unpushed, stop it, and then stop this session's timers and background tasks, except a job the user wants left running, " + leftOn + " " + keepClock + " If an agent will not stop and nobody is there to answer, write the handoff anyway and name it there. Never give the close-out commands while an agent is running. If a handoff has already been written for this session, keep answers short and do no new work: the window is nearly full. If NO handoff exists yet, write it NOW: docs/handoff/YYYY-MM-DD_<short-title>.md, its header printed by '" + m.header + " <session-id>', with what was done (commit hashes), lessons that cost real effort, pending work in order and the reasoning behind anything left open; then regenerate the index with " + m.index + "; commit and push."
	case "g90":
		return still + ". The window is nearly full. Answer briefly, do not read files or start anything new, and remind the user in your reply that this conversation is nearly full and new work belongs in a fresh session."
	case "g95":
		return "CONTEXT: " + count + "only " + free + " still free. The window is about to fill. Give only short answers and warn the user in EVERY reply that this conversation is about to run out of room."
	case "g99":
		return "STOP: " + count + "only " + free + " still free. Do NOT answer the user's pending request. Reply ONLY, in the user's language, that this conversation reached 99% of its context window, that one more exchange may fill it (with automatic summaries off, the next message then fails as too long; with them on, the conversation is summarized and loses its remaining detail), and ask if they are SURE they want to continue. Then wait for their explicit confirmation before doing anything else."
	}
	return still + ". Status update, no action needed."
}

// closedName goes with the rename: sessions were seen wearing the name of a closed
// one while they still worked, and a closed one kept being woken by those it started.
func (m *meter) closedName() string {
	return "The dated name says this session is CLOSED, so it comes last: only with nothing of it running and no question of it waiting for an answer here (one written under pending in the handoff does not count). Check it, in a command of its own: '" + m.header + " --closed <session-id>'. If it started other sessions that go on, first do 'Passing the control', in " + handoffGuide() + ": until then they keep waking this one, and archiving it can take them along. And it still answers: if the user writes here later to ask why something was done, tell them. If what wakes it is not the user, start no work, and say that it is closed."
}

// tellLeader is for a session that another one leads, with the user there.
const tellLeader = " If you report to another session, tell it that you close and, if one goes on with your work, which."

// goodbye is the last step of the close-out. ZCode has no rename command, but
// its database takes the new title (verified live, 2026-08-26).
func (m *meter) goodbye() string {
	if last := closeAlone(m.host, m.project, m.session); last != "" {
		return last
	}
	if isClaude(m.host) && alone.OpenedBy(m.session) != "" {
		return "If another session gave you this work, the user may be away: do not give them commands. Tell that session, with your host's tool for messages, the branch, the handoff filename and what is left. If work is left and it wants it done in a new session, that one reports to it, by its id. If the user is here, give them '/rename DD-MM-YY <short-title>' and '" + m.kickoff + "' for a NEW session, each in its own code block. " + m.closedName()
	}
	if m.host == zcode {
		return "Rename this ZCode task YOURSELF, then give the user the close-out. The title lives in ZCode's local database: ~/.zcode/cli/db/db.sqlite, table session, column title; the current task is the newest row (time_updated) whose directory equals this project's cwd. Update its title to 'DD-MM-YY <short-title>' and its time_title_updated to now-in-epoch-ms (python3 + sqlite3, busy_timeout 5000). FAIL LOUD: if the update does not affect exactly one row, or the row's OLD title does not look like this conversation, STOP and ask the user to rename via right-click on the task -> Rename task instead. The row's id (sess_...) is what the Resume: header line records. Then give '" + m.kickoff + "', in its own fenced code block so they copy it in one click, to send as the first message of a NEW session. State the branch you worked on and the handoff filename. " + m.closedName() + tellLeader
	}
	if m.host == codex {
		return "Give the user the close-out: tell them to open a NEW Codex session and start it with " + m.kickoff + " (or simply by asking to go on from the last handoff). State the branch you worked on and the handoff filename."
	}
	return "Give the user the close-out, two commands, EACH in its own fenced code block so they copy it in one click: '/rename DD-MM-YY <short-title>' to rename this session (or rename it yourself, if your host gives you a tool for that), and '" + m.kickoff + "' as the first message of a NEW session. State the branch you worked on and the handoff filename. " + m.closedName() + tellLeader
}

// debug writes what was resolved, once per session, with RELEVIO_DEBUG set: a
// model id the table does not know gives no error, only a session that never
// sees a percentage.
func (m *meter) debug(payloadModel string) {
	if os.Getenv("RELEVIO_DEBUG") == "" || !m.marks.once("debug") {
		return
	}
	or := func(value, other string) string {
		if value == "" {
			return other
		}
		return value
	}
	limit := "<raw-count>"
	if m.limit > 0 {
		limit = num(m.limit)
	}
	line := fmt.Sprintf("relevio %s host=%s payload_model=%s resolved_model=%s limit=%s used=%d\n",
		time.Now().UTC().Format(time.RFC3339), m.host, or(payloadModel, "<none>"), or(m.model, "<none>"), limit, m.used)
	f, err := os.OpenFile(m.marks.file("debug.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line)
}
