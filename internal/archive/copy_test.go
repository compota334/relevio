package archive

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

// withCopy is a machine whose first session is archived and sent to a folder.
func withCopy(t *testing.T) (m *machine, cloud string) {
	m = newMachine(t).setup()
	cloud = m.dir + "/cloud"
	os.Mkdir(cloud, 0o700)
	m.transcript("-p", one, "{}\n")
	m.must("", "sync", "--all")
	m.must("", "remote", "set", "folder", cloud)
	m.must("", "push")
	return m, cloud
}

func (m *machine) only(pattern string) string {
	m.t.Helper()
	found, _ := filepath.Glob(pattern)
	if len(found) != 1 {
		m.t.Fatalf("%s: %v", pattern, found)
	}
	return base.Slash(found[0])
}

// Without the catalog, a new machine would never hear of the bundles that did
// arrive: a send cut between the two has to send it the next time.
func TestACatalogThatDidNotArriveIsSentAgain(t *testing.T) {
	m, cloud := withCopy(t)
	catalog := m.only(cloud + "/machines/*/catalog.age")
	before := fileHash(catalog)
	// A folder in the place of its temporary name makes that one file fail.
	m.write("cloud/"+strings.TrimPrefix(catalog, cloud+"/")+".part/x", "")
	m.transcript("-p", two, "{}\n")
	m.must("", "sync", "--all")
	if fileHash(catalog) != before || !strings.Contains(m.read("home/remote.status"), "state fail") {
		t.Fatal("the send was not cut")
	}
	os.RemoveAll(catalog + ".part")
	m.must("", "sync", "--all")
	if fileHash(catalog) == before {
		t.Error("the catalog in the copy is still the old one")
	}
	m.must("", "verify")
	// And one that did arrive is not sent for nothing.
	after := fileHash(catalog)
	m.must("", "sync", "--all")
	if fileHash(catalog) != after {
		t.Error("a catalog with nothing new was sent")
	}
}

func TestAnAuditThatDidNotFinishIsMadeAgain(t *testing.T) {
	m, cloud := withCopy(t)
	a, _ := m.open("")
	a.configUnset("remote_audit_at")
	lost := m.only(cloud + "/machines/*/b/*.age")
	os.Remove(lost)
	m.write("cloud/"+strings.TrimPrefix(lost, cloud+"/")+".part/x", "")
	m.must("", "sync", "--all") // it sees that one is missing, and cannot send it
	os.RemoveAll(lost + ".part")
	m.must("", "sync", "--all")
	if !isFile(lost) {
		t.Error("the copy lacks a bundle, and nobody looks again until tomorrow")
	}
}

func TestNothingChangesUnderAnUnfinishedPull(t *testing.T) {
	m, cloud := withCopy(t)
	m.write("home/.pull-in-progress", "")
	rec := m.key.String() + "\n"
	for _, c := range [][]string{
		{"push"}, {"forget", one}, {"keys", "reset"}, {"keys", "rotate-recovery"},
		{"remote", "set", "folder", cloud}, {"remote", "off"}, {"stamp", "setup"}, {"backfill"},
	} {
		m.refuses("did not finish", rec, c...)
	}
	m.refuses("move that folder away", "", "setup")
}

// A copy given from the folder where the user stands is used from any other.
func TestAPullKeepsAWholePath(t *testing.T) {
	m, cloud := withCopy(t)
	other := newMachine(t)
	t.Chdir(filepath.Dir(cloud))
	other.must(m.key.String()+"\n", "pull", "folder", "./cloud", "--only-recovery")
	t.Chdir(t.TempDir())
	other.must("", "push")
}

// Hard links that a killed push left would keep a forgotten conversation here.
func TestWhatAKilledPushLeftGoes(t *testing.T) {
	m, _ := withCopy(t)
	left := filepath.Dir(m.write("home/.push.1/x.age", "x"))
	m.must(one[:8]+"\n", "forget", one)
	if exists(left) {
		t.Error("the bundle is still on this disk")
	}
	done := temporary(m.dir + "/home/.push.2")
	m.write("home/.push.2/x.age", "x")
	removeUnfinished()
	if exists(m.dir + "/home/.push.2") {
		t.Error("a signal leaves it behind")
	}
	done()
}

