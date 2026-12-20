package request

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// OrdinaryJSONLimit accommodates the editor's maximum escaped text and
// metadata. Large binary or base64 transfers use dedicated handlers.
const OrdinaryJSONLimit int64 = 1 << 20
const IdentityJSONLimit int64 = 4 << 10

// BindJSONStrict decodes one JSON object, rejects unknown fields and then runs
// the same struct validation used by Gin. Dynamic object endpoints should keep
// using their own schema-aware decoder instead.
func BindJSONStrict(c *gin.Context, target interface{}) error {
	return bindJSONStrict(c, target, false, OrdinaryJSONLimit)
}

// BindJSONStrictOptional applies the strict decoder when a body is present and
// accepts an empty body for endpoints whose metadata is optional.
func BindJSONStrictOptional(c *gin.Context, target interface{}) error {
	return bindJSONStrict(c, target, true, OrdinaryJSONLimit)
}

func BindIdentityJSON(c *gin.Context, target interface{}, optional bool) error {
	return bindJSONStrict(c, target, optional, IdentityJSONLimit)
}

func bindJSONStrict(c *gin.Context, target interface{}, optional bool, limit int64) error {
	if c.Request.ContentLength > limit {
		return &http.MaxBytesError{Limit: limit}
	}
	if c.Request.Body == nil {
		if optional {
			return nil
		}
		return io.EOF
	}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if optional && err == io.EOF {
			return nil
		}
		return err
	}
	var trailing interface{}
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return fmt.Errorf("request body must contain exactly one JSON value")
		}
		return fmt.Errorf("invalid trailing JSON: %w", err)
	}
	return binding.Validator.ValidateStruct(target)
}
