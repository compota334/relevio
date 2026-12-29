// Package archive keeps an encrypted copy of every Claude Code conversation on
// this machine, so that one Claude Code deleted can be put back and resumed.
//
// Each session is compressed and encrypted with age to two keys: a main key,
// itself locked by a passphrase, and a recovery key only the user has. Archiving
// needs neither: it encrypts to their public halves, so nothing that runs in the
// background ever holds a secret. What needs one runs only in the user's own
// terminal.
//
// The archive lives in ~/.relevio (or $RELEVIO_HOME), outside every git
// repository. Its folders, names and records are a format: relevio wrote them in
// bash up to v0.26, and an archive made then goes on working.
package archive

import (
	"bufio"
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/compota334/relevio/internal/base"
)

const (
	formatNumber = "1"
	day          = 24 * time.Hour
)

//go:embed text
var texts embed.FS

// text is one of the long texts, whatever line endings the checkout had.
func text(name string) string {
	b, err := texts.ReadFile("text/" + name)
	if err != nil {
		panic(err) // the file is part of the program
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// exit ends a command with that code, once it has said why by itself.
type exit int

func (e exit) Error() string { return "exit " + strconv.Itoa(int(e)) }

type archive struct {
	home     string // ~/.relevio, or RELEVIO_HOME
	claude   string // Claude Code's own folder
	projects string
	self     string // the command to show the user, up to the archive command
	out, err io.Writer
	gate     bool // the test gate, see newArchive
	vault    vault
	knobs    knobs

	stdin *bufio.Reader
	style style

	run     runState
	rows    map[string]row // the current sessions in the index, by folder/id
	forgot  map[string]bool
	copy    copyState
	stamps  map[string]stampRow
	dirty   bool // the stamps have something to save
	atExit  []func()
	exiting sync.Once
	swap    sync.Mutex // held while the archive changes places: a signal waits for it
	workers int        // sessions archived side by side, 1 when it is not set
	behind  bool       // a background run
	records sync.Mutex // held over run, rows and the index: see apart
}

// knobs are the times and the limits, which only the tests change.
type knobs struct {
	setupBackfill bool
	quiet         time.Duration // how long a transcript must sit still before a sweep takes it
	lockWait      time.Duration
	stableWait    bool
	freeKB        int64 // -1 asks the disk
	failAfter     int   // 0 never fails
	stampMaxWait  time.Duration
	stampRetry    time.Duration
	upgradeAfter  time.Duration
	explorers     []string
	calendars     []string
}

// newArchive resolves the places and the test gate.
//
// The gate, RELEVIO_TEST_INSECURE_KEYS=1, stores the main key unprotected and
// reads secrets from standard input, because the tests have no terminal. It is
// honoured ONLY for a throwaway home, never the real one.
func newArchive(out, errOut io.Writer) (*archive, error) {
	claude := base.ConfigDir()
	a := &archive{
		home: base.EnvPath("RELEVIO_HOME", base.HomeDir()+"/.relevio"), claude: claude, projects: claude + "/projects",
		out: out, err: errOut, stdin: bufio.NewReader(os.Stdin), self: selfCommand(),
		gate: os.Getenv("RELEVIO_TEST_INSECURE_KEYS") == "1", vault: systemVault{},
		knobs: knobs{
			setupBackfill: true, quiet: 2 * time.Minute, lockWait: 2 * time.Minute, stableWait: true, freeKB: -1,
			stampMaxWait: day, stampRetry: time.Hour, upgradeAfter: time.Hour,
			explorers: []string{"https://blockstream.info/api", "https://mempool.space/api"},
			calendars: calendarPool,
		},
	}
	if !filepath.IsAbs(a.home) {
		abs, err := filepath.Abs(a.home)
		if err != nil {
			return nil, err
		}
		a.home = base.Slash(abs)
	}
	if !a.gate {
		return a, nil
	}
	if os.Getenv("RELEVIO_HOME") == "" || samePath(a.home, base.HomeDir()+"/.relevio") {
		return nil, base.Failf("RELEVIO_TEST_INSECURE_KEYS is for tests only, and only with RELEVIO_HOME pointing at a throwaway directory. Unset it.")
	}
	a.vault = folderVault(os.Getenv("RELEVIO_TEST_KEYCHAIN"))
	return a, a.knobs.fromTests()
}

func (k *knobs) fromTests() error {
	k.setupBackfill = os.Getenv("RELEVIO_TEST_SETUP_BACKFILL") == "yes"
	k.stableWait = os.Getenv("RELEVIO_TEST_STABLE_WAIT") != "0"
	for _, n := range []struct {
		name string
		set  func(int64)
	}{
		{"QUIET_MIN", func(v int64) { k.quiet = time.Duration(v) * time.Minute }},
		{"LOCK_WAIT", func(v int64) { k.lockWait = time.Duration(v) * time.Second }},
		{"FREE_KB", func(v int64) { k.freeKB = v }},
		{"FAIL_AFTER", func(v int64) { k.failAfter = int(v) }},
		{"STAMP_MAX_WAIT", func(v int64) { k.stampMaxWait = time.Duration(v) * time.Second }},
		{"STAMP_RETRY", func(v int64) { k.stampRetry = time.Duration(v) * time.Second }},
		{"STAMP_UPGRADE_AFTER", func(v int64) { k.upgradeAfter = time.Duration(v) * time.Second }},
	} {
		value := os.Getenv("RELEVIO_TEST_" + n.name)
		if value == "" {
			continue
		}
		v, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return base.Failf("RELEVIO_TEST_%s is not a number.", n.name)
		}
		n.set(v)
	}
	if v := base.Words(os.Getenv("RELEVIO_TEST_EXPLORERS")); len(v) > 0 {
		k.explorers = v
	}
	if v := base.Words(os.Getenv("RELEVIO_TEST_CALENDARS")); len(v) > 0 {
		k.calendars = v
	}
	return nil
}

// Run runs one archive command and returns its exit code.
func Run(args []string) int {
	restrictNewFiles()
	a, err := newArchive(os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR: "+err.Error())
		return 2
	}
	a.style = styleFor(os.Stdout, os.Stderr)
	// Closing the terminal or pressing Ctrl-C releases the lock, wipes what is
	// half done and turns the terminal's echo back on.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-stop
		a.swap.Lock()
		a.records.Lock() // no session may enter the index once the lock is released
		removeUnfinished()
		a.finish(exit(130))
		os.Exit(130)
	}()
	err = a.command(args)
	a.finish(err)
	var code exit
	switch {
	case err == nil:
		return 0
	case errors.As(err, &code):
		return int(code)
	}
	fmt.Fprintln(os.Stderr, "ERROR: "+err.Error())
	return 2
}

