package archive

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

// The copy off this machine. What leaves is encrypted, names included: bundles
// travel under opaque names, and the index, the folders, the upload records and
// the stamps travel as ONE encrypted catalog. Here those files stay plain: they
// show nothing that ~/.claude/projects does not already show.

const (
	catalogHeader = "relevio-catalog 1"
	auditEvery    = day
)

var (
	// catalogFiles is what the catalog carries besides its META and stamps/.
	catalogFiles = []string{"index.tsv", "folders.tsv", "forgotten.tsv", "remote.tsv", "stamps.tsv"}
	keyFiles     = []string{"main.age", "recipients.txt", "recipients.mac"}
	// copyKeys describe what the copy holds; setting another one forgets them.
	copyKeys = []string{"catalog_seq", "catalog_hash", "catalog_stamps", "sent_main.age", "sent_recipients.txt", "sent_recipients.mac", "readme_sent", "remote_audit_at"}
)

// upload is one line of remote.tsv: a bundle in the copy, and what it was when it
// was sent. One whose bytes or mtime changed here is sent again.
type upload struct {
	folder, bundle       string
	bytes, mtime         int64
	sha, sum, uploadedAt string
}

func (u upload) path() string { return u.folder + "/" + u.bundle }

// copyState is what is known of the copy during a command.
type copyState struct {
	t       *transport
	uploads map[string]upload // by opaque name
	names   map[string]string // folder/bundle to opaque name
	salt    string
	sent    int
	pending int
}

func (a *archive) copyIsSet() bool { return a.config("remote_kind") != "" }

// loadCopy reads where the copy is and what was sent to it.
func (a *archive) loadCopy() error {
	t := &transport{kind: a.config("remote_kind"), target: a.config("remote_target"), hash: a.config("remote_hash"), home: a.home}
	machine := a.config("machine")
	switch {
	case t.kind == "":
		return base.Failf("no off-machine copy is set. Set one with: %s remote set folder <path> (or rclone <remote:path>).", a.self)
	case !isHex(machine, 12):
		return base.Failf("%s/config has no valid machine id; run remote set again.", a.home)
	case t.hash != "md5" && t.hash != "sha1":
		return base.Failf("%s/config does not say which checksum the copy is checked by; run remote set again.", a.home)
	}
	t.base = t.target + "/machines/" + machine
	if t.kind == "rclone" {
		t.rclone = a.config("rclone")
		if t.rclone == "" || !isProgram(t.rclone) {
			return base.Failf("rclone is missing at '%s': install it (sudo apt install rclone) and run remote set again.", base.Safe(t.rclone))
		}
	}
	a.copy = copyState{t: t, salt: a.config("copy_salt")}
	return a.loadUploads()
}

func isProgram(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular() && (base.OnWindows || info.Mode()&0o111 != 0)
}

func (a *archive) uploadsFile() string { return a.home + "/remote.tsv" }

func (a *archive) loadUploads() error {
	a.copy.uploads, a.copy.names = map[string]upload{}, map[string]string{}
	content, err := os.ReadFile(a.uploadsFile())
	if errors.Is(err, os.ErrNotExist) || err == nil && len(content) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if firstLine(content) != copyHeader {
		return base.Failf("%s is not a relevio upload record.", a.uploadsFile())
	}
	if n := badLine("remote", content); n != 0 {
		return base.Failf("%s line %d is malformed; nothing was sent or fetched.", a.uploadsFile(), n)
	}
	for line := range strings.Lines(strings.TrimPrefix(string(content), copyHeader+"\n")) {
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
		u := upload{f[1], f[2], number(f[3]), number(f[4]), f[5], f[6], f[7]}
		a.copy.uploads[f[0]] = u
		a.copy.names[u.path()] = f[0]
	}
	return nil
}

func (a *archive) saveUploads() error {
	lines := make([]string, 0, len(a.copy.uploads))
	for name, u := range a.copy.uploads {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\n", name, u.folder, u.bundle, u.bytes, u.mtime, u.sha, u.sum, u.uploadedAt))
	}
	slices.SortFunc(lines, func(x, y string) int { return strings.Compare(x[33:], y[33:]) }) // past the opaque name
	return writeFile(a.uploadsFile(), []byte(copyHeader+"\n"+strings.Join(lines, "")))
}

