package archive

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/compota334/relevio/internal/base"
)

// A timestamp proves that one archived conversation, byte for byte, existed no
// later than a Bitcoin block, without trusting relevio, the user or this
// computer's clock. It does NOT prove who wrote it, or that it is true.
//
// What is stamped is a small "leaf" text with sha256(salt + newline +
// transcript). The salt is random and each generation has its own, so what the
// public calendars see reveals nothing, and nobody can confirm a guessed
// conversation against it. Only the hash of the leaf leaves the machine.
//
// Leaves go out in batches: when the oldest has waited a day, when 10 000 wait,
// or on `stamp now`. Bitcoin confirms a batch some hours later, and the next run
// completes its proofs.

const maxBatch = 10000

// stampRow is one line of stamps.tsv. It belongs to one archived CONTENT (folder,
// session and transcript hash), not to a file name: a session that is rewritten
// takes the name <id>.tgz.age over from its previous bundle.
type stampRow [10]string

// state is pending (waits for a batch), stamped (waits for Bitcoin), complete (in
// a block) or needs-key (its transcript is no longer here: stamp backfill).
const (
	stState = iota
	stID
	stFolder
	stBundle // where that content is now
	stSalt
	stLeaf
	stQueued
	stSent
	stHeight
	stSha
)

func (s stampRow) key() string { return s[stFolder] + "/" + s[stID] + "/" + s[stSha] }

func (a *archive) stampDir() string            { return a.home + "/stamps" }
func (a *archive) stampsFile() string          { return a.home + "/stamps.tsv" }
func (a *archive) leafFile(leaf string) string { return a.stampDir() + "/" + leaf + ".leaf" }
func (a *archive) stamping() bool              { return a.config("stamping") == "on" }

func (a *archive) loadStamps() error {
	a.stamps, a.dirty = map[string]stampRow{}, false
	content, err := os.ReadFile(a.stampsFile())
	if errors.Is(err, os.ErrNotExist) || err == nil && len(content) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	if firstLine(content) != stampHeader {
		return base.Failf("%s is not a relevio stamp record.", a.stampsFile())
	}
	if n := badLine("stamps", content); n != 0 {
		return base.Failf("%s line %d is malformed.", a.stampsFile(), n)
	}
	for line := range strings.Lines(strings.TrimPrefix(string(content), stampHeader+"\n")) {
		s := stampRow(strings.Split(strings.TrimSuffix(line, "\n"), "\t"))
		a.stamps[s.key()] = s
	}
	return nil
}

func (a *archive) setStamp(s stampRow) { a.stamps[s.key()], a.dirty = s, true }

func (a *archive) saveStamps() error {
	if !a.dirty {
		return nil
	}
	var lines []string
	for _, s := range a.sortedStamps() {
		lines = append(lines, strings.Join(s[:], "\t")+"\n")
	}
	a.dirty = false
	return writeFile(a.stampsFile(), []byte(stampHeader+"\n"+strings.Join(lines, "")))
}

// sortedStamps go by folder and bundle, so that the same stamps are the same file.
func (a *archive) sortedStamps() []stampRow {
	var all []stampRow
	for _, s := range a.stamps {
		all = append(all, s)
	}
	slices.SortFunc(all, func(x, y stampRow) int {
		return strings.Compare(x[stFolder]+"\t"+x[stBundle]+"\t"+x[stSha], y[stFolder]+"\t"+y[stBundle]+"\t"+y[stSha])
	})
	return all
}

// salted is the hash a verifier gets with:
// (printf '%s\n' "<salt>"; cat conversation.jsonl) | sha256sum
func salted(salt string, transcript io.Reader) (string, error) {
	h := sha256.New()
	io.WriteString(h, salt+"\n")
	_, err := io.Copy(h, transcript)
	return hex.EncodeToString(h.Sum(nil)), err
}

// writeLeaf keeps the text that is stamped, and returns its name: its own hash.
func (a *archive) writeLeaf(saltedHash string) (string, error) {
	leaf := "relevio timestamp leaf 1\nsalted-sha256 " + saltedHash + "\n"
	name := sha256Hex([]byte(leaf))
	if err := privateDir(a.stampDir()); err != nil {
		return "", err
	}
	return name, writeFile(a.leafFile(name), []byte(leaf))
}