func TestALockedRcloneConfigIsLeftAlone(t *testing.T) {
	if _, err := exec.LookPath("rclone"); err != nil {
		t.Skip("rclone is not installed")
	}
	m := newMachine(t).setup()
	const locked = "# Encrypted rclone configuration File\n\nRCLONE_ENCRYPT_V0:\nabcd\n"
	t.Setenv("RCLONE_CONFIG", m.write("rclone.conf", locked))
	m.refuses("locked with a password", "keyid12345\nsecret123456\n", "remote", "connect", "b2", "bucket")
	if m.read("rclone.conf") != locked {
		t.Error("it was written to")
	}
}

// A key is changed because it leaked: nothing in the copy may still open with it,
// even when both encryptions fall in the same second.
func TestANewKeyReplacesTheWholeCopy(t *testing.T) {
	m, cloud := withCopy(t)
	sent := m.only(cloud + "/machines/*/b/*.age")
	before := fileHash(sent)
	// The records say what the bundles will be: the same size, and any time.
	now := func() string {
		info, err := os.Stat(m.only(m.dir + "/home/archive/-p/*.age"))
		if err != nil {
			t.Fatal(err)
		}
		return strconv.FormatInt(info.ModTime().Unix(), 10)
	}
	for range 5 { // until the two fall in the same second
		was := now()
		m.must(m.key.String()+"\n", "keys", "reset")
		after := fileHash(sent)
		if after == before {
			t.Fatal("the copy still opens with the old key")
		}
		if before = after; now() == was {
			return
		}
	}
	t.Skip("no two encryptions fell in the same second")
}

func TestForgetLeavesNothingBehind(t *testing.T) {
	m, _ := withCopy(t)
	m.must("", "stamp", "setup")
	m.transcript("-p", two, "{}\n")
	m.must("", "sync", "--all")
	half := m.write("home/archive/-p/"+one+".tgz.age.tmp.99", "x")
	rows, leaves := func() int { return strings.Count(m.read("home/stamps.tsv"), "\t"+one+"\t") }, m.dir+"/home/stamps"
	before, _ := os.ReadDir(leaves)
	if rows() != 1 || len(before) != 2 {
		t.Fatal("nothing waits to be stamped: ", m.read("home/stamps.tsv"))
	}
	m.must(one[:8]+"\n", "forget", one)
	after, _ := os.ReadDir(leaves)
	if exists(half) || rows() != 0 || len(after) != 1 {
		t.Errorf("left: half a bundle %v, %d stamp row(s), %d leaf file(s)", exists(half), rows(), len(after))
	}
	m.must("", "sync", "--all")
	if strings.Contains(m.read("home/index.tsv"), one) {
		t.Error("it came back")
	}
}

// The list of what must not come back is written first, and never started over.
func TestAForgetThatCannotWriteItsListRemovesNothing(t *testing.T) {
	m, _ := withCopy(t)
	os.Mkdir(m.dir+"/home/forgotten.tsv", 0o700) // it cannot be read as a file
	m.refuses("nothing was removed", one[:8]+"\n", "forget", one)
	if !strings.Contains(m.read("home/index.tsv"), one) || !isFile(m.only(m.dir+"/home/archive/-p/*.age")) {
		t.Error("something was removed")
	}
}

func TestAMistypedPullDoesNotBlockSetup(t *testing.T) {
	m := newMachine(t)
	os.Mkdir(m.dir+"/empty", 0o700)
	m.refuses("no relevio copy found", "", "pull", "folder", m.dir+"/empty")
	m.write("home/.pull-in-progress", "") // or one that stopped before the keys came
	m.setup()
	m.transcript("-p", one, "{}\n")
	m.must("", "sync", "--all")
	if !strings.Contains(m.read("home/index.tsv"), one) {
		t.Error("it is set up, and archives nothing")
	}
}

