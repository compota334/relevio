// Package settings is what relevio has to do with Claude Code's own settings: it
// reads them, and changes four keys of the user's file when the user says yes.
package settings

import (
	"bytes"
	"encoding/json"
	"slices"
)

// Object is a JSON object with its keys in the order they were written and its
// values untouched, so a settings file can be changed without rewriting the rest.
type Object []Member

// Member is one key with its value, as it was written.
type Member struct {
	Key   string
	Value json.RawMessage
}

// Parse reads a whole JSON object; ok is false for anything else. A
// repeated key keeps its first place and its last value, as every reader does.
func Parse(data []byte) (o Object, ok bool) {
	data = withoutBOM(data)
	if !json.Valid(data) {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if start, err := dec.Token(); err != nil || start != json.Delim('{') {
		return nil, false
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, false
		}
		var value json.RawMessage
		if dec.Decode(&value) != nil {
			return nil, false
		}
		o.Set(key.(string), value)
	}
	return o, true
}

// withoutBOM drops the mark some Windows editors put at the start of a file.
func withoutBOM(data []byte) []byte { return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) }

func (o Object) index(key string) int {
	return slices.IndexFunc(o, func(m Member) bool { return m.Key == key })
}

// Get is the value of a key, as it was written.
func (o Object) Get(key string) (json.RawMessage, bool) {
	if i := o.index(key); i >= 0 {
		return o[i].Value, true
	}
	return nil, false
}

// Set gives a key its value, in its place when it has one.
func (o *Object) Set(key string, value json.RawMessage) {
	if i := o.index(key); i >= 0 {
		(*o)[i].Value = value
		return
	}
	*o = append(*o, Member{key, value})
}

func (o *Object) remove(key string) {
	if i := o.index(key); i >= 0 {
		*o = slices.Delete(*o, i, i+1)
	}
}

// key is a name as JSON, with < > and & left as they were.
func key(name string) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(name); err != nil {
		panic(err) // a text is always valid
	}
	return bytes.TrimSpace(b.Bytes())
}

// span is where one member is in the text of a file.
type span struct {
	key               string
	lead              []byte // what is between the one before, or the {, and the key, with its comma
	from, value, tail int    // where the key and the value begin, and where the value ends
}

// over is the text of a file with the object's members in it: what did not change stays
// byte for byte, with its indentation and its line endings.
func (o Object) over(text []byte) []byte {
	if len(bytes.TrimSpace(withoutBOM(text))) == 0 {
		text = []byte("{\n}\n")
	}
	mark := len(text) - len(withoutBOM(text))
	dec := json.NewDecoder(bytes.NewReader(text[mark:]))
	at := func() int { return mark + int(dec.InputOffset()) }
	must := func(err error) {
		if err != nil {
			panic(err) // it was valid when it was read
		}
	}
	_, err := dec.Token()
	must(err)
	start := at()
	was := Object{}
	var spans []span
	for end := start; dec.More(); end = at() {
		key, err := dec.Token()
		must(err)
		from := end + bytes.IndexByte(text[end:], '"')
		var value json.RawMessage
		must(dec.Decode(&value))
		spans = append(spans, span{key.(string), text[end:from], from, at() - len(value), at()})
		was.Set(key.(string), value)
	}
	var out bytes.Buffer
	out.Write(text[:start])
	lead, rest := []byte("\n  "), text[start:]
	if len(spans) > 0 {
		lead, rest = spans[len(spans)-1].lead, text[spans[len(spans)-1].tail:]
	}
	add := func(lead []byte, parts ...[]byte) {
		comma := bytes.IndexByte(lead, ',')
		if first := out.Len() == start; first {
			lead = lead[comma+1:]
		} else if comma < 0 {
			out.WriteByte(',')
		}
		out.Write(lead)
		for _, part := range parts {
			out.Write(part)
		}
	}
	for _, s := range spans {
		now, is := o.Get(s.key)
		old, _ := was.Get(s.key)
		switch {
		case !is:
		case bytes.Equal(now, old):
			add(s.lead, text[s.from:s.tail])
		default:
			add(s.lead, text[s.from:s.value], now)
		}
	}
	for _, m := range o {
		if _, is := was.Get(m.Key); !is {
			add(lead, key(m.Key), []byte(": "), m.Value)
		}
	}
	out.Write(rest)
	return out.Bytes()
}
