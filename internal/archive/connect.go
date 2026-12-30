package archive

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

var (
	bucketName   = pattern(`^[a-z0-9][a-z0-9.-]{1,62}$`)
	endpointURL  = pattern(`^https://[A-Za-z0-9.-]+(:[0-9]+)?/?$`)
	providerWord = pattern(`^[A-Za-z]+$`)
	cloudKeyID   = pattern(`^[A-Za-z0-9]{8,128}$`)
	cloudSecret  = pattern(`^[A-Za-z0-9/+=_-]{8,256}$`)
)

// connect joins a cloud account in one step. What the assistant cannot do for the
// user is type the cloud key; the provider, the bucket and the endpoint come as
// arguments. It writes rclone's remote itself, never on a command line, where
// other programs could see the key; proves that it works, and sends everything.
//
//	remote connect b2 <bucket>                       Backblaze B2
//	remote connect s3 <bucket> <endpoint> [provider] R2, AWS, Wasabi, MinIO...
//	remote connect gdrive [folder]                   Google Drive (browser login)
func (a *archive) connect(args []string) error {
	args = append(slices.Clone(args), "", "", "", "")
	kind, bucket, endpoint, provider := args[0], args[1], args[2], args[3]
	if provider == "" {
		provider = "Other"
	}
	if err := a.needTerminal(); err != nil {
		return err
	}
	if err := a.needOwnKeys("a copy off this machine takes"); err != nil {
		return err
	}
	rclone, err := findRclone()
	if err != nil {
		return err
	}
	out, _ := exec.Command(rclone, "config", "file").Output()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	conf := strings.TrimSpace(lines[len(lines)-1])
	if conf == "" {
		return base.Failf("rclone does not say where its config lives.")
	}
	if err := os.MkdirAll(filepath.Dir(conf), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(conf, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return base.Failf("rclone's config cannot be written: %v", err)
	}
	defer f.Close()
	if err := os.Chmod(conf, 0o600); err != nil {
		return err
	}
	name := "relevio-" + kind
	known, err := os.ReadFile(conf)
	if err != nil {
		return err
	}
	if kind != "gdrive" && strings.Contains(string(known), "RCLONE_ENCRYPT_V") {
		return base.Failf("rclone's config (%s) is locked with a password, and adding a key to it from here would break it. Add the remote yourself with rclone config, then run: %s remote set rclone <remote:path>", base.Slash(conf), a.self)
	}
	has := slices.Contains(strings.Split(strings.ReplaceAll(string(known), "\r", ""), "\n"), "["+name+"]")
	t := &transport{kind: "rclone", rclone: rclone, home: a.home}
	switch kind {
	case "b2", "s3":
		if !bucketName().MatchString(bucket) {
			return base.Failf("'%s' is not a bucket name (lower case letters, digits, dots and dashes).", base.Safe(bucket))
		}
		if kind == "s3" && !endpointURL().MatchString(endpoint) {
			return base.Failf("the endpoint must be an https:// address, for example https://<account id>.r2.cloudflarestorage.com")
		}
		if kind == "s3" && !providerWord().MatchString(provider) {
			return base.Failf("the provider is one word, for example Cloudflare, AWS, Wasabi or Minio.")
		}
		t.target = name + ":" + bucket + "/relevio"
		if has {
			return base.Failf("an rclone remote called %s already exists. Remove it first (rclone config delete %s) or use remote set rclone %s.", name, name, t.target)
		}
		section, err := a.askCloudKey(name, kind, bucket, endpoint, provider, conf)
		if err != nil {
			return err
		}
		// Proven in a private config first: a key that does not work never
		// reaches rclone's own.
		probe := a.home + "/.connect.conf"
		a.onExit(func() { _ = os.Remove(probe) })
		if err := writeFile(probe, []byte(section)); err != nil {
			return err
		}
		a.step("Checking", "that the key opens the bucket")
		// A listing really asks the provider; a mkdir on S3 may not.
		t.env = []string{"RCLONE_CONFIG=" + probe}
		if _, err := t.list("lsf", "--max-depth", "1", t.target); err != nil {
			return base.Failf("%v. Nothing was kept; check the key and the bucket and run it again.", err)
		}
		t.env = nil
		if _, err := fmt.Fprint(f, "\n"+section); err != nil {
			return base.Failf("rclone's config cannot be written: %v", err)
		}
		_ = os.Remove(probe)
	case "gdrive":
		if bucket == "" {
			bucket = "relevio"
		}
		t.target = name + ":" + bucket
		if !has {
			a.title("☁  connecting Google Drive")
			a.say("Your browser opens: choose your Google account and allow rclone. It sees only the files it creates.")
			if exec.Command(rclone, "config", "create", name, "drive", "scope=drive.file").Run() != nil {
				return base.Failf("the Google login did not finish. Nothing was saved; run it again.")
			}
		}
		if _, err := t.run("mkdir", t.target); err != nil {
			return err
		}
	default:
		return base.Failf("remote connect needs: b2 <bucket>, s3 <bucket> <endpoint> [provider], or gdrive [folder].")
	}
	a.good("The cloud answers with this key.")
	if err := a.setCopy("rclone", t.target, true); err != nil {
		return err
	}
	if err := a.lockOr(busy); err != nil {
		return err
	}
	if err := a.pushNow(0); err != nil {
		a.warn("ERROR: %v", err)
		a.caution("Connected and kept; the first send did not finish. It is retried after every session, or now with push.")
	}
	return nil
}

// askCloudKey returns the section of rclone's config with the key the user types.
func (a *archive) askCloudKey(name, kind, bucket, endpoint, provider, conf string) (string, error) {
	idLabel, secretLabel := "the access key ID", "the secret access key"
	if kind == "b2" {
		idLabel, secretLabel = "the key ID (keyID, a short code)", "the application key (applicationKey, shown once when you created it)"
	}
	a.title("☁  connecting the copy off this machine (" + kind + ", bucket " + bucket + ")")
	a.say(`Use a key that can reach ONLY this bucket: if it ever leaks, nothing else
of yours is exposed. The key goes into rclone's own config (%s),
readable only by you; it is never shown, logged or sent to the assistant.`, base.Slash(conf))
	a.step("1 of 2", idLabel)
	a.print("Key ID: ")
	id := a.line()
	a.step("2 of 2", secretLabel)
	a.pasteHint()
	a.print("Secret (hidden): ")
	secret, err := a.secret()
	if err != nil {
		return "", base.Failf("the key could not be read: %v", err)
	}
	secret = trimKey(secret)
	if !cloudKeyID().MatchString(id) || !cloudSecret().MatchString(secret) {
		return "", base.Failf("that does not look like a key ID and a key (letters and digits, no spaces). Nothing was saved; run it again.")
	}
	if kind == "b2" {
		return fmt.Sprintf("[%s]\ntype = b2\naccount = %s\nkey = %s\nhard_delete = false\n", name, id, secret), nil
	}
	return fmt.Sprintf("[%s]\ntype = s3\nprovider = %s\naccess_key_id = %s\nsecret_access_key = %s\nendpoint = %s\nno_check_bucket = true\n",
		name, provider, id, secret, endpoint), nil
}
