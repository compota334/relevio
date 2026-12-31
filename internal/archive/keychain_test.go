package archive

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withKeychain is a machine whose keychain is a folder.
func withKeychain(t *testing.T) (m *machine, held func() int) {
	m = newMachine(t)
	chain := m.dir + "/chain"
	if err := os.Mkdir(chain, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RELEVIO_TEST_KEYCHAIN", chain)
	return m, func() int { all, _ := filepath.Glob(chain + "/*"); return len(all) }
}

// heldRecovery is the recovery key that the user will be shown.
func (m *machine) heldRecovery() string {
	m.t.Helper()
	b, err := os.ReadFile(m.dir + "/chain/" + lineValue(m.dir+"/home/config", heldRecovery+"="))
	if err != nil {
		m.t.Fatal(err)
	}
	return string(b)
}

func TestTheKeychainFromSetupToANewMachine(t *testing.T) {
	m, held := withKeychain(t)
	m.transcript("-p", one, `{"cwd":"/w"}`+"\n")
	m.must("", "setup", "--keychain")
	if held() != 2 || exists(m.dir+"/home/keys/main.age") || exists(m.dir+"/home/keys/main.key") {
		t.Fatal("the keys are not in the keychain, and only there")
	}
	m.must("", "sync", "--all")
	os.RemoveAll(m.dir + "/cc/projects/-p")
	m.must("", "restore", one)
	m.must("", "keys", "check")

	// No copy leaves this machine with keys its owner does not have.
	cloud := m.dir + "/cloud"
	os.Mkdir(cloud, 0o700)
	for _, command := range [][]string{
		{"remote", "set", "folder", cloud}, {"remote", "connect", "b2", "bucket"},
		{"keys", "reset"}, {"keys", "rotate-recovery"}, {"keys", "passphrase"}, {"keys", "check", "--recovery"},
	} {
		m.refuses("keys save", "", command...)
	}

	recovery := m.heldRecovery()
	m.refuses("did not match three times", "a\nb\nc\n", "keys", "save")
	if held() != 2 {
		t.Fatal("the keychain forgot a key the user does not have")
	}
	m.must(recovery+"\n", "keys", "save")
	if held() != 1 {
		t.Errorf("the keychain holds %d keys, want the main one", held())
	}
	m.must("", "restore", one)
	// From here `keys check` is about the passphrase, not the keychain's copy.
	os.Rename(m.dir+"/home/keys/main.key", m.dir+"/aside")
	m.refuses("passphrase cannot open anything", "", "keys", "check")
	os.Rename(m.dir+"/aside", m.dir+"/home/keys/main.key")
	m.must("", "keys", "check")
	m.must("", "remote", "set", "folder", cloud)
	m.must("", "push")

	other := newMachine(t)
	other.must(recovery+"\n", "pull", "folder", cloud, "--only-recovery")
	other.must(recovery+"\n", "restore", one, "--recovery")

	// A new main key leaves nothing of the old one behind.
	m.must(recovery+"\n", "keys", "reset")
	if held() != 0 || strings.Contains(m.read("home/config"), heldMain) {
		t.Error("the keychain still has the key that was replaced")
	}
	m.must("", "keys", "check")
}

func TestNoKeychainSetsNothingUp(t *testing.T) {
	m := newMachine(t)
	t.Setenv("RELEVIO_TEST_KEYCHAIN", m.dir+"/nothere")
	m.refuses("could not keep the key", "", "setup", "--keychain")
	if exists(m.dir+"/home/keys") || exists(m.dir+"/home/config") {
		t.Error("something was left set up")
	}
	m.must("", "notice")
	if !strings.Contains(m.screen, "with a passphrase instead") {
		t.Error(m.screen)
	}
	m.setup() // and the other way still works
}

// The conversations already here are archived at once: they have to fit.
func TestAFullDiskSetsNothingUp(t *testing.T) {
	m, held := withKeychain(t)
	m.transcript("-p", one, strings.Repeat("x", 1<<20))
	t.Setenv("RELEVIO_TEST_FREE_KB", "1")
	m.refuses("not enough free space", "", "setup", "--keychain")
	if held() != 0 || exists(m.dir+"/home/config") {
		t.Error("something was left set up")
	}
}

// One that is being set up by another run is not reported as done by this one.
func TestTwoSetupsAtOnce(t *testing.T) {
	m, held := withKeychain(t)
	a, _ := m.open("")
	if err := a.makeHome(); err != nil {
		t.Fatal(err)
	}
	if err := a.takeLock(false); err != nil {
		t.Fatal(err)
	}
	m.must("", "setup", "--keychain")
	if held() != 0 || strings.Contains(m.screen, "is set up") || m.read("home/keychain.status") != "" {
		t.Error(m.screen)
	}
	a.finish(nil)
	m.must("", "setup", "--keychain")
}

// lockedVault is a keychain whose unlock window the user cancels.
type lockedVault struct{ asked int }

func (v *lockedVault) set(string, string) error   { v.asked++; return errVaultSilent }
func (v *lockedVault) get(string) (string, error) { v.asked++; return "", errVaultSilent }
func (v *lockedVault) remove(string) error        { v.asked++; return errVaultSilent }

func TestACancelledKeychainIsAskedOnce(t *testing.T) {
	m := newMachine(t)
	a, _ := m.open("")
	v := &lockedVault{}
	a.vault = v
	err := a.command([]string{"setup", "--keychain"})
	a.finish(err)
	if err == nil || v.asked != 1 {
		t.Errorf("%v, asked %d times", err, v.asked)
	}
}

// A key swapped in the keychain must not pass for the archive's.
func TestAnotherKeyInTheKeychain(t *testing.T) {
	m, _ := withKeychain(t)
	m.must("", "setup", "--keychain")
	m.write("chain/"+lineValue(m.dir+"/home/config", heldMain+"="), m.key.String())
	m.refuses("not this archive's key", "", "keys", "check")
}

// It is off until the environment asks for it.
func TestTheArchiveSetsItselfUpOnlyWhenAsked(t *testing.T) {
	m, held := withKeychain(t)
	a, _ := m.open("")
	if line := a.notice(); !strings.Contains(line, "NOT SET UP") {
		t.Error(line)
	}
	if autoSetup() || held() != 0 {
		t.Error("it is on by itself")
	}
	t.Setenv("RELEVIO_ARCHIVE_AUTO", "1")
	if line := a.notice(); line != "" {
		t.Error("a machine about to be set up is told to do it by hand: ", line)
	}
	m.must("", "setup", "--keychain", "--background")
	m.must("", "notice")
	if !strings.Contains(m.screen, "ARCHIVE ON") {
		t.Error(m.screen)
	}
	m.must("", "notice")
	if m.screen != "" {
		t.Error("said twice: ", m.screen)
	}
}

// A new computer that set its archive up by itself still takes the copy, and what
// it had is kept and opens.
func TestPullOverAnArchiveThatSetItselfUp(t *testing.T) {
	m, cloud := withCopy(t)
	other, _ := withKeychain(t)
	other.transcript("-q", two, `{"cwd":"/w"}`+"\n")
	other.must("", "setup", "--keychain")
	const gone = "33333333-0000-4000-8000-000000000003"
	other.transcript("-q", gone, `{"cwd":"/w"}`+"\n")
	other.must("", "sync", "--all")
	other.must(gone[:8]+"\n", "forget", gone)

	// A mistake in the command moves nothing.
	empty := other.dir + "/empty"
	os.Mkdir(empty, 0o700)
	other.refuses("no relevio copy found", "", "pull", "folder", empty)
	if left, _ := filepath.Glob(other.dir + "/home.before-pull-*"); len(left) != 0 {
		t.Fatal("moved for nothing: ", left)
	}

	other.must(m.key.String()+"\n", "pull", "folder", cloud, "--only-recovery")
	aside := other.only(other.dir + "/home.before-pull-*")
	if exists(aside+"/lock") || !exists(aside+"/archive/-q/"+two+".tgz.age") || exists(other.dir+"/home/archive/-q") {
		t.Error("the two archives are mixed")
	}
	other.must(m.key.String()+"\n", "restore", one, "--recovery")

	// What was forgotten here is not archived again, not even after the pull.
	other.must("", "sync", "--all")
	if exists(other.dir+"/home/archive/-q/"+gone+".tgz.age") || !exists(other.dir+"/home/archive/-q/"+two+".tgz.age") {
		t.Error("what was forgotten came back, or the rest was not archived")
	}

	// One whose keys the user has is never moved.
	m.refuses("already has an archive", "", "pull", "folder", cloud, "--only-recovery")

	// The helpers always work on "home", so what was moved takes its place.
	os.RemoveAll(other.dir + "/home")
	os.Rename(aside, other.dir+"/home")
	os.RemoveAll(other.dir + "/cc/projects/-q")
	other.must("", "restore", two)
}
