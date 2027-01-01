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

// format writes the object indented by two spaces.
func (o Object) format() []byte {
	var flat, out bytes.Buffer
	flat.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			flat.WriteByte(',')
		}
		flat.Write(key(m.Key))
		flat.WriteByte(':')
		flat.Write(m.Value)
	}
	flat.WriteByte('}')
	if err := json.Indent(&out, flat.Bytes(), "", "  "); err != nil {
		panic(err) // every part was valid JSON when it was read
	}
	out.WriteByte('\n')
	return out.Bytes()
}
