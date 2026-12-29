package archive

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

func (a *archive) cmdKeys(args []string) error {
	sub, use := "", mainKey
	if len(args) > 0 {
		sub = args[0]
	}
	if len(args) > 1 && args[1] == "--recovery" {
		use = recoveryKey
	}
	if err := a.checkWritable(); err != nil {
		return err
	}
	if sub != "check" || use != mainKey || !a.onlyInKeychain() {
		if err := a.needTerminal(); err != nil {
			return err
		}
	}
	if err := a.needSetUp(); err != nil {
		return err
	}
	if sub != "check" {
		if err := a.needWhole(); err != nil {
			return err
		}
	}
	if sub == "passphrase" || sub == "reset" || sub == "rotate-recovery" {
		if err := a.needOwnKeys("changing a key takes"); err != nil {
			return err
		}
	}
	switch sub {
	case "save":
		return a.keysSave()
	case "check":
		return a.keysCheck(use)
	case "passphrase":
		return a.keysPassphrase()
	case "reset":
		return a.keysReset()
	case "rotate-recovery":
		return a.keysRotateRecovery()
	}
	return base.Failf("keys needs check [--recovery], save, passphrase, reset or rotate-recovery.")
}

func (a *archive) keysCheck(use string) error {
	open := a.identity
	if use == mainKey && !a.onlyInKeychain() {
		// The user's own passphrase is what is tested, not the keychain's copy.
		open = func(_, why string) (*age.X25519Identity, error) { return a.passphraseIdentity(why) }
	}
	key, err := open(use, "Testing your passphrase: nothing is opened or changed.")
	if err != nil {
		return err
	}
	if !a.canaryOpens(key) {
		a.warn("that key does NOT open the archive.")
		return exit(1)
	}
	switch {
	case use == recoveryKey:
		a.say("recovery key works.")
	case a.onlyInKeychain():
		a.say("the key in this computer's keychain works.")
	default:
		a.say("passphrase works.")
	}
	state, err := a.checkSeal(use, key)
	switch {
	case err != nil:
		return err
	case state == sealGood:
		a.say("The key list is sealed and intact.")
	case state == sealMissing: // an archive from before the seal existed
		if err := a.writeSeal(use, key); err != nil {
			return err
		}
		a.say("The key list is now sealed with this key (an off-machine copy needs it). It holds:")
		for _, k := range publicKeys(a.keyFile("recipients.txt")) {
			a.say("  %s...", cut(k, 16))
		}
		a.say("An archive has exactly two keys (status shows them the same way). If you see more, or one you do not recognize, run keys rotate-recovery.")
	default:
		a.warn("WARNING: the key list (keys/recipients.txt) does NOT match its seal: a key may have been added behind your back. Do not push; compare it with status and run keys rotate-recovery.")
		return exit(1)
	}
	return nil
}

func (a *archive) keysPassphrase() error {
	if a.gate {
		return base.Failf("the test keys have no passphrase to change.")
	}
	key, err := a.mainIdentity("Changing the passphrase. First, your CURRENT one.")
	if err != nil {
		return err
	}
	a.say("Now choose the NEW %s. age asks twice; leave it empty and age invents one (words joined by dashes): save it as \"relevio archive passphrase\". The recovery key does not change.", namePass)
	if err := a.protectMainKey(key, a.keyFile("main")); err != nil {
		return base.Failf("the new passphrase was not set (%v); the old one still works.", err)
	}
	a.say("Passphrase changed. The recovery key is unchanged.")
	return nil
}

