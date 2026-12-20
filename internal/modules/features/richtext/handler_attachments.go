package richtext

import (
	"context"
	"errors"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
	requestutil "github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"strings"
)

const richTextAttachmentFormSlack = int64(64 * 1024)

func (h *Handler) UploadAttachment(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后再上传文章附件。 ")
		return
	}
	resolve := h.readPrincipal(c)
	if resolve == nil {
		writeAttachmentError(c, identityport.ErrUserSessionPrincipalUnavailable, 0)
		return
	}
	principal, err := resolve(c.Request.Context())
	if err != nil || principal.Validate() != nil || principal.Actor.Kind != "user" || principal.Audience != "user" {
		writeAttachmentError(c, identityport.ErrUserSessionPrincipalUnavailable, 0)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxArticleAttachmentBytes+richTextAttachmentFormSlack)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeAttachmentError(c, ErrAssetTooLarge, 0)
			return
		}
		response.ErrorWithDetails(c, http.StatusBadRequest, 73002, "请选择要上传的文章附件。", attachmentLimits())
		return
	}
	if form := c.Request.MultipartForm; form != nil {
		defer form.RemoveAll()
		if len(form.Value) != 0 || len(form.File) != 1 || len(form.File["file"]) != 1 {
			response.Error(c, http.StatusBadRequest, 10001, "附件请求只能包含一个文件，请重新选择后重试。")
			return
		}
	}
	if fileHeader.Size <= 0 || fileHeader.Size > MaxArticleAttachmentBytes {
		writeAttachmentError(c, ErrAssetTooLarge, fileHeader.Size)
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 73002, "无法读取所选附件文件，请重新选择后再试。 ")
		return
	}
	defer file.Close()
	attachment, err := h.svc.UploadAttachmentForPrincipal(c.Request.Context(), c.Param("id"), fileHeader.Filename, fileHeader.Header.Get("Content-Type"), fileHeader.Size, file, resolve)
	if err != nil {
		writeAttachmentError(c, err, fileHeader.Size)
		return
	}
	response.Created(c, attachment)
}

func (h *Handler) BindAttachment(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后再添加文章附件。 ")
		return
	}
	var req AttachmentBindRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "附件请求无效，请检查资源后重试。 ")
		return
	}
	attachment, err := h.svc.AttachExistingForPrincipal(c.Request.Context(), c.Param("id"), req.AssetID, req.DisplayName, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Created(c, attachment)
}

func (h *Handler) AttachPersonalDocument(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后再从个人文档添加文章附件。")
		return
	}
	var req PersonalDocumentAttachmentRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "个人文档附件请求无效，请重新选择文件后重试。")
		return
	}
	attachment, err := h.svc.AttachPersonalDocumentForPrincipal(c.Request.Context(), c.Param("id"), req.DocumentID, req.DisplayName, h.readPrincipal(c))
	if err != nil {
		writePersonalDocumentAttachmentError(c, err)
		return
	}
	response.Created(c, attachment)
}

func (h *Handler) ListAttachments(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后查看文章附件。 ")
		return
	}
	_ = userID
	items, err := h.svc.ListAttachmentsForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Success(c, gin.H{"items": items, "limit": MaxArticleAttachmentCount})
}

func (h *Handler) RemoveAttachment(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后移除文章附件。 ")
		return
	}
	if c.Request.Body != nil {
		var extra [1]byte
		if n, err := c.Request.Body.Read(extra[:]); n != 0 || err != io.EOF {
			response.Error(c, http.StatusBadRequest, 10001, "移除附件请求不能包含正文。")
			return
		}
	}
	if err := h.svc.RemoveAttachmentForPrincipal(c.Request.Context(), c.Param("id"), c.Param("attachment_id"), h.readPrincipal(c)); err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.NoContent(c)
}

func (h *Handler) RenameAttachment(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后修改附件名称。")
		return
	}
	var req AttachmentUpdateRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "附件名称无效，请输入 1 至 255 个字符。")
		return
	}
	ack, err := h.svc.RenameAttachmentForPrincipal(c.Request.Context(), c.Param("id"), c.Param("attachment_id"), req.DisplayName, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Success(c, ack)
}

func (h *Handler) ReorderAttachments(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后调整附件顺序。 ")
		return
	}
	var req AttachmentReorderRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "附件排序请求无效。 ")
		return
	}
	ack, err := h.svc.ReorderAttachmentsForPrincipal(c.Request.Context(), c.Param("id"), req.AttachmentIDs, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Success(c, ack)
}

func (h *Handler) DownloadAttachment(c *gin.Context) { h.serveAttachment(c, false) }

func (h *Handler) ContentAttachment(c *gin.Context) { h.serveAttachment(c, true) }

func (h *Handler) serveAttachment(c *gin.Context, inline bool) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后访问文章附件。 ")
		return
	}
	_ = userID
	opened, err := h.svc.OpenAttachmentForPrincipal(c.Request.Context(), c.Param("id"), c.Param("attachment_id"), h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	h.serveOpenedAttachment(c, opened, inline)
}

func safeDownloadName(value string) string {
	value = strings.ReplaceAll(strings.TrimSpace(value), `"`, "'")
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	if value == "" {
		return "attachment"
	}
	return value
}

func attachmentLimits() gin.H {
	return gin.H{"accepted_extensions": []string{".pdf", ".mp3", ".mp4", ".doc", ".docx", ".xls", ".xlsx", ".zip", ".rar"},
		"max_file_bytes": MaxArticleAttachmentBytes, "max_attachment_count": MaxArticleAttachmentCount, "max_total_bytes": MaxArticleAttachmentTotalBytes}
}

type attachmentUsageReader interface {
	Usage(context.Context, string) (corestorage.ObjectUsage, error)
}

func attachmentObjectUsage(objects corestorage.ObjectPort, owner string) (corestorage.ObjectUsage, error) {
	reader, ok := objects.(attachmentUsageReader)
	if !ok {
		return corestorage.ObjectUsage{}, errors.New("attachment object usage is unavailable")
	}
	return reader.Usage(context.Background(), owner)
}
