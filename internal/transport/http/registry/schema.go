package registry

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Schema is the subset of JSON Schema used for typed HTTP messages.
// Closed objects ensure clients cannot set fields owned by a handler.
type Schema struct {
	Type                 string             `json:"type"`
	Format               string             `json:"format,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty"`
	Required             []string           `json:"required,omitempty"`
	Items                *Schema            `json:"items,omitempty"`
	AdditionalProperties *bool              `json:"additionalProperties,omitempty"`
}

type Empty struct{}

func schema(t reflect.Type, seen map[reflect.Type]bool) (*Schema, error) {
	if t == reflect.TypeFor[Empty]() {
		return nil, nil
	}
	if seen[t] {
		return nil, fmt.Errorf("recursive HTTP type %s", t)
	}
	seen[t] = true
	defer delete(seen, t)
	switch t {
	case reflect.TypeFor[time.Time]():
		return &Schema{Type: "string", Format: "date-time"}, nil
	case reflect.TypeFor[uuid.UUID]():
		return &Schema{Type: "string", Format: "uuid"}, nil
	}
	switch t.Kind() {
	case reflect.String:
		return &Schema{Type: "string"}, nil
	case reflect.Bool:
		return &Schema{Type: "boolean"}, nil
	case reflect.Int, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint32, reflect.Uint64:
		return &Schema{Type: "integer"}, nil
	case reflect.Float32, reflect.Float64:
		return &Schema{Type: "number"}, nil
	case reflect.Slice:
		inner, err := schema(t.Elem(), seen)
		if err != nil {
			return nil, err
		}
		if inner == nil {
			return nil, errors.New("array of empty type")
		}
		return &Schema{Type: "array", Items: inner}, nil
	case reflect.Struct:
		no := false
		result := &Schema{Type: "object", Properties: map[string]*Schema{}, AdditionalProperties: &no}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name, options, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "-" {
				continue
			}
			if !f.IsExported() {
				return nil, fmt.Errorf("hidden transport field %s.%s", t, f.Name)
			}
			fieldType := f.Type
			// PATCH distinguishes omission from an explicitly supplied empty
			// string, array or object. JSON null is always rejected by shape.
			if options == "omitempty" && name != "" && fieldType.Kind() == reflect.Pointer {
				fieldType = fieldType.Elem()
			}
			child, err := schema(fieldType, seen)
			if err != nil {
				return nil, err
			}
			if child == nil {
				return nil, fmt.Errorf("unexpected empty field %s.%s", t, f.Name)
			}
			if f.Anonymous && name == "" && child.Type == "object" {
				for k, v := range child.Properties {
					if result.Properties[k] != nil {
						return nil, fmt.Errorf("duplicate field %s", k)
					}
					result.Properties[k] = v
				}
				result.Required = append(result.Required, child.Required...)
				continue
			}
			if name == "" || result.Properties[name] != nil || options != "" && options != "omitempty" {
				return nil, fmt.Errorf("missing or ambiguous JSON field %s.%s", t, f.Name)
			}
			result.Properties[name] = child
			if options != "omitempty" {
				result.Required = append(result.Required, name)
			}
		}
		if len(result.Properties) == 0 {
			return nil, fmt.Errorf("no declared properties for %s", t)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unsupported HTTP type %s", t)
	}
}