// keysReset is for a lost passphrase: with the recovery key, everything is
// encrypted again to a new main key.
func (a *archive) keysReset() error {
	if err := a.lockOr(busyOther); err != nil {
		return err
	}
	recovery, err := a.recoveryIdentity()
	if err != nil {
		return err
	}
	main, err := age.GenerateX25519Identity()
	if err != nil {
		return err
	}
	if !a.gate {
		a.say("Recovery key accepted. Now choose the NEW %s. age asks twice; leave it empty and age invents one (words joined by dashes): save it as \"relevio archive passphrase\". The recovery key stays the same.", namePass)
	}
	a.onExit(func() {
		_ = os.Remove(a.keyFile("main.new.age"))
		_ = os.Remove(a.keyFile("main.new.key"))
	})
	if err := a.protectMainKey(main, a.keyFile("main.new")); err != nil {
		return base.Failf("the new passphrase was not set (%v); nothing changed.", err)
	}
	held := a.config(heldMain)
	n, err := a.reencrypt(recovery, main, recovery, func(at string) error {
		// First of all: cut after this, the passphrase is asked for, and not a key
		// of the keychain's that no longer opens anything.
		if err := a.configUnset(heldMain); err != nil {
			return err
		}
		for _, end := range []string{".age", ".key"} {
			if !exists(a.keyFile("main.new" + end)) {
				continue
			}
			if exists(a.keyFile("main" + end)) {
				if err := rename(a.keyFile("main"+end), a.keyFile("old/main."+at+end)); err != nil {
					return err
				}
			}
			if err := rename(a.keyFile("main.new"+end), a.keyFile("main"+end)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if held != "" {
		_ = a.vault.remove(held)
	}
	a.log("keys reset: %d bundle(s) re-encrypted to a new main key", n)
	a.say("Done: %d bundle(s) now open with the new passphrase. The recovery key is the same.", n)
	a.copyAfterRekey()
	return nil
}

// keysRotateRecovery is for a leaked recovery key: a new one takes its place, and
// everything is encrypted again.
func (a *archive) keysRotateRecovery() error {
	if err := a.lockOr(busyOther); err != nil {
		return err
	}
	main, err := a.mainIdentity("Replacing your recovery key. First, your passphrase opens the archive.")
	if err != nil {
		return err
	}
	if !a.canaryOpens(main) {
		return base.Failf("that passphrase does not open this archive; nothing changed.")
	}
	old := "none"
	for _, k := range publicKeys(a.keyFile("recipients.txt")) {
		if k != main.Recipient().String() {
			old = k
			break
		}
	}
	a.say("A NEW recovery key replaces the old one. The old one stops opening this archive once this finishes.")
	recovery, err := a.newRecoveryKey("Step 1 of 2", "Step 2 of 2")
	if err != nil {
		return err
	}
	if recovery == nil {
		return base.Failf("the new recovery key did not match three times; nothing changed (the old one still works).")
	}
	n, err := a.reencrypt(main, main, recovery, func(at string) error {
		return copyFile(a.keyFile("recipients.txt"), a.keyFile("old/recipients."+at+".txt"))
	})
	if err != nil {
		return err
	}
	a.log("keys rotate-recovery: %d bundle(s) re-encrypted; old recovery %s... removed", n, cut(old, 12))
	a.say("Done: %d bundle(s) now open with your passphrase and the NEW recovery key. The old recovery key opens nothing here any more.", n)
	a.copyAfterRekey()
	return nil
}

// reencrypt encrypts every bundle to a new pair of keys. Everything is made in
// archive.new, and each bundle is proven to open before the next: until the last
// one is, nothing old is touched. swap then puts the keys' files in place.
func (a *archive) reencrypt(opens, main, recovery *age.X25519Identity, swap func(at string) error) (int, error) {
	fresh, list := a.home+"/archive.new", a.keyFile("recipients.txt.new")
	_ = os.RemoveAll(fresh) // left by one that was cut
	a.onExit(func() { _ = os.RemoveAll(fresh); _ = os.Remove(list) })
	if err := writeRecipients(list, main.Recipient().String(), recovery.Recipient().String()); err != nil {
		return 0, err
	}
	to, err := a.recipients(list)
	if err != nil {
		return 0, err
	}
	var files []string
	err = filesUnder(a.home+"/archive", func(p string, _ fs.FileInfo) error {
		if strings.HasSuffix(p, ".age") {
			files = append(files, strings.TrimPrefix(p, a.home+"/archive/"))
		}
		return nil
	})
	if err != nil {
		return 0, base.Failf("the archive cannot be read (%v); nothing changed.", err)
	}
	if err := privateDir(fresh); err != nil {
		return 0, err
	}
	for i, name := range files {
		if a.knobs.failAfter > 0 && i >= a.knobs.failAfter {
			return 0, base.Failf("test: forced failure after %d bundle(s); nothing changed.", a.knobs.failAfter)
		}
		if err := privateDir(path.Dir(fresh + "/" + name)); err != nil {
			return 0, err
		}
		if err := recrypt(a.home+"/archive/"+name, fresh+"/"+name, opens, to); err != nil {
			return 0, base.Failf("re-encrypting %s failed (%v); nothing changed.", base.Safe(name), err)
		}
		if err := opensWith(fresh+"/"+name, main); err != nil {
			return 0, base.Failf("the re-encrypted %s does not open with the new key; nothing changed.", base.Safe(name))
		}
		a.say("  re-encrypted %d of %d", i+1, len(files))
	}
	at := utcStamp()
	if err := privateDir(a.keyFile("old")); err != nil {
		return 0, err
	}
	// From here to the new key list, stopping would leave half of each.
	a.swap.Lock()
	defer a.swap.Unlock()
	old := a.home + "/archive.old." + at
	if err := rename(a.home+"/archive", old); err != nil {
		return 0, err
	}
	if err := rename(fresh, a.home+"/archive"); err != nil {
		return 0, errors.Join(err, rename(old, a.home+"/archive"))
	}
	if err := swap(at); err != nil {
		return 0, err
	}
	if err := a.installKeyList(main, recovery); err != nil {
		return 0, err
	}
	if err := os.RemoveAll(old); err != nil {
		a.warn("The bundles encrypted to the old keys are still in %s: delete that folder. (%v)", old, err)
	}
	return len(files), nil
}

func recrypt(from, to string, key age.Identity, recipients []age.Recipient) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	plain, err := age.Decrypt(in, key)
	if err != nil {
		return err
	}
	return sealFile(to, recipients, func(w io.Writer) error { _, err := io.Copy(w, plain); return err })
}

func opensWith(file string, key age.Identity) error {
	in, err := os.Open(file)
	if err != nil {
		return err
	}
	defer in.Close()
	plain, err := age.Decrypt(in, key)
	if err == nil {
		_, err = io.Copy(io.Discard, plain)
	}
	return err
}

// copyAfterRekey sends the new bundles: the ones in the copy still open with the
// OLD key.
func (a *archive) copyAfterRekey() {
	if !a.copyIsSet() {
		return
	}
	a.say("Replacing every bundle in the off-machine copy (they were encrypted to the old key)...")
	// A push knows a new bundle by its size and its time in seconds, and one that
	// was encrypted again within the same second has both: no record stands now.
	if err := a.sendAllAgain(); err != nil {
		a.stepStatus("remote", "fail", err.Error())
	} else {
		a.pushAfterRun()
	}
	if a.stepField("remote", "state") == "ok" {
		a.say("  copy: replaced. Your provider may still keep old versions or a trash folder for a while: empty them if the old key leaked.")
	} else {
		a.say("  copy: NOT replaced yet: %s. Until a push succeeds, the copy still opens with the old key.", safeMessage(a.stepField("remote", "message")))
	}
}

// cmdForget removes a session from the archive for good, and keeps it from coming
// back.
func (a *archive) cmdForget(args []string) error {
	id := strings.Join(args, " ")
	if len(args) > 1 {
		return base.Failf("forget takes one session id.")
	}
	if err := a.checkWritable(); err != nil {
		return err
	}
	if err := a.needTerminal(); err != nil {
		return err
	}
	if !sessionID().MatchString(id) {
		return base.Failf("'%s' is not a session id.", base.Safe(id))
	}
	if err := a.needSetUp(); err != nil {
		return err
	}
	if err := a.needWhole(); err != nil {
		return err
	}
	files, err := a.bundlesOf(id)
	if err != nil {
		return err
	}
	a.say("This removes from the archive, FOR GOOD:")
	for _, f := range files {
		weight := "already missing"
		if info, err := os.Stat(a.home + "/archive/" + f); err == nil {
			weight = humanBytes(info.Size())
		}
		a.say("  %s (%s)", base.Safe(f), weight)
	}
	a.say("and the session will never be archived again. This cannot be undone.")
	a.print("Type the first 8 characters of the id to confirm: ")
	if a.line() != id[:8] {
		return base.Failf("that does not match; nothing was removed.")
	}
	if err := a.lockOr(busyOther); err != nil {
		return err
	}
	// Asked again under the lock: a run that just ended may have added one.
	if files, err = a.bundlesOf(id); err != nil {
		return err
	}
	// First that it must not come back, then what there is of it: a cut between the
	// two leaves something to forget again, never something archived again.
	list, err := os.ReadFile(a.home + "/forgotten.tsv")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return base.Failf("the list of forgotten sessions cannot be read, so nothing was removed: %v", err)
	}
	if err := writeFile(a.home+"/forgotten.tsv", append(list, id+"\t"+utcISO()+"\n"...)); err != nil {
		return err
	}
	for _, f := range files {
		if err := remove(a.home + "/archive/" + f); err != nil {
			return base.Failf("%s could not be removed: %v", base.Safe(f), err)
		}
	}
	if err := errors.Join(a.removeHalfBundles(id), a.dropUnsentStamps(id)); err != nil {
		return err
	}
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	if err := a.writeIndex(slices.DeleteFunc(rows, func(r row) bool { return r[colID] == id })); err != nil {
		return err
	}
	a.log("forgot %s", id)
	a.say("Removed. Session %s will not be archived again.", id)
	if a.copyIsSet() {
		a.pushAfterRun()
		if a.stepField("remote", "state") == "ok" {
			a.say("Removed from the off-machine copy too.")
		} else {
			a.say("NOT yet removed from the off-machine copy: %s. The next push removes it.", safeMessage(a.stepField("remote", "message")))
		}
	}
	return nil
}

// removeHalfBundles takes away what a run that was killed, or a power cut, left of
// a session: a bundle under its temporary name.
func (a *archive) removeHalfBundles(id string) error {
	folders, err := os.ReadDir(a.home + "/archive")
	if err != nil {
		return err
	}
	for _, folder := range folders {
		dir := a.home + "/archive/" + folder.Name()
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), id+".tgz.age.") {
				if err := remove(dir + "/" + e.Name()); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// bundlesOf is every bundle of a session, as folder/name: those in the index, and
// the orphan generations, kept because they had no line in it.
func (a *archive) bundlesOf(id string) ([]string, error) {
	rows, err := a.readIndex()
	if err != nil {
		return nil, err
	}
	var files []string
	for _, r := range rows {
		if r[colID] != id {
			continue
		}
		if !namesFit(id, r[colFolder], r[colBundle]) {
			return nil, base.Failf("the index names an unexpected file for %s (%s). Nothing was removed.", id, base.Safe(r.path()))
		}
		files = append(files, r.path())
	}
	folders, _ := os.ReadDir(a.home + "/archive")
	for _, folder := range folders {
		entries, _ := os.ReadDir(a.home + "/archive/" + folder.Name())
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), id+".orphan-") && namesFit(id, folder.Name(), e.Name()) {
				files = append(files, folder.Name()+"/"+e.Name())
			}
		}
	}
	if len(files) == 0 {
		return nil, base.Failf("session %s is not archived.", id)
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}