// queueStamps gives a leaf to every archived content that has none. The
// transcript is read from Claude Code's folder while it still begins with what
// was archived; otherwise it waits for a key.
func (a *archive) queueStamps() error {
	if err := a.loadStamps(); err != nil {
		return err
	}
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	for _, r := range rows {
		if s, known := a.stamps[r.key()+"/"+r[colSha]]; known {
			if s[stBundle] != r[colBundle] { // the same content is an older generation now
				s[stBundle] = r[colBundle]
				a.setStamp(s)
			}
			continue
		}
		s := stampRow{"needs-key", r[colID], r[colFolder], r[colBundle], base.None, base.None,
			strconv.FormatInt(time.Now().Unix(), 10), base.None, base.None, r[colSha]}
		file, n := a.projects+"/"+r[colFolder]+"/"+r[colID]+".jsonl", number(r[colBytes])
		if r.current() && prefixHash(file, n) == r[colSha] {
			f, err := os.Open(file)
			if err != nil {
				return err
			}
			err = a.giveLeaf(&s, io.LimitReader(f, n))
			f.Close()
			if err != nil {
				return err
			}
		}
		a.setStamp(s)
	}
	return a.saveStamps()
}

// dropUnsentStamps leaves out of the next batch a session that was forgotten. What
// the calendars already have is a hash that says nothing without its salt.
func (a *archive) dropUnsentStamps(id string) error {
	if err := a.loadStamps(); err != nil {
		return err
	}
	for key, s := range a.stamps {
		if s[stID] != id || s[stState] != "pending" && s[stState] != "needs-key" {
			continue
		}
		if s[stLeaf] != base.None {
			if err := remove(a.leafFile(s[stLeaf])); err != nil {
				return err
			}
		}
		delete(a.stamps, key)
		a.dirty = true
	}
	return a.saveStamps()
}

func (a *archive) giveLeaf(s *stampRow, transcript io.Reader) error {
	salt := randomHex(32)
	sum, err := salted(salt, transcript)
	if err != nil {
		return err
	}
	leaf, err := a.writeLeaf(sum)
	if err != nil {
		return err
	}
	s[stState], s[stSalt], s[stLeaf], s[stQueued] = "pending", salt, leaf, strconv.FormatInt(time.Now().Unix(), 10)
	return nil
}

// due says whether enough time went by since the last try, and notes this one.
func (a *archive) due(key string, force bool) (bool, error) {
	last := time.Unix(number(a.config(key)), 0)
	if !force && time.Since(last) < a.knobs.stampRetry {
		return false, nil
	}
	return true, a.configSet(key, strconv.FormatInt(time.Now().Unix(), 10))
}

// sendStamps sends every leaf that waits, in one batch. Without force it waits
// for a batch worth sending.
func (a *archive) sendStamps(force bool) error {
	var waiting []stampRow
	oldest := time.Now()
	for _, s := range a.sortedStamps() {
		if s[stState] == "pending" {
			waiting = append(waiting, s)
			if at := time.Unix(number(s[stQueued]), 0); at.Before(oldest) {
				oldest = at
			}
		}
	}
	if len(waiting) == 0 || !force && time.Since(oldest) < a.knobs.stampMaxWait && len(waiting) < maxBatch {
		return nil
	}
	if ok, err := a.due("stamp_last_try", force); !ok || err != nil {
		return err
	}
	now := strconv.FormatInt(time.Now().Unix(), 10)
	done := func(s stampRow) { s[stState], s[stSent] = "stamped", now; a.setStamp(s) }
	var batch []stampRow
	var digests [][]byte
	for _, s := range waiting {
		digest, err := hex.DecodeString(s[stLeaf])
		if err != nil || fileHash(a.leafFile(s[stLeaf])) != s[stLeaf] {
			return base.Failf("the leaf %s in %s is damaged or missing.", base.Safe(s[stLeaf]), a.stampDir())
		}
		// Sent by a run that was cut before it could write it down.
		if proof, err := a.readProof(s[stLeaf]); err == nil && bytes.Equal(proof.msg, digest) {
			done(s)
			continue
		}
		batch, digests = append(batch, s), append(digests, digest)
	}
	if len(batch) == 0 {
		return nil
	}
	proofs, err := stampAll(digests, a.knobs.calendars)
	if err != nil {
		return trouble(fmt.Sprintf("no timestamp calendar answered (%s); the %d leaf(s) stay queued", cut(safeMessage(err.Error()), 70), len(batch)))
	}
	for i, s := range batch {
		if err := a.writeProof(s[stLeaf], proofs[i]); err != nil {
			return err
		}
		done(s)
	}
	a.log("stamps: %d leaf(s) sent to the calendars", len(batch))
	return nil
}