// opaque is the name of a bundle in the copy, which says nothing of it.
func (a *archive) opaque(path string) string {
	if name := a.copy.names[path]; name != "" {
		return name
	}
	return sha256Hex([]byte(a.copy.salt + "/" + path))[:32]
}

// --- push ---

// push sends every bundle the index names, then the keys, then the catalog LAST:
// one in the copy never names a bundle that is not there. The lock is held.
//
// With audit it first asks what the copy really holds, and sends again whatever
// is missing or altered. Without, it trusts the upload records, so an archiving
// run with nothing new costs no network at all.
func (a *archive) push(limit int, audit bool) error {
	if err := a.loadCopy(); err != nil {
		return err
	}
	c, t := &a.copy, a.copy.t
	var there map[string]string
	if audit {
		var err error
		if there, err = t.sums(true); err != nil {
			return err
		}
		if err := a.configSet("remote_audit_at", strconv.FormatInt(time.Now().Unix(), 10)); err != nil {
			return err
		}
	}
	changed, wanted, err := a.pushBundles(limit, audit, there)
	if err != nil {
		return err
	}
	// A bundle leaves the copy only when its session was forgotten on purpose.
	// Anything else missing from the index (one damaged, or emptied) is never a
	// reason to delete.
	a.loadForgotten()
	for name, u := range c.uploads {
		if wanted[name] {
			continue
		}
		if !a.forgot[u.bundle[:36]] {
			a.log("push: %s is in the copy but not in the index; kept (only forget removes from the copy)", u.bundle)
			continue
		}
		if err := t.remove("b/" + name + ".age"); err != nil {
			return err
		}
		delete(c.uploads, name)
		changed = true
	}
	if changed {
		if err := a.saveUploads(); err != nil {
			return err
		}
	}
	keys, err := a.pushKeys(audit, there)
	if err != nil {
		return err
	}
	if err := a.pushCatalog(changed || keys, audit, there); err != nil {
		return err
	}
	if a.config("readme_sent") != "1" {
		readme := a.home + "/.copy-readme"
		err := writeFile(readme, []byte(text("copy-readme.txt")))
		if err == nil {
			err = t.putReadme(readme)
		}
		_ = os.Remove(readme)
		if err != nil {
			return err
		}
		if err := a.configSet("readme_sent", "1"); err != nil {
			return err
		}
	}
	// It is all there, but without both seals a new machine could not trust it.
	if mac := a.keyFile("recipients.mac"); lineValue(mac, mainKey+" ") == "" || lineValue(mac, recoveryKey+" ") == "" {
		return trouble("sent, but the key list is not sealed with both keys, so a new machine could not trust this copy: run keys check and keys check --recovery once")
	}
	return nil
}

func (a *archive) pushBundles(limit int, audit bool, there map[string]string) (changed bool, wanted map[string]bool, err error) {
	c, t := &a.copy, a.copy.t
	rows, err := a.readIndex()
	if err != nil {
		return false, nil, err
	}
	wanted = map[string]bool{}
	fresh := map[string]upload{}
	var files []sent
	for _, r := range rows {
		if !namesFit(r[colID], r[colFolder], r[colBundle]) {
			return false, nil, base.Failf("the index names an unexpected file (%s). Nothing was sent.", base.Safe(r.path()))
		}
		file := a.home + "/archive/" + r.path()
		info, err := os.Stat(file)
		if err != nil {
			a.log("push: %s is in the index but missing on disk; not sent", r.path())
			continue
		}
		name := a.opaque(r.path())
		wanted[name] = true
		if u, known := c.uploads[name]; known && u.bytes == info.Size() && u.mtime == info.ModTime().Unix() {
			if now := there["b/"+name+".age"]; !audit || now == u.sum || now == fmt.Sprintf("size:%d", u.bytes) {
				continue
			}
		}
		if limit > 0 && len(files) >= limit {
			c.pending++
			continue
		}
		sum, err := t.sum(file)
		sha := fileHash(file)
		if err != nil || sha == "" {
			return false, nil, trouble("could not hash " + safeMessage(r.path()))
		}
		files = append(files, sent{file, "b/" + name + ".age"})
		fresh[name] = upload{r[colFolder], r[colBundle], info.Size(), info.ModTime().Unix(), sha, sum, utcISO()}
	}
	if len(files) == 0 {
		return false, wanted, nil
	}
	if err := t.putAll(files); err != nil {
		return false, nil, err
	}
	// The proof that the copy holds what was sent.
	got, err := t.sumsOf(files)
	if err != nil {
		return false, nil, err
	}
	for name, u := range fresh {
		if got["b/"+name+".age"] != u.sum {
			return false, nil, trouble("the copy of a bundle does not match what was sent by " + t.hash + "; it is sent again next time")
		}
		c.uploads[name] = u
	}
	c.sent = len(files)
	return true, wanted, a.saveUploads()
}