// The signal's goroutine takes this lock before it cleans up.
func TestASignalWaitsForTheKeySwap(t *testing.T) {
	m, _ := withCopy(t)
	a, _ := m.open("")
	main, err := a.mainIdentity("")
	if err != nil {
		t.Fatal(err)
	}
	asked := false
	_, err = a.reencrypt(main, main, m.key, func(string) error {
		asked = true
		if a.swap.TryLock() {
			t.Error("a signal would clean up in the middle of the swap")
			a.swap.Unlock()
		}
		return nil
	})
	if err != nil || !asked || !a.swap.TryLock() {
		t.Error("the swap did not end: ", err)
	}
}

// What restore prints is pasted into a shell, and a bundle brought from a copy may
// be the work of whoever can write there.
func TestAPlantedFolderMakesNoCommand(t *testing.T) {
	for _, name := range []string{"x\x1b[8m", "x\ry", "x\u202ey", "a\x00b", "a/b", ".."} {
		if isFolder(name) {
			t.Errorf("%q is taken for a folder", name)
		}
	}
	if got := quotePowerShell("a'b\u2018c\u2019d\u201ae\u201bf"); got != "'a''b\u2018\u2018c\u2019\u2019d\u201a\u201ae\u201b\u201bf'" {
		t.Error(got)
	}
	m := newMachine(t)
	a, screen := m.open("")
	onWindows(t)
	a.printResume(`\\server\share`, one)
	if strings.Contains(screen.String(), "cd ") || !strings.Contains(screen.String(), "claude --resume "+one) {
		t.Error(screen.String())
	}
}

// A leaked recovery key is replaced, and whoever has it puts the old key list, with
// its good seal, back in the copy.
func TestAReplacedKeyCannotComeBack(t *testing.T) {
	m, cloud := withCopy(t)
	keys := m.only(cloud + "/machines/*/keys")
	old := map[string][]byte{}
	for _, name := range []string{"recipients.txt", "recipients.mac"} {
		old[name], _ = os.ReadFile(keys + "/" + name)
	}
	leaked := m.key.String()
	fresh, err := age.GenerateX25519Identity()
	if err != nil {
		t.Fatal(err)
	}
	m.key = fresh
	m.write("rec.key", fresh.String()+"\n")
	m.must(fresh.String()+"\n", "keys", "rotate-recovery")

	// The test gate keeps the main key in a file: having it stands for typing it.
	computer := func() *machine {
		other := newMachine(t)
		other.write("home/keys/main.key", m.read("home/keys/main.key"))
		return other
	}
	good := computer()
	good.must(fresh.String()+"\n", "pull", "folder", cloud)
	if len(publicKeys(good.dir+"/home/keys/recipients.txt")) != 2 {
		t.Error("the key list did not come")
	}
	for name, content := range old {
		os.WriteFile(keys+"/"+name, content, 0o600)
	}
	other := computer()
	other.refuses("NOT exactly your two keys", fresh.String()+"\n", "pull", "folder", cloud)
	other.transcript("-p", two, "{}\n")
	other.must("", "sync", "--all")
	if exists(other.dir + "/home/archive/-p") {
		t.Error("something was encrypted to the leaked key")
	}
	// With one key it cannot be known, and that is said, with what to do.
	alone := computer()
	alone.must("", "pull", "folder", cloud, "--only-passphrase")
	if !strings.Contains(alone.screen, "keys rotate-recovery") {
		t.Error("nobody is told: ", alone.screen)
	}
	alone.refuses("both your keys", leaked, "pull", "folder", cloud, "--recovery")
}

// Up to v0.27 a catalog that did not arrive was taken for sent. The first push of
// this version puts such a copy right.
func TestAnOlderCopyLeftBehindIsPutRight(t *testing.T) {
	m, cloud := withCopy(t)
	catalog := m.only(cloud + "/machines/*/catalog.age")
	behind, _ := os.ReadFile(catalog)
	a, _ := m.open("")
	hash := a.config("catalog_hash")
	m.transcript("-p", two, "{}\n")
	m.must("", "sync", "--all")
	os.WriteFile(catalog, behind, 0o600)
	a.configSet("catalog_hash", hash)
	a.configUnset("catalog_sent")
	m.must("", "push")
	if fileHash(catalog) == sha256Hex(behind) {
		t.Error("the copy still does not know of the last conversation")
	}
}
