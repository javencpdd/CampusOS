package theme

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"
)

// Parse enforces the exact field names and shape before Go's typed decode.
// This keeps the command line and import endpoint strict about duplicate
// keys, nulls, case variants, unknown properties, missing fields and types.
func Parse(data []byte) (Pack, error) {
	var p Pack
	if err := p.UnmarshalJSON(data); err != nil {
		return Pack{}, err
	}
	if err := Validate(p); err != nil {
		return Pack{}, err
	}
	return p, nil
}

// UnmarshalJSON applies the same wire checks to a standalone package and
// a package nested in an installation or draft request. Reject an empty
// optional asset or layout override before omitempty can erase its presence.
// Call Validate before using a decoded Pack to check values and PNG contents.
func (p *Pack) UnmarshalJSON(data []byte) error {
	if len(data) > MaxBytes || !utf8.Valid(data) {
		return fmt.Errorf("invalid UTF-8 or package too large")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := shape(decoder, reflect.TypeFor[Pack](), false); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return fmt.Errorf("trailing JSON")
	}
	type wire Pack
	var decoded wire
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*p = Pack(decoded)
	return nil
}

func shape(d *json.Decoder, typ reflect.Type, allowEmpty bool) error {
	token, err := d.Token()
	if err != nil {
		return err
	}
	switch typ.Kind() {
	case reflect.Struct:
		if token != json.Delim('{') {
			return fmt.Errorf("expected object")
		}
		allowed := map[string]reflect.Type{}
		required := map[string]bool{}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			k, options, _ := strings.Cut(f.Tag.Get("json"), ",")
			allowed[k] = f.Type
			if options != "omitempty" {
				required[k] = true
			}
		}
		for d.More() {
			key, err := d.Token()
			name, ok := key.(string)
			if err != nil || !ok || allowed[name] == nil {
				return fmt.Errorf("unknown or duplicate field")
			}
			if err := shape(d, allowed[name], name == "description"); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			delete(allowed, name)
			delete(required, name)
		}
		end, err := d.Token()
		if err != nil || end != json.Delim('}') {
			return fmt.Errorf("expected end of object")
		}
		for k := range required {
			return fmt.Errorf("missing %s", k)
		}
	case reflect.Slice:
		if token != json.Delim('[') || !d.More() {
			return fmt.Errorf("expected nonempty list")
		}
		for i := 0; d.More(); i++ {
			if i >= 4 {
				return fmt.Errorf("too many items")
			}
			if err := shape(d, typ.Elem(), false); err != nil {
				return err
			}
		}
		end, err := d.Token()
		if err != nil || end != json.Delim(']') {
			return fmt.Errorf("expected end of list")
		}
	case reflect.String:
		if value, ok := token.(string); !ok || !allowEmpty && value == "" {
			return fmt.Errorf("expected string")
		}
	default:
		return fmt.Errorf("unsupported field")
	}
	return nil
}