// pushKeys sends the ones that changed (a new passphrase rewrites main.age), or
// that an audit finds missing or altered.
func (a *archive) pushKeys(audit bool, there map[string]string) (changed bool, err error) {
	var files []sent
	sums := map[string]string{}
	for _, name := range keyFiles {
		if !isFile(a.keyFile(name)) {
			continue
		}
		sum, err := a.copy.t.sum(a.keyFile(name))
		if err != nil {
			return false, err
		}
		if a.config("sent_"+name) == sum && (!audit || there["keys/"+name] == sum) {
			continue
		}
		files, sums[name] = append(files, sent{a.keyFile(name), "keys/" + name}), sum
	}
	if err := a.copy.t.putAll(files); err != nil {
		return false, err
	}
	for name, sum := range sums {
		if err := a.configSet("sent_"+name, sum); err != nil {
			return false, err
		}
	}
	return len(files) > 0, nil
}

// pushCatalog writes it again when anything changed, the stamps included, and when
// an audit finds that the one in the copy is not the last this machine wrote.
func (a *archive) pushCatalog(changed, audit bool, there map[string]string) error {
	stamps := ""
	if exists(a.home + "/stamps.tsv") {
		stamps = fileHash(a.home + "/stamps.tsv")
	}
	if !changed && a.config("catalog_seq") != "" && stamps == a.config("catalog_stamps") &&
		(!audit || there["catalog.age"] == a.config("catalog_hash")) {
		return nil
	}
	file := a.home + "/.catalog.age"
	defer os.Remove(file)
	if err := a.writeCatalog(file); err != nil {
		return trouble("could not encrypt the catalog: " + safeMessage(err.Error()))
	}
	if err := a.copy.t.put(file, "catalog.age"); err != nil {
		return err
	}
	sum, err := a.copy.t.sum(file)
	if err != nil {
		return err
	}
	if err := a.configSet("catalog_hash", sum); err != nil {
		return err
	}
	return a.configSet("catalog_stamps", stamps)
}

// writeCatalog packs all that a new machine needs to know of the copy, encrypted
// to the same keys as the bundles. Its number tells how recent it is.
func (a *archive) writeCatalog(file string) error {
	seq := number(a.config("catalog_seq")) + 1
	to, err := a.recipients(a.keyFile("recipients.txt"))
	if err != nil {
		return err
	}
	err = writeWith(file, func(w io.Writer) error {
		sealed, err := age.Encrypt(w, to...)
		if err != nil {
			return err
		}
		zipped := gzip.NewWriter(sealed)
		t := tar.NewWriter(zipped)
		add := func(name string, content []byte) error {
			if err := t.WriteHeader(&tar.Header{Name: "./" + name, Mode: 0o600, Size: int64(len(content)), ModTime: time.Now()}); err != nil {
				return err
			}
			_, err := t.Write(content)
			return err
		}
		meta := fmt.Appendf(nil, "%s\nseq %d\nmachine %s\ncopy_salt %s\nwritten %s\nrelevio_version %s\n",
			catalogHeader, seq, a.config("machine"), a.config("copy_salt"), utcISO(), base.Version)
		if err := add("META", meta); err != nil {
			return err
		}
		for _, name := range catalogFiles {
			content, err := os.ReadFile(a.home + "/" + name)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err == nil {
				err = add(name, content)
			}
			if err != nil {
				return err
			}
		}
		if isDir(a.stampDir()) {
			err = filesUnder(a.stampDir(), func(p string, _ fs.FileInfo) error {
				name := "stamps/" + filepath.Base(p)
				if !stampFile.MatchString(name) {
					return nil // the client of the bash versions left backups there
				}
				content, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				return add(name, content)
			})
			if err != nil {
				return err
			}
		}
		return errors.Join(t.Close(), zipped.Close(), sealed.Close())
	})
	if err != nil {
		return err
	}
	return a.configSet("catalog_seq", strconv.FormatInt(seq, 10))
}

