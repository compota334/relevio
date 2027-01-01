package handoff

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

var (
	claudeID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	zcodeID  = regexp.MustCompile(`^sess_[A-Za-z0-9_-]+$`)
	devName  = regexp.MustCompile(`^[A-Z][A-Z0-9_-]*$`)

	notInName = regexp.MustCompile(`[^A-Z0-9-]+`)
)

// runHeader prints the header of this session's handoff with everything git and
// the host already know, and leaves the agent only what needs judgement: written
// by hand, those fields came from the previous handoff or from a guess.
func runHeader(out *bufio.Writer, args []string) error {
	id, noID, since, closed := "", false, "", false
	for ; len(args) > 0; args = args[1:] {
		switch a := args[0]; {
		case a == "--since":
			if len(args) < 2 || args[1] == "" {
				return base.Failf("--since needs a date")
			}
			since, args = args[1], args[1:]
		case a == "--no-session-id":
			noID = true
		case a == "--closed":
			closed = true
		case a == "-h" || a == "--help":
			return errHelp
		case strings.HasPrefix(a, "-"):
			return base.Failf("unknown argument: %s (usage: relevio-header.sh <session-id> [--since <date>])", base.Printable(a))
		case id != "":
			return base.Failf("more than one session id given")
		default:
			id = a
		}
	}
	if closed {
		if !sessionID.MatchString(id) || noID || since != "" {
			return base.Failf("usage: relevio-header.sh --closed <session-id>")
		}
		return checkClosed(out, id)
	}
	// With the id of another, that one would count as closed, and its work as this one's.
	if me := os.Getenv("CLAUDE_CODE_SESSION_ID"); me != "" && id != "" && me != id {
		return base.Failf("%s is not this session, which is %s. A handoff names the session that writes it", base.Printable(id), base.Printable(me))
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
	resume, err := r.resumeLine(id, noID)
	if err != nil {
		return err
	}
	dev, source := r.config["relevio.dev"], ""
	if dev == "" {
		if dev, source = r.likelyDev(); dev == "" {
			return base.Failf(`relevio does not know this developer's short name, which the Dev field needs: this clone records none, no earlier handoff of theirs was found, and git's user.name gives none. Ask the user for it, then record it once for this clone:

    git config relevio.dev NICO

(their own short name, in capitals).`)
		}
	}
	if !devName.MatchString(dev) {
		return base.Failf(`git config relevio.dev holds "%s", which is not a short name in capitals (letters, digits, '_' or '-', such as NICO or ANA_B). Ask the user for the right one and record it with: git config relevio.dev <NAME>`, base.Safe(dev))
	}
	if r.here == "" {
		return base.Failf("this checkout is on a detached HEAD, so there is no branch to record. A handoff names the branch its work lives on: switch to that branch first (the close-out detaches only AFTER the handoff is pushed).")
	}
	if list := base.Hidden(r.here); len(list) > 0 {
		return base.Failf("the name of this branch, %s, has a character that nobody can see (%s), and no handoff with it could be read. Give the branch another name, with the user's OK: git branch -m <new-name>", base.Safe(r.here), list[0])
	}
	start, startedOn, err := r.sessionStart(id, noID, since)
	if err != nil {
		return err
	}
	// Not recorded: a wrong name would then be repeated for ever, in silence.
	if source != "" {
		fmt.Fprintf(os.Stderr, "relevio-header: Dev is %s, taken from %s because this clone records no name. Tell the user in one line; this keeps it, or another: git config relevio.dev %s\n", dev, source, dev)
	}
	// Said out loud, because a mistyped --since is still a date git accepts.
	fmt.Fprintf(os.Stderr, "relevio-header: counting your commits since %s\n", time.Unix(start, 0).Format("2006-01-02 15:04"))
	if id != "" {
		warnRunning(id)
	}
	ours, err := r.ownCommits(start, startedOn)
	if err != nil {
		return err
	}
	commits := "none"
	if len(ours) > 0 {
		commits = ours[0] + ".." + ours[len(ours)-1]
	}
	// From the session's own commits: the range may hold a teammate's.
	areas, err := r.areasOfCommits(ours)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, `Session: <fill in: DD-MM-YY short title, the name /rename will give this conversation>
Date: %s
Dev: %s
Branch: %s
Commits: %s
Areas: %s
Resume: %s
Topics: <fill in: comma-separated lowercase tags>
Summary: <fill in: one line, and no vertical bar character>

%s`, time.Now().Format(time.DateOnly), dev, r.here, commits, areas, resume, text("outline.md"))
	return nil
}

// likelyDev is the short name to use when nobody recorded one, and where it came
// from. A close-out often has no one watching, and one that stops here leaves no
// handoff at all. The name this person signed before goes first: a name spelled
// two ways splits one person's sessions in two. Only this machine's branches are
// read: anybody who pushes can write somebody else's email in a commit.
func (r *repo) likelyDev() (name, source string) {
	if me := r.config["user.email"]; me != "" {
		added, _ := log(r.top, "--branches", "--diff-filter=A", "--no-renames", "--fixed-strings", "--author=<"+me+">", "--format=%H", "--name-only", "-20", "--", folder)
		commit := ""
		for _, line := range splitLines(added) {
			if isHash(line) {
				commit = line
			} else if commit != "" && handoffName.MatchString(strings.TrimPrefix(line, folder+"/")) {
				got, err := r.objects.get(commit + ":" + line)
				if err != nil {
					break
				}
				if dev := looseIdentity(string(got.data)).dev; len(dev) <= 32 && devName.MatchString(dev) {
					return dev, "the last handoff committed with their email"
				}
			}
		}
	}
	name = strings.Trim(notInName.ReplaceAllString(strings.ToUpper(r.config["user.name"]), "_"), "_")
	if !devName.MatchString(name) {
		return "", ""
	}
	return name, "git's user.name"
}

