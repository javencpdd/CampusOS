package http_test

import (
	"bytes"
	"context"
	"fmt"
	"github.com/google/uuid"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	files "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func (s instance) waitForCount(t *testing.T, sql string, want int, args ...any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		var n int
		if err := s.pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == want {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("condition did not settle, got %d want %d", n, want)
		case <-tick.C:
		}
	}
}

func TestPersonalUploadRevokedDuringBody(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	configurePersonal(t, s.owner(t), true)
	b := s.signedIn(t, s.data.Reader)
	device, d := personalDevice(t, b, s.data.Reader, fileGrant())
	_, c := d.exchange(t, fileGrant())
	data := bytes.Repeat([]byte("校园"), 32000)
	reservation := c.reserve(t, personalFileInput(files.Standalone, uuid.Nil, data))
	source, sink := io.Pipe()
	defer sink.Close()
	request, err := http.NewRequestWithContext(t.Context(), "PUT", s.root+personalUploads+"/"+reservation.ID.String()+"/content", source)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("Authorization", "Bearer "+c.key)
	request.ContentLength = int64(len(data))
	status := make(chan int, 1)
	go func() {
		result, err := http.DefaultClient.Do(request)
		if err != nil {
			status <- 0
			return
		}
		defer result.Body.Close()
		io.Copy(io.Discard, result.Body)
		status <- result.StatusCode
	}()
	if _, err := sink.Write(data[:4096]); err != nil {
		t.Fatal(err)
	}
	s.waitForCount(t, `SELECT count(*) FROM assets.objects WHERE id=$1 AND state='writing'`, 1, reservation.ID)
	b.request(t, "DELETE", devicesPath+"/"+device.ID.String(), nil, 204)
	// Complete the stream. The second permission check must abort the staged
	// writer; no bytes can become a readable object, including after cleanup.
	_, _ = sink.Write(data[4096:])
	sink.Close()
	select {
	case result := <-status:
		if result != 401 {
			t.Fatalf("revoked upload returned %d", result)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("revoked writer hung")
	}
	b.usage(t, 0, 0)
	b.request(t, "GET", filePath(reservation.ID), nil, 404)
	s.waitForCount(t, `SELECT count(*) FROM assets.objects WHERE id=$1 AND state IN ('ready','writing','reserved')`, 0, reservation.ID)
}

func TestPersonalRevokeStreamingDownloadAndQuotas(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	owner := s.owner(t)
	data := bytes.Repeat([]byte("abc\n"), 1<<21)
	configurePersonal(t, owner, true, func(policy *api.PersonalBudget) { policy.Concurrent = 1; policy.DailyBytes = int64(2 * len(data)) })
	b := s.signedIn(t, s.data.Author)
	f := b.saveFile(t, "long.txt", data)
	path := personalContent(personalFiles, f.ID, f.Revision)
	_, d := personalDevice(t, b, s.data.Author, fileGrant())
	_, d2 := personalDevice(t, b, s.data.Author, fileGrant())
	grant, first := d.exchange(t, fileGrant())
	_, second := d2.exchange(t, fileGrant())
	// A small receive window creates real backpressure on the server.
	transport := &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		c, err := (&net.Dialer{}).DialContext(ctx, network, address)
		if err != nil {
			return nil, err
		}
		if err := c.(*net.TCPConn).SetReadBuffer(32 << 10); err != nil {
			c.Close()
			return nil, err
		}
		return c, nil
	}}
	defer transport.CloseIdleConnections()
	client := http.Client{Transport: transport, Timeout: 24 * time.Second}
	req, err := http.NewRequestWithContext(t.Context(), "GET", s.root+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+first.key)
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || res.ContentLength != int64(len(data)) {
		t.Fatal("missing attachment", res.StatusCode)
	}
	buf := make([]byte, 4096)
	if _, err = io.ReadFull(res.Body, buf); err != nil || !bytes.Equal(buf, data[:len(buf)]) {
		t.Fatal("missing prefix", err)
	}
	s.waitForCount(t, "SELECT count(*) FROM identity.personal_downloads", 1)
	second.request(t, "GET", path, nil, 429)
	d.request(t, "DELETE", personalBase+"/grants/"+grant.GrantID.String(), nil, 204)
	n, err := io.Copy(io.Discard, res.Body)
	if err == nil || n+int64(len(buf)) >= int64(len(data)) {
		t.Fatalf("download continued after revocation, %v %d", err, n)
	}
	res.Body.Close()
	s.waitForCount(t, "SELECT count(*) FROM identity.personal_downloads", 0)
	first.request(t, "GET", path, nil, 401)
	if !bytes.Equal(second.request(t, "GET", path, nil, 200), data) {
		t.Fatal("unexpected bytes")
	}
	second.request(t, "GET", path, nil, 429)
	state := response[api.PersonalSettings](t, owner, "GET", policyPath, nil, 200)
	if state.Bytes != int64(2*len(data)) || state.Rejected < 2 {
		t.Fatal(fmt.Sprintf("wrong allocation bytes=%d rejected=%d", state.Bytes, state.Rejected))
	}
	s.waitForCount(t, "SELECT count(*) FROM identity.personal_downloads", 0)
}