func (a *archive) command(args []string) error {
	name := ""
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}
	run, known := map[string]func([]string) error{
		"setup": a.cmdSetup, "status": a.cmdStatus, "guide": a.cmdGuide, "notice": a.cmdNotice,
		"sync": a.cmdSync, "backfill": a.cmdBackfill, "list": a.cmdList,
		"restore": a.cmdRestore, "keys": a.cmdKeys, "forget": a.cmdForget,
		"remote": a.cmdRemote, "push": a.cmdPush, "verify": a.cmdVerify, "pull": a.cmdPull,
		"stamp": a.cmdStamp, "proof": a.cmdProof, "proof-check": a.cmdProofCheck,
		"off": a.cmdOff, "on": a.cmdOn,
	}[name]
	switch {
	case known:
		return run(args)
	case name == "-h", name == "--help", name == "help":
		a.print(text("usage.txt"))
		return nil
	case name == "":
		a.print(text("usage.txt"))
		return exit(2)
	}
	return base.Failf("unknown command '%s'. Run with --help for the list.", base.Safe(name))
}

// onExit leaves something to undo when the command ends, however it ends.
func (a *archive) onExit(f func()) { a.atExit = append(a.atExit, f) }

// finish undoes in reverse order: what was made last goes first, and the lock is
// released after the files it protected are gone.
func (a *archive) finish(err error) {
	a.exiting.Do(func() {
		a.endInterrupted(err)
		for i := len(a.atExit) - 1; i >= 0; i-- {
			a.atExit[i]()
		}
	})
}

