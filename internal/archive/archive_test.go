package archive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

const (
	one = "11111111-0000-4000-8000-000000000001"
	two = "22222222-0000-4000-8000-000000000002"
)

// machine is a throwaway computer: a home for the archive and a Claude folder.
type machine struct {
	t      *testing.T
	dir    string
	key    *age.X25519Identity // the recovery key
	screen string              // what the last command showed
}

func newMachine(t *testing.T) *machine {
	key, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	m := &machine{t: t, dir: base.Slash(t.TempDir()), key: key}
	m.write("rec.key", key.String()+"\n")
	return m
}

func (m *machine) write(name, content string) string {
	m.t.Helper()
	file := m.dir + "/" + name
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		m.t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		m.t.Fatal(err)
	}
	return file
}

// transcript writes a session that nobody has touched for an hour.
func (m *machine) transcript(folder, id, content string) string {
	file := m.write("cc/projects/"+folder+"/"+id+".jsonl", content)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		m.t.Fatal(err)
	}
	return file
}

func (m *machine) read(name string) string {
	content, _ := os.ReadFile(m.dir + "/" + name)
	return string(content)
}

// open is this machine's archive, ready to run one command.
func (m *machine) open(typed string) (*archive, *bytes.Buffer) {
	m.t.Helper()
	for name, v := range map[string]string{
		"RELEVIO_HOME": m.dir + "/home", "CLAUDE_CONFIG_DIR": m.dir + "/cc", "XDG_CACHE_HOME": m.dir + "/cache",
		"RELEVIO_TEST_INSECURE_KEYS": "1", "RELEVIO_TEST_RECOVERY_IDENTITY": m.dir + "/rec.key",
		"RELEVIO_TEST_STABLE_WAIT": "0", "RELEVIO_TEST_LOCK_WAIT": "1",
	} {
		m.t.Setenv(name, v)
	}
	var screen bytes.Buffer
	a, err := newArchive(&screen, &screen)
	if err != nil {
		m.t.Fatal(err)
	}
	a.stdin.Reset(strings.NewReader(typed))
	return a, &screen
}

func (m *machine) run(typed string, args ...string) error {
	m.t.Helper()
	a, screen := m.open(typed)
	err := a.command(args)
	a.finish(err)
	m.screen = screen.String()
	return err
}

func (m *machine) must(typed string, args ...string) {
	m.t.Helper()
	if err := m.run(typed, args...); err != nil {
		m.t.Fatalf("%v: %v\n%s", args, err, m.screen)
	}
}

func (m *machine) refuses(why, typed string, args ...string) {
	m.t.Helper()
	if err := m.run(typed, args...); err == nil || !strings.Contains(err.Error()+m.screen, why) {
		m.t.Errorf("%v: want a refusal with %q, got %v\n%s", args, why, err, m.screen)
	}
}

func (m *machine) setup() *machine {
	m.must(m.key.String()+"\n", "setup")
	return m
}

