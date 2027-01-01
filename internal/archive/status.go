package archive

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

const week = 7 * day

// pulling says that a pull was started here and did not finish. What it brought
// so far is not proven yet, so nothing is archived on top of it.
func (a *archive) pulling() bool { return exists(a.home + "/.pull-in-progress") }

const pullUnfinished = "bringing the archive back from its copy did not finish, so nothing is archived: rerun the same pull"

// needWhole is what a command that changes the archive or its copy asks first: with
// half of it here, the copy would be told of an archive that is not the user's.
func (a *archive) needWhole() error {
	if a.pulling() {
		return base.Failf("%s", pullUnfinished)
	}
	return nil
}

func (a *archive) cmdStatus([]string) error {
	if err := a.checkHome(); err != nil {
		return err
	}
	if !a.isSetUp() {
		a.say("archive: NOT SET UP. Conversations are not being archived.")
		a.say("  Set it up in your own terminal: %s setup", a.self)
		if a.isOff() {
			a.say("  (turned off: the start-of-session notice is silenced)")
		}
		return exit(1)
	}
	if err := a.checkFormat(); err != nil {
		return err
	}
	healthy := true
	bad := func(format string, v ...any) { a.say(format, v...); healthy = false }
	if a.isOff() {
		a.say("archive: OFF (nothing new is archived; run 'on' to resume)")
	} else {
		a.say("archive: on, in %s", a.home)
	}
	if a.pulling() {
		bad("  PULL NOT FINISHED: %s", pullUnfinished)
	}
	if exists(a.keyFile("main.key")) {
		bad("  INSECURE TEST KEYS: the main key is stored unprotected (test gate)")
	}
	keys := publicKeys(a.keyFile("recipients.txt"))
	line := fmt.Sprintf("  keys: %d recipient(s):", len(keys))
	for _, k := range keys {
		line += " " + cut(k, 12) + "..."
	}
	a.say("%s", line)
	switch {
	case a.onlyInKeychain():
		a.say("  keys kept in this computer's keychain: opening asks for nothing, and if the computer is lost so is the archive. Before a copy elsewhere, in your own terminal: %s keys save", a.self)
	case a.config(heldMain) != "":
		a.say("  the main key is also in this computer's keychain: opening asks for nothing")
	}

	at := number(a.statusField("at"))
	switch state := a.statusField("state"); state {
	case "":
		a.say("  last run: none yet")
	case "running":
		if pid := int(number(a.statusField("pid"))); base.Alive(pid) {
			a.say("  last run: running now (pid %d)", pid)
		} else {
			bad("  last run: INTERRUPTED (started %s, process gone)", localTime(at))
		}
		if since, why := a.lastFailure(); since != "" {
			bad("  the one before: FAILING since %s: %s", localTime(number(since)), safeMessage(why))
		}
	case "fail":
		bad("  last run: FAILING since %s: %s", localTime(at), safeMessage(a.statusField("message")))
	default:
		a.say("  last run: ok, %s; %s", localTime(at), safeMessage(a.statusField("counts")))
		if !a.isOff() && time.Since(time.Unix(at, 0)) > week {
			bad("  STALE: no successful run in over 7 days")
		}
	}

	rows, err := a.readIndex()
	switch {
	case err != nil:
		bad("  archived: CANNOT READ the index: %v", err)
	case !exists(a.indexFile()):
		a.say("  archived: nothing yet")
	default:
		sessions, older, deleted, bytes := 0, 0, 0, int64(0)
		for _, r := range rows {
			if !r.current() {
				older++
				continue
			}
			sessions++
			bytes += number(r[colBundleBytes])
			if r[colState] == "deleted-in-claude" {
				deleted++
			}
		}
		line := fmt.Sprintf("  archived: %d session(s), %s encrypted", sessions, humanBytes(bytes))
		if older > 0 {
			line += fmt.Sprintf("; %d older generation(s)", older)
		}
		if deleted > 0 {
			line += fmt.Sprintf("; %d deleted in Claude, kept", deleted)
		}
		a.say("%s", line)
	}
	if a.loadForgotten(); len(a.forgot) > 0 {
		a.say("  forgotten: %d session(s), never archived again", len(a.forgot))
	}
	a.say("  Claude Code keeps conversations: cleanupPeriodDays %s in %s/settings.json", cleanupPeriod(a.claude+"/settings.json"), a.claude)
	a.say("  Claude Code's own conversations: %s in %s", folderBytes(a.projects), a.projects)

	// The stamps and the copy report for themselves: a broken config there shows
	// as a failing line, never as a status that stops half way.
	if err := a.showStamps(); err != nil {
		bad("  stamps: CANNOT READ: %s", cut(safeMessage(err.Error()), 150))
	}
	if a.stamping() && a.stepField("stamps", "state") == "fail" {
		healthy = false
	}
	if !a.copyIsSet() {
		a.say("  copy off this machine: none (same disk, same failure). Set one with: remote set folder <path> | remote set rclone <remote:path>")
	} else if err := a.showCopy(); err != nil {
		bad("  copy: CANNOT READ: %s", cut(safeMessage(err.Error()), 150))
	} else if a.stepField("remote", "state") == "fail" {
		healthy = false
	}
	if !healthy {
		return exit(1)
	}
	return nil
}

