package registry

import (
	"bytes"
	"encoding/json"
	"net/url"
	"unicode/utf8"
)

const MaxQueryBytes = 4096

// Never silently drop a duplicate or malformed filter, which could turn
// a narrowly scoped list request into a broader one.
func decodeQuery(raw string, declared *Schema, dest any) error {
	if len(raw) > MaxQueryBytes {
		return BadInput
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return BadInput
	}
	query := make(map[string]string, len(values))
	for key, items := range values {
		if declared.Properties[key] == nil || len(items) != 1 || !utf8.ValidString(items[0]) {
			return BadInput
		}
		query[key] = items[0]
	}
	data, err := json.Marshal(query)
	if err != nil || shape(json.NewDecoder(bytes.NewReader(data)), declared) != nil || json.Unmarshal(data, dest) != nil {
		return BadInput
	}
	return nil
}
