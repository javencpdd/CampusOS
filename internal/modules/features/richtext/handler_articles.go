package richtext

import (
	requestutil "github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func (h *Handler) CreateDraft(c *gin.Context) {
	userID, displayName, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "unauthorized")
		return
	}
	var req SaveArticleRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "invalid request: "+err.Error())
		return
	}
	_ = userID
	result, err := h.svc.CreateDraftForPrincipal(c.Request.Context(), displayName, req, h.readPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Created(c, result)
}

func (h *Handler) UpdateDraft(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "unauthorized")
		return
	}
	var req SaveArticleRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "invalid request: "+err.Error())
		return
	}
	_ = userID
	result, err := h.svc.UpdateDraftForPrincipal(c.Request.Context(), c.Param("id"), req, h.readPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *Handler) Publish(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "unauthorized")
		return
	}
	_ = userID
	result, err := h.svc.PublishForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *Handler) Offline(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "unauthorized")
		return
	}
	_ = userID
	result, err := h.svc.OfflineForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *Handler) Delete(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "unauthorized")
		return
	}
	_ = userID
	if err := h.svc.DeleteForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c)); err != nil {
		writeRichTextError(c, err)
		return
	}
	response.NoContent(c)
}

func articleGovernanceReason(c *gin.Context, fallback string) (string, bool) {
	reason := fallback
	if c.Request.ContentLength != 0 {
		var req struct {
			Reason string `json:"reason"`
		}
		if err := requestutil.BindJSONStrict(c, &req); err != nil {
			response.Error(c, http.StatusBadRequest, 10001, "invalid moderation request: "+err.Error())
			return "", false
		}
		if strings.TrimSpace(req.Reason) == "" {
			response.Error(c, http.StatusBadRequest, 10001, "moderation reason is required")
			return "", false
		}
		reason = strings.TrimSpace(req.Reason)
	}
	return reason, true
}

func (h *Handler) AdminOffline(c *gin.Context) {
	reason, ok := articleGovernanceReason(c, "administrator marked richtext article offline")
	if !ok {
		return
	}
	result, err := h.svc.AdminGovernanceForPrincipal(c.Request.Context(), c.Param("id"), "take_down", reason, h.adminPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *Handler) AdminRestore(c *gin.Context) {
	reason, ok := articleGovernanceReason(c, "administrator restored richtext article")
	if !ok {
		return
	}
	result, err := h.svc.AdminGovernanceForPrincipal(c.Request.Context(), c.Param("id"), "direct_restore", reason, h.adminPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *Handler) AdminDelete(c *gin.Context) {
	reason, ok := articleGovernanceReason(c, "administrator moved richtext article to trash")
	if !ok {
		return
	}
	if _, err := h.svc.AdminGovernanceForPrincipal(c.Request.Context(), c.Param("id"), "trash", reason, h.adminPrincipal(c)); err != nil {
		writeRichTextError(c, err)
		return
	}
	response.NoContent(c)
}

func (h *Handler) Preview(c *gin.Context) {
	var req PreviewRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "invalid request: "+err.Error())
		return
	}
	result, err := h.svc.Preview(c.Request.Context(), req.ContentHTML)
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, result)
}

func (h *Handler) GetPublished(c *gin.Context) {
	article, err := h.svc.GetArticleForPrincipal(c.Request.Context(), c.Param("id"), nil)
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, article)
}

func (h *Handler) GetMine(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "unauthorized")
		return
	}
	_ = userID
	article, err := h.svc.GetArticleForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, article)
}