// cleanupPeriod is how long Claude Code keeps conversations, as its settings say.
func cleanupPeriod(file string) string {
	const unset = "unset (30 days)"
	content, err := base.ReadSettings(file, true)
	if os.IsNotExist(err) {
		return unset
	}
	if err != nil || !json.Valid(content) {
		return "unreadable"
	}
	var settings map[string]json.RawMessage
	if json.Unmarshal(content, &settings) != nil || settings["cleanupPeriodDays"] == nil {
		return unset
	}
	return base.Safe(string(settings["cleanupPeriodDays"]))
}

func folderBytes(dir string) string {
	var total int64
	err := filesUnder(dir, func(_ string, info fs.FileInfo) error { total += info.Size(); return nil })
	if err != nil {
		return "size unavailable (" + safeMessage(err.Error()) + ")"
	}
	return humanBytes(total)
}

// cmdList shows what is archived, from the index alone. Nothing is decrypted.
func (a *archive) cmdList(args []string) error {
	if len(args) > 1 {
		return base.Failf("list takes at most one query.")
	}
	q := strings.Join(args, "")
	if err := a.checkHome(); err != nil {
		return err
	}
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	if size(a.indexFile()) == 0 {
		a.say("Nothing archived yet.")
		return nil
	}
	const format = "%-36s  %-16s  %10s  %-17s  %s"
	a.say(format, "SESSION", "ARCHIVED", "SIZE", "STATE", "CWD")
	for _, r := range rows {
		if q != "" && !strings.HasPrefix(r[colID], q) && !strings.Contains(r[colFolder], q) && !strings.Contains(r[colCwd], q) {
			continue
		}
		at := r[colAt]
		if len(at) >= 16 {
			at = at[:10] + " " + at[11:16]
		}
		a.say(format, base.Printable(r[colID]), base.Printable(at), base.Printable(r[colBundleBytes]), base.Printable(r[colState]), base.Printable(base.Slash(r[colCwd])))
	}
	return nil
}

// --- what a session start is told ---

func (a *archive) cmdNotice([]string) error {
	if line := a.notice(); line != "" {
		a.say("%s", line)
	}
	return nil
}

// ailment is what is wrong with the archive, or empty: as the notice says it to the
// agent, and in the words the welcome shows the user.
type ailment struct{ notice, plain string }

func (a *archive) ailing() ailment {
	const tell = ". Tell the user in one line."
	err := a.checkHome()
	if err == nil && a.isSetUp() {
		err = a.checkWritable()
	}
	if err != nil {
		what := cut(safeMessage(err.Error()), 200)
		return ailment{"ARCHIVE FAILING: " + what + tell, "failing: " + what}
	}
	if a.isOff() {
		return ailment{}
	}
	if a.pulling() {
		return ailment{"ARCHIVE FAILING: " + pullUnfinished + tell, "stopped: " + pullUnfinished}
	}
	if !a.isSetUp() {
		return ailment{}
	}
	if exists(a.keyFile("main.key")) {
		return ailment{"ARCHIVE USES INSECURE TEST KEYS: its main key is stored unprotected" + tell, "its key is stored without protection"}
	}
	if at, why := a.lastFailure(); at != "" {
		since, what := localTime(number(at)), cut(safeMessage(why), 150)
		return ailment{fmt.Sprintf("ARCHIVE FAILING since %s: %s. Tell the user in one line; the details are in: %s status", since, what, a.self),
			"failing since " + since + ": " + what}
	}
	// Of another version, runs refuse it. With no config at all they fail, and say so
	// above.
	if exists(a.home + "/config") {
		if err := a.checkFormat(); err != nil {
			what := cut(safeMessage(err.Error()), 200)
			return ailment{"ARCHIVE FAILING: " + what + tell, "failing: " + what}
		}
	}
	// The copy, only when the archive itself has nothing to say.
	if a.copyIsSet() && a.stepField("remote", "state") == "fail" {
		what := cut(safeMessage(a.stepField("remote", "message")), 150)
		return ailment{"ARCHIVE COPY FAILING: " + what + ". Tell the user in one line; details: " + a.self + " remote status", "on here, but the copy elsewhere is failing: " + what}
	}
	switch a.statusField("state") {
	case "running":
		if !base.Alive(int(number(a.statusField("pid")))) {
			// The next run goes on from there, so it asks nothing of the user.
			return ailment{notice: "ARCHIVE INTERRUPTED: the last archiving run stopped before finishing; the next one resumes it. Tell the user in one line only if they ask about the archive."}
		}
	case "ok":
		if time.Since(time.Unix(number(a.statusField("at")), 0)) > week {
			return ailment{"ARCHIVE STALE: no archiving run has succeeded in over a week. Tell the user in one line; the details are in: " + a.self + " status",
				"nothing was kept in over a week"}
		}
	}
	return ailment{}
}

