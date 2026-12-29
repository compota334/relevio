package archive

import (
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/zalando/go-keyring"

	"github.com/compota334/relevio/internal/base"
)

// The system keychain (macOS Keychain, Windows Credential Manager, the Secret
// Service of a Linux desktop) can hold the archive's keys, so that archiving
// starts with nothing for the user to type.
//
// What that protects: whoever gets into the user's account can open the archive,
// which is no worse than before on that machine, where Claude Code keeps the same
// conversations in clear. A copy off this machine is protected as always, because
// none can be set until the user has both keys (`keys save`): until then the
// recovery key waits in the keychain too, and losing the computer loses the
// archive. relevio says so where it matters.
//
// The config names each key held there by its public half, which is no secret.
const (
	heldMain     = "keychain_main"
	heldRecovery = "keychain_recovery"
)

// autoSetup says whether a session start sets the archive up by itself. OFF unless
// the user's environment asks for it.
func autoSetup() bool { return os.Getenv("RELEVIO_ARCHIVE_AUTO") == "1" }

// vault is a place for secrets, by the public half of each key.
type vault interface {
	set(name, secret string) error
	get(name string) (string, error)
	remove(name string) error
}

// systemVault is the real one. It can ask the user to unlock it, and a background
// run must not wait for ever for somebody who is not there.
type systemVault struct{}

const (
	vaultService = "relevio archive"
	vaultWait    = time.Minute
)

var errVaultSilent = errors.New("the keychain did not answer")

func inTime[T any](do func() (T, error)) (T, error) {
	type answer struct {
		value T
		err   error
	}
	got := make(chan answer, 1)
	go func() { v, err := do(); got <- answer{v, err} }()
	select {
	case a := <-got:
		return a.value, a.err
	case <-time.After(vaultWait):
		var none T
		return none, errVaultSilent
	}
}

func (systemVault) set(name, secret string) error {
	_, err := inTime(func() (bool, error) { return true, keyring.Set(vaultService, name, secret) })
	return err
}

func (systemVault) get(name string) (string, error) {
	return inTime(func() (string, error) { return keyring.Get(vaultService, name) })
}

