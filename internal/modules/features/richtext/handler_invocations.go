package richtext

import (
	requestutil "github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (h *Handler) CreatePDFInvocation(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后预览 PDF 附件。 ")
		return
	}
	var req PluginUIInvocationRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "预览请求无效，请重新打开附件。 ")
		return
	}
	threadID := strings.TrimSpace(c.Query("thread_id"))
	if req.PluginKey != "" || req.ResourceType != "" || req.SurfaceID != "" {
		invocation, err := h.svc.CreateInvocationForPrincipal(c.Request.Context(), req, h.readPrincipal(c))
		if err != nil {
			writeAttachmentError(c, err, 0)
			return
		}
		response.Created(c, invocation)
		return
	}
	if threadID == "" {
		response.Error(c, http.StatusBadRequest, 73002, "预览请求缺少文章标识。 ")
		return
	}
	invocation, err := h.svc.CreateInvocationForPrincipal(c.Request.Context(), PluginUIInvocationRequest{PluginKey: PDFViewerPluginKey, SurfaceID: PDFViewerSurfaceID, ResourceType: InvocationContextArticleAttachment, ThreadID: threadID, ResourceID: req.AttachmentID, Presentation: req.Presentation}, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Created(c, invocation)
}

func (h *Handler) CreatePersonalAssetPDFInvocation(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后预览个人 PDF 附件。")
		return
	}
	var req PersonalAssetPDFInvocationRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 73002, "预览请求无效，请返回个人空间后重新打开附件。")
		return
	}
	invocation, err := h.svc.CreateInvocationForPrincipal(c.Request.Context(), PluginUIInvocationRequest{PluginKey: PDFViewerPluginKey, SurfaceID: PDFViewerSurfaceID, ResourceType: InvocationContextPersonalAsset, ResourceID: c.Param("id"), Presentation: req.Presentation}, h.readPrincipal(c))
	if err != nil {
		writePersonalAssetError(c, err)
		return
	}
	response.Created(c, invocation)
}

func (h *Handler) GetPDFInvocation(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后打开 PDF 预览。 ")
		return
	}
	opened, invocation, err := h.svc.OpenInvocationForPrincipal(c.Request.Context(), c.Param("id"), false, h.readPrincipal(c))
	attachment := &opened.Attachment
	if opened.Reader != nil {
		_ = opened.Reader.Close()
	}
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	resourceID := invocation.AssetID
	if invocation.ContextKind == InvocationContextPersonalDocument {
		resourceID = invocation.PersonalDocumentID
	}
	resource := gin.H{"resource_type": invocation.ContextKind, "resource_id": resourceID}
	if invocation.ContextKind == InvocationContextArticleAttachment {
		article, err := h.svc.store.GetArticleByContentID(c.Request.Context(), invocation.ArticleContentID)
		if err != nil {
			writeAttachmentError(c, err, 0)
			return
		}
		resource["thread_id"], resource["resource_id"] = article.ThreadID, invocation.AttachmentID
	}
	response.Success(c, gin.H{"invocation": invocation, "attachment": attachment, "resource_context": resource})
}

func (h *Handler) DownloadPDFInvocation(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后下载文件。")
		return
	}
	opened, _, err := h.svc.OpenInvocationForPrincipal(c.Request.Context(), c.Param("id"), true, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	h.serveOpenedAttachment(c, opened, false)
}

func (h *Handler) PDFInvocationContent(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后读取 PDF 内容。 ")
		return
	}
	opened, _, err := h.svc.OpenInvocationForPrincipal(c.Request.Context(), c.Param("id"), false, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	h.serveOpenedAttachment(c, opened, true)
}

func (h *Handler) serveOpenedAttachment(c *gin.Context, opened AttachmentOpen, inline bool) {
	defer opened.Reader.Close()
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后读取附件。")
		return
	}
	release, admitted := h.admitContent(c, userID)
	if !admitted {
		return
	}
	defer release()
	// Bound slow content writers without imposing a global deadline on SSE.
	// Gin exposes its underlying writer through Unwrap; recorders may not.
	controller := http.NewResponseController(c.Writer)
	if err := controller.SetWriteDeadline(time.Now().Add(2 * time.Minute)); err == nil {
		defer controller.SetWriteDeadline(time.Time{})
	}
	reader, ok := opened.Reader.(io.ReadSeeker)
	if !ok {
		response.Error(c, http.StatusServiceUnavailable, 10006, "附件存储暂不支持安全范围读取，请下载文件后查看。 ")
		return
	}
	if inline && opened.Attachment.Asset.MimeType != "application/pdf" {
		response.Error(c, http.StatusBadRequest, 73002, "该附件格式不支持在线预览，请下载后使用本地软件打开。 ")
		return
	}
	c.Header("Content-Type", opened.Attachment.Asset.MimeType)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	if opened.Object.SHA256 != "" {
		c.Header("ETag", strconv.Quote(opened.Object.SHA256))
	}
	disposition := "attachment"
	if inline {
		disposition = "inline"
	}
	c.Header("Content-Disposition", disposition+`; filename="`+safeDownloadName(opened.Attachment.DisplayName)+`"`)
	http.ServeContent(c.Writer, c.Request, safeDownloadName(opened.Attachment.DisplayName), opened.Object.UpdatedAt, reader)
}