func (a *archive) readProof(leaf string) (*proofNode, error) {
	content, err := os.ReadFile(a.leafFile(leaf) + ".ots")
	if err != nil {
		return nil, err
	}
	return parseProof(content)
}

func (a *archive) writeProof(leaf string, proof *proofNode) error {
	content, err := proofFile(proof)
	if err != nil {
		return err
	}
	return writeFile(a.leafFile(leaf)+".ots", content)
}

// completeStamps asks for the Bitcoin part of what was sent an hour ago or more.
func (a *archive) completeStamps(force bool) error {
	var waiting []stampRow
	for _, s := range a.sortedStamps() {
		if s[stState] == "stamped" && (force || time.Since(time.Unix(number(s[stSent]), 0)) >= a.knobs.upgradeAfter) {
			waiting = append(waiting, s)
		}
	}
	if len(waiting) == 0 {
		return nil
	}
	if ok, err := a.due("stamp_last_upgrade", force); !ok || err != nil {
		return err
	}
	u := &upgrader{answers: map[string]*proofNode{}, down: map[string]bool{}}
	if a.gate {
		u.extra = a.knobs.calendars
	}
	confirmed, damaged := 0, 0
	for _, s := range waiting {
		proof, err := a.readProof(s[stLeaf])
		changed := false
		if err == nil {
			changed, err = u.upgrade(proof)
		}
		if err != nil {
			damaged++
			a.log("stamps: the proof of %s: %v", s[stID], err)
			continue
		}
		if changed {
			if err := a.writeProof(s[stLeaf], proof); err != nil {
				return err
			}
		}
		if height, _, done := proof.bitcoin(); done {
			s[stState], s[stHeight] = "complete", strconv.FormatUint(height, 10)
			a.setStamp(s)
			confirmed++
		}
	}
	for _, t := range u.troubles {
		a.log("stamps: %s", t)
	}
	if confirmed > 0 {
		a.log("stamps: %d proof(s) confirmed in Bitcoin", confirmed)
	}
	if damaged > 0 {
		return trouble(fmt.Sprintf("%d proof(s) cannot be read or completed; the log says which", damaged))
	}
	return nil
}

// runStamps is one turn of the whole thing. What was done is saved even when a
// step fails.
func (a *archive) runStamps(force bool) error {
	err := a.queueStamps()
	if err == nil {
		err = a.sendStamps(force)
	}
	if err == nil {
		err = a.completeStamps(force)
	}
	if err = errors.Join(err, a.saveStamps()); err != nil {
		a.stepStatus("stamps", "fail", err.Error())
		a.log("stamps: %v", err)
		return err
	}
	a.stepStatus("stamps", "ok", "")
	return nil
}

// stampAfterRun never fails the archiving run: the stamps have their own status.
func (a *archive) stampAfterRun() {
	if a.stamping() {
		_ = a.runStamps(false)
	}
}

// --- commands ---

