package archive

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

// cmdRestore puts a session back where claude --resume finds it, only once every
// file is proven to be what was archived.
func (a *archive) cmdRestore(args []string) error {
	id, use, older, replace, only := "", mainKey, "", false, ""
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--recovery":
			use = recoveryKey
		case arg == "--replace":
			replace = true
		case (arg == "--generation" || arg == "--folder") && i+1 < len(args):
			i++
			if arg == "--folder" {
				only = args[i]
			} else {
				older = args[i]
			}
		case strings.HasPrefix(arg, "-"):
			return base.Failf("unknown restore option '%s'", base.Safe(arg))
		case id != "":
			return base.Failf("give one session id")
		default:
			id = arg
		}
	}
	if err := a.checkHome(); err != nil {
		return err
	}
	if use != mainKey || a.config(heldMain) == "" { // the keychain asks for nothing
		if err := a.needTerminal(); err != nil {
			return err
		}
	}
	if !sessionID().MatchString(id) {
		return base.Failf("'%s' is not a session id (a UUID such as 14a94261-6409-412a-9ef9-dafb55e2cdbd).", base.Safe(id))
	}
	if err := a.needSetUp(); err != nil {
		return err
	}
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return base.Failf("nothing is archived yet.")
	}
	r, err := a.pick(rows, id, only, older)
	if err != nil {
		return err
	}
	folder, name := r[colFolder], r[colBundle]
	if !namesFit(id, folder, name) || !isNumber(r[colBytes]) {
		return base.Failf("the index entry for %s names an unexpected folder or file. Nothing was restored.", id)
	}
	dest := a.projects + "/" + folder
	file := dest + "/" + id + ".jsonl"
	// Two copies of an id make claude --resume say it does not exist.
	for _, other := range a.folders() {
		if there := a.projects + "/" + other + "/" + id + ".jsonl"; other != folder && exists(there) {
			return base.Failf("session %s already exists in another folder (%s); a second copy would make claude --resume fail. Nothing was restored.", id, base.Safe(there))
		}
	}
	if info, err := os.Stat(file); err == nil {
		if n := number(r[colBytes]); info.Size() >= n && prefixHash(file, n) == r[colSha] {
			a.say("Session %s is already in place and intact (the archived copy is a prefix of it); nothing to restore.", id)
			a.printResume(r[colCwd], id)
			return nil
		}
		if !replace {
			return base.Failf("a different copy of session %s is in %s. Nothing was restored. To put the archived copy back anyway, rerun with --replace: the current copy is moved aside, never deleted.", id, base.Printable(dest))
		}
		if time.Since(info.ModTime()) < 10*time.Minute {
			return base.Failf("the current copy of session %s was written less than 10 minutes ago: that conversation may be open right now. Close it, wait, and rerun.", id)
		}
	}
	if err := privateDir(dest); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(dest, ".relevio-restore.")
	if err != nil {
		return err
	}
	a.onExit(func() { _ = os.RemoveAll(stage) })
	stage = base.Slash(stage)
	// A sweep running now could rename this bundle into a generation.
	if err := a.lockOr(busy + " Nothing was restored."); err != nil {
		return err
	}
	key, err := a.identity(use, "Restoring conversation "+id+". To open it, use either key; this one is the everyday one (for the other, rerun with --recovery).")
	if err != nil {
		return err
	}
	cwd, err := unpack(a.home+"/archive/"+folder+"/"+name, stage, r, key)
	if err != nil {
		return err
	}
	return a.putBack(stage, dest, r, cwd)
}

// pick is the one line of the index a restore or a proof is about.
func (a *archive) pick(rows []row, id, folder, older string) (row, error) {
	var found []row
	for _, r := range rows {
		if r[colID] == id && (older != "" && r[colBundle] == older || older == "" && r.current()) &&
			(folder == "" || r[colFolder] == folder) {
			found = append(found, r)
		}
	}
	switch {
	case len(found) == 1:
		return found[0], nil
	case len(found) > 1:
		a.warn("Session %s is archived from %d project folders; pick one with --folder:", id, len(found))
		for _, r := range found {
			a.warn("  --folder %s   (%s)", base.Printable(r[colFolder]), base.Printable(base.Slash(r[colCwd])))
		}
		return row{}, exit(1)
	case older != "":
		return row{}, base.Failf("no generation '%s' of session %s in the index (list shows them).", base.Safe(older), id)
	}
	a.warn("Session %s is not archived.", id)
	for _, r := range rows {
		if strings.HasPrefix(r[colID], id[:8]) {
			a.warn("  near match: %s (%s, %s)", base.Printable(r[colID]), base.Printable(r[colState]), base.Printable(base.Slash(r[colCwd])))
		}
	}
	return row{}, exit(1)
}

