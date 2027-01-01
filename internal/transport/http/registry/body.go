package registry

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"

	"github.com/google/uuid"
)

var errShape = errors.New("invalid JSON shape")

// Validate the exact wire shape before decoding typed values. The standard
// library alone accepts alternate field casing, duplicate keys and nulls.
func shape(d *json.Decoder, s *Schema) error {
	token, err := d.Token()
	if err != nil {
		return err
	}
	switch s.Type {
	case "object":
		if token != json.Delim('{') {
			return errShape
		}
		seen := make(map[string]bool, len(s.Properties))
		for d.More() {
			key, err := d.Token()
			name, ok := key.(string)
			if err != nil || !ok || seen[name] || s.Properties[name] == nil {
				return errShape
			}
			seen[name] = true
			if err := shape(d, s.Properties[name]); err != nil {
				return err
			}
		}
		if end, err := d.Token(); err != nil || end != json.Delim('}') {
			return errShape
		}
		for _, required := range s.Required {
			if !seen[required] {
				return errShape
			}
		}
	case "array":
		if token != json.Delim('[') {
			return errShape
		}
		for d.More() {
			if err := shape(d, s.Items); err != nil {
				return err
			}
		}
		if end, err := d.Token(); err != nil || end != json.Delim(']') {
			return errShape
		}
	case "string":
		value, ok := token.(string)
		if !ok {
			return errShape
		}
		if s.Format == "uuid" {
			id, err := uuid.Parse(value)
			if err != nil || id.String() != value {
				return errShape
			}
		}
	case "number", "integer":
		v, ok := token.(json.Number)
		if !ok {
			return errShape
		}
		if s.Type == "integer" {
			if _, err := v.Int64(); err != nil {
				return errShape
			}
		}
	case "boolean":
		if _, ok := token.(bool); !ok {
			return errShape
		}
	default:
		return errShape
	}
	return nil
}

func decode[I any](r *http.Request, op Operation, body *I) error {
	if upload, ok := any(body).(*Upload); ok {
		return decodeStream(r, op, upload)
	}
	if op.Input == nil {
		if r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
			return BadInput
		}
		if op.Query != nil {
			return decodeQuery(r.URL.RawQuery, op.Query, body)
		}
		return nil
	}
	typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || typ != "application/json" || r.Header.Get("Content-Encoding") != "" {
		return Unsupported
	}
	if r.ContentLength > op.MaxBytes {
		return TooLarge
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, op.MaxBytes+1))
	if err != nil {
		return BadInput
	}
	if int64(len(data)) > op.MaxBytes {
		return TooLarge
	}
	if !utf8.Valid(data) {
		return BadInput
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := shape(decoder, op.Input); err != nil {
		return BadInput
	}
	if _, err := decoder.Token(); err != io.EOF {
		return BadInput
	}
	if err := json.Unmarshal(data, body); err != nil {
		return BadInput
	}
	return nil
}
