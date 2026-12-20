// Package threadfeature shares HTTP mechanics for Community-backed Features.
// Each Feature keeps its route methods, DTOs, policies and error translator.
package threadfeature

import (
	"context"
	"errors"
	"strings"

	"github.com/campusos/CampusOS/internal/modules/core/community/domain"
	communityport "github.com/campusos/CampusOS/internal/modules/core/community/port"
	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/pkg/apperror"
	"github.com/campusos/CampusOS/pkg/auth"
	requestutil "github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
)

type PrincipalFactory func(*gin.Context) identityport.SessionPrincipalResolver
type ErrorWriter func(*gin.Context, error)

func CurrentUser(c *gin.Context) (string, string, bool) {
	rawID, ok := c.Get("user_id")
	if !ok {
		return "", "", false
	}
	userID, ok := rawID.(string)
	if !ok || strings.TrimSpace(userID) == "" {
		return "", "", false
	}
	name := c.GetString("nickname")
	if strings.TrimSpace(name) == "" {
		name = c.GetString("username")
	}
	return userID, name, true
}

// UserPrincipalResolver captures only middleware-owned claims. Authority is reloaded
// through Identity when the Feature/Core invokes the returned resolver.
func UserPrincipalResolver(c *gin.Context, verifier identityport.SessionVerifier, strength identityport.SessionStrengthReader) identityport.SessionPrincipalResolver {
	claims := &auth.JWTClaims{UserID: c.GetString("user_id"), SessionID: c.GetString("session_id"), AuthVersion: c.GetInt64("auth_version"), TokenType: auth.AccessTokenType}
	return func(ctx context.Context) (identityport.PrincipalContext, error) {
		return identityport.ResolveUserSessionPrincipal(ctx, verifier, strength, claims)
	}
}

func requireUser(c *gin.Context) (string, bool) {
	_, name, ok := CurrentUser(c)
	if !ok {
		response.ErrorDescriptor(c, apperror.AuthRequired, nil)
	}
	return name, ok
}

func ListPublic[Rows any](c *gin.Context, list func(context.Context, domain.ThreadListFilter) (Rows, int64, error), writeError ErrorWriter) {
	page, pageSize, ok := response.ParsePagination(c, 20, 100)
	if !ok {
		return
	}
	items, total, err := list(c.Request.Context(), domain.ThreadListFilter{
		Page: page, PageSize: pageSize, CategoryID: strings.TrimSpace(c.Query("category_id")),
		Keyword: strings.TrimSpace(c.Query("keyword")), Tag: strings.TrimSpace(c.Query("tag")),
	})
	if err != nil {
		writeError(c, err)
		return
	}
	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}
	response.List(c, items, &response.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages})
}

func Create[Request, Result any](c *gin.Context, principal PrincipalFactory, create func(context.Context, string, Request, identityport.SessionPrincipalResolver) (Result, error), writeError ErrorWriter) {
	displayName, ok := requireUser(c)
	if !ok {
		return
	}
	var req Request
	if requestutil.BindJSONStrict(c, &req) != nil {
		response.ErrorDescriptor(c, apperror.RequestInvalid, nil)
		return
	}
	result, err := create(c.Request.Context(), displayName, req, principal(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.Created(c, result)
}

func GetMine[Result any](c *gin.Context, principal PrincipalFactory, get func(context.Context, string, identityport.SessionPrincipalResolver) (Result, error), writeError ErrorWriter) {
	if _, ok := requireUser(c); !ok {
		return
	}
	result, err := get(c.Request.Context(), c.Param("id"), principal(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

// Update serves both detail and status DTOs without interpreting either. The
// owning service still chooses its operation, state machine and transaction.
func Update[Request, Result any](c *gin.Context, principal PrincipalFactory, update func(context.Context, string, Request, identityport.SessionPrincipalResolver) (Result, error), writeError ErrorWriter) {
	if _, ok := requireUser(c); !ok {
		return
	}
	var req Request
	if requestutil.BindJSONStrict(c, &req) != nil {
		response.ErrorDescriptor(c, apperror.RequestInvalid, nil)
		return
	}
	result, err := update(c.Request.Context(), c.Param("id"), req, principal(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func WriteError(c *gin.Context, err error, translator *apperror.Translator) {
	switch {
	case errors.Is(err, identityport.ErrUserSessionPrincipalUnavailable):
		response.ErrorDescriptor(c, apperror.AuthInvalidToken, nil)
	case errors.Is(err, identityport.ErrPolicyFactsChanged):
		response.ErrorDescriptor(c, apperror.ResourceConflict, nil)
	case errors.Is(err, communityport.ErrAuthorCommandDenied):
		response.ErrorDescriptor(c, apperror.PermissionDenied, nil)
	case errors.Is(err, communityport.ErrAuthorCommandInvalid):
		response.ErrorDescriptor(c, apperror.RequestInvalid, nil)
	case errors.Is(err, communityport.ErrAuthorCommandUnavailable), errors.Is(err, identityport.ErrPolicyDecisionMismatch):
		response.Error(c, 503, 50001, "当前创建校验暂不可用，请稍后重试")
	default:
		response.WriteError(c, translator.Translate(err))
	}
}