// notice is the one line for the session start's notice slot, or nothing. A
// background run cannot speak, so this speaks for it.
func (a *archive) notice() string {
	if t := a.ailing(); t.notice != "" {
		return t.notice
	}
	if a.isOff() {
		return ""
	}
	if !a.isSetUp() {
		if a.setsItselfUp() || !firstToday() {
			return ""
		}
		if a.stepField("keychain", "state") == "fail" {
			return "ARCHIVE NOT SET UP: relevio could not keep its keys in this computer's keychain (" + cut(safeMessage(a.stepField("keychain", "message")), 150) + "). Tell the user in one line that they can set it up with a passphrase instead, in their own terminal, with: " + a.self + " setup (or 'off' to stop this notice). Never run setup yourself: it asks for a passphrase."
		}
		return "ARCHIVE NOT SET UP: relevio is not archiving this machine's conversations yet. Tell the user in one line that they can set it up in their own terminal with: " + a.self + " setup (or 'off' to stop this notice). Never run setup yourself: it asks for a passphrase."
	}
	if a.stepField("keychain", "state") == "new" {
		a.stepStatus("keychain", "ok", "")
		return "ARCHIVE ON: relevio now keeps an encrypted copy of this machine's conversations in " + a.home + ", with its keys in the computer's keychain. Tell the user in one line, and that a copy off this machine is up to them (you can walk them through it: " + a.self + " guide)."
	}
	return ""
}

// setsItselfUp says whether a session start is going to set the archive up. A
// keychain that failed once is not tried again: it could ask to be unlocked at
// every start.
func (a *archive) setsItselfUp() bool {
	return autoSetup() && !a.isSetUp() && !a.isOff() && !a.pulling() && a.stepField("keychain", "state") != "fail"
}

// firstToday is true once a day per machine: the reminder to set the archive up
// must not become a nag. The folder is refused when someone else may control it,
// as the context hook refuses it.
func firstToday() bool {
	dir := base.EnvPath("XDG_CACHE_HOME", base.HomeDir()+"/.cache") + "/relevio/markers"
	if privateDir(dir) != nil {
		return false
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !base.OwnedByUser(info) {
		return false
	}
	f, err := os.OpenFile(dir+"/archive-notice-"+time.Now().Format("20060102"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	return f.Close() == nil
}

// SessionStart is what the session-start hook asks for: the notice, when its slot
// is free, and this start's sweep, launched in the background. The notice is of
// the PREVIOUS run, so it is read before the sweep begins.
func SessionStart(project, transcript string, notice bool) string {
	a, err := newArchive(os.Stdout, os.Stderr)
	if err != nil {
		return "ARCHIVE FAILING: " + cut(safeMessage(err.Error()), 200) + ". Tell the user in one line."
	}
	line := ""
	if notice {
		line = a.notice()
	}
	if a.setsItselfUp() {
		err := a.checkWritable()
		if err == nil {
			err = launch([]string{"setup", "--keychain", "--background"})
		}
		if err != nil && notice && firstToday() {
			return "ARCHIVE FAILING: " + cut(safeMessage(err.Error()), 200) + " Tell the user in one line."
		}
		return line
	}
	if !a.isSetUp() || a.isOff() {
		return line // there is nothing to sweep into
	}
	if err := background([]string{"--from-start", "--project", project, "--transcript", transcript}); err != nil && line == "" && notice {
		line = "ARCHIVE FAILING: " + cut(safeMessage(err.Error()), 200) + " Tell the user in one line."
	}
	return line
}

// SessionEnd archives the session that is closing, in the background. The hook's
// host waits for nobody, and nobody reads what it prints: a failure is left where
// the next session start finds it.
func SessionEnd(session, transcript string) error {
	a, err := newArchive(os.Stdout, os.Stderr)
	if err != nil || !a.isSetUp() || a.isOff() {
		return err
	}
	return background([]string{"--session", session, "--transcript", transcript, "--wait-stable"})
}