// The whole life of an archive, on every system the tests run on.
func TestFromSetupToANewMachine(t *testing.T) {
	m := newMachine(t).setup()
	first := `{"cwd":"/w/a b","version":"2.1.1"}` + "\n" + `{"secret":"PLAIN"}` + "\n"
	file := m.transcript("-p", one, first)
	side := m.write("cc/projects/-p/"+one+"/subagents/x.txt", "side")
	old := time.Now().Add(-time.Hour)
	os.Chtimes(side, old, old)
	m.transcript("-p", two, `{"cwd":"/w"}`+"\n")
	m.must("", "backfill")
	if !strings.Contains(m.screen, "archived 2 skipped 0 deferred 0 failed 0") {
		t.Fatal(m.screen)
	}
	filesUnder(m.dir+"/home", func(p string, _ os.FileInfo) error {
		if content, _ := os.ReadFile(p); bytes.Contains(content, []byte("PLAIN")) {
			t.Errorf("%s holds the conversation in clear", p)
		}
		return nil
	})
	m.must("", "sync", "--all")
	if got := lineValue(m.dir+"/home/status", "counts "); got != "archived 0 skipped 2 deferred 0 failed 0" {
		t.Error(got)
	}

	// Lost, and back.
	os.RemoveAll(m.dir + "/cc/projects/-p")
	m.must("", "restore", one)
	if m.read("cc/projects/-p/"+one+".jsonl") != first || m.read("cc/projects/-p/"+one+"/subagents/x.txt") != "side" {
		t.Error("what came back is not what was archived")
	}
	if left, _ := filepath.Glob(m.dir + "/cc/projects/-p/.relevio-restore*"); len(left) > 0 {
		t.Error("something half done was left: ", left)
	}

	// Written again from the start: the previous one is kept.
	os.Remove(file)
	m.transcript("-p", one, `{"cwd":"/w","other":1}`+"\n")
	m.must("", "sync", "--folder", "-p")
	if index := m.read("home/index.tsv"); strings.Count(index, "superseded") != 1 {
		t.Error(index)
	}

	cloud := m.dir + "/cloud"
	os.Mkdir(cloud, 0o700)
	m.must("", "remote", "set", "folder", cloud)
	m.must("", "push")
	m.must("", "verify")
	m.must("", "push")
	if !strings.Contains(m.screen, "Done: 0 bundle(s) sent") {
		t.Error(m.screen)
	}

	other := newMachine(t)
	other.must(m.key.String()+"\n", "pull", "folder", cloud, "--only-recovery")
	if other.read("home/index.tsv") != m.read("home/index.tsv") {
		t.Error("the new machine has another index")
	}
	other.must(m.key.String()+"\n", "restore", one, "--recovery")
	if other.read("cc/projects/-p/"+one+".jsonl") != m.read("cc/projects/-p/"+one+".jsonl") {
		t.Error("the new machine restores something else")
	}
	other.must("", "push")
	if !strings.Contains(other.screen, "Done: 0 bundle(s) sent") {
		t.Error(other.screen)
	}

	m.must(m.key.String()+"\n", "keys", "reset")
	m.must("", "keys", "check")
	m.must(one[:8]+"\n", "forget", one)
	if strings.Contains(m.read("home/index.tsv"), one) {
		t.Error("forget left it in the index")
	}
	if exists(m.dir + "/home/lock") {
		t.Error("the lock was left")
	}
}

// --- what a tar may bring ---

type entry struct {
	tar.Header
	content string
}

func file(name, content string) entry {
	return entry{tar.Header{Name: name, Mode: 0o600, Size: int64(len(content))}, content}
}

// seal writes a tar.gz.age the way somebody with the public key could.
func (m *machine) seal(name string, to age.Recipient, entries ...entry) {
	m.t.Helper()
	var b bytes.Buffer
	sealed, err := age.Encrypt(&b, to)
	if err != nil {
		m.t.Fatal(err)
	}
	zipped := gzip.NewWriter(sealed)
	w := tar.NewWriter(zipped)
	for _, e := range entries {
		if err := w.WriteHeader(&e.Header); err != nil {
			m.t.Fatal(err)
		}
		io.WriteString(w, e.content)
	}
	if err := errors.Join(w.Close(), zipped.Close(), sealed.Close()); err != nil {
		m.t.Fatal(err)
	}
	m.write(name, b.String())
}

func TestABundleBringsOnlyItsSession(t *testing.T) {
	m := newMachine(t).setup()
	m.transcript("-p", one, "{}\n")
	m.must("", "backfill")
	os.Remove(m.dir + "/cc/projects/-p/" + one + ".jsonl")
	manifest := file("MANIFEST", manifestHeader+"\n")
	link := entry{Header: tar.Header{Name: one + "/link", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}}
	hard := entry{Header: tar.Header{Name: one + "/hard", Typeflag: tar.TypeLink, Linkname: "MANIFEST"}}
	device := entry{Header: tar.Header{Name: one + "/dev", Typeflag: tar.TypeChar}}
	for why, bad := range map[string]entry{
		"unexpected entry": file("other.txt", "x"),
		"UNEXPECTED ENTRY": file("/etc/x", "x"),
		"'..'":             file(one+"/../../../escaped", "x"),
		"a link":           link,
		"A LINK":           hard,
		"device":           device,
	} {
		m.seal("home/archive/-p/"+one+".tgz.age", m.key.Recipient(), manifest, file(one+".jsonl", "{}\n"), bad)
		m.refuses(strings.ToLower(why), m.key.String()+"\n", "restore", one, "--recovery")
	}
	// The manifest and the index have to agree with what is inside.
	m.seal("home/archive/-p/"+one+".tgz.age", m.key.Recipient(), manifest, file(one+".jsonl", "changed\n"))
	m.refuses("does not match its index", m.key.String()+"\n", "restore", one, "--recovery")
	m.seal("home/archive/-p/"+one+".tgz.age", m.key.Recipient(), file("MANIFEST", manifestHeader+"\nfile 00 1 ../../../rec.key\n"), file(one+".jsonl", "{}\n"))
	m.refuses("damaged manifest", m.key.String()+"\n", "restore", one, "--recovery")
	m.seal("home/archive/-p/"+one+".tgz.age", m.key.Recipient(), file("MANIFEST", "relevio-archive-manifest 2\n"), file(one+".jsonl", "{}\n"))
	m.refuses("newer relevio", m.key.String()+"\n", "restore", one, "--recovery")
	if exists(m.dir+"/escaped") || exists(m.dir+"/cc/projects/-p/"+one+".jsonl") {
		t.Error("something was written")
	}
	if left, _ := os.ReadDir(m.dir + "/cc/projects/-p"); len(left) > 0 {
		t.Error("something was left: ", left)
	}
}

