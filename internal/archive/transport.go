package archive

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// The copy off this machine goes to a folder that a sync client mirrors (Google
// Drive for desktop, Dropbox, OneDrive, Syncthing, a NAS), or to rclone, which
// talks to the provider itself. This file is all that differs between them.
//
// Layout of the copy, under the target the user chose:
//
//	README.txt                             plain: what this folder is
//	machines/<machine>/b/<opaque>.age      one bundle, the same bytes as here
//	machines/<machine>/keys/main.age       the main key, locked by the passphrase
//	machines/<machine>/keys/recipients.*   public keys and their seal
//	machines/<machine>/catalog.age         index, folders, forgotten, uploads, stamps

type transport struct {
	kind   string // folder or rclone
	target string
	base   string // this machine's folder in the copy
	rclone string
	hash   string   // md5 or sha1, the checksum the provider keeps
	env    []string // for rclone, besides this program's own
	home   string
}

// trouble is a reason one line long that the user can act on.
type trouble string

func (t trouble) Error() string { return string(t) }

const errNotThere = trouble("not found in the copy")

var rcloneOptions = []string{"--retries", "2", "--low-level-retries", "3", "--contimeout", "15s", "--timeout", "60s"}

// sent is a file on its way: from here, to that path in this machine's folder.
type sent struct{ from, to string }

