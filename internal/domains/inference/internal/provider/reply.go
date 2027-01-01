package provider

import (
	"bytes"
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// The gateway may include vendor metadata. Check the whole document before
// decoding into Go structs, which otherwise merge duplicate object members and
// accept case variants of protocol fields. The HTTP client caps input at 128 KiB.
func decodeCompletion(data []byte, out *completion) bool {
	if !utf8.Valid(data) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	return checkValue(d, 0) && json.Unmarshal(data, out) == nil
}

func checkValue(d *json.Decoder, depth int) bool {
	v, err := d.Token()
	if err != nil {
		return false
	}
	open, nested := v.(json.Delim)
	if !nested {
		return true
	}
	if depth >= 16 || open != '{' && open != '[' {
		return false
	}
	var names map[string]bool
	close := json.Delim(']')
	if open == '{' {
		names = make(map[string]bool)
		close = '}'
	}
	for d.More() {
		if open == '{' {
			k, err := d.Token()
			name, ok := k.(string)
			if err != nil || !ok || names[name] || !canonicalName(name) {
				return false
			}
			names[name] = true
		}
		if !checkValue(d, depth+1) {
			return false
		}
	}
	end, err := d.Token()
	return err == nil && end == close
}

func canonicalName(name string) bool {
	for _, key := range [...]string{"choices", "message", "role", "content", "tool_calls", "function_call", "finish_reason"} {
		if name != key && strings.EqualFold(name, key) {
			return false
		}
	}
	return true
}