func (a *archive) print(s string)               { io.WriteString(a.out, s) }
func (a *archive) say(format string, v ...any)  { fmt.Fprintf(a.out, format+"\n", v...) }
func (a *archive) warn(format string, v ...any) { fmt.Fprintf(a.err, format+"\n", v...) }

// --- the archive's home ---

// checkHome refuses a home that could leak or be swapped: a link can point the
// archive anywhere, and another owner can read or replace it.
func (a *archive) checkHome() error {
	info, err := os.Lstat(a.home)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil
	case err != nil:
		return base.Failf("cannot look at %s: %v", a.home, err)
	case info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0: // a Windows junction is irregular
		return base.Failf("%s is a symbolic link. The archive must be a real directory you own: move the link away and rerun.", a.home)
	case !info.IsDir() || !base.OwnedByUser(info):
		return base.Failf("%s exists but is not a directory owned by you. Move it away and rerun.", a.home)
	}
	return nil
}

// checkWritable also refuses a home inside a git work tree, one `git add -A`
// away from a commit. It is apart from checkHome so that off, on, list and the
// notice still work for a user whose home folder is itself a work tree.
func (a *archive) checkWritable() error {
	if err := a.checkHome(); err != nil {
		return err
	}
	dir := a.home
	for !isDir(dir) && filepath.Dir(dir) != dir {
		dir = filepath.Dir(dir)
	}
	if tree, err := base.Git(dir, "rev-parse", "--show-toplevel"); err == nil {
		return base.Failf("%s is inside a git work tree (%s). An archive of conversations must never be committable: set RELEVIO_HOME to a directory outside every repository.", a.home, tree)
	}
	return nil
}

func (a *archive) isSetUp() bool { return size(a.home+"/keys/recipients.txt") > 0 }
func (a *archive) isOff() bool   { return exists(a.home + "/off") }

// needSetUp is what every command that reads the archive asks first.
func (a *archive) needSetUp() error {
	if !a.isSetUp() {
		return base.Failf("the archive is not set up in %s.", a.home)
	}
	return a.checkFormat()
}

func (a *archive) checkFormat() error {
	if !exists(a.home + "/config") {
		return base.Failf("%s/config is missing: run setup first.", a.home)
	}
	if f := a.config("format"); f != formatNumber {
		return base.Failf("%s/config is format '%s', and this relevio reads format %s. Update relevio.", a.home, base.Safe(f), formatNumber)
	}
	return nil
}

// makeHome creates the folders, readable only by the user.
func (a *archive) makeHome() error {
	for _, dir := range []string{"", "/keys", "/archive"} {
		if err := privateDir(a.home + dir); err != nil {
			return err
		}
	}
	return nil
}

// --- small files of "key value" lines ---

// config reads one key of the config file, "" when it is not there.
func (a *archive) config(key string) string { return lineValue(a.home+"/config", key+"=") }

// configSet writes one line per key. A line break would plant other keys.
func (a *archive) configSet(key, value string) error {
	if strings.ContainsAny(value, "\r\n") {
		return base.Failf("config value for %s has a line break: refused (it would plant other keys).", key)
	}
	return a.configEdit(key, key+"="+value+"\n")
}

func (a *archive) configSetAll(pairs [][2]string) error {
	for _, p := range pairs {
		if err := a.configSet(p[0], p[1]); err != nil {
			return err
		}
	}
	return nil
}

func (a *archive) configUnset(keys ...string) error {
	for _, key := range keys {
		if err := a.configEdit(key, ""); err != nil {
			return err
		}
	}
	return nil
}

func (a *archive) configEdit(key, line string) error {
	old, err := os.ReadFile(a.home + "/config")
	if err != nil {
		return err
	}
	var b strings.Builder
	for l := range strings.Lines(string(old)) {
		if name, _, _ := strings.Cut(strings.TrimSuffix(l, "\n"), "="); name == key {
			b.WriteString(line)
			line = ""
			continue
		}
		b.WriteString(strings.TrimSuffix(l, "\n") + "\n")
	}
	b.WriteString(line)
	return writeFile(a.home+"/config", []byte(b.String()))
}

