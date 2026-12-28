package archive

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// OpenTimestamps, the part relevio needs: reading and writing proof files, asking
// the public calendars for one, and completing it once Bitcoin has it. The format
// is that of python-opentimestamps 0.5.0, whose results the tests compare with.
//
// A proof is a tree. Each node is a message, each edge an operation that makes
// the next message out of it, and the leaves are attestations: "this message is
// the merkle root of Bitcoin block N", or "calendar X promises to know more".

const (
	otsMagic      = "\x00OpenTimestamps\x00\x00Proof\x00\xbf\x89\xe2\xe8\x84\xe8\x92\x94"
	otsVersion    = 1
	otsMaxMessage = 4096
	otsMaxPayload = 8192
	otsMaxURI     = 1000
	otsMaxDepth   = 256

	opSHA1    = 0x02
	opSHA256  = 0x08
	opAppend  = 0xf0
	opPrepend = 0xf1
	opReverse = 0xf2
	opHexlify = 0xf3

	tagPending  = "\x83\xdf\xe3\x0d\x2e\xf9\x0c\x8e"
	tagBitcoin  = "\x05\x88\x96\x0d\x73\xd7\x19\x01"
	tagLitecoin = "\x06\x86\x9a\x0d\x73\xd7\x1b\x45"
	tagEthereum = "\x30\xfe\x80\x87\xb5\xc7\xea\xd7"
)

type proofNode struct {
	msg   []byte
	atts  []attestation
	edges []proofEdge
}

type proofEdge struct {
	op  byte
	arg string // of append and prepend
	to  *proofNode
}

type attestation struct {
	tag     string
	uri     string // of a pending one
	height  uint64 // of a block
	payload string // of one this program does not know
}

func apply(op byte, arg string, msg []byte) ([]byte, error) {
	var out []byte
	switch op {
	case opSHA1:
		sum := sha1.Sum(msg)
		out = sum[:]
	case opSHA256:
		sum := sha256.Sum256(msg)
		out = sum[:]
	case opAppend:
		out = append(slices.Clone(msg), arg...)
	case opPrepend:
		out = append([]byte(arg), msg...)
	case opReverse:
		out = slices.Clone(msg)
		slices.Reverse(out)
	case opHexlify:
		out = []byte(hex.EncodeToString(msg))
	default:
		// RIPEMD-160 (03) and Keccak (67) exist too. No calendar uses them, and
		// Go's library has neither.
		return nil, fmt.Errorf("it uses an operation this program does not know (%02x)", op)
	}
	if len(out) == 0 || len(out) > otsMaxMessage {
		return nil, errors.New("one of its messages has an impossible length")
	}
	return out, nil
}

// child is the node an operation leads to, made when it is not there.
func (n *proofNode) child(op byte, arg string) (*proofNode, error) {
	for _, e := range n.edges {
		if e.op == op && e.arg == arg {
			return e.to, nil
		}
	}
	msg, err := apply(op, arg, n.msg)
	if err != nil {
		return nil, err
	}
	to := &proofNode{msg: msg}
	n.edges = append(n.edges, proofEdge{op, arg, to})
	return to, nil
}

func (n *proofNode) attest(a attestation) bool {
	if slices.Contains(n.atts, a) {
		return false
	}
	n.atts = append(n.atts, a)
	return true
}

// merge adds to a node all that another one of the same message has.
func (n *proofNode) merge(other *proofNode) (changed bool, err error) {
	for _, a := range other.atts {
		changed = n.attest(a) || changed
	}
	for _, e := range other.edges {
		mine, err := n.child(e.op, e.arg)
		if err != nil {
			return changed, err
		}
		more, err := mine.merge(e.to)
		if changed = changed || more; err != nil {
			return changed, err
		}
	}
	return changed, nil
}

// each calls do for every node of the tree.
func (n *proofNode) each(do func(*proofNode)) {
	do(n)
	for _, e := range n.edges {
		e.to.each(do)
	}
}

// bitcoin is the earliest block the proof is anchored in, with its merkle root in
// the byte order the explorers show.
func (n *proofNode) bitcoin() (height uint64, root string, found bool) {
	n.each(func(at *proofNode) {
		for _, a := range at.atts {
			if a.tag == tagBitcoin && (!found || a.height < height) {
				reversed := slices.Clone(at.msg)
				slices.Reverse(reversed)
				height, root, found = a.height, hex.EncodeToString(reversed), true
			}
		}
	})
	return height, root, found
}

