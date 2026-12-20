package httpapi

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/campusos/CampusOS/pkg/request"
	"github.com/gin-gonic/gin"
)

func TestRequestLimitsPreserveUploadAndRejectOversizeIdentity(t *testing.T) {
	r := gin.New()
	r.Use(requestBodyLimits(time.Second))
	r.POST("/api/v1/auth/login", func(c *gin.Context) {
		var body struct{ Password string }
		if err := request.BindIdentityJSON(c, &body, false); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusNoContent)
	})
	r.POST("/api/v1/richtext/articles/:id/attachments/upload", func(c *gin.Context) {
		n, err := io.Copy(io.Discard, c.Request.Body)
		if err != nil || n != 2<<20 {
			t.Errorf("upload got %d bytes: %v", n, err)
		}
		c.Status(http.StatusNoContent)
	})
	payload := `{"password":"` + strings.Repeat("x", 2<<20) + `"}`
	for _, tc := range []struct {
		name    string
		path    string
		body    string
		chunked bool
		status  int
	}{
		{"ordinary login", "/api/v1/auth/login", `{"password":"owned-fixture"}`, false, 204},
		{"large content length", "/api/v1/auth/login", payload, false, 413},
		{"large chunked JSON", "/api/v1/auth/login", payload, true, 400},
		{"allowed attachment", "/api/v1/richtext/articles/12/attachments/upload", strings.Repeat("a", 2<<20), true, 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			if tc.chunked {
				req.ContentLength = -1
				req.TransferEncoding = []string{"chunked"}
			}
			res := httptest.NewRecorder()
			r.ServeHTTP(res, req)
			if res.Code != tc.status {
				t.Fatalf("status = %d, want %d", res.Code, tc.status)
			}
		})
	}
}

func TestRequestLimitStopsSlowBodyRead(t *testing.T) {
	r := gin.New()
	r.Use(requestBodyLimits(100 * time.Millisecond))
	r.POST("/api/v1/auth/login", func(c *gin.Context) {
		var body struct{ Password string }
		if err := request.BindIdentityJSON(c, &body, false); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusNoContent)
	})
	server := httptest.NewServer(r)
	defer server.Close()
	host := strings.TrimPrefix(server.URL, "http://")
	conn, err := net.DialTimeout("tcp", host, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(conn, "POST /api/v1/auth/login HTTP/1.1\r\nHost: %s\r\nContent-Length: 32\r\nConnection: close\r\n\r\n{\"", host)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("partial body returned %d", res.StatusCode)
	}
}
