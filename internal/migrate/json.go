package migrate

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"tunvexa/internal/domain"
	"tunvexa/internal/profiles"
)

var malformed = domain.Fail(domain.Invalid, "Invalid or oversized v2rayN JSON export. SQLite databases are not supported.")

// Check keys before building a map. Unmarshal alone accepts duplicate keys,
// including different spellings of the same security option.
func document(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	remaining := 300000
	var value func(int) (any, error)
	value = func(depth int) (any, error) {
		remaining--
		if depth > 16 || remaining < 0 {
			return nil, malformed
		}
		tok, e := dec.Token()
		if e != nil {
			return nil, malformed
		}
		switch tok {
		case json.Delim('{'):
			obj := map[string]any{}
			for dec.More() {
				key, e := dec.Token()
				name, ok := key.(string)
				if e != nil || !ok || len(name) > 256 || !domain.Text(name) {
					return nil, malformed
				}
				name = strings.ToLower(name)
				if _, ok = obj[name]; ok {
					return nil, malformed
				}
				child, e := value(depth + 1)
				if e != nil {
					return nil, e
				}
				obj[name] = child
			}
			if end, e := dec.Token(); e != nil || end != json.Delim('}') {
				return nil, malformed
			}
			return obj, nil
		case json.Delim('['):
			var list []any
			for dec.More() {
				if len(list) >= profiles.MaxRecords {
					return nil, malformed
				}
				child, e := value(depth + 1)
				if e != nil {
					return nil, e
				}
				list = append(list, child)
			}
			if end, e := dec.Token(); e != nil || end != json.Delim(']') {
				return nil, malformed
			}
			return list, nil
		default:
			return tok, nil
		}
	}
	root, e := value(0)
	doc, ok := root.(map[string]any)
	if e != nil || !ok {
		return nil, malformed
	}
	if _, e := dec.Token(); e != io.EOF {
		return nil, malformed
	}
	return doc, nil
}
