package archive

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

// Which of the two keys a step uses, as recipients.mac names them.
const (
	mainKey     = "main"
	recoveryKey = "recovery"
)

func (a *archive) keyFile(name string) string { return a.home + "/keys/" + name }

// --- what encrypts: the public halves ---

// recipients are the keys everything is encrypted to.
func (a *archive) recipients(file string) ([]age.Recipient, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, base.Failf("the key list cannot be read: %v", err)
	}
	defer f.Close()
	to, err := age.ParseRecipients(f)
	if err != nil {
		return nil, base.Failf("%s is not a list of keys: %v", file, err)
	}
	return to, nil
}

// sealFile writes a file encrypted to those keys, whole or not at all.
func sealFile(file string, to []age.Recipient, write func(io.Writer) error) error {
	return writeWith(file, func(w io.Writer) error {
		sealed, err := age.Encrypt(w, to...)
		if err != nil {
			return err
		}
		if err := write(sealed); err != nil {
			return err
		}
		return sealed.Close()
	})
}

// publicKeys are the lines of a key list that hold a key.
func publicKeys(file string) []string {
	content, _ := os.ReadFile(file)
	var keys []string
	for line := range strings.Lines(string(content)) {
		if line = strings.TrimRight(line, "\r\n"); strings.HasPrefix(line, "age1") {
			keys = append(keys, line)
		}
	}
	return keys
}

func writeRecipients(file, main, recovery string) error {
	return writeFile(file, fmt.Appendf(nil, `# relevio recipients, format %s. Every archive is encrypted to every key below.
# main (passphrase-protected key, %s)
%s
# recovery (its secret half is NOT stored anywhere by relevio)
%s
`, formatNumber, time.Now().UTC().Format("2006-01-02"), main, recovery))
}

const canary = "relevio-canary 1"

// writeCanary leaves a file that tells whether a key opens the archive.
func (a *archive) writeCanary() error {
	to, err := a.recipients(a.keyFile("recipients.txt"))
	if err != nil {
		return err
	}
	return sealFile(a.keyFile("canary.age"), to, func(w io.Writer) error {
		_, err := io.WriteString(w, canary+"\n")
		return err
	})
}

func (a *archive) canaryOpens(key *age.X25519Identity) bool {
	content, err := os.ReadFile(a.keyFile("canary.age"))
	if err != nil {
		return false
	}
	r, err := age.Decrypt(bytes.NewReader(content), key)
	if err != nil {
		return false
	}
	got, err := io.ReadAll(r)
	return err == nil && strings.TrimRight(string(got), "\n") == canary
}

// --- what decrypts: read in the user's terminal, kept in memory only ---

// identity is the key for a step: --recovery picks the one the user types.
// why is a line that says what the key is for.
func (a *archive) identity(use, why string) (*age.X25519Identity, error) {
	if use == recoveryKey {
		return a.recoveryIdentity()
	}
	return a.mainIdentity(why)
}

func (a *archive) mainIdentity(why string) (*age.X25519Identity, error) {
	key, err := a.heldKey(heldMain)
	if key != nil || err != nil && a.onlyInKeychain() {
		return key, err
	}
	if err != nil {
		a.warn("%v\nYour passphrase opens it too.", err)
	}
	return a.passphraseIdentity(why)
}

// passphraseIdentity asks for the passphrase, whatever the keychain has.
func (a *archive) passphraseIdentity(why string) (*age.X25519Identity, error) {
	if err := a.needTerminal(); err != nil {
		return nil, err
	}
	if content, err := os.ReadFile(a.keyFile("main.key")); a.gate && err == nil {
		return parseIdentity(content)
	}
	locked, err := os.ReadFile(a.keyFile("main.age"))
	if err != nil {
		return nil, base.Failf("%s is missing, so the passphrase cannot open anything. Rerun the same command with --recovery and your %s.", a.keyFile("main.age"), nameRec)
	}
	if a.gate {
		return nil, base.Failf("the test keys are not in %s.", a.keyFile("main.key"))
	}
	a.warn("\n%s", why)
	a.warn("%s🔑 age now asks for your %s%s:\n  %s.\n  Not the recovery key.", a.style.bold, namePass, a.style.reset, lookPass)
	a.pasteHint()
	pass, err := a.askSecret("Enter passphrase:")
	if err != nil {
		return nil, base.Failf("the passphrase could not be read: %v", err)
	}
	if key, err := unlock(locked, pass); err == nil {
		return key, nil
	}
	return nil, base.Failf("the passphrase did not open the archive. Try again. If you typed the long AGE-SECRET-KEY-1 code, that is your recovery key: rerun the same command with --recovery. If you lost the passphrase, run: %s keys reset", a.self)
}

