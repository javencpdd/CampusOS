package richtext

import (
	"errors"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
	requestutil "github.com/campusos/CampusOS/pkg/request"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const richTextAssetFormSlack = int64(64 * 1024)

func (h *Handler) UploadAsset(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后再上传文章图片。")
		return
	}
	maxBytes := h.svc.MaxAssetBytes()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+richTextAssetFormSlack)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeRichTextAssetUploadError(c, ErrAssetTooLarge, maxBytes, 0)
			return
		}
		response.ErrorWithDetails(c, http.StatusBadRequest, 10001, "请选择要上传的文章图片。", richTextAssetUploadDetails(maxBytes, 0))
		return
	}
	if fileHeader.Size > maxBytes {
		writeRichTextAssetUploadError(c, ErrAssetTooLarge, maxBytes, fileHeader.Size)
		return
	}
	if form := c.Request.MultipartForm; form != nil {
		defer form.RemoveAll()
		valid := len(form.File) == 1 && len(form.File["file"]) == 1
		for key, values := range form.Value {
			valid = valid && (key == "thread_id" || key == "article_content_id") && len(values) == 1
		}
		if !valid {
			response.Error(c, http.StatusBadRequest, 10001, "图片请求包含无效字段，请重新选择后重试。")
			return
		}
	}
	file, err := fileHeader.Open()
	if err != nil {
		response.Error(c, http.StatusBadRequest, 10001, "无法读取所选图片文件，请重新选择后再试。")
		return
	}
	defer file.Close()

	asset, err := h.svc.UploadAssetForPrincipal(c.Request.Context(), file, c.PostForm("thread_id"), c.PostForm("article_content_id"), h.readPrincipal(c))
	if err != nil {
		writeRichTextAssetUploadError(c, err, maxBytes, fileHeader.Size)
		return
	}
	response.Success(c, asset)
}

func (h *Handler) ListMyAssets(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后查看已上传的文章图片。")
		return
	}
	items, err := h.svc.ListInlineImagesForPrincipal(c.Request.Context(), h.readPrincipal(c))
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	response.Success(c, gin.H{"items": items, "limit": 200})
}

func (h *Handler) ServeAsset(c *gin.Context) {
	var resolve identityport.SessionPrincipalResolver
	if c.GetHeader("Authorization") != "" {
		resolve = h.readPrincipal(c)
	}
	image, err := h.svc.ReadInlineImageForPrincipal(c.Request.Context(), c.Param("user_id"), c.Param("filename"), c.Query("thread_id"), c.Query("store"), resolve)
	if err != nil {
		writeRichTextError(c, err)
		return
	}
	corestorage.ServeCheckedImage(c, image)
}

func (h *Handler) ListUserAssets(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后查看个人附件。 ")
		return
	}
	limit := 0
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			response.Error(c, http.StatusBadRequest, 73002, "每页附件数量须为 1–200 的整数，请修改 limit 参数后重试。")
			return
		}
		limit = parsed
	}
	_ = userID
	page, err := h.svc.UserAssetPageForPrincipal(c.Request.Context(), c.Query("status"), c.Query("cursor"), limit, h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Success(c, page)
}

func (h *Handler) DownloadMyUserAsset(c *gin.Context) {
	userID, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后下载个人附件。")
		return
	}
	_ = userID
	opened, err := h.svc.OpenUserAssetForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writePersonalAssetError(c, err)
		return
	}
	h.serveOpenedAttachment(c, opened, false)
}

func (h *Handler) TrashUserAsset(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后移入回收站。 ")
		return
	}
	if !assetMutationNoBody(c) {
		return
	}
	ack, err := h.svc.TrashUserAssetForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Success(c, ack)
}

func (h *Handler) RestoreUserAsset(c *gin.Context) {
	_, _, ok := currentUser(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, 20001, "请先登录后恢复附件。 ")
		return
	}
	if !assetMutationNoBody(c) {
		return
	}
	ack, err := h.svc.RestoreUserAssetForPrincipal(c.Request.Context(), c.Param("id"), h.readPrincipal(c))
	if err != nil {
		writeAttachmentError(c, err, 0)
		return
	}
	response.Success(c, ack)
}

func assetMutationNoBody(c *gin.Context) bool {
	if c.Request.Body == nil {
		return true
	}
	var first [1]byte
	n, err := c.Request.Body.Read(first[:])
	if n != 0 || err != io.EOF {
		response.Error(c, http.StatusBadRequest, 10001, "附件状态请求无需请求体，请刷新后重试。")
		return false
	}
	return true
}

// AssetGovernanceSummary exposes only aggregate counts and bytes. It is an
// Admin operator view, never a user-file listing or live database browser.
func (h *Handler) AssetGovernanceSummary(c *gin.Context) {
	if !assetMutationNoBody(c) {
		return
	}
	summary, err := h.svc.AssetGovernanceSummaryForPrincipal(c.Request.Context(), h.adminPrincipal(c))
	if err != nil {
		writeAssetGovernanceError(c, err)
		return
	}
	response.Success(c, summary)
}

func (h *Handler) AdminQuarantineUserAsset(c *gin.Context) {
	h.assetAdminLifecycle(c, "quarantine")
}

func (h *Handler) AdminRestoreQuarantinedUserAsset(c *gin.Context) {
	h.assetAdminLifecycle(c, "restore")
}

func (h *Handler) assetAdminLifecycle(c *gin.Context, operation string) {
	proof := h.adminPrincipal(c)
	if _, err := proof(c.Request.Context()); err != nil {
		writeAssetGovernanceError(c, err)
		return
	}
	var req AssetAdminLifecycleRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 73002, "资产治理请求无效，请只填写 1 至 500 个字符的原因。")
		return
	}
	ack, err := h.svc.AdminAssetLifecycleForPrincipal(c.Request.Context(), c.Param("id"), operation, req.Reason, proof)
	if err != nil {
		writeAssetGovernanceError(c, err)
		return
	}
	response.Success(c, ack)
}

func (h *Handler) AdminPreviewUserAssetPurge(c *gin.Context) {
	if !assetMutationNoBody(c) {
		return
	}
	preview, err := h.svc.PreviewAssetPurgeForPrincipal(c.Request.Context(), c.Param("id"), h.adminPrincipal(c))
	if err != nil {
		writeAssetGovernanceError(c, err)
		return
	}
	response.Success(c, preview)
}

func (h *Handler) AdminPurgeUserAsset(c *gin.Context) {
	proof := h.adminPrincipal(c)
	if _, err := proof(c.Request.Context()); err != nil {
		writeAssetGovernanceError(c, err)
		return
	}
	var req AssetGovernanceActionRequest
	if err := requestutil.BindJSONStrict(c, &req); err != nil {
		response.Error(c, http.StatusBadRequest, 73002, "清除请求无效，请填写原因并确认附件标识。")
		return
	}
	if strings.TrimSpace(req.ConfirmAssetID) != c.Param("id") {
		response.Error(c, http.StatusBadRequest, 73002, "二次确认失败：确认的附件标识必须与待清除附件一致。")
		return
	}
	ack, err := h.svc.AdminPurgeAssetForPrincipal(c.Request.Context(), c.Param("id"), req.Reason, proof)
	if err != nil {
		writeAssetGovernanceError(c, err)
		return
	}
	response.Success(c, ack)
}