func TestNamesThatEscape(t *testing.T) {
	was := base.OnWindows
	t.Cleanup(func() { base.OnWindows = was })
	base.OnWindows = false
	for name, want := range map[string]bool{
		"a/b": false, "a/..b": false, "../a": true, "a/../b": true, "/a": true, `a\..\b`: false, "a:b": false,
	} {
		if escapes(name) != want {
			t.Errorf("%s: %v", name, !want)
		}
	}
	onWindows(t)
	for _, name := range []string{`a\..\b`, `C:\x`, "C:x", "a:stream", "../a"} {
		if !escapes(name) {
			t.Errorf("%s does not escape on Windows", name)
		}
	}
}

func TestAPullThatDidNotFinishArchivesNothing(t *testing.T) {
	m := newMachine(t).setup()
	cloud := m.dir + "/cloud"
	os.Mkdir(cloud, 0o700)
	m.must("", "remote", "set", "folder", cloud)
	m.must("", "push")
	// Somebody adds a key of theirs to the copy's list.
	stranger, _ := age.GenerateX25519Identity()
	list, _ := filepath.Glob(cloud + "/machines/*/keys/recipients.txt")
	content, _ := os.ReadFile(list[0])
	os.WriteFile(list[0], append(content, stranger.Recipient().String()+"\n"...), 0o600)

	other := newMachine(t)
	other.refuses("does NOT match its seal", m.key.String()+"\n", "pull", "folder", cloud, "--only-recovery")
	other.transcript("-p", one, "{}\n")
	other.must("", "sync", "--all")
	if left, _ := os.ReadDir(other.dir + "/home/archive"); len(left) > 0 {
		t.Error("a conversation was encrypted to a list nobody proved")
	}
	other.must("", "notice")
	if !strings.Contains(other.screen, "did not finish") {
		t.Error("nobody is told: ", other.screen)
	}
}

func TestACatalogKeepsTheOldClientsBackupsOut(t *testing.T) {
	m := newMachine(t)
	leaf := strings.Repeat("a", 64) + ".leaf"
	meta := file("./META", catalogHeader+"\nseq 1\nmachine 0123456789ab\ncopy_salt "+strings.Repeat("0", 64)+"\n")
	m.seal("catalog", m.key.Recipient(), meta, file("./remote.tsv", copyHeader+"\n"),
		file("./stamps/"+leaf, "x"), file("./stamps/"+leaf+".ots.bak", "x"))
	files, err := readCatalog(m.dir+"/catalog", "0123456789ab", m.key)
	if err != nil || len(files) != 3 || files["stamps/"+leaf] == nil {
		t.Errorf("%d files, %v", len(files), err)
	}
	for _, bad := range []string{"./stamps/../x", "./.pull-in-progress", "index.tsv", "./config", "./keys/main.key"} {
		m.seal("catalog", m.key.Recipient(), meta, file("./remote.tsv", copyHeader+"\n"), file(bad, "x"))
		if _, err := readCatalog(m.dir+"/catalog", "0123456789ab", m.key); err == nil {
			t.Errorf("%s was taken", bad)
		}
	}
}

// --- the lock ---

