package outbound

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"time"
)

// ErrUnknown deliberately discards network and provider diagnostics that
// may include a URL, header or response body. A failure need not imply the
// receiver did nothing, so this adapter never retries.
var ErrUnknown = errors.New("outbound response unconfirmed")

type Response struct {
	Status      int
	ContentType string
	Body        []byte
}

func Post(ctx context.Context, target string, payload []byte, headers http.Header, limit int64) (Response, error) {
	return exchange(ctx, http.MethodPost, target, payload, headers, limit)
}

// Head checks a fixed endpoint without submitting a delivery.
func Head(ctx context.Context, target string, headers http.Header) (int, error) {
	res, err := exchange(ctx, http.MethodHead, target, nil, headers, 1)
	return res.Status, err
}

// Get reads metadata from the same approved origin with identical response limits.
func Get(ctx context.Context, target string, headers http.Header, limit int64) (Response, error) {
	return exchange(ctx, http.MethodGet, target, nil, headers, limit)
}

func exchange(ctx context.Context, method, target string, payload []byte, headers http.Header, limit int64) (Response, error) {
	if _, err := Target(target); err != nil || limit < 1 || limit > 1<<20 {
		return Response{}, ErrTarget
	}
	if _, ok := ctx.Deadline(); !ok {
		return Response{}, ErrTarget
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(payload))
	if err != nil {
		return Response{}, ErrTarget
	}
	req.Header = headers.Clone()
	req.GetBody = nil
	transport := &http.Transport{
		DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 32 << 10,
		TLSHandshakeTimeout: 5 * time.Second,
		// No environment proxy, connection reuse or implicit HTTP/2 replay.
		Protocols: &http.Protocols{},
	}
	transport.Protocols.SetHTTP1(true)
	// RoundTrip makes exactly one exchange and never follows Location.
	res, err := transport.RoundTrip(req)
	if err != nil {
		return Response{}, ErrUnknown
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return Response{}, ErrUnknown
	}
	return Response{Status: res.StatusCode, ContentType: res.Header.Get("Content-Type"), Body: data}, nil
}
