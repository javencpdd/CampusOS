// Package mcp exposes a small stdio server backed exclusively by the
// machine HTTP interface. It has no database, cookie or admin access.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/platform/outbound"
)

var (
	errUnavailable = errors.New("campus library unavailable")
	errInvalid     = errors.New("invalid tool arguments")
	tokenPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{32,256}$`)
)

type Client struct{ base, token string }

func New(root, token string) (*Client, error) {
	origin, err := outbound.Target(root)
	if err != nil || strings.TrimSuffix(root, "/") != origin || !tokenPattern.MatchString(token) {
		return nil, errors.New("invalid MCP configuration")
	}
	return &Client{base: origin + "/api/machines/library", token: token}, nil
}

func (c *Client) request(ctx context.Context, path string, in, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	h := http.Header{"Authorization": {"Bearer " + c.token}, "Accept": {"application/json"}}
	var res outbound.Response
	var err error
	if in == nil {
		res, err = outbound.Get(ctx, c.base, h, 4096)
	} else {
		data, e := json.Marshal(in)
		if e != nil {
			return errInvalid
		}
		h.Set("Content-Type", "application/json")
		res, err = outbound.Post(ctx, c.base+path, data, h, 256<<10)
	}
	media, _, parseErr := mime.ParseMediaType(res.ContentType)
	if err != nil || res.Status != 200 || parseErr != nil || media != "application/json" || !object(res.Body) || json.Unmarshal(res.Body, out) != nil {
		return errUnavailable
	}
	return nil
}

func object(raw []byte) bool {
	data := bytes.TrimSpace(raw)
	return len(data) > 1 && data[0] == '{' && json.Valid(data)
}

func (c *Client) tools(ctx context.Context) (any, error) {
	var cfg api.Tools
	if err := c.request(ctx, "", nil, &cfg); err != nil {
		return nil, err
	}
	list := []tool{searchTool}
	if cfg.AllowRead {
		list = append(list, openTool)
	}
	return map[string]any{"tools": list}, nil
}