// unlock opens main.age with the passphrase.
func unlock(locked []byte, pass string) (*age.X25519Identity, error) {
	by, err := age.NewScryptIdentity(pass)
	if err != nil {
		return nil, err
	}
	r, err := age.Decrypt(bytes.NewReader(locked), by)
	if err != nil {
		return nil, err
	}
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return parseIdentity(content)
}

// parseIdentity takes the key out of the text age-keygen writes.
func parseIdentity(content []byte) (*age.X25519Identity, error) {
	for line := range strings.Lines(string(content)) {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, secretPrefix) {
			key, err := age.ParseX25519Identity(line)
			if err != nil {
				return nil, errors.New("the main key is damaged") // never with the key in it
			}
			return key, nil
		}
	}
	return nil, errors.New("there is no key in it")
}

const secretPrefix = "AGE-SECRET-KEY-1"

// typedKey reads an age key as it is pasted; ok is false when it is not one.
func (a *archive) typedKey() (typed string, key *age.X25519Identity, err error) {
	s, err := a.secret()
	if err != nil {
		return "", nil, err
	}
	typed = strings.ToUpper(trimKey(s))
	key, bad := age.ParseX25519Identity(typed)
	if bad != nil {
		key = nil
	}
	return typed, key, nil
}

func (a *archive) recoveryIdentity() (*age.X25519Identity, error) {
	if err := a.needOwnKeys("the recovery key takes"); err != nil {
		return nil, err
	}
	key, err := a.typedRecoveryKey()
	if err != nil {
		return nil, err
	}
	if !slices.Contains(publicKeys(a.keyFile("recipients.txt")), key.Recipient().String()) {
		return nil, base.Failf("that key is not one of this archive's keys (it is an age key, but from another archive or an old setup).")
	}
	return key, nil
}

// typedRecoveryKey is a recovery key, of this archive or not.
func (a *archive) typedRecoveryKey() (*age.X25519Identity, error) {
	a.warn("\nThis step wants your %s:\n  %s.\n  Not the passphrase.", nameRec, lookRec)
	a.pasteHint()
	fmt.Fprint(a.err, "Recovery key (hidden): ")
	_, key, err := a.typedKey()
	if err != nil {
		return nil, base.Failf("the key could not be read: %v", err)
	}
	if key == nil {
		return nil, base.Failf("that is not a recovery key: a recovery key is one long code that starts with AGE-SECRET-KEY-1. If what you have is words joined by dashes, that is your passphrase: rerun the same command WITHOUT --recovery.")
	}
	return key, nil
}

// --- making them ---

// keyText is a key as age-keygen writes it, which is what main.age has inside.
func keyText(key *age.X25519Identity) []byte {
	return fmt.Appendf(nil, "# created: %s\n# public key: %s\n%s\n", time.Now().Format(time.RFC3339), key.Recipient(), key)
}

// protectMainKey writes <stem>.age, locked by a passphrase the user chooses
// twice; under the test gate, <stem>.key in clear.
func (a *archive) protectMainKey(key *age.X25519Identity, stem string) error {
	if a.gate {
		return writeFile(stem+".key", keyText(key))
	}
	pass, err := a.askSecret("Enter passphrase (leave empty to autogenerate a secure one):")
	if err != nil {
		return err
	}
	if pass == "" {
		pass = inventPassphrase()
		a.warn("age: using autogenerated passphrase %q", pass)
	} else {
		again, err := a.askSecret("Confirm passphrase:")
		if err != nil {
			return err
		}
		if again != pass {
			return errors.New("passphrases didn't match")
		}
	}
	by, err := age.NewScryptRecipient(pass)
	if err != nil {
		return err
	}
	return sealFile(stem+".age", []age.Recipient{by}, func(w io.Writer) error {
		_, err := w.Write(keyText(key))
		return err
	})
}

