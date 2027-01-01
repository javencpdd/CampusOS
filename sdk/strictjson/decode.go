// Package strictjson reads bounded, closed JSON schemas shared by author tools and the server.
// Supported shapes are non-empty strings, integers, booleans, arrays and tagged structs.
package strictjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"
)

var ErrInvalid = errors.New("invalid JSON shape")

// Decode rejects unknown, case-variant, duplicate, missing and null fields.
// Only optional keys tagged omitempty can be omitted. The caller limits input bytes.
func Decode[T any](data []byte, maxItems int) (T, error) {
	var out T
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if !utf8.Valid(data) || !shape(d, reflect.TypeFor[T](), maxItems) {
		return out, ErrInvalid
	}
	if _, err := d.Token(); err != io.EOF || json.Unmarshal(data, &out) != nil {
		var zero T
		return zero, ErrInvalid
	}
	return out, nil
}

func shape(d *json.Decoder, t reflect.Type, limit int) bool {
	token, err := d.Token()
	if err != nil {
		return false
	}
	switch t.Kind() {
	case reflect.Struct:
		if token != json.Delim('{') {
			return false
		}
		fields := make(map[string]reflect.StructField, t.NumField())
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			fields[name] = f
		}
		for d.More() {
			k, err := d.Token()
			name, ok := k.(string)
			f, found := fields[name]
			if err != nil || !ok || !found || !shape(d, f.Type, limit) {
				return false
			}
			delete(fields, name)
		}
		for _, f := range fields {
			if !strings.HasSuffix(f.Tag.Get("json"), ",omitempty") {
				return false
			}
		}
		end, err := d.Token()
		return err == nil && end == json.Delim('}')
	case reflect.Slice:
		if token != json.Delim('[') {
			return false
		}
		for i := 0; d.More(); i++ {
			if i >= limit || !shape(d, t.Elem(), limit) {
				return false
			}
		}
		end, err := d.Token()
		return err == nil && end == json.Delim(']')
	case reflect.String:
		s, ok := token.(string)
		return ok && s != "" && !strings.ContainsRune(s, utf8.RuneError)
	case reflect.Int, reflect.Int32, reflect.Int64:
		_, ok := token.(json.Number)
		return ok
	case reflect.Bool:
		_, ok := token.(bool)
		return ok
	default:
		return false
	}
}