func (a *archive) cmdStamp(args []string) error {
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
	if sub != "status" {
		if err := a.needWhole(); err != nil {
			return err
		}
	}
	switch sub {
	case "status":
		return a.showStamps()
	case "off":
		if err := a.configUnset("stamping"); err != nil {
			return err
		}
		a.say("Timestamping is off. Proofs already made stay valid and stay in %s.", a.stampDir())
		return nil
	case "setup":
		// The lock first: with a run holding it, nothing is turned on.
		if err := a.lockOr(busy); err != nil {
			return err
		}
		if err := a.configSet("stamping", "on"); err != nil {
			return err
		}
		if err := a.queueStamps(); err != nil {
			return err
		}
		a.say("Timestamping is on. Bitcoin confirms each batch a few hours after it is sent.")
		if err := a.showStamps(); err != nil {
			return err
		}
		a.say("Queued ones go out within a day by themselves, or now with: %s stamp now", a.self)
		return nil
	case "now", "backfill":
		if sub == "backfill" {
			if err := a.needTerminalFor(mainKey); err != nil {
				return err
			}
		}
		if !a.stamping() {
			return base.Failf("timestamping is off: run stamp setup first.")
		}
		if err := a.lockOr(busy); err != nil {
			return err
		}
		if sub == "backfill" {
			return a.stampBackfill(slices.Contains(args, "--recovery"))
		}
		if err := a.runStamps(true); err != nil {
			return base.Failf("%v. Nothing is lost: they are sent next time.", err)
		}
		return a.showStamps()
	}
	return base.Failf("stamp needs: setup | status | now | backfill | off")
}

func (a *archive) showStamps() error {
	if !a.stamping() {
		a.say("stamps: off. Turn on with: stamp setup")
		return nil
	}
	if err := a.loadStamps(); err != nil {
		return err
	}
	n := map[string]int{}
	for _, s := range a.stamps {
		n[s[stState]]++
	}
	a.say("stamps: %d proven in Bitcoin, %d waiting for Bitcoin, %d queued for the next batch", n["complete"], n["stamped"], n["pending"])
	if n["needs-key"] > 0 {
		a.say("  %d need a key: their transcript is gone from this machine. Run in your terminal: %s stamp backfill", n["needs-key"], a.self)
	}
	if a.stepField("stamps", "state") == "fail" {
		a.say("  last try FAILED: %s", safeMessage(a.stepField("stamps", "message")))
	}
	return nil
}

// stampBackfill gives a leaf to what is no longer on this machine, by opening its
// bundle. The conversation goes through memory only.
func (a *archive) stampBackfill(recovery bool) error {
	if err := a.queueStamps(); err != nil {
		return err
	}
	var waiting []stampRow
	for _, s := range a.sortedStamps() {
		if s[stState] == "needs-key" {
			waiting = append(waiting, s)
		}
	}
	if len(waiting) == 0 {
		a.say("Nothing needs a key: every archived conversation has its leaf.")
		return nil
	}
	a.say("%d archived conversation(s) are no longer on this machine; opening them to compute their leaf (nothing is written in clear).", len(waiting))
	use := mainKey
	if recovery {
		use = recoveryKey
	}
	key, err := a.identity(use, "Opening archived conversations to timestamp them.")
	if err != nil {
		return err
	}
	done := 0
	for _, s := range waiting {
		err := a.eachTranscript(s[stFolder], s[stBundle], s[stID], key, func(in io.Reader) error {
			h := sha256.New()
			if err := a.giveLeaf(&s, io.TeeReader(in, h)); err != nil {
				return err
			}
			if hex.EncodeToString(h.Sum(nil)) != s[stSha] {
				return errDamaged
			}
			return nil
		})
		if err != nil {
			a.log("stamp backfill: could not open %s/%s: %v", s[stFolder], s[stBundle], err)
			a.say("  NOT opened: %s (%v)", base.Safe(s[stFolder]+"/"+s[stBundle]), err)
			continue
		}
		a.setStamp(s)
		done++
	}
	if err := a.saveStamps(); err != nil {
		return err
	}
	a.say("Done: %d leaf(s) computed; they go out in the next batch (or now: stamp now).", done)
	return nil
}

// eachTranscript opens the conversation inside a bundle.
func (a *archive) eachTranscript(folder, name, id string, key age.Identity, do func(io.Reader) error) error {
	found := false
	err := eachEntry(a.home+"/archive/"+folder+"/"+name, key, func(h *tar.Header, in io.Reader) error {
		if h.Name != id+".jsonl" || entryKind(h) != 'f' || found {
			return nil
		}
		found = true
		return do(in)
	})
	if err == nil && !found {
		err = errDamaged
	}
	return err
}