// inventPassphrase is ten of the 2048 words of BIP39, as age does it: 110 bits.
func inventPassphrase() string {
	words := base.Words(text("words.txt"))
	pick := make([]byte, 20)
	rand.Read(pick) // it never fails: Go stops the program instead
	var out []string
	for i := 0; i < len(pick); i += 2 {
		out = append(out, words[(int(pick[i])<<8|int(pick[i+1]))%len(words)])
	}
	return strings.Join(out, "-")
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// newRecoveryKey makes a recovery key, shows it once and has the user paste it
// back. It is never stored. It is nil when what was pasted never matched.
func (a *archive) newRecoveryKey(show, confirm string) (*age.X25519Identity, error) {
	key, err := age.GenerateX25519Identity()
	if file := os.Getenv("RELEVIO_TEST_RECOVERY_IDENTITY"); a.gate && file != "" {
		var content []byte
		if content, err = os.ReadFile(file); err == nil {
			key, err = parseIdentity(content)
		}
	}
	if err != nil {
		return nil, err
	}
	if ok, err := a.confirmRecoveryKey(key, show, confirm); !ok || err != nil {
		return nil, err
	}
	return key, nil
}

// confirmRecoveryKey shows the key once and has the user paste it back.
func (a *archive) confirmRecoveryKey(key *age.X25519Identity, show, confirm string) (bool, error) {
	s := a.style
	a.step(show, "your "+nameRec)
	a.say("You do not make this one: relevio just CREATED it for you, and this is the\nonly time it is shown. It is the line in the box:")
	a.keyBox(key.String())
	a.say(`Copy that whole line now (select it, then %sCtrl+Shift+C%s on Linux, %sCmd+C%s on
macOS) and save it in your password manager or on paper, as
"relevio archive recovery key". It is NOT the passphrase.`, s.bold, s.reset, s.bold, s.reset)
	a.step(confirm, "paste that same AGE-SECRET-KEY-1 line back, to prove you saved it")
	a.pasteHint()
	for try := 1; ; try++ {
		a.print("Recovery key (hidden): ")
		typed, got, err := a.typedKey()
		if err != nil {
			return false, err
		}
		if got != nil && got.String() == key.String() {
			return true, nil
		}
		// Say what was pasted instead, so the next try is the right one.
		switch {
		case typed == "":
			a.say("Nothing was pasted (only Enter).")
		case strings.HasPrefix(typed, secretPrefix):
			a.say("That is an age key, but not the one shown above (a key from another setup, or cut short?).")
		case strings.Contains(typed, "-"):
			a.say("That looks like words joined by dashes: your PASSPHRASE, not the recovery key. Copy the AGE-SECRET-KEY-1 line shown above.")
		default:
			a.say("That is not a recovery key: it must be the single line starting AGE-SECRET-KEY-1 shown above.")
		}
		if try == 3 {
			return false, nil
		}
		a.say("Try again (%d of 3).", try)
	}
}

// --- the seal of the key list ---

// recipients.txt is public and travels to the copy, where anyone who can write
// could add a key of their own: every later bundle would then be readable by
// them. recipients.mac binds the list to each secret key, one line per key:
// sha256(sha256(secret) newline sha256(recipients.txt)). The input has a fixed
// length, so it cannot be extended. Writing or checking a line needs that secret,
// so it happens only where the user types a key.
func (a *archive) seal(key *age.X25519Identity) (string, error) {
	list, err := os.ReadFile(a.keyFile("recipients.txt"))
	if err != nil {
		return "", err
	}
	return sha256Hex([]byte(sha256Hex([]byte(key.String()+"\n")) + "\n" + sha256Hex(list))), nil
}

func (a *archive) writeSeal(which string, key *age.X25519Identity) error {
	seal, err := a.seal(key)
	if err != nil {
		return err
	}
	old, _ := os.ReadFile(a.keyFile("recipients.mac"))
	var b strings.Builder
	for line := range strings.Lines(string(old)) {
		if !strings.HasPrefix(line, which+" ") {
			b.WriteString(line)
		}
	}
	b.WriteString(which + " " + seal + "\n")
	return writeFile(a.keyFile("recipients.mac"), []byte(b.String()))
}

type sealState int

const (
	sealGood sealState = iota
	sealBroken
	sealMissing
)

func (a *archive) checkSeal(which string, key *age.X25519Identity) (sealState, error) {
	have := lineValue(a.keyFile("recipients.mac"), which+" ")
	if have == "" {
		return sealMissing, nil
	}
	want, err := a.seal(key)
	if err != nil || have != want {
		return sealBroken, err
	}
	return sealGood, nil
}

// installKeyList makes recipients.txt.new the key list, sealed with both keys.
func (a *archive) installKeyList(main, recovery *age.X25519Identity) error {
	if err := rename(a.keyFile("recipients.txt.new"), a.keyFile("recipients.txt")); err != nil {
		return err
	}
	if err := remove(a.keyFile("recipients.mac")); err != nil {
		return err
	}
	if err := a.writeSeal(mainKey, main); err != nil {
		return err
	}
	if err := a.writeSeal(recoveryKey, recovery); err != nil {
		return err
	}
	return a.writeCanary()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
