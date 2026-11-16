package dbbackup

import (
	"context"
	"crypto/subtle"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/pkg/apperror"
	"github.com/campusos/CampusOS/pkg/auth"
	"github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service  *Service
	sessions identityport.AdminSessionAuthorityReader
}

func NewHandler(service *Service, sessions identityport.AdminSessionAuthorityReader) *Handler {
	return &Handler{service, sessions}
}
func (h *Handler) resolver(c *gin.Context) identityport.SessionPrincipalResolver {
	claims := &auth.JWTClaims{UserID: c.GetString("admin_account_id"), SessionID: c.GetString("session_id"), AuthVersion: c.GetInt64("auth_version"), TokenType: auth.AccessTokenType}
	return func(ctx context.Context) (identityport.PrincipalContext, error) {
		return identityport.ResolveAdminSessionPrincipal(ctx, h.sessions, claims)
	}
}
func backupError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrMFA):
		response.ErrorDescriptor(c, apperror.IdentityMFAStepUpRequired, nil)
	case errors.Is(err, identityport.ErrAdminSessionPrincipalUnavailable):
		response.ErrorDescriptor(c, apperror.AuthInvalidToken, nil)
	case errors.Is(err, ErrConflict), errors.Is(err, identityport.ErrPolicyFactsChanged):
		response.Error(c, 409, 10001, "备份策略已变更或已有任务运行，请刷新后重试")
	case errors.Is(err, ErrInvalid):
		response.Error(c, 400, 10001, "备份参数或文件校验无效")
	case errors.Is(err, ErrDenied), errors.Is(err, identityport.ErrGovernanceAuthorityUnavailable):
		response.Error(c, 403, 10001, "当前管理员无权执行此备份操作")
	default:
		response.Error(c, 503, 10001, "备份服务未就绪或操作未确认，请刷新检查状态；检查目录权限和 PostgreSQL 客户端版本")
	}
}
func (h *Handler) ready(c *gin.Context, write bool) bool {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	if h == nil || h.service == nil {
		backupError(c, ErrUnavailable)
		return false
	}
	if c.Request.URL.RawQuery != "" {
		backupError(c, ErrInvalid)
		return false
	}
	if write {
		cookie, e := c.Cookie("campusos_admin_csrf")
		header := c.GetHeader("X-Admin-CSRF-Token")
		if e != nil || len(cookie) < 16 || len(cookie) > 256 || subtle.ConstantTimeCompare([]byte(cookie), []byte(header)) != 1 {
			backupError(c, ErrDenied)
			return false
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	}
	return true
}
func (h *Handler) Read(c *gin.Context) {
	if !h.ready(c, false) {
		return
	}
	v, e := h.service.Read(c.Request.Context(), h.resolver(c))
	if e != nil {
		backupError(c, e)
		return
	}
	response.Success(c, v)
}
func (h *Handler) Update(c *gin.Context) {
	if !h.ready(c, true) {
		return
	}
	var input Policy
	if request.BindJSONStrict(c, &input) != nil {
		backupError(c, ErrInvalid)
		return
	}
	v, e := h.service.Update(c.Request.Context(), h.resolver(c), input)
	if e != nil {
		backupError(c, e)
		return
	}
	response.Success(c, v)
}
func (h *Handler) Run(c *gin.Context) {
	if !h.ready(c, true) {
		return
	}
	var input RunRequest
	if request.BindJSONStrict(c, &input) != nil {
		backupError(c, ErrInvalid)
		return
	}
	v, e := h.service.Run(c.Request.Context(), h.resolver(c), input)
	if e != nil {
		backupError(c, e)
		return
	}
	response.Success(c, v)
}
func (h *Handler) Export(c *gin.Context) {
	if !h.ready(c, true) {
		return
	}
	var input ExportRequest
	if request.BindJSONStrict(c, &input) != nil {
		backupError(c, ErrInvalid)
		return
	}
	file, check, e := h.service.OpenExport(c.Request.Context(), h.resolver(c), input)
	if e != nil {
		backupError(c, e)
		return
	}
	defer file.Close()
	i, e := file.Stat()
	if e != nil {
		backupError(c, ErrUnavailable)
		return
	}
	if e = check(c.Request.Context()); e != nil {
		backupError(c, e)
		return
	}
	name, _ := slotName(input.Slot)
	c.Header("Content-Type", "application/x-tar")
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Header("Content-Length", strconv.FormatInt(i.Size(), 10))
	buffer := make([]byte, 64<<10)
	last := time.Now()
	for {
		if c.Request.Context().Err() != nil {
			return
		}
		if time.Since(last) > time.Second {
			if check(c.Request.Context()) != nil {
				return
			}
			last = time.Now()
		}
		n, e := file.Read(buffer)
		if n > 0 {
			if _, writeErr := c.Writer.Write(buffer[:n]); writeErr != nil {
				return
			}
		}
		if e == io.EOF {
			return
		}
		if e != nil {
			return
		}
	}
}