// cmdProof makes the folder that a colleague, an auditor or a court can check.
func (a *archive) cmdProof(args []string) error {
	id, out, folder, use := "", "", "", mainKey
	if len(args) > 0 {
		id, args = args[0], args[1:]
	}
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--recovery":
			use = recoveryKey
		case args[i] == "--out" && i+1 < len(args):
			i++
			out = args[i]
		case args[i] == "--folder" && i+1 < len(args):
			i++
			folder = args[i]
		default:
			return base.Failf("unknown proof option '%s'", base.Safe(args[i]))
		}
	}
	if err := a.checkHome(); err != nil {
		return err
	}
	if err := a.needSetUp(); err != nil {
		return err
	}
	if !sessionID().MatchString(id) {
		return base.Failf("'%s' is not a session id.", base.Safe(id))
	}
	rows, err := a.readIndex()
	if err != nil {
		return err
	}
	r, err := a.pick(rows, id, folder, "")
	if err != nil {
		return err
	}
	if err := a.loadStamps(); err != nil {
		return err
	}
	s, known := a.stamps[r.key()+"/"+r[colSha]]
	if !known {
		return base.Failf("session %s has no timestamp yet (stamp status shows what is queued).", id)
	}
	block := s[stHeight]
	switch s[stState] {
	case "complete":
	case "stamped":
		block = "(not confirmed yet: run proof again in a few hours)"
		a.say("Note: this proof is not confirmed in Bitcoin yet (usually a few hours). It will be checkable then; run proof again later for the final one.")
	default:
		return base.Failf("session %s is %s: its timestamp has not been sent yet. Run stamp now (or stamp backfill).", id, s[stState])
	}
	if out == "" {
		here, err := os.Getwd()
		if err != nil {
			return err
		}
		out = here + "/relevio-proof-" + id[:8]
	}
	out = base.Slash(out)
	if exists(out) {
		return base.Failf("%s already exists; choose another folder with --out.", base.Safe(out))
	}
	// The key before the folder: a wrong one leaves nothing behind.
	file, n := a.projects+"/"+r[colFolder]+"/"+id+".jsonl", number(r[colBytes])
	var key age.Identity
	here := prefixHash(file, n) == r[colSha]
	if !here {
		if !namesFit(id, r[colFolder], r[colBundle]) {
			return base.Failf("the index entry for %s names an unexpected folder or file.", id)
		}
		if err := a.needTerminalFor(use); err != nil {
			return err
		}
		if key, err = a.identity(use, "The conversation is no longer on this machine: opening the archived copy for the proof."); err != nil {
			return err
		}
	}
	if err := privateDir(out); err != nil {
		return err
	}
	finished := false
	a.onExit(func() {
		if !finished {
			_ = os.RemoveAll(out)
		}
	})
	write := func(in io.Reader) error {
		return writeWith(out+"/conversation.jsonl", func(w io.Writer) error { _, err := io.Copy(w, in); return err })
	}
	if here {
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		err = write(io.LimitReader(f, n))
		f.Close()
		if err != nil {
			return err
		}
	} else if err := a.eachTranscript(r[colFolder], r[colBundle], id, key, write); err != nil {
		return base.Failf("the archived conversation could not be opened: %v.", err)
	}
	if fileHash(out+"/conversation.jsonl") != r[colSha] {
		return base.Failf("the conversation is not the one that was archived. Nothing was made.")
	}
	err = errors.Join(
		writeFile(out+"/salt.txt", []byte(s[stSalt]+"\n")),
		copyFile(a.leafFile(s[stLeaf]), out+"/leaf.txt"),
		copyFile(a.leafFile(s[stLeaf])+".ots", out+"/leaf.txt.ots"),
		writeFile(out+"/VERIFY.txt", []byte(strings.Replace(text("verify.txt"), "$BLOCK", block, 1))))
	if err != nil {
		return err
	}
	finished = true
	a.say("Proof folder: %s", out)
	a.say("  conversation.jsonl  the conversation, in clear: it holds EVERYTHING that passed through the tools.")
	a.say("                      Read it for secrets (keys, passwords) before you share this folder.")
	a.say("  salt.txt, leaf.txt, leaf.txt.ots, VERIFY.txt  what the other person needs to check it.")
	a.say("Check it yourself first: %s proof-check %s", a.self, quoteForUser(out))
	return nil
}