// unpack puts a bundle's files in a folder and returns the session's own folder.
// The bundle is read twice: what it may not hold is refused before anything of it
// is written.
func unpack(file, to string, r row, key age.Identity) (cwd string, err error) {
	id, name := r[colID], r[colBundle]
	refuse := func(format string, v ...any) error {
		return base.Failf(name+" "+format+" Nothing was restored.", v...)
	}
	explain := func(err error) error {
		var ours base.Fatal
		switch {
		case err == nil, errors.As(err, &ours):
			return err
		case errors.Is(err, errKey):
			return base.Failf("that key could not open %s. Nothing was restored.", name)
		case errors.Is(err, errDamaged):
			return refuse("is damaged.")
		}
		return refuse("could not be unpacked (%v).", err)
	}
	var manifest []byte
	err = eachEntry(file, key, func(h *tar.Header, in io.Reader) error {
		switch {
		case !sessionEntry(h.Name, id):
			return refuse("holds an unexpected entry (%s).", base.Safe(h.Name))
		case escapes(h.Name):
			return refuse("holds a path with '..'.")
		case entryKind(h) == '?':
			return refuse("holds a link or a device file.")
		case h.Name == "MANIFEST" && h.Size < 64<<20:
			var err error
			manifest, err = io.ReadAll(in)
			return err
		}
		return nil
	})
	if err != nil {
		return "", explain(err)
	}
	if firstLine(manifest) != manifestHeader {
		return "", base.Failf("%s was made by a newer relevio (or is damaged): its manifest is not format %s. Update relevio.", name, formatNumber)
	}
	err = eachEntry(file, key, func(h *tar.Header, in io.Reader) error {
		target := to + "/" + h.Name
		if entryKind(h) == 'd' {
			return os.MkdirAll(target, 0o700)
		}
		if err := os.MkdirAll(path.Dir(target), 0o700); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		_, err = io.Copy(f, in)
		if closed := f.Close(); err == nil {
			err = closed
		}
		if err == nil {
			err = os.Chtimes(target, h.ModTime, h.ModTime)
		}
		return err
	})
	if err != nil {
		return "", explain(err)
	}
	for line := range bytes.Lines(manifest) {
		f := strings.SplitN(strings.TrimRight(string(line), "\n"), " ", 4)
		if f[0] != "file" {
			continue
		}
		if len(f) != 4 || escapes(f[3]) {
			return "", refuse("has a damaged manifest.")
		}
		n, sum, err := hashFile(to+"/"+f[3], nil)
		if err != nil || sum != f[1] || strconv.FormatInt(n, 10) != f[2] {
			return "", refuse("failed its integrity check (%s).", base.Safe(f[3]))
		}
	}
	if sum := fileHash(to + "/" + id + ".jsonl"); sum == "" || sum != r[colSha] {
		return "", refuse("does not match its index entry.")
	}
	return valueIn(manifest, "cwd "), nil
}

// putBack moves the unpacked session into its project folder. What was there is
// moved aside, never deleted.
func (a *archive) putBack(stage, dest string, r row, cwd string) error {
	id, at := r[colID], utcStamp()
	file, side := dest+"/"+id+".jsonl", dest+"/"+id
	aside := func(what string) error { return rename(what, what+".relevio-replaced-"+at) }
	if exists(file) {
		if err := aside(file); err != nil {
			return err
		}
		if exists(side) {
			if err := aside(side); err != nil {
				return err
			}
		}
		a.say("The copy that was there is kept as %s.jsonl.relevio-replaced-%s.", id, at)
	} else if exists(side) {
		// Claude Code can delete a transcript and leave its side folder.
		if err := aside(side); err != nil {
			return err
		}
		a.say("A leftover %s/ folder (no transcript) is kept as %s.relevio-replaced-%s.", id, id, at)
	}
	if exists(file) || exists(side) {
		return base.Failf("something appeared at %s while restoring. Nothing was restored.", side)
	}
	// Claude Code deletes conversations by their age: this one is of today.
	now := time.Now()
	if err := os.Chtimes(stage+"/"+id+".jsonl", now, now); err != nil {
		return err
	}
	if isDir(stage + "/" + id) {
		if err := rename(stage+"/"+id, side); err != nil {
			return err
		}
	}
	if err := rename(stage+"/"+id+".jsonl", file); err != nil {
		return err
	}
	a.say("Restored session %s into %s.", id, base.Printable(dest))
	if r[colState] == "deleted-in-claude" {
		a.say("Note: you had deleted this session in Claude earlier.")
	}
	a.printResume(cwd, id)
	return nil
}

func (a *archive) printResume(cwd, id string) {
	cwd = base.Slash(cwd)
	switch {
	// The folder comes from the bundle, and one brought from a copy may be somebody
	// else's work. On Windows even asking whether //server/folder exists sends the
	// user's credentials to that server.
	case cwd == "" || cwd == base.None || base.OnWindows && strings.HasPrefix(cwd, "//") || !filepath.IsAbs(cwd) || !isDir(cwd):
		if cwd == "" {
			cwd = "unknown"
		}
		a.say("\nIts project folder (%s) no longer exists. Reopen it with:\n\n  claude --resume %s", base.Safe(cwd), id)
	case base.OnWindows: // PowerShell 5 has no &&
		a.say("\nReopen it with:\n\n  cd %s; claude --resume %s", quotePowerShell(cwd), id)
	default:
		a.say("\nReopen it with:\n\n  cd '%s' && claude --resume %s", strings.ReplaceAll(cwd, "'", `'\''`), id)
	}
	a.say("\nReopening sends the whole conversation to the model again, so the first message costs a full context load.")
}
