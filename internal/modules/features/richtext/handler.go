package richtext

import (
	"context"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/pkg/auth"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc              *Service
	contentAdmission contentAdmission
	verifier         identityport.SessionVerifier
	strength         identityport.SessionStrengthReader
	adminAuthority   identityport.AdminSessionAuthorityReader
}

func (h *Handler) SetSessionProof(verifier identityport.SessionVerifier, strength identityport.SessionStrengthReader) {
	h.verifier, h.strength = verifier, strength
}

func (h *Handler) SetAdminSessionAuthority(reader identityport.AdminSessionAuthorityReader) {
	h.adminAuthority = reader
}

func (h *Handler) adminPrincipal(c *gin.Context) identityport.SessionPrincipalResolver {
	id := c.GetString("admin_account_id")
	claims := &auth.JWTClaims{UserID: id, SessionID: c.GetString("session_id"), AuthVersion: c.GetInt64("auth_version"), TokenType: auth.AccessTokenType}
	return func(ctx context.Context) (identityport.PrincipalContext, error) {
		if id == "" || c.GetString("user_id") != id {
			return identityport.PrincipalContext{}, identityport.ErrAdminSessionPrincipalUnavailable
		}
		return identityport.ResolveAdminSessionPrincipal(ctx, h.adminAuthority, claims)
	}
}

func (h *Handler) readPrincipal(c *gin.Context) identityport.SessionPrincipalResolver {
	claims := &auth.JWTClaims{UserID: c.GetString("user_id"), SessionID: c.GetString("session_id"), AuthVersion: c.GetInt64("auth_version"), TokenType: auth.AccessTokenType}
	return func(ctx context.Context) (identityport.PrincipalContext, error) {
		return identityport.ResolveUserSessionPrincipal(ctx, h.verifier, h.strength, claims)
	}
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Status(c *gin.Context) {
	response.Success(c, h.svc.Status())
}

func currentUser(c *gin.Context) (string, string, bool) {
	rawID, ok := c.Get("user_id")
	if !ok {
		return "", "", false
	}
	id, ok := rawID.(string)
	if !ok || id == "" {
		return "", "", false
	}
	displayName := "Anonymous"
	if rawName, ok := c.Get("nickname"); ok {
		if name, ok := rawName.(string); ok && name != "" {
			displayName = name
		}
	}
	if displayName == "Anonymous" {
		if rawName, ok := c.Get("username"); ok {
			if name, ok := rawName.(string); ok && name != "" {
				displayName = name
			}
		}
	}
	return id, displayName, true
}
