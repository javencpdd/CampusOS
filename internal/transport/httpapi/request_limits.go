package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
)

const uploadBodyLimit int64 = 66 << 20

func requestBodyLimits(ordinaryDeadline time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		r := c.Request
		if r.Body == nil || r.Body == http.NoBody {
			c.Next()
			return
		}
		limit, upload := requestBodyLimit(c.FullPath(), r.Method)
		if r.ContentLength > limit {
			response.ErrorWithDetails(c, http.StatusRequestEntityTooLarge, 10001, "请求体超过大小限制", gin.H{"max_bytes": limit})
			c.Abort()
			return
		}
		r.Body = http.MaxBytesReader(c.Writer, r.Body, limit)
		if !upload {
			// The server's ReadTimeout bounds uploads. Shorten only ordinary
			// request-body reads so streaming responses have no write deadline.
			_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Now().Add(ordinaryDeadline))
		}
		c.Next()
	}
}

func requestBodyLimit(route, method string) (bytes int64, upload bool) {
	if method == http.MethodPost {
		switch route {
		case "/api/v1/admin/plugin-v5/packages",
			"/api/v1/spaces/me/avatar",
			"/api/v1/spaces/me/styles/packs/validate",
			"/api/v1/spaces/me/styles/packs/apply",
			"/api/v1/home/style-packs/validate",
			"/api/v1/home/style-packs/apply",
			"/api/v1/home/logo",
			"/api/v1/documents/upload",
			"/api/v1/schedule/me/import",
			"/api/v1/content/assets/images",
			"/api/v1/richtext/assets",
			"/api/v1/richtext/articles/:id/attachments/upload":
			return uploadBodyLimit, true
		case "/api/v1/web-companion/result":
			return 1500000, false
		}
	}
	if strings.HasPrefix(route, "/api/v1/auth/") {
		return request.IdentityJSONLimit, false
	}
	return request.OrdinaryJSONLimit, false
}