func TestTheLock(t *testing.T) {
	m := newMachine(t).setup()
	lock := m.dir + "/home/lock"
	a, _ := m.open("")
	if err := a.takeLock(false); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(m.read("home/lock/pid")); got != strconv.Itoa(os.Getpid()) {
		t.Errorf("the lock names %q", got)
	}
	b, _ := m.open("")
	if err := b.takeLock(false); !errors.Is(err, errBusy) {
		t.Errorf("a live lock was taken: %v", err)
	}
	b.finish(nil)
	if !exists(lock) {
		t.Error("one that does not have the lock released it")
	}
	a.finish(nil)
	if exists(lock) {
		t.Error("the lock was not released")
	}

	// Its process is gone, or never wrote its number.
	gone := exec.Command(os.Args[0], "-test.run=^$")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	for _, pid := range []string{strconv.Itoa(gone.Process.Pid) + "\n", "", "x\n", "0\n", "-1\n"} {
		m.write("home/lock/pid", pid)
		c, _ := m.open("")
		if err := c.takeLock(false); err != nil {
			t.Errorf("a dead lock (%q) was not taken: %v", pid, err)
		}
		c.finish(nil)
		if left, _ := filepath.Glob(m.dir + "/home/.lock*"); len(left) > 0 || exists(lock) {
			t.Errorf("something of the lock was left: %v", left)
		}
	}
	if !strings.Contains(m.read("home/log"), "took over a stale lock") {
		t.Error("the log does not say it")
	}
}

func TestOnlyOneTakesADeadLock(t *testing.T) {
	m := newMachine(t).setup()
	if os.Getenv("RELEVIO_LOCK_CHILD") != "" {
		t.Skip()
	}
	m.write("home/lock/pid", "0\n")
	m.open("") // sets the environment the children get
	var children []*exec.Cmd
	var outs []*bytes.Buffer
	for range 8 {
		c := exec.Command(os.Args[0], "-test.run=^TestLockChild$", "-test.v")
		c.Env = append(os.Environ(), "RELEVIO_LOCK_CHILD=1")
		var out bytes.Buffer
		c.Stdout = &out
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		children, outs = append(children, c), append(outs, &out)
	}
	won := 0
	for i, c := range children {
		c.Wait()
		if strings.Contains(outs[i].String(), "HAS THE LOCK") {
			won++
		}
	}
	if won != 1 {
		t.Errorf("%d of 8 had the lock at once", won)
	}
}