// --- the file ---

type otsReader struct{ b []byte }

var errTruncated = errors.New("it ends too soon")

func (r *otsReader) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.b) {
		return nil, errTruncated
	}
	out := r.b[:n]
	r.b = r.b[n:]
	return out, nil
}

func (r *otsReader) byte() (byte, error) {
	b, err := r.take(1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

func (r *otsReader) number() (uint64, error) {
	var v uint64
	for i := range 9 {
		b, err := r.byte()
		if err != nil {
			return 0, err
		}
		v |= uint64(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return v, nil
		}
	}
	return 0, errors.New("it holds a number that is too long")
}

func (r *otsReader) text(least, most int) (string, error) {
	n, err := r.number()
	if err != nil {
		return "", err
	}
	if n < uint64(least) || n > uint64(most) {
		return "", errors.New("one of its fields has an impossible length")
	}
	b, err := r.take(int(n))
	return string(b), err
}

func (r *otsReader) attestation() (a attestation, err error) {
	tag, err := r.take(8)
	if err != nil {
		return a, err
	}
	a.tag = string(tag)
	payload, err := r.text(0, otsMaxPayload)
	if err != nil {
		return a, err
	}
	in := &otsReader{[]byte(payload)}
	switch a.tag {
	case tagPending:
		a.uri, err = in.text(0, otsMaxURI)
		if err == nil && strings.ContainsFunc(a.uri, func(c rune) bool {
			return !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._/:", c)
		}) {
			err = errors.New("a calendar's address has characters it may not have")
		}
	case tagBitcoin, tagLitecoin, tagEthereum:
		a.height, err = in.number()
		if err == nil && a.height > 1<<32-1 {
			err = errors.New("a block's height is impossible")
		}
	default:
		a.payload = payload
		return a, nil
	}
	if err == nil && len(in.b) > 0 {
		err = errors.New("an attestation has something left over")
	}
	return a, err
}

func (r *otsReader) node(msg []byte, depth int) (*proofNode, error) {
	if depth == 0 {
		return nil, errors.New("it is nested too deep")
	}
	n := &proofNode{msg: msg}
	for last := false; !last; {
		tag, err := r.byte()
		if err != nil {
			return nil, err
		}
		last = tag != 0xff
		if !last {
			if tag, err = r.byte(); err != nil {
				return nil, err
			}
		}
		if tag == 0 {
			a, err := r.attestation()
			if err != nil {
				return nil, err
			}
			n.attest(a)
			continue
		}
		arg := ""
		if tag == opAppend || tag == opPrepend {
			if arg, err = r.text(1, otsMaxMessage); err != nil {
				return nil, err
			}
		}
		if slices.ContainsFunc(n.edges, func(e proofEdge) bool { return e.op == tag && e.arg == arg }) {
			return nil, errors.New("it repeats an operation")
		}
		out, err := apply(tag, arg, msg)
		if err != nil {
			return nil, err
		}
		to, err := r.node(out, depth-1)
		if err != nil {
			return nil, err
		}
		n.edges = append(n.edges, proofEdge{tag, arg, to})
	}
	return n, nil
}

// parseProof reads a .ots file. The root's message is the hash of the stamped
// file, always a sha256 in relevio's.
func parseProof(content []byte) (*proofNode, error) {
	r := &otsReader{content}
	if magic, err := r.take(len(otsMagic)); err != nil || string(magic) != otsMagic {
		return nil, errors.New("it is not an OpenTimestamps proof")
	}
	head, err := r.take(2)
	if err != nil {
		return nil, err
	}
	if head[0] != otsVersion {
		return nil, fmt.Errorf("its version is %d, and this program reads %d", head[0], otsVersion)
	}
	length := map[byte]int{opSHA1: sha1.Size, opSHA256: sha256.Size}[head[1]]
	if length == 0 {
		return nil, fmt.Errorf("it is of a hash this program does not know (%02x)", head[1])
	}
	digest, err := r.take(length)
	if err != nil {
		return nil, err
	}
	n, err := r.node(digest, otsMaxDepth)
	if err == nil && len(r.b) > 0 {
		err = errors.New("it has something left over at the end")
	}
	return n, err
}

func putNumber(b *bytes.Buffer, v uint64) {
	for ; v > 0x7f; v >>= 7 {
		b.WriteByte(byte(v) | 0x80)
	}
	b.WriteByte(byte(v))
}

func putText(b *bytes.Buffer, s string) {
	putNumber(b, uint64(len(s)))
	b.WriteString(s)
}

func (a attestation) write(b *bytes.Buffer) {
	var payload bytes.Buffer
	switch a.tag {
	case tagPending:
		putText(&payload, a.uri)
	case tagBitcoin, tagLitecoin, tagEthereum:
		putNumber(&payload, a.height)
	default:
		payload.WriteString(a.payload)
	}
	b.WriteString(a.tag)
	putText(b, payload.String())
}

// write puts attestations and operations in the order of the reference program,
// so that the same proof is always the same bytes.
func (n *proofNode) write(b *bytes.Buffer) error {
	atts, edges := slices.Clone(n.atts), slices.Clone(n.edges)
	if len(atts)+len(edges) == 0 {
		return errors.New("a proof with nothing in it")
	}
	slices.SortFunc(atts, func(x, y attestation) int {
		return cmp.Or(cmp.Compare(x.tag, y.tag), cmp.Compare(x.uri, y.uri), cmp.Compare(x.height, y.height), cmp.Compare(x.payload, y.payload))
	})
	slices.SortFunc(edges, func(x, y proofEdge) int { return cmp.Or(cmp.Compare(x.op, y.op), cmp.Compare(x.arg, y.arg)) })
	left := len(atts) + len(edges)
	fork := func() {
		if left--; left > 0 {
			b.WriteByte(0xff)
		}
	}
	for _, a := range atts {
		fork()
		b.WriteByte(0)
		a.write(b)
	}
	for _, e := range edges {
		fork()
		b.WriteByte(e.op)
		if e.arg != "" {
			putText(b, e.arg)
		}
		if err := e.to.write(b); err != nil {
			return err
		}
	}
	return nil
}

func proofFile(n *proofNode) ([]byte, error) {
	b := bytes.NewBufferString(otsMagic)
	b.WriteByte(otsVersion)
	b.WriteByte(opSHA256)
	b.Write(n.msg)
	err := n.write(b)
	return b.Bytes(), err
}

// --- the calendars ---

// calendarPool takes what is stamped, and calendarHosts are who may be asked to
// complete a proof: a proof made by somebody else must not send this program
// anywhere it names.
var (
	calendarPool  = []string{"https://a.pool.opentimestamps.org", "https://b.pool.opentimestamps.org", "https://a.pool.eternitywall.com", "https://ots.btc.catallaxy.com"}
	calendarHosts = []string{".calendar.opentimestamps.org", ".calendar.eternitywall.com", ".calendar.catallaxy.com"}
)

const (
	calendarTimeout = 10 * time.Second
	calendarAnswer  = 10000 // bytes, far over any answer
)

var (
	errNotYet = errors.New("it is not in Bitcoin yet")
	web       = &http.Client{CheckRedirect: func(to *http.Request, via []*http.Request) error {
		if to.URL.Scheme != "https" || to.URL.Hostname() != via[0].URL.Hostname() || len(via) > 5 {
			return errors.New("it was sent to another place")
		}
		return nil
	}}
)

func ask(method, address string, body []byte, wait time.Duration, most int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.opentimestamps.v1, */*")
	req.Header.Set("User-Agent", "relevio")
	resp, err := web.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, errNotYet
	default:
		return nil, fmt.Errorf("it answered %d", resp.StatusCode)
	}
	content, err := io.ReadAll(io.LimitReader(resp.Body, most+1))
	if err == nil && int64(len(content)) > most {
		err = errors.New("its answer is too long")
	}
	return content, err
}

func askCalendar(method, address string, body, msg []byte) (*proofNode, error) {
	content, err := ask(method, address, body, calendarTimeout, calendarAnswer)
	if err != nil {
		return nil, err
	}
	r := &otsReader{content}
	n, err := r.node(msg, otsMaxDepth)
	if err == nil && len(r.b) > 0 {
		err = errors.New("its answer has something left over")
	}
	return n, err
}

// stampAll makes one proof for each digest with a single question to each
// calendar: the digests are joined in a merkle tree, and only its tip is sent.
// At least two calendars must answer.
func stampAll(digests [][]byte, calendars []string) ([]*proofNode, error) {
	roots := make([]*proofNode, len(digests))
	level := make([]*proofNode, len(digests))
	for i, d := range digests {
		roots[i] = &proofNode{msg: d}
		// The proofs may end up apart: without a number of its own, each would
		// give away the digest of its neighbour.
		nonce := make([]byte, 16)
		rand.Read(nonce)
		n, err := roots[i].child(opAppend, string(nonce))
		if err != nil {
			return nil, err
		}
		if level[i], err = n.child(opSHA256, ""); err != nil {
			return nil, err
		}
	}
	for len(level) > 1 {
		var next []*proofNode
		for i := 0; i+1 < len(level); i += 2 {
			left, right := level[i], level[i+1]
			both, err := left.child(opAppend, string(right.msg))
			if err != nil {
				return nil, err
			}
			right.edges = append(right.edges, proofEdge{opPrepend, string(left.msg), both})
			up, err := both.child(opSHA256, "")
			if err != nil {
				return nil, err
			}
			next = append(next, up)
		}
		if len(level)%2 == 1 {
			next = append(next, level[len(level)-1])
		}
		level = next
	}
	tip := level[0]
	type answer struct {
		n   *proofNode
		err error
	}
	answers := make(chan answer, len(calendars))
	for _, c := range calendars {
		go func() {
			n, err := askCalendar("POST", c+"/digest", tip.msg, tip.msg)
			if err != nil {
				err = fmt.Errorf("%s: %w", c, err)
			}
			answers <- answer{n, err}
		}()
	}
	good, last := 0, error(nil)
	for range calendars {
		got := <-answers
		if got.err == nil {
			_, got.err = tip.merge(got.n)
		}
		if got.err == nil {
			good++
		} else {
			last = got.err
		}
	}
	if good < 2 {
		return nil, fmt.Errorf("%d of %d answered, 2 are needed; the last trouble: %v", good, len(calendars), last)
	}
	return roots, nil
}

// upgrader completes proofs. Those of one batch share their question, so each is
// asked once; and a calendar that does not answer is not asked again.
type upgrader struct {
	extra    []string // calendars allowed besides the known ones
	answers  map[string]*proofNode
	down     map[string]bool
	troubles []string
}

func (u *upgrader) allows(uri string) bool {
	if slices.Contains(u.extra, uri) {
		return true
	}
	at, err := url.Parse(uri)
	return err == nil && at.Scheme == "https" && at.Path == "" && at.Port() == "" &&
		slices.ContainsFunc(calendarHosts, func(h string) bool { return strings.HasSuffix(at.Hostname(), h) })
}

// upgrade asks the calendars of a proof for its Bitcoin part, and says whether it
// got anything new.
func (u *upgrader) upgrade(proof *proofNode) (changed bool, err error) {
	if _, _, done := proof.bitcoin(); done {
		return false, nil
	}
	type question struct {
		at  *proofNode
		uri string
	}
	var all []question
	proof.each(func(n *proofNode) {
		for _, a := range n.atts {
			if a.tag == tagPending {
				all = append(all, question{n, a.uri})
			}
		}
	})
	for _, q := range all {
		if u.down[q.uri] || !u.allows(q.uri) {
			continue
		}
		address := q.uri + "/timestamp/" + hex.EncodeToString(q.at.msg)
		got, asked := u.answers[address]
		if !asked {
			var err error
			got, err = askCalendar("GET", address, nil, q.at.msg)
			if err != nil && !errors.Is(err, errNotYet) {
				u.down[q.uri] = true
				u.troubles = append(u.troubles, fmt.Sprintf("%s: %v", q.uri, err))
			}
			u.answers[address] = got
		}
		if got != nil {
			more, err := q.at.merge(got)
			if err != nil {
				return changed, err
			}
			changed = changed || more
		}
	}
	return changed, nil
}