// why reads rclone's reason. Its exit code does not tell a lost login from a lost
// network (measured: both are 1), so it comes from its message.
func (t *transport) why(stderr string) error {
	has := func(marks ...string) bool {
		return slices.ContainsFunc(marks, func(m string) bool { return strings.Contains(stderr, m) })
	}
	name, _, _ := strings.Cut(t.target, ":")
	switch {
	case has("couldn't fetch token", "invalid_grant", "token expired"):
		return trouble("the login to " + name + " expired: run in your terminal: rclone config reconnect " + name + ":")
	// Google answers "Quota exceeded for quota metric 'Queries'" when too many
	// requests reach it, and rclone's shared app hits it often (measured
	// 2026-11-25). It is not a full disk.
	case has("rateLimitExceeded", "userRateLimitExceeded", "quota metric"):
		return trouble("Google rate limit, not a full disk - retried next time. If it repeats, give rclone its own Google client id - see the relevio archive docs")
	case has("storageQuotaExceeded", "storage quota", "Quota", "quota"):
		return trouble("the cloud storage is full: quota exceeded")
	case has("dial tcp", "no such host", "connection refused", "i/o timeout", "network is unreachable", "TLS handshake timeout"):
		return trouble("no connection to the cloud: offline, or the provider is down")
	case has("InvalidAccessKeyId", "SignatureDoesNotMatch", "AccessDenied", "bad_auth_token", "unauthorized", "401", "403 Forbidden"):
		return trouble("the cloud refused the key: check the key ID, the secret, and that the key may use this bucket")
	case has("directory not found", "object not found", "file not found"):
		return errNotThere
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	return trouble("rclone failed: " + cut(safeMessage(lines[len(lines)-1]), 160))
}

func (t *transport) run(args ...string) ([]byte, error) {
	cmd := exec.Command(t.rclone, append(append([]string{}, rcloneOptions...), args...)...)
	cmd.Env = append(os.Environ(), t.env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var failed *exec.ExitError
	switch {
	case err == nil:
		return out, nil
	case errors.As(err, &failed):
		return nil, t.why(stderr.String())
	}
	return nil, trouble("rclone could not be run: " + cut(safeMessage(err.Error()), 100))
}

// list is run for a listing: a folder that is not there yet is an empty one.
func (t *transport) list(args ...string) ([]byte, error) {
	out, err := t.run(args...)
	if errors.Is(err, errNotThere) {
		return nil, nil
	}
	return out, err
}

// ready says whether a synced folder is there to be used.
func (t *transport) ready() error {
	if t.kind == "folder" && !isDir(t.target) {
		return trouble("the folder " + safeMessage(t.target) + " is gone: is the drive or the sync client mounted")
	}
	return nil
}

// put sends one file. A folder gets it through a temporary name; an object store
// shows an object only once its upload is complete (measured on Drive), and every
// call costs against the provider's rate limit, so there it is one call.
func (t *transport) put(from, to string) error {
	if t.kind == "rclone" {
		_, err := t.run("copyto", from, t.base+"/"+to)
		return err
	}
	return t.putFile(from, t.base+"/"+to)
}

func (t *transport) putFile(from, to string) error {
	if err := t.ready(); err != nil {
		return err
	}
	part := to + ".part"
	err := os.MkdirAll(path.Dir(to), 0o700)
	if err == nil {
		err = copyFile(from, part)
	}
	if err == nil {
		err = rename(part, to)
	}
	if err != nil {
		return trouble("could not write into " + safeMessage(t.target) + ": disk full or no permission")
	}
	return nil
}

// putAll sends many files to one folder of the copy. rclone sends them side by
// side; what was cut half way fails the checksum that follows.
func (t *transport) putAll(files []sent) error {
	if t.kind != "rclone" {
		for _, f := range files {
			if err := t.put(f.from, f.to); err != nil {
				return err
			}
		}
		return nil
	}
	if len(files) == 0 {
		return nil
	}
	// rclone takes a folder with the files under their names in the copy. Those
	// are second names of the same files (hard links, which need no privilege on
	// any system), or copies on a disk that has none.
	stage, err := os.MkdirTemp(t.home, ".push.")
	if err != nil {
		return trouble("could not prepare what to send: " + safeMessage(err.Error()))
	}
	defer temporary(stage)()
	for _, f := range files {
		name := stage + "/" + path.Base(f.to)
		if os.Link(f.from, name) != nil {
			if err := copyFile(f.from, name); err != nil {
				return trouble("could not prepare what to send: " + safeMessage(err.Error()))
			}
		}
	}
	// Everything here has to go: rclone would skip one of the same size and time,
	// and one that was altered in the copy can have both.
	_, err = t.run("copy", "--ignore-times", "--transfers", "8", stage, t.base+"/"+path.Dir(files[0].to))
	return err
}

func (t *transport) get(from, to string) error {
	if t.kind == "rclone" {
		_, err := t.run("copyto", t.base+"/"+from, to)
		if err == nil && !isFile(to) {
			err = errNotThere
		}
		return err
	}
	if err := t.ready(); err != nil {
		return err
	}
	if !isFile(t.base + "/" + from) {
		return errNotThere
	}
	if err := copyFile(t.base+"/"+from, to); err != nil {
		return trouble("could not read from the copy: " + safeMessage(err.Error()))
	}
	return nil
}

// getAll brings files of one folder of the copy into a folder here, each under its
// own name. What did not come is not there: the caller checks every one, and what
// did come before an error is good to use.
func (t *transport) getAll(from string, names []string, to string) error {
	if t.kind != "rclone" {
		for _, name := range names {
			if err := t.get(from+"/"+name, to+"/"+name); err != nil {
				return err
			}
		}
		return nil
	}
	list, done, err := t.fileList(names)
	if err != nil {
		return err
	}
	defer done()
	_, err = t.run("copy", "--files-from", list, "--transfers", "8", t.base+"/"+from, to)
	return err
}

// fileList writes the names rclone has to take, one per line.
func (t *transport) fileList(names []string) (file string, done func(), err error) {
	list, err := os.CreateTemp(t.home, ".files.")
	if err != nil {
		return "", nil, trouble("could not list the files: " + safeMessage(err.Error()))
	}
	done = temporary(list.Name())
	_, err = list.WriteString(strings.Join(names, "\n") + "\n")
	if closed := list.Close(); err == nil {
		err = closed
	}
	if err != nil {
		done()
		return "", nil, trouble("could not list the files: " + safeMessage(err.Error()))
	}
	return list.Name(), done, nil
}

// remove takes a file out of the copy; one that is already gone is fine.
func (t *transport) remove(name string) error {
	if t.kind == "rclone" {
		if _, err := t.run("deletefile", t.base+"/"+name); err != nil && !errors.Is(err, errNotThere) {
			return err
		}
		return nil
	}
	if err := t.ready(); err != nil {
		return err
	}
	if err := remove(t.base + "/" + name); err != nil {
		return trouble("could not delete from the copy: " + safeMessage(err.Error()))
	}
	return nil
}

func (t *transport) newHash() hash.Hash {
	if t.hash == "sha1" {
		return sha1.New()
	}
	return md5.New()
}

// sum is a file's checksum, as the provider would give it.
func (t *transport) sum(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := t.newHash()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// sums is what the copy says it holds, by path. A provider answers from its own
// records, so nothing is downloaded; a folder is read back. quick, for the audit
// of every day, takes a folder's bundles by their size ("size:<bytes>"): reading
// all of them back, or downloading a streamed folder, is not a daily thing.
func (t *transport) sums(quick bool) (map[string]string, error) {
	if t.kind == "rclone" {
		return t.providerSums("hashsum", t.hash, t.base)
	}
	if err := t.ready(); err != nil {
		return nil, err
	}
	all := map[string]string{}
	if !isDir(t.base) {
		return all, nil
	}
	err := filesUnder(t.base, func(p string, info fs.FileInfo) error {
		name := strings.TrimPrefix(p, base.Slash(t.base)+"/")
		if strings.HasSuffix(name, ".part") {
			return nil
		}
		if quick && strings.HasPrefix(name, "b/") {
			all[name] = fmt.Sprintf("size:%d", info.Size())
			return nil
		}
		sum, err := t.sum(p)
		all[name] = sum
		return err
	})
	if err != nil {
		return nil, trouble("the copy cannot be read: " + safeMessage(err.Error()))
	}
	return all, nil
}

// sumsOf is sums for the files that were just sent, and only those.
func (t *transport) sumsOf(files []sent) (map[string]string, error) {
	if t.kind != "rclone" {
		all := map[string]string{}
		for _, f := range files {
			if sum, err := t.sum(t.base + "/" + f.to); err == nil {
				all[f.to] = sum
			}
		}
		return all, nil
	}
	var names []string
	for _, f := range files {
		names = append(names, f.to)
	}
	list, done, err := t.fileList(names)
	if err != nil {
		return nil, err
	}
	defer done()
	return t.providerSums("hashsum", t.hash, "--files-from", list, t.base)
}

func (t *transport) providerSums(args ...string) (map[string]string, error) {
	out, err := t.list(args...)
	if err != nil {
		return nil, err
	}
	all := map[string]string{}
	for line := range strings.Lines(string(out)) {
		if f := base.Words(line); len(f) == 2 && !strings.HasSuffix(f[1], ".part") {
			all[f[1]] = f[0]
		}
	}
	return all, nil
}

// machines are the ones with a folder in the copy.
func (t *transport) machines() ([]string, error) {
	var names []string
	if t.kind == "rclone" {
		out, err := t.list("lsf", "--dirs-only", t.target+"/machines")
		if err != nil {
			return nil, err
		}
		names = base.Words(strings.ReplaceAll(string(out), "/", ""))
	} else {
		if err := t.ready(); err != nil {
			return nil, err
		}
		entries, _ := os.ReadDir(t.target + "/machines")
		for _, e := range entries {
			names = append(names, e.Name())
		}
	}
	var ids []string
	for _, n := range names {
		if isHex(n, 12) {
			ids = append(ids, n)
		}
	}
	return ids, nil
}

// putReadme is the only file of the copy outside this machine's own folder.
func (t *transport) putReadme(from string) error {
	if t.kind == "rclone" {
		_, err := t.run("copyto", from, t.target+"/README.txt")
		return err
	}
	return t.putFile(from, t.target+"/README.txt")
}

// chooseHash picks the checksum the copy is proven by. A folder is read back
// here, so any would do. With rclone it is the one the provider keeps: md5 (Drive,
// S3, R2), or sha1 (B2 keeps no other, measured 2026-11-26).
func (t *transport) chooseHash() error {
	t.hash = "md5"
	if t.kind == "folder" {
		return nil
	}
	out, err := t.run("backend", "features", t.target)
	var features struct{ Hashes []string }
	if err == nil && json.Unmarshal(out, &features) != nil {
		err = trouble("no answer")
	}
	switch {
	case err != nil:
		return base.Failf("could not ask the provider which checksums it keeps: %v", err)
	case slices.Contains(features.Hashes, "md5"):
	case slices.Contains(features.Hashes, "sha1"):
		t.hash = "sha1"
	default:
		return base.Failf("the provider behind %s keeps neither an md5 nor a sha1 of its files, so relevio could not prove the copy is intact without downloading all of it. Use another provider (B2, S3, R2, Google Drive) or a synced folder.", safeMessage(t.target))
	}
	return nil
}

func findRclone() (string, error) {
	file, err := exec.LookPath("rclone")
	if err != nil {
		return "", base.Failf("rclone is not installed: sudo apt install rclone (Linux), brew install rclone (macOS), winget install Rclone.Rclone (Windows), or see https://rclone.org/install/")
	}
	return base.Slash(file), nil
}
