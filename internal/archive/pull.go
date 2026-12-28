package archive

import (
	"archive/tar"
	"errors"
	"io"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

const nothingBack = " Nothing was brought back."

// cmdPull is for a new (or reinstalled) machine: it brings the keys, the catalog
// and every bundle from the copy into an EMPTY home. Cut half way, the same
// command goes on from where it was.
//
// age does not say who wrote a file, so nothing that comes from the copy is
// believed: the key list by its seal, the records field by field, the bundles by
// their hash.
func (a *archive) cmdPull(args []string) error {
	if len(args) < 2 {
		return base.Failf("pull needs: folder <path>, or rclone <remote:path> [--machine <id>] [--only-passphrase | --only-recovery].")
	}
	t := &transport{kind: args[0], target: args[1], home: a.home}
	machine, only := "", ""
	for i := 2; i < len(args); i++ {
		switch {
		case args[i] == "--machine" && i+1 < len(args):
			i++
			machine = args[i]
		case args[i] == "--only-passphrase":
			only = mainKey
		case args[i] == "--only-recovery":
			only = recoveryKey
		case args[i] == "--recovery", args[i] == "--accept-unsealed":
			return base.Failf("pull asks for both your keys now, so %s is gone. If one is lost, use --only-passphrase or --only-recovery.", args[i])
		default:
			return base.Failf("unknown pull option '%s'", base.Safe(args[i]))
		}
	}
	if err := a.checkWritable(); err != nil {
		return err
	}
	if err := a.needTerminal(); err != nil {
		return err
	}
	if a.isSetUp() && !a.pulling() {
		return base.Failf("this machine already has an archive in %s. pull is for an empty one (a new or reinstalled computer); to check the copy from here, use verify.", a.home)
	}
	if err := oneLine(t.target); err != nil {
		return err
	}
	switch t.kind {
	case "folder":
		if !isDir(t.target) {
			return base.Failf("'%s' is not a folder.", safeMessage(t.target))
		}
		full, err := realPath(t.target)
		if err != nil {
			return base.Failf("'%s' cannot be read: %v", safeMessage(t.target), err)
		}
		t.target = full
	case "rclone":
		if err := checkRemoteName(t.target); err != nil {
			return err
		}
		var err error
		if t.rclone, err = findRclone(); err != nil {
			return err
		}
	default:
		return base.Failf("pull needs: folder <path>, or rclone <remote:path>.")
	}
	if err := t.chooseHash(); err != nil {
		return err
	}
	if err := a.makeHome(); err != nil {
		return err
	}
	if err := a.lockOr(busy); err != nil {
		return err
	}
	machine, err := chooseMachine(t, machine)
	if err != nil {
		return err
	}
	t.base = t.target + "/machines/" + machine
	a.say("Bringing back the archive of machine %s from %s.", machine, safeMessage(t.target))
	// A session that starts or ends meanwhile must not archive into a home whose
	// index is about to be replaced.
	if err := writeFile(a.home+"/.pull-in-progress", nil); err != nil {
		return err
	}
	if err := t.get("keys/recipients.txt", a.keyFile("recipients.txt")); err != nil {
		return base.Failf("the copy has no keys/recipients.txt: %v", err)
	}
	if err := t.get("keys/main.age", a.keyFile("main.age")); err != nil && only != recoveryKey && !a.gate { // the test keys have no passphrase
		return base.Failf("the copy has no keys/main.age, so the passphrase cannot open it: rerun with --only-recovery and your %s.", nameRec)
	}
	tmp, err := os.MkdirTemp(a.home, ".pull.")
	if err != nil {
		return err
	}
	a.onExit(func() { _ = os.RemoveAll(tmp) })
	if err := t.get("catalog.age", tmp+"/catalog.age"); err != nil {
		return base.Failf("the copy has no catalog: %v", err)
	}
	if err := a.writeConfig(); err != nil {
		return err
	}
	key, err := a.provenKeys(t, only)
	if err != nil {
		return err
	}
	files, err := readCatalog(tmp+"/catalog.age", machine, key)
	if err != nil {
		return err
	}
	if err := a.installCatalog(t, machine, tmp+"/catalog.age", files); err != nil {
		return err
	}
	a.say("Catalog #%s, written %s. Fetching the bundles...", a.config("catalog_seq"), base.Safe(valueIn(files["META"], "written ")))
	if err := a.fetchBundles(); err != nil {
		return err
	}
	n := len(a.copy.uploads)
	if err := remove(a.home + "/.pull-in-progress"); err != nil {
		return err
	}
	a.stepStatus("remote", "ok", "pulled "+strconv.Itoa(n))
	a.log("pull: machine %s, %d bundle(s), catalog #%s", machine, n, a.config("catalog_seq"))
	a.say("Done: %d bundle(s) back in %s, every one checked by sha256.", n, a.home)
	a.say("Put any conversation back with: %s restore <session id>   (list shows them)", a.self)
	a.say("This machine now continues the same copy. If the old computer still runs relevio, run 'remote off' there.")
	return nil
}

func chooseMachine(t *transport, wanted string) (string, error) {
	all, err := t.machines()
	switch {
	case err != nil:
		return "", err
	case len(all) == 0:
		return "", base.Failf("no relevio copy found at %s (no machines/ folder in it).", safeMessage(t.target))
	case wanted == "" && len(all) == 1:
		return all[0], nil
	case wanted == "":
		return "", base.Failf("the copy holds %d machines; pick one with --machine: %s", len(all), strings.Join(all, " "))
	case !slices.Contains(all, wanted):
		return "", base.Failf("machine '%s' is not in the copy.", base.Safe(wanted))
	}
	return wanted, nil
}

// provenKeys asks for BOTH keys and takes the copy's key list only when it is
// exactly those two. The seal is not enough: it proves that the list was the
// user's once, and whoever can write to the copy can put back the one from before
// keys rotate-recovery, leaked key included. only is for when the other key is lost.
func (a *archive) provenKeys(t *transport, only string) (*age.X25519Identity, error) {
	list := publicKeys(a.keyFile("recipients.txt"))
	if only != "" {
		return a.provenByOne(t, only, list)
	}
	main, err := a.mainIdentity("Bringing the archive back takes BOTH your keys, to prove that the copy's key list is yours. First, the passphrase.")
	if err != nil {
		return nil, err
	}
	recovery, err := a.typedRecoveryKey()
	if err != nil {
		return nil, err
	}
	mine := []string{main.Recipient().String(), recovery.Recipient().String()}
	slices.Sort(mine)
	slices.Sort(list)
	if mine[0] == mine[1] || !slices.Equal(mine, list) {
		return nil, base.Failf("the copy's key list is NOT exactly your two keys. Either one you typed is an old one, or someone changed the list, for example to put back a key you had replaced." + nothingBack)
	}
	if err := remove(a.keyFile("recipients.mac")); err != nil {
		return nil, err
	}
	return main, errors.Join(a.writeSeal(mainKey, main), a.writeSeal(recoveryKey, recovery))
}

// provenByOne trusts the seal, which one key can check, and says what that leaves
// open.
func (a *archive) provenByOne(t *transport, only string, list []string) (*age.X25519Identity, error) {
	key, err := a.identity(only, "Opening the copy's catalog (the list of what it holds).")
	if err != nil {
		return nil, err
	}
	if !slices.Contains(list, key.Recipient().String()) {
		return nil, base.Failf("the copy's key list does not contain the key you typed: it is not this archive's." + nothingBack)
	}
	err = t.get("keys/recipients.mac", a.keyFile("recipients.mac"))
	if errors.Is(err, errNotThere) {
		return nil, base.Failf("the copy's key list has no seal: either it was made before relevio sealed key lists, or someone removed the seal. Without it you need BOTH keys: rerun without --only-passphrase or --only-recovery.")
	}
	if err != nil {
		return nil, base.Failf("the seal of the copy's key list could not be read: %v", err)
	}
	if state, err := a.checkSeal(only, key); err != nil || state != sealGood {
		return nil, base.Failf("the copy's key list does NOT match its seal: someone may have added a key to it." + nothingBack + " Do not use this copy until you know why.")
	}
	replace := "keys rotate-recovery"
	if only == recoveryKey {
		replace = "keys reset"
	}
	a.caution("Only one of your keys was checked. If you ever replaced the other one because it leaked, whoever can write to this copy may have put it back. Replace it as soon as this ends, before you go on working: " + a.self + " " + replace)
	return key, nil
}

// maxCatalog is far over any real one (a thousand sessions are 300 KB) and keeps
// a made-up catalog from filling the memory.
const maxCatalog = 1 << 30

// readCatalog opens the catalog in memory and checks everything in it.
func readCatalog(file, machine string, key age.Identity) (map[string][]byte, error) {
	files := map[string][]byte{}
	left := int64(maxCatalog)
	err := eachEntry(file, key, func(h *tar.Header, in io.Reader) error {
		name := strings.TrimPrefix(h.Name, "./")
		switch {
		case h.Name == "./", h.Name == "./stamps/":
		case strings.HasSuffix(name, ".leaf.ots.bak") && stampFile().MatchString(strings.TrimSuffix(name, ".bak")):
			// The OpenTimestamps client leaves these, and the bash versions sent them.
			return nil
		case !strings.HasPrefix(h.Name, "./") || name != "META" && !slices.Contains(catalogFiles, name) && !stampFile().MatchString(name):
			return base.Failf("the catalog holds an unexpected entry (%s).", base.Safe(h.Name))
		}
		// A link would make what follows read a file of this machine (an SSH key,
		// a cloud token) into the archive, and the next push would send it out.
		if entryKind(h) == '?' {
			return base.Failf("the catalog holds a link or a special file: it was not made by relevio." + nothingBack)
		}
		if entryKind(h) == 'd' {
			return nil
		}
		if left -= h.Size; left < 0 {
			return base.Failf("the catalog is too big to be relevio's." + nothingBack)
		}
		content, err := io.ReadAll(in)
		files[name] = content
		return err
	})
	switch {
	case errors.Is(err, errKey):
		return nil, base.Failf("that key could not open the copy's catalog." + nothingBack)
	case errors.Is(err, errDamaged):
		return nil, base.Failf("the catalog is damaged.")
	case err != nil:
		return nil, err
	}
	meta := files["META"]
	if firstLine(meta) != catalogHeader {
		return nil, base.Failf("the catalog was made by a newer relevio (or is damaged). Update relevio.")
	}
	if strings.Count("\n"+string(meta), "\nmachine ") != 1 || valueIn(meta, "machine ") != machine {
		return nil, base.Failf("the catalog names another machine than its folder: the copy is inconsistent." + nothingBack)
	}
	if seq := valueIn(meta, "seq "); !isNumber(seq) || len(seq) > 9 || !isHash(valueIn(meta, "copy_salt ")) {
		return nil, base.Failf("the catalog's header is malformed: it was not made by relevio." + nothingBack)
	}
	for _, k := range []struct{ kind, name, header, wrong string }{
		{"index", "index.tsv", indexHeader, "the catalog's index is not a format " + formatNumber + " index."},
		{"remote", "remote.tsv", copyHeader, "the catalog has no upload records."},
		{"stamps", "stamps.tsv", stampHeader, "the catalog's stamp records are not relevio's."},
		{"forgotten", "forgotten.tsv", "", ""},
		{"folders", "folders.tsv", "", ""},
	} {
		content, there := files[k.name]
		if k.header != "" && (there || k.kind == "remote") && firstLine(content) != k.header {
			return nil, base.Failf("%s", k.wrong)
		}
		if n := badLine(k.kind, content); n != 0 {
			return nil, base.Failf("the catalog's %s line %d is malformed: it was not made by relevio.%s", k.name, n, nothingBack)
		}
	}
	return files, nil
}

// installCatalog makes this home the one the catalog describes.
func (a *archive) installCatalog(t *transport, machine, catalog string, files map[string][]byte) error {
	for name, content := range files {
		if name == "META" {
			continue
		}
		if strings.HasPrefix(name, "stamps/") {
			if err := privateDir(a.stampDir()); err != nil {
				return err
			}
		}
		if err := writeFile(a.home+"/"+name, content); err != nil {
			return err
		}
	}
	sum, err := t.sum(catalog)
	if err != nil {
		return err
	}
	set := [][2]string{
		{"machine", machine}, {"copy_salt", valueIn(files["META"], "copy_salt ")}, {"remote_kind", t.kind},
		{"remote_target", t.target}, {"remote_hash", t.hash}, {"catalog_seq", valueIn(files["META"], "seq ")}, {"catalog_hash", sum}, {"catalog_sent", "1"},
	}
	if t.kind == "rclone" {
		set = append(set, [2]string{"rclone", t.rclone})
	}
	if stamps, there := files["stamps.tsv"]; there {
		set = append(set, [2]string{"catalog_stamps", sha256Hex(stamps)})
	}
	for _, name := range keyFiles {
		if isFile(a.keyFile(name)) {
			sum, err := t.sum(a.keyFile(name))
			if err != nil {
				return err
			}
			set = append(set, [2]string{"sent_" + name, sum})
		}
	}
	if err := a.configSetAll(set); err != nil {
		return err
	}
	return a.writeCanary()
}

func (a *archive) fetchBundles() error {
	if err := a.loadCopy(); err != nil {
		return err
	}
	c, total, i := &a.copy, len(a.copy.uploads), 0
	for name, u := range c.uploads {
		i++
		if !namesFit(cut(u.bundle, 36), u.folder, u.bundle) {
			return base.Failf("the catalog names an unexpected file (%s). Stopped.", base.Safe(u.path()))
		}
		file := a.home + "/archive/" + u.path()
		if err := privateDir(path.Dir(file)); err != nil {
			return err
		}
		if fileHash(file) != u.sha {
			part := file + ".part"
			if err := c.t.get("b/"+name+".age", part); err != nil {
				return base.Failf("bundle %d of %d could not be fetched: %v. Rerun the same pull to resume.", i, total, err)
			}
			if fileHash(part) != u.sha {
				_ = os.Remove(part)
				return base.Failf("bundle %d of %d in the copy is not what was sent (sha256). Stopped; the rest are untouched.", i, total)
			}
			if err := errors.Join(os.Chmod(part, 0o600), rename(part, file)); err != nil {
				return err
			}
		}
		// The file here is new, and so is its time: without this, the next push
		// would send everything back.
		info, err := os.Stat(file)
		if err != nil {
			return err
		}
		u.bytes, u.mtime = info.Size(), info.ModTime().Unix()
		c.uploads[name] = u
		if i%50 == 0 {
			a.say("  %d of %d", i, total)
		}
	}
	return a.saveUploads()
}