var stampFile = regexp.MustCompile(`^stamps/[0-9a-f]{64}\.leaf(\.ots)?$`)

// pushAfterRun sends what is new after an archiving run, with an audit a day. It
// never fails the run: the copy has a status of its own.
func (a *archive) pushAfterRun() {
	if !a.copyIsSet() {
		return
	}
	last := number(a.config("remote_audit_at"))
	if err := a.push(0, time.Since(time.Unix(last, 0)) >= auditEvery); err != nil {
		a.stepStatus("remote", "fail", err.Error())
		a.log("push: %v", err)
		return
	}
	a.stepStatus("remote", "ok", fmt.Sprintf("sent %d", a.copy.sent))
}

// --- commands ---

func (a *archive) cmdRemote(args []string) error {
	sub := ""
	if len(args) > 0 {
		sub, args = args[0], args[1:]
	}
	if err := a.checkWritable(); err != nil {
		return err
	}
	if !a.isSetUp() {
		return base.Failf("the archive is not set up in %s: run setup first.", a.home)
	}
	if err := a.checkFormat(); err != nil {
		return err
	}
	switch sub {
	case "set":
		if len(args) != 2 {
			return base.Failf("remote set needs: folder <path>, or rclone <remote:path>.")
		}
		if err := a.setCopy(args[0], args[1], false); err != nil {
			return err
		}
		a.say("Off-machine copy set: %s %s.", args[0], safeMessage(a.config("remote_target")))
		a.say("Every bundle, the keys and an encrypted catalog go there; names are opaque.")
		a.say("Send everything now with: %s push   (later runs send only what is new)", a.self)
		return nil
	case "connect":
		return a.connect(args)
	case "status":
		return a.showCopy()
	case "off":
		if !a.copyIsSet() {
			a.say("No off-machine copy is set.")
			return nil
		}
		for _, k := range []string{"remote_kind", "remote_target", "remote_hash", "rclone"} {
			if err := a.configUnset(k); err != nil {
				return err
			}
		}
		if err := a.forgetCopy(); err != nil {
			return err
		}
		a.say("The off-machine copy is no longer updated. What is already there stays; delete it from the provider yourself if you want it gone.")
		return nil
	}
	return base.Failf("remote needs: connect b2|s3|gdrive ... | set folder <path> | set rclone <remote:path> | status | off")
}

// forgetCopy drops what was known of the last copy.
func (a *archive) forgetCopy() error {
	for _, k := range copyKeys {
		if err := a.configUnset(k); err != nil {
			return err
		}
	}
	return errors.Join(remove(a.uploadsFile()), remove(a.home+"/remote.status"))
}

func oneLine(target string) error {
	if target == "" || strings.ContainsAny(target, "\r\n") {
		return base.Failf("the copy's target must be one line, not empty.")
	}
	return nil
}

