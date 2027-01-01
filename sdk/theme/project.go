package theme

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"
)

// The project format deliberately has no user-controlled file names,
// external dependencies, URLs or archive expansion. The CLI can enforce
// these bounds before reading a single byte from an untrusted project.
func SourceLimit(name string) int {
	switch name {
	case "manifest.json", "tokens.json", "layout.json", "surfaces.json":
		return 64 << 10
	case "images/logo.png":
		return MaxLogoBytes
	case "images/artwork.png":
		return MaxArtBytes
	}
	return 0
}

// Encode emits a deterministic, portable document, with no trailing padding.
func Encode(p Pack) ([]byte, error) {
	if err := Validate(p); err != nil {
		return nil, err
	}
	return json.Marshal(p)
}

// Sources returns the editable parts of a pack, suitable for an in-memory
// file system as well as the command line. The image bytes are unchanged.
func Sources(p Pack) (map[string][]byte, error) {
	b, err := Encode(p)
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return nil, err
	}
	parts := make(map[string][]byte)
	for _, name := range []string{"tokens", "layout", "surfaces"} {
		component, err := json.MarshalIndent(fields[name], "", "  ")
		if err != nil {
			return nil, err
		}
		parts[name+".json"] = append(component, '\n')
		delete(fields, name)
	}
	for name, src := range map[string]string{"logo": p.Logo, "artwork": p.Artwork} {
		delete(fields, name)
		if src == "" {
			continue
		}
		raw, err := base64.StdEncoding.Strict().DecodeString(src)
		if err != nil {
			return nil, err
		}
		parts["images/"+name+".png"] = raw
	}
	manifest, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return nil, err
	}
	parts["manifest.json"] = append(manifest, '\n')
	return parts, nil
}

// Assemble validates the complete, closed set of project files. Nested
// objects retain their raw keys until Parse checks for duplicates.
func Assemble(parts map[string][]byte) (Pack, error) {
	for name, data := range parts {
		limit := SourceLimit(name)
		if limit == 0 {
			return Pack{}, fmt.Errorf("unexpected project file %q", name)
		}
		if len(data) == 0 || len(data) > limit {
			return Pack{}, fmt.Errorf("%s: empty or too large", name)
		}
	}
	fields, err := manifestFields(parts["manifest.json"])
	if err != nil {
		return Pack{}, fmt.Errorf("manifest.json: %w", err)
	}
	for _, key := range []string{"tokens", "layout", "surfaces"} {
		name := key + ".json"
		data := parts[name]
		if !utf8.Valid(data) || !json.Valid(data) {
			return Pack{}, fmt.Errorf("%s: expected a single UTF-8 JSON object", name)
		}
		fields[key] = data
	}
	for _, key := range []string{"logo", "artwork"} {
		if data, ok := parts["images/"+key+".png"]; ok {
			fields[key], err = json.Marshal(base64.StdEncoding.EncodeToString(data))
			if err != nil {
				return Pack{}, err
			}
		}
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return Pack{}, err
	}
	return Parse(data)
}

func manifestFields(data []byte) (map[string]json.RawMessage, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("invalid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	token, err := dec.Token()
	if err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("expected object")
	}
	out := make(map[string]json.RawMessage)
	for dec.More() {
		field, err := dec.Token()
		key, ok := field.(string)
		if err != nil || !ok {
			return nil, fmt.Errorf("invalid field")
		}
		switch key {
		case "schema", "engine", "id", "name", "target", "version", "author", "license", "description":
		default:
			return nil, fmt.Errorf("unknown field %q", key)
		}
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("duplicate field %q", key)
		}
		value, err := dec.Token()
		text, ok := value.(string)
		if err != nil || !ok {
			return nil, fmt.Errorf("%s must be a string", key)
		}
		out[key], err = json.Marshal(text)
		if err != nil {
			return nil, err
		}
	}
	if token, err = dec.Token(); err != nil || token != json.Delim('}') {
		return nil, fmt.Errorf("expected end of object")
	}
	if _, err = dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing JSON")
	}
	return out, nil
}
