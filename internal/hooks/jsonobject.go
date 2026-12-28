package hooks

import (
	"bytes"
	"encoding/json"
	"slices"
)

// object is a JSON object with its keys in the order they were written and its
// values untouched, so a settings file can be changed without rewriting the rest.
type object []member

type member struct {
	key   string
	value json.RawMessage
}

// parseObject reads a whole JSON object; ok is false for anything else. A
// repeated key keeps its first place and its last value, as every reader does.
func parseObject(data []byte) (o object, ok bool) {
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
		o.set(key.(string), value)
	}
	return o, true
}

// withoutBOM drops the mark some Windows editors put at the start of a file.
func withoutBOM(data []byte) []byte { return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) }

func (o object) index(key string) int {
	return slices.IndexFunc(o, func(m member) bool { return m.key == key })
}

func (o object) get(key string) (json.RawMessage, bool) {
	if i := o.index(key); i >= 0 {
		return o[i].value, true
	}
	return nil, false
}

func (o *object) set(key string, value json.RawMessage) {
	if i := o.index(key); i >= 0 {
		(*o)[i].value = value
		return
	}
	*o = append(*o, member{key, value})
}

// format writes the object indented by two spaces.
func (o object) format() []byte {
	var flat, out bytes.Buffer
	flat.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			flat.WriteByte(',')
		}
		flat.Write(bytes.TrimSpace(encode(m.key, "")))
		flat.WriteByte(':')
		flat.Write(m.value)
	}
	flat.WriteByte('}')
	if err := json.Indent(&out, flat.Bytes(), "", "  "); err != nil {
		panic(err) // every part was valid JSON when it was read
	}
	out.WriteByte('\n')
	return out.Bytes()
}