func TestLockChild(t *testing.T) {
	if os.Getenv("RELEVIO_LOCK_CHILD") == "" {
		t.Skip("run by TestOnlyOneTakesADeadLock")
	}
	a, err := newArchive(os.Stdout, os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if a.takeLock(false) == nil {
		t.Log("HAS THE LOCK")
		time.Sleep(2 * time.Second) // longer than any other takes to try
		a.finish(nil)
	}
}

// --- records ---

func TestRecordsAreCheckedFieldByField(t *testing.T) {
	sha := strings.Repeat("a", 64)
	index := []string{"active", one, "-p", "/w", "-", "10", sha, "1", "1", one + ".tgz.age", "9", "-"}
	remote := []string{sha[:32], "-p", one + ".20260101T000000Z.tgz.age", "9", "1", sha, sha[:40], "-"}
	stamps := []string{"needs-key", one, "-p", one + ".tgz.age", "-", "-", "1", "-", "-", sha}
	for _, c := range []struct {
		kind string
		good []string
		bad  map[int]string
	}{
		{"index", index, map[int]string{0: "other", 1: "x", 2: "../..", 5: "a[$(id)]", 6: "zz", 7: "", 9: two + ".tgz.age", 10: "-1"}},
		{"remote", remote, map[int]string{0: "x", 1: "..", 2: "../../x.tgz.age", 3: "9999999999999", 5: sha[:63], 6: sha[:33]}},
		{"stamps", stamps, map[int]string{0: "done", 3: "x.tgz.age", 4: "salt", 5: "../x", 6: "-", 8: "x", 9: "-"}},
		{"folders", []string{"-p", "/w", "1"}, map[int]string{0: ".", 2: "x"}},
		{"forgotten", []string{one, "2026"}, map[int]string{0: "x"}},
	} {
		if !valid(c.kind, c.good) {
			t.Errorf("%s: a good record is refused", c.kind)
		}
		for i, v := range c.bad {
			f := append([]string{}, c.good...)
			f[i] = v
			if valid(c.kind, f) {
				t.Errorf("%s: %q is taken in field %d", c.kind, v, i)
			}
		}
		if c.kind != "folders" && c.kind != "forgotten" && valid(c.kind, append(c.good, "more")) {
			t.Errorf("%s: a field too many is taken", c.kind)
		}
	}
	content := indexHeader + "\n" + strings.Join(index, "\t") + "\nactive\tx\n"
	if n := badLine("index", []byte(content)); n != 3 {
		t.Errorf("the bad line is %d", n)
	}
}

func TestADamagedIndexStopsTheRun(t *testing.T) {
	m := newMachine(t).setup()
	m.transcript("-p", one, "{}\n")
	for content, why := range map[string]string{
		"#relevio-archive-index\t2\n":        "is not a format 1 index",
		indexHeader + "\nactive\tx\t../..\n": "line 2 is malformed",
	} {
		m.write("home/index.tsv", content)
		m.refuses(why, "", "sync", "--all")
		if m.read("home/index.tsv") != content {
			t.Error("the index was changed")
		}
		if got := lineValue(m.dir+"/home/status", "message "); !strings.Contains(got, "stopped early") || !strings.Contains(got, why) {
			t.Errorf("the status says %q", got)
		}
	}
}

// --- Windows ---

func onWindows(t *testing.T) {
	was := base.OnWindows
	base.OnWindows = true
	t.Cleanup(func() { base.OnWindows = was })
}

func TestWindowsPaths(t *testing.T) {
	onWindows(t)
	if !samePath(`C:\Users\Ana\.claude\projects`, "c:/users/ana/.claude/projects") {
		t.Error("the same folder is not the same")
	}
	if !under(`C:\Code\App\sub`, "c:/code/app") || under("C:/Code/Application", "C:/Code/App") {
		t.Error("what is below a folder is told wrong")
	}
	for _, name := range []string{`..\x`, "C:", "a:b", "x|y", ".."} {
		if isFolder(name) {
			t.Errorf("%q is taken as a folder's name", name)
		}
	}
	t.Setenv("RELEVIO_HOME", `D:\it's mine`)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	if got := selfCommand(); !strings.HasPrefix(got, `$env:RELEVIO_HOME='D:\it''s mine'; & '`) || !strings.HasSuffix(got, "' archive") {
		t.Error(got)
	}
	if got := cwdIn([]byte(`{"cwd":"C:\\Users\\Ana\\app"}`)); got != `C:\Users\Ana\app` {
		t.Error(got)
	}
}

func TestQuoting(t *testing.T) {
	for in, want := range map[string]string{
		"/plain/path-1.2": "/plain/path-1.2", "/a b": `/a\ b`, "a'b": `a\'b`, "$(x)": `\$\(x\)`, "": "''", "ñ": "'ñ'",
	} {
		if got := quoteShell(in); got != want {
			t.Errorf("%q is quoted %s, want %s", in, got, want)
		}
	}
}

func TestTheRealHomeIsNeverForTests(t *testing.T) {
	m := newMachine(t)
	m.open("")
	t.Setenv("HOME", m.dir)
	t.Setenv("USERPROFILE", m.dir)
	for _, home := range []string{"", m.dir + "/.relevio", m.dir + "/x/../.relevio/"} {
		t.Setenv("RELEVIO_HOME", home)
		if _, err := newArchive(io.Discard, io.Discard); err == nil {
			t.Errorf("the test gate opened for %q", home)
		}
	}
}

func TestAPassphraseLocksTheMainKey(t *testing.T) {
	key, _ := age.GenerateX25519Identity()
	by, _ := age.NewScryptRecipient("one two")
	by.SetWorkFactor(10)
	var b bytes.Buffer
	w, _ := age.Encrypt(&b, by)
	w.Write(keyText(key))
	w.Close()
	if got, err := unlock(b.Bytes(), "one two"); err != nil || got.String() != key.String() {
		t.Error("the passphrase does not open it: ", err)
	}
	if _, err := unlock(b.Bytes(), "one three"); err == nil {
		t.Error("another passphrase opens it")
	}
	if words := strings.Split(inventPassphrase(), "-"); len(words) != 10 {
		t.Error(len(words), " words")
	}
	if n := len(base.Words(text("words.txt"))); n != 2048 {
		t.Error(n, " words to choose from")
	}
}