// setCopy points the copy at a target. checked says that rclone was just seen to
// reach it.
func (a *archive) setCopy(kind, target string, checked bool) error {
	if err := oneLine(target); err != nil {
		return err
	}
	t := &transport{kind: kind, target: target, home: a.home}
	switch kind {
	case "folder":
		var err error
		if t.target, err = a.checkCopyFolder(target); err != nil {
			return err
		}
	case "rclone":
		var err error
		if t.rclone, err = findRclone(); err != nil {
			return err
		}
		if !strings.Contains(target, ":") {
			return base.Failf("an rclone target looks like <remote>:<path>, for example relevio-gdrive:relevio")
		}
		if !checked {
			a.say("Checking access to %s...", safeMessage(target))
			if _, err := t.run("mkdir", target); err != nil {
				return err
			}
		}
	default:
		return base.Failf("remote set needs: folder <path>, or rclone <remote:path>.")
	}
	if err := t.chooseHash(); err != nil {
		return err
	}
	set := [][2]string{{"remote_hash", t.hash}, {"remote_kind", kind}, {"remote_target", t.target}}
	if kind == "rclone" {
		set = append(set, [2]string{"rclone", t.rclone})
	}
	if a.config("machine") == "" {
		set = append(set, [2]string{"machine", randomHex(6)})
	}
	if a.config("copy_salt") == "" {
		set = append(set, [2]string{"copy_salt", randomHex(32)})
	}
	for _, s := range set {
		if err := a.configSet(s[0], s[1]); err != nil {
			return err
		}
	}
	return a.forgetCopy()
}

// checkCopyFolder returns the real path of a folder that may hold the copy.
func (a *archive) checkCopyFolder(target string) (string, error) {
	shown := safeMessage(target)
	if !isDir(target) {
		return "", base.Failf("'%s' is not a folder. Create it (or let the sync client create it) first.", shown)
	}
	home := a.home
	for _, p := range []*string{&target, &home} {
		full, err := filepath.Abs(*p)
		if err == nil {
			full, err = filepath.EvalSymlinks(full)
		}
		if err != nil {
			return "", base.Failf("'%s' cannot be read: %v", shown, err)
		}
		*p = base.Slash(full)
	}
	if under(target, home) {
		return "", base.Failf("the copy cannot live inside the archive itself.")
	}
	if _, err := base.Git(target, "rev-parse", "--show-toplevel"); err == nil {
		return "", base.Failf("'%s' is inside a git repository: the copy must never be one commit away from a push.", shown)
	}
	// Asked by writing: on Windows the permissions do not tell.
	probe, err := os.CreateTemp(target, ".relevio-probe.")
	if err != nil {
		return "", base.Failf("'%s' is not writable.", shown)
	}
	probe.Close()
	_ = os.Remove(probe.Name())
	return target, nil
}

func (a *archive) showCopy() error {
	if !a.copyIsSet() {
		a.say("copy: none set. Set one with: remote set folder <path> | remote set rclone <remote:path>")
		return nil
	}
	if err := a.loadCopy(); err != nil {
		return err
	}
	a.say("copy: %s %s (this machine: %s)", a.copy.t.kind, safeMessage(a.copy.t.target), a.config("machine"))
	a.say("  sent: %d bundle(s); catalog #%s", len(a.copy.uploads), a.config("catalog_seq"))
	at := localTime(number(a.stepField("remote", "at")))
	switch a.stepField("remote", "state") {
	case "":
		a.say("  last push: none yet (run push)")
	case "ok":
		a.say("  last push: ok, %s", at)
	default:
		a.say("  last push: FAILING since %s: %s", at, base.Safe(a.stepField("remote", "message")))
	}
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	behind := 0
	for _, r := range rows {
		info, err := os.Stat(a.home + "/archive/" + r.path())
		if err != nil {
			continue
		}
		if u, known := a.copy.uploads[a.copy.names[r.path()]]; !known || u.bytes != info.Size() || u.mtime != info.ModTime().Unix() {
			behind++
		}
	}
	if behind > 0 {
		a.say("  behind: %d bundle(s) not in the copy yet", behind)
	}
	return nil
}

func (a *archive) cmdPush(args []string) error {
	limit := 0
	if len(args) > 0 {
		if args[0] != "--limit" || len(args) > 2 {
			return base.Failf("push takes only --limit <n>.")
		}
		if len(args) == 2 {
			limit = int(number(args[1]))
		}
		if limit <= 0 {
			return base.Failf("--limit needs a positive number.")
		}
	}
	if err := a.checkWritable(); err != nil {
		return err
	}
	if err := a.needSetUp(); err != nil {
		return err
	}
	if !a.copyIsSet() {
		return base.Failf("no off-machine copy is set: remote set folder <path> | remote set rclone <remote:path>")
	}
	if a.pulling() {
		return base.Failf("%s", pullUnfinished)
	}
	if err := a.lockOr(busy); err != nil {
		return err
	}
	return a.pushNow(limit)
}