// cmdProofCheck does what VERIFY.txt says, with two block explorers as the source
// for Bitcoin: one that answers is enough, and one that disagrees is a failure.
// It needs no archive.
func (a *archive) cmdProofCheck(args []string) error {
	dir := strings.Join(args, " ")
	if dir == "" || !isDir(dir) {
		return base.Failf("give the proof folder: proof-check <folder>")
	}
	for _, f := range []string{"conversation.jsonl", "salt.txt", "leaf.txt", "leaf.txt.ots"} {
		if !isFile(dir + "/" + f) {
			return base.Failf("%s has no %s: not a relevio proof folder.", base.Safe(base.Slash(dir)), f)
		}
	}
	salt, err := os.ReadFile(dir + "/salt.txt")
	if err != nil {
		return err
	}
	leaf, err := os.ReadFile(dir + "/leaf.txt")
	if err != nil {
		return err
	}
	f, err := os.Open(dir + "/conversation.jsonl")
	if err != nil {
		return err
	}
	sum, err := salted(strings.TrimRight(firstLine(salt), "\r"), f)
	f.Close()
	if err != nil {
		return err
	}
	if sum != valueIn(leaf, "salted-sha256 ") {
		return base.Failf("the conversation does NOT match the stamped leaf: it was changed after it was stamped (or the salt is wrong).")
	}
	a.say("1. conversation.jsonl matches the stamped leaf (salted sha256).")
	content, err := os.ReadFile(dir + "/leaf.txt.ots")
	if err != nil {
		return err
	}
	proof, err := parseProof(content)
	if err != nil {
		return base.Failf("leaf.txt.ots is not a readable proof: %v.", err)
	}
	if hex.EncodeToString(proof.msg) != sha256Hex(leaf) {
		return base.Failf("leaf.txt.ots is the proof of another file, not of leaf.txt.")
	}
	height, root, found := proof.bitcoin()
	if !found {
		a.say("2. NOT confirmed in Bitcoin yet: the calendars still hold it. Try again in a few hours.")
		return exit(1)
	}
	agree, disagree := 0, 0
	for _, api := range a.knobs.explorers {
		got, at, err := blockAt(api, height)
		switch {
		case err != nil:
			a.say("   %s: no answer", api)
		case got == root:
			agree++
			a.say("   %s: block %d matches (block time %s).", api, height, time.Unix(at, 0).UTC().Format("2006-01-02 15:04:05 UTC"))
		default:
			disagree++
			a.say("   %s: block %d does NOT match.", api, height)
		}
	}
	if disagree > 0 {
		return base.Failf("a Bitcoin explorer disagrees with the proof: it is not valid.")
	}
	if agree == 0 {
		return base.Failf("no Bitcoin explorer answered (offline?). The proof is not checked yet; try again, or use opentimestamps.org.")
	}
	a.say("2. The leaf is in Bitcoin block %d: the conversation existed no later than that block.", height)
	return nil
}

// blockAt asks an explorer for a block's merkle root and time.
func blockAt(api string, height uint64) (root string, at int64, err error) {
	const wait = 20 * time.Second
	hash, err := ask("GET", fmt.Sprintf("%s/block-height/%d", api, height), nil, wait, 200)
	if err != nil {
		return "", 0, err
	}
	name := strings.TrimSpace(string(hash))
	if !isHash(name) {
		return "", 0, errors.New("its answer is not a block")
	}
	content, err := ask("GET", api+"/block/"+name, nil, wait, 1<<20)
	if err != nil {
		return "", 0, err
	}
	var block struct {
		Root string `json:"merkle_root"`
		Time int64  `json:"timestamp"`
	}
	if json.Unmarshal(content, &block) != nil || block.Root == "" {
		return "", 0, errors.New("its answer is not a block")
	}
	return block.Root, block.Time, nil
}
