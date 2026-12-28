package archive

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
)

// The proofs, and what the OpenTimestamps library reads in them, come from
// tests/ots-golden.py. RELEVIO_OTS_GOLDEN names a bigger set of the same.
func TestProofsReadAsTheLibraryDoes(t *testing.T) {
	file := "testdata/proofs.json"
	if other := os.Getenv("RELEVIO_OTS_GOLDEN"); other != "" {
		file = other
	}
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var all []struct {
		Proof, Digest, Bad string
		Atts               []string
	}
	if err := json.Unmarshal(content, &all); err != nil {
		t.Fatal(err)
	}
	good, bad, unknown := 0, 0, 0
	for i, want := range all {
		raw, _ := hex.DecodeString(want.Proof)
		n, err := parseProof(raw)
		if want.Bad != "" {
			bad++
			if err == nil {
				t.Errorf("%d: accepted, and the library refuses it (%s)", i, want.Bad)
			}
			continue
		}
		if err != nil {
			// The two operations Go's library has no hash for. No calendar uses them.
			if strings.Contains(err.Error(), "does not know") {
				unknown++
				continue
			}
			t.Errorf("%d: refused (%v), and the library accepts it", i, err)
			continue
		}
		good++
		var atts []string
		var first uint64
		found := false
		n.each(func(at *proofNode) {
			for _, a := range at.atts {
				switch a.tag {
				case tagPending:
					atts = append(atts, "pending "+a.uri)
				case tagBitcoin:
					root := slices.Clone(at.msg)
					slices.Reverse(root)
					atts = append(atts, fmt.Sprintf("bitcoin %d %x", a.height, root))
					if !found || a.height < first {
						first, found = a.height, true
					}
				}
			}
		})
		slices.Sort(atts)
		if hex.EncodeToString(n.msg) != want.Digest || !slices.Equal(atts, want.Atts) {
			t.Errorf("%d: read %x %q, want %s %q", i, n.msg, atts, want.Digest, want.Atts)
		}
		if height, root, ok := n.bitcoin(); ok != found || height != first || ok && !slices.Contains(want.Atts, fmt.Sprintf("bitcoin %d %s", height, root)) {
			t.Errorf("%d: the earliest block is %d %s %v", i, height, root, ok)
		}
		// Written again, a proof is the same bytes. The damaged ones may have lost
		// the library's order, so only the others are compared.
		if i%2 == 0 {
			if again, err := proofFile(n); err != nil || !bytes.Equal(again, raw) {
				t.Errorf("%d: written again it is not the same (%v)", i, err)
			}
		}
	}
	t.Logf("%d read the same, %d refused by both, %d with an unknown operation", good, bad, unknown)
	if good < len(all)/2 || bad == 0 {
		t.Errorf("only %d good and %d bad proofs were compared", good, bad)
	}
}

func TestProofsNeverPanic(t *testing.T) {
	n := &proofNode{msg: make([]byte, 32)}
	n.attest(attestation{tag: tagBitcoin, height: 5})
	whole, err := proofFile(n)
	if err != nil {
		t.Fatal(err)
	}
	for i := range whole {
		if _, err := parseProof(whole[:i]); err == nil {
			t.Errorf("cut at %d it is accepted", i)
		}
	}
	if _, err := parseProof(append(whole, 0)); err == nil {
		t.Error("something left over is accepted")
	}
	// Nested without end.
	deep := []byte(otsMagic + "\x01\x08" + strings.Repeat("x", 32) + strings.Repeat("\x08", 5000))
	if _, err := parseProof(deep); err == nil || !strings.Contains(err.Error(), "deep") {
		t.Errorf("nested without end: %v", err)
	}
}

func TestOneQuestionForABatch(t *testing.T) {
	asked, sent := 0, 0
	calendar := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := &proofNode{}
		if r.Method == "POST" {
			sent++
			n.attest(attestation{tag: tagPending, uri: "http://" + r.Host})
		} else {
			asked++
			n.attest(attestation{tag: tagBitcoin, height: 7})
		}
		var b bytes.Buffer
		n.write(&b)
		w.Write(b.Bytes())
	}))
	defer calendar.Close()
	closed := httptest.NewServer(nil)
	closed.Close()

	var digests [][]byte
	for i := range 5 {
		digests = append(digests, bytes.Repeat([]byte{byte(i)}, 32))
	}
	if _, err := stampAll(digests, []string{calendar.URL, closed.URL}); err == nil {
		t.Error("one calendar was enough")
	}
	sent = 0
	proofs, err := stampAll(digests, []string{calendar.URL, calendar.URL, closed.URL})
	if err != nil || sent != 2 {
		t.Fatalf("%d questions, %v", sent, err)
	}
	u := &upgrader{extra: []string{calendar.URL}, answers: map[string]*proofNode{}, down: map[string]bool{}}
	roots := map[string]bool{}
	for i, p := range proofs {
		// What goes to the disk is a file of its own.
		raw, err := proofFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if p, err = parseProof(raw); err != nil || !bytes.Equal(p.msg, digests[i]) {
			t.Fatal(err)
		}
		if changed, err := u.upgrade(p); !changed || err != nil {
			t.Fatalf("%d: not completed: %v", i, err)
		}
		height, root, ok := p.bitcoin()
		if !ok || height != 7 {
			t.Errorf("%d: block %d", i, height)
		}
		roots[root] = true
	}
	if len(roots) != 1 || asked != 1 {
		t.Errorf("%d roots and %d questions for one batch", len(roots), asked)
	}
}

func TestOnlyKnownCalendarsAreAsked(t *testing.T) {
	u := &upgrader{}
	for uri, want := range map[string]bool{
		"https://alice.btc.calendar.opentimestamps.org":      true,
		"https://finney.calendar.eternitywall.com":           true,
		"http://alice.btc.calendar.opentimestamps.org":       false,
		"https://alice.btc.calendar.opentimestamps.org:8443": false,
		"https://alice.btc.calendar.opentimestamps.org/x":    false,
		"https://calendar.opentimestamps.org.evil.com":       false,
		"https://evilcalendar.opentimestamps.org":            false,
		"http://127.0.0.1:1":                                 false,
	} {
		if got := u.allows(uri); got != want {
			t.Errorf("%s: %v", uri, got)
		}
	}
}