// pushNow is a push the user asked for, said in words. The lock is held.
func (a *archive) pushNow(limit int) error {
	a.say("Sending to the copy (%s)...", safeMessage(a.config("remote_target")))
	if err := a.push(limit, true); err != nil {
		a.stepStatus("remote", "fail", err.Error())
		a.log("push: %v", err)
		return base.Failf("%v. Nothing is lost: what was not sent is sent next time.", err)
	}
	a.stepStatus("remote", "ok", fmt.Sprintf("sent %d", a.copy.sent))
	a.good(fmt.Sprintf("Done: %d bundle(s) sent, catalog #%s. Every name is opaque, everything encrypted.", a.copy.sent, a.config("catalog_seq")))
	if a.copy.pending > 0 {
		a.say("%d more left (--limit); run push again.", a.copy.pending)
	}
	return nil
}

// cmdVerify checks the copy, with no secret: the provider's checksum of EVERY
// bundle, a few picked at random and downloaded, and the catalog.
func (a *archive) cmdVerify(args []string) error {
	sample := 3
	if len(args) > 0 {
		if args[0] != "--sample" || len(args) > 2 {
			return base.Failf("verify takes only --sample <n>.")
		}
		if len(args) != 2 || !isNumber(args[1]) {
			return base.Failf("--sample needs a number.")
		}
		sample = int(number(args[1]))
	}
	if err := a.checkHome(); err != nil {
		return err
	}
	if err := a.needSetUp(); err != nil {
		return err
	}
	if err := a.loadCopy(); err != nil {
		return err
	}
	c, t := &a.copy, a.copy.t
	if len(c.uploads) == 0 {
		return base.Failf("nothing has been sent yet: run push first.")
	}
	there, err := t.sums(false)
	if err != nil {
		return err
	}
	missing, altered := 0, 0
	names := make([]string, 0, len(c.uploads))
	for name, u := range c.uploads {
		names = append(names, name)
		switch there["b/"+name+".age"] {
		case u.sum:
		case "":
			missing++
			a.say("  MISSING in the copy: %s", base.Safe(u.path()))
		default:
			altered++
			a.say("  ALTERED in the copy: %s", base.Safe(u.path()))
		}
	}
	a.say("Checked %d bundle(s) by the provider's own %s: %d missing, %d altered.", len(names), t.hash, missing, altered)
	tmp, err := os.MkdirTemp(a.home, ".verify.")
	if err != nil {
		return err
	}
	a.onExit(func() { _ = os.RemoveAll(tmp) })
	rand.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	for _, name := range names[:min(sample, len(names))] {
		u, file := c.uploads[name], tmp+"/bundle"
		err := t.get("b/"+name+".age", file)
		if err == nil && fileHash(file) != u.sha {
			err = trouble("not what was sent")
		}
		if err == nil {
			a.say("  downloaded and checked (sha256): %s", base.Safe(u.path()))
		} else {
			altered++
			a.say("  DOWNLOAD FAILED OR DIFFERENT: %s (%v)", base.Safe(u.path()), err)
		}
		_ = os.Remove(file)
	}
	if err := t.get("catalog.age", tmp+"/catalog"); err != nil {
		altered++
		a.say("  CATALOG missing in the copy (%v).", err)
	} else if sum, err := t.sum(tmp + "/catalog"); err != nil || sum != a.config("catalog_hash") {
		altered++
		a.say("  CATALOG in the copy is NOT the one this machine wrote last (replaced or rolled back).")
	} else {
		a.say("  catalog #%s: the one this machine wrote.", a.config("catalog_seq"))
	}
	if missing+altered > 0 {
		a.stepStatus("remote", "fail", fmt.Sprintf("verify: %d missing, %d altered or unreadable", missing, altered))
		a.say("Run push to send again what is missing or altered.")
		return exit(1)
	}
	a.stepStatus("remote", "ok", fmt.Sprintf("verified %d", len(names)))
	a.say("The copy is complete and intact.")
	return nil
}