func (r *repo) resumeLine(id string, noID bool) (string, error) {
	switch {
	case noID && id != "":
		return "", base.Failf("give a session id or --no-session-id, not both")
	case noID:
		return "unknown (this session had no id to record)", nil
	case id == "":
		return "", base.Failf(`no session id given. relevio states it at session start, on the line beginning "SESSION ID". If that line is not in your context, the session began before relevio v0.24.5: rerun with --no-session-id, and say so to the user.`)
	case claudeID.MatchString(id): // Codex ids have the same form
		content, _ := os.ReadFile(filepath.Join(r.state, "sessions", id))
		if _, _, host, _ := startRecord(string(content)); host == "codex" {
			return "codex resume " + id, nil
		}
		return "claude --resume " + id, nil
	case zcodeID.MatchString(id):
		return id + " (reopen it from ZCode's session list)", nil
	}
	return "", base.Failf(`"%s" is not a session id: a Claude Code id is a UUID, a ZCode id is sess_ followed by letters, digits, '-' and '_'. Use the exact id from the line beginning "SESSION ID".`, base.Safe(id))
}

// sessionStart is when the session began and, when relevio recorded it, the
// commit it began on.
func (r *repo) sessionStart(id string, noID bool, since string) (int64, string, error) {
	fail := func(format string, a ...any) (int64, string, error) { return 0, "", base.Failf(format, a...) }
	if since != "" {
		at, err := r.dateOf(since)
		return at.Unix(), "", err
	}
	if noID {
		return fail(`with --no-session-id there is no start record to read, so give the session's start with --since "<date>" (ask the user if you do not know it).`)
	}
	file := filepath.Join(r.state, "sessions", id)
	content, err := os.ReadFile(file)
	if err != nil {
		return fail(`relevio holds no record of when session %s began (it started before relevio v0.24.5 and its transcript gave no start, or it ran in another clone). Ask the user when this session started and rerun with --since "<date>".`, id)
	}
	start, startedOn, _, ok := startRecord(string(content))
	if !ok {
		return fail(`the start record %s is not a timestamp. Rerun with --since "<date>".`, base.Slash(file))
	}
	if startedOn == "" {
		return start, "", nil
	}
	commit, err := r.objects.commit(startedOn)
	if err != nil {
		return 0, "", err
	}
	// That boundary is gone: said, instead of counting by time alone.
	if commit == "" {
		return fail(`the commit this session started on (%s) no longer exists in this clone, so relevio cannot tell where the session's commits begin. Ask the user when the session started and rerun with --since "<date>".`, base.Safe(startedOn[:min(12, len(startedOn))]))
	}
	return start, commit, nil
}

// dateOf reads a date in any form git accepts.
func (r *repo) dateOf(text string) (time.Time, error) {
	out, _ := base.Git(r.top, "rev-parse", "--since="+text)
	at, is := strings.CutPrefix(out, "--max-age=")
	n, err := strconv.ParseInt(at, 10, 64)
	if !is || err != nil {
		return time.Time{}, base.Failf(`git does not read "%s" as a date. Use a form such as "2026-10-15 09:30".`, base.Safe(text))
	}
	return time.Unix(n, 0), nil
}

// startRecord is what the session-start hook writes: when, on which commit, and the
// host when it is not Claude Code or ZCode.
func startRecord(content string) (start int64, commit, host string, ok bool) {
	line, _, _ := strings.Cut(content, "\n")
	words := base.Words(line)
	if len(words) == 0 {
		return 0, "", "", false
	}
	n, err := strconv.ParseUint(words[0], 10, 63) // unsigned: digits and nothing else
	for _, word := range words[1:] {
		if word == "codex" {
			host = word
		} else {
			commit = word
		}
	}
	return int64(n), commit, host, err == nil
}

// ownCommits are the ones this user committed since then on the branch's own line
// of history. What a merge brought in sits on its second parent and is not this
// session's, even under the same email; the merge itself is only yours in name. A
// rebase commits yours again with a fresh date, so they still count.
//
// The date is a filter, not git's --since: that one may stop at the first commit
// with an older date, which an amend or a skewed clock leaves in the middle.
func (r *repo) ownCommits(start int64, startedOn string) ([]string, error) {
	me := r.config["user.email"]
	if me == "" {
		return nil, base.Failf("git has no user.email here, so relevio cannot tell your commits from the ones you pulled. Set it (git config user.email ...) and rerun.")
	}
	args := []string{"--first-parent", "--reverse", "--no-merges", "--format=%h%x09%ct%x09%ce", "HEAD"}
	if startedOn != "" {
		args = append(args, "^"+startedOn)
	}
	out, err := log(r.top, args...)
	if err != nil {
		return nil, base.Failf("git could not read this branch's history.")
	}
	var ours []string
	for line := range strings.Lines(out) {
		f := strings.SplitN(strings.TrimRight(line, "\r\n"), "\t", 3)
		if at, _ := strconv.ParseInt(f[1], 10, 64); at >= start && f[2] == me {
			ours = append(ours, f[0])
		}
	}
	return ours, nil
}