func (systemVault) remove(name string) error {
	_, err := inTime(func() (bool, error) { return true, keyring.Delete(vaultService, name) })
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

// folderVault stands for the keychain in the tests, which must never touch the
// developer's. A folder that is not there is a machine with no keychain.
type folderVault string

func (v folderVault) set(name, secret string) error {
	return os.WriteFile(string(v)+"/"+name, []byte(secret), 0o600)
}

func (v folderVault) get(name string) (string, error) {
	b, err := os.ReadFile(string(v) + "/" + name)
	return string(b), err
}

func (v folderVault) remove(name string) error { return remove(string(v) + "/" + name) }

// heldKey is a key the keychain has, nil when this archive keeps none there. An
// error is one that should be there and could not be read.
func (a *archive) heldKey(which string) (*age.X25519Identity, error) {
	public := a.config(which)
	if public == "" {
		return nil, nil
	}
	secret, err := a.vault.get(public)
	if err != nil {
		return nil, base.Failf("the system keychain did not give the archive's key: %s. Unlock it (or log in to your desktop) and try again.", safeMessage(err.Error()))
	}
	key, err := age.ParseX25519Identity(strings.TrimSpace(secret))
	if err != nil || key.Recipient().String() != public {
		return nil, base.Failf("what the system keychain holds is not this archive's key.")
	}
	return key, nil
}

// onlyInKeychain says that the user has neither key: `keys save` was not run.
func (a *archive) onlyInKeychain() bool { return a.config(heldRecovery) != "" }

// needTerminalFor is needTerminal for a command that opens the archive, unless the
// keychain has the key and there is no secret to ask for.
func (a *archive) needTerminalFor(use string) error {
	if use == mainKey && a.config(heldMain) != "" {
		return nil
	}
	return a.needTerminal()
}

// needOwnKeys refuses what makes no sense, or is not safe, while the recovery key
// is only in this computer's keychain.
func (a *archive) needOwnKeys(why string) error {
	if !a.onlyInKeychain() {
		return nil
	}
	return base.Failf("%s your own two keys first: they are still only in this computer's keychain. Run in your own terminal: %s keys save", why, a.self)
}

// setupInKeychain sets the archive up with nothing to type. The conversations that
// are already here are archived by a run of its own, in the background. mine is
// false when another run is doing it, or did.
func (a *archive) setupInKeychain() (mine bool, err error) {
	if err := a.makeHome(); err != nil {
		return false, err
	}
	if _, _, err := a.needRoom(); err != nil {
		return false, err
	}
	// Two sessions that open together both try.
	if err := a.takeLock(false); errors.Is(err, errBusy) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if a.isSetUp() {
		return false, nil
	}
	main, err := age.GenerateX25519Identity()
	if err != nil {
		return false, err
	}
	recovery, err := age.GenerateX25519Identity()
	if err != nil {
		return false, err
	}
	keys := []struct {
		which string
		key   *age.X25519Identity
	}{{heldMain, main}, {heldRecovery, recovery}}
	done := false
	var stored []string // only these: each removal could ask to unlock the keychain again
	a.onExit(func() {
		if !done {
			for _, public := range stored {
				_ = a.vault.remove(public)
			}
			_ = os.RemoveAll(a.home + "/keys")
			_ = os.Remove(a.home + "/config")
		}
	})
	if err := a.writeConfig(); err != nil {
		return false, err
	}
	for _, k := range keys {
		public := k.key.Recipient().String()
		if err := a.vault.set(public, k.key.String()); err != nil {
			return false, base.Failf("this computer's keychain could not keep the key (%s).", safeMessage(err.Error()))
		}
		stored = append(stored, public)
		if err := a.configSet(k.which, public); err != nil {
			return false, err
		}
		// Read back before anything is encrypted to it.
		if _, err := a.heldKey(k.which); err != nil {
			return false, err
		}
	}
	if err := a.installFirstKeys(main, recovery); err != nil {
		return false, err
	}
	done = true
	a.log("set up with its keys in the system keychain")
	return true, nil
}

// cmdSetupInKeychain is setup --keychain, and what a session start launches when
// the user turned RELEVIO_ARCHIVE_AUTO on.
func (a *archive) cmdSetupInKeychain(automatic bool) error {
	if err := a.checkWritable(); err != nil {
		return err
	}
	if a.pulling() {
		return a.needWhole()
	}
	if a.isSetUp() {
		if automatic {
			return nil
		}
		return base.Failf("the archive is already set up in %s (status shows it).", a.home)
	}
	mine, err := a.setupInKeychain()
	if err != nil {
		// A background run is read by the next session start.
		if isDir(a.home) {
			a.stepStatus("keychain", "fail", err.Error())
		}
		return base.Failf("%v Nothing was set up. The other way is with a passphrase, in your own terminal: %s setup", err, a.self)
	}
	if !mine {
		a.say("Another run is setting the archive up right now; status shows how it went.")
		return nil
	}
	state := "ok"
	if automatic {
		state = "new"
	}
	a.stepStatus("keychain", state, "")
	// Its own run, which takes the lock when this one lets it go.
	if a.knobs.setupBackfill {
		if err := background([]string{"--all"}); err != nil {
			return err
		}
	}
	a.good("The archive is set up in " + a.home + ", with its keys in this computer's keychain.")
	a.say(`The conversations already on this machine are being archived in the background
(status shows it). Opening one again asks for nothing.
If this computer is lost, so is the archive. To keep a copy elsewhere, first
save your own two keys, in your own terminal: %s keys save`, a.self)
	return nil
}

// keysSave gives the user the two keys: a passphrase they choose for the main one,
// and the recovery key, shown once. From here the archive can have a copy off this
// machine. The main key stays in the keychain, and opening goes on asking nothing.
func (a *archive) keysSave() error {
	if !a.onlyInKeychain() {
		return base.Failf("you already have your two keys: the keychain keeps no recovery key. To change one: keys passphrase, or keys rotate-recovery.")
	}
	// Another run that wrote the config meanwhile could bring back what this takes out.
	if err := a.lockOr(busyOther); err != nil {
		return err
	}
	main, err := a.heldKey(heldMain)
	if err != nil {
		return err
	}
	recovery, err := a.heldKey(heldRecovery)
	if err != nil {
		return err
	}
	if main == nil {
		return base.Failf("%s/config does not say which main key the keychain has.", a.home)
	}
	mine := []string{main.Recipient().String(), recovery.Recipient().String()}
	list := publicKeys(a.keyFile("recipients.txt"))
	slices.Sort(mine)
	slices.Sort(list)
	if !slices.Equal(mine, list) {
		return base.Failf("the archive's key list is not exactly the two keys in the keychain: someone may have changed it. Nothing was done.")
	}
	a.title("🔐 your own two keys")
	a.say(`With them you can open this archive on another computer. Save both in a password
manager, or on paper. Never paste either into Claude or any chat.`)
	a.step("Step 1 of 3", "choose your "+namePass)
	a.pasteHint()
	if err := a.protectMainKey(main, a.keyFile("main")); err != nil {
		return base.Failf("the passphrase was not set (%v); nothing changed.", err)
	}
	saved, err := a.confirmRecoveryKey(recovery, "Step 2 of 3", "Step 3 of 3")
	if err != nil {
		return err
	}
	if !saved {
		return base.Failf("the recovery key did not match three times, so it stays in the keychain. Run keys save again.")
	}
	// The keychain forgets it only now that the user has proven to have it.
	if err := a.configUnset(heldRecovery); err != nil {
		return err
	}
	if err := a.vault.remove(recovery.Recipient().String()); err != nil {
		a.caution("The recovery key could not be taken out of the keychain (" + safeMessage(err.Error()) + "). Delete the entry \"" + vaultService + "\" that ends in " + recovery.Recipient().String()[54:] + " by hand.")
	}
	a.log("keys save: the user has both keys")
	a.good("Both keys are yours. You can now set a copy off this machine, and close this terminal (clear its scrollback: it showed your recovery key).")
	return nil
}