// lineValue is the rest of the first line of a file with that start.
func lineValue(file, start string) string {
	content, _ := os.ReadFile(file)
	return valueIn(content, start)
}

func valueIn(content []byte, start string) string {
	for line := range bytes.Lines(content) {
		if v, ok := bytes.CutPrefix(bytes.TrimRight(line, "\r\n"), []byte(start)); ok {
			return string(v)
		}
	}
	return ""
}

// statusLine keeps a message to one line and to what a notice can carry.
func statusLine(s string) string {
	return cut(strings.NewReplacer("\n", " ", "\t", " ", "\r", " ").Replace(s), 200)
}

func cut(s string, n int) string { return s[:min(n, len(s))] }

// stepStatus writes the small status file of the copy or of the stamps.
func (a *archive) stepStatus(step, state, message string) {
	content := fmt.Sprintf("state %s\nat %d\nmessage %s\n", state, time.Now().Unix(), statusLine(message))
	if err := writeFile(a.home+"/"+step+".status", []byte(content)); err != nil {
		a.warn("relevio: cannot write %s/%s.status: %v", a.home, step, err)
	}
}

func (a *archive) stepField(step, field string) string {
	return lineValue(a.home+"/"+step+".status", field+" ")
}

// safeMessage is the one alphabet for any outside text (an error, a path, a
// provider's message) that reaches the user or the agent.
func safeMessage(s string) string {
	b := []byte(s)
	for i, c := range b {
		if !base.IsLetter(c) && (c < '0' || c > '9') && !strings.ContainsRune(" ._/:(),-", rune(c)) {
			b[i] = '?'
		}
	}
	return string(b)
}

func (a *archive) log(format string, v ...any) {
	f, err := os.OpenFile(a.home+"/log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return // no home yet, or one that cannot be written: the command says so itself
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", utcISO(), fmt.Sprintf(format, v...))
}

// capLog keeps the last thousand lines.
func (a *archive) capLog() {
	content, err := os.ReadFile(a.home + "/log")
	if err != nil {
		return
	}
	if lines := bytes.SplitAfter(content, []byte("\n")); len(lines) > 1001 {
		_ = writeFile(a.home+"/log", bytes.Join(lines[len(lines)-1001:], nil))
	}
}

func utcISO() string   { return time.Now().UTC().Format(time.RFC3339) }
func utcStamp() string { return time.Now().UTC().Format("20060102T150405Z") }

func localTime(unix int64) string { return time.Unix(unix, 0).Format("2006-01-02 15:04") }

func humanBytes(n int64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	v, i := float64(n), 0
	for ; v >= 1024 && i < len(units)-1; i++ {
		v /= 1024
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}

// number is a field that must be digits; anything else is 0.
func number(s string) int64 {
	if !isNumber(s) {
		return 0
	}
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// --- off / on / guide ---

func (a *archive) cmdOff([]string) error {
	if err := a.checkHome(); err != nil {
		return err
	}
	if err := privateDir(a.home); err != nil {
		return err
	}
	if err := writeFile(a.home+"/off", nil); err != nil {
		return err
	}
	a.say("archive: OFF. Nothing new is archived; what is archived stays. Turn it back on with 'on'.")
	return nil
}

func (a *archive) cmdOn([]string) error {
	if err := a.checkHome(); err != nil {
		return err
	}
	if err := remove(a.home + "/off"); err != nil {
		return err
	}
	if a.isSetUp() {
		a.say("archive: on.")
	} else {
		a.say("archive: on, but NOT SET UP yet: run setup in your own terminal.")
	}
	return nil
}

// cmdGuide is for the AI assistant: the commands it may run, the ones only the
// user may type, and how to keep the user's part small. It reads no secret.
func (a *archive) cmdGuide([]string) error {
	a.print(strings.NewReplacer("$RH", a.home, "$SELF_CMD", a.self, "$CC_DIR", a.claude).Replace(text("guide.txt")))
	return nil
}
