package richtext

import (
	"errors"
	"fmt"

	communityport "github.com/campusos/CampusOS/internal/modules/core/community/port"
	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
	"github.com/campusos/CampusOS/pkg/apperror"
	"github.com/campusos/CampusOS/pkg/response"
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

func writeAttachmentError(c *gin.Context, err error, providedBytes int64, usages ...corestorage.ObjectUsage) {
	if errors.Is(err, ErrAttachmentCompensationPending) || errors.Is(err, corestorage.ErrObjectCompensationPending) {
		response.Error(c, http.StatusServiceUnavailable, 73001, "附件未保存成功，临时文件清理尚未完成，请稍后检查容量再重试。")
		return
	}
	if writeReadProofError(c, err) {
		return
	}
	details := attachmentLimits()
	if providedBytes > 0 {
		details["provided_bytes"] = providedBytes
	}
	var usage *corestorage.ObjectUsage
	if len(usages) > 0 {
		usage = &usages[0]
		details["used_bytes"] = usage.UsedBytes
		details["quota_bytes"] = usage.QuotaBytes
		details["remaining_bytes"] = usage.RemainingBytes
	}
	switch {
	case errors.Is(err, ErrAttachmentLimit), errors.Is(err, ErrAssetTooLarge):
		response.ErrorWithDetails(c, http.StatusRequestEntityTooLarge, 73002, fmt.Sprintf("附件超过限制：单个文件最大 %s，每篇文章最多 %d 个附件。", formatRichTextAssetBytes(MaxArticleAttachmentBytes), MaxArticleAttachmentCount), details)
	case errors.Is(err, ErrAttachmentAlreadyBound):
		response.Error(c, http.StatusConflict, 73002, "该附件已经添加到当前文章，无需重复添加。")
	case errors.Is(err, ErrAttachmentTotalSize):
		response.ErrorWithDetails(c, http.StatusConflict, 73002, fmt.Sprintf("文章附件总大小不能超过 %s，请移除部分附件后重试。", formatRichTextAssetBytes(MaxArticleAttachmentTotalBytes)), details)
	case errors.Is(err, ErrAttachmentType):
		response.ErrorWithDetails(c, http.StatusBadRequest, 73002, "附件格式不受支持。允许 PDF、MP3、MP4、DOC/DOCX、XLS/XLSX、ZIP、RAR；可执行文件和脚本不允许上传。", details)
	case errors.Is(err, ErrAttachmentContent):
		response.ErrorWithDetails(c, http.StatusBadRequest, 73002, "附件内容与扩展名或声明类型不一致，可能已损坏或存在安全风险。请重新导出后上传。", details)
	case errors.Is(err, ErrAssetQuotaExceeded):
		message := "个人空间剩余容量不足，无法保存附件。请清理文件或联系管理员扩容后重试。"
		if usage != nil {
			message = fmt.Sprintf("个人空间剩余容量不足：已用 %s / 配额 %s，剩余 %s。请清理文件或联系管理员扩容后重试。", formatRichTextAssetBytes(usage.UsedBytes), formatRichTextAssetBytes(usage.QuotaBytes), formatRichTextAssetBytes(usage.RemainingBytes))
		}
		response.ErrorWithDetails(c, http.StatusConflict, 73002, message, details)
	case errors.Is(err, ErrAssetReferenced):
		response.Error(c, http.StatusConflict, 73002, "该附件仍被图文文章引用，不能移入回收站。请先从所有文章中移除它。")
	case errors.Is(err, ErrInvocationExpired), errors.Is(err, ErrInvocationNotFound):
		response.Error(c, http.StatusGone, 73004, "PDF 预览已过期、被撤销或当前无权访问。请返回文章或个人空间后重新打开。")
	case errors.Is(err, ErrInvocationPresentation):
		response.Error(c, http.StatusBadRequest, 73002, "预览展示方式无效，请使用弹窗、抽屉、全屏或新标签页重新打开。")
	case errors.Is(err, ErrPluginDisabled):
		response.Error(c, http.StatusServiceUnavailable, 73001, "PDF 预览插件当前未启用。你仍可下载有权访问的附件后使用本地阅读器打开。")
	case errors.Is(err, ErrPluginAuthorization):
		message := "PDF 预览尚未获得所需授权。请在插件中心确认个人数据用途，或联系管理员授予 PDF Viewer 权限。"
		var authorizationErr *PDFViewerAuthorizationError
		if errors.As(err, &authorizationErr) && strings.TrimSpace(authorizationErr.Message) != "" {
			message = authorizationErr.Message
		}
		response.Error(c, http.StatusForbidden, 73003, message)
	case errors.Is(err, ErrPermissionDenied):
		response.Error(c, http.StatusForbidden, 73003, "当前无权访问该文章附件。")
	case errors.Is(err, ErrAttachmentNotFound), errors.Is(err, ErrAssetNotFound), errors.Is(err, ErrArticleNotFound), errors.Is(err, communityport.ErrThreadNotFound):
		response.Error(c, http.StatusNotFound, 73004, "文章或个人附件不存在、已下架或当前无权访问。")
	default:
		writeRichTextError(c, err)
	}
}

func writePersonalDocumentAttachmentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrAssetNotFound), errors.Is(err, ErrPermissionDenied):
		response.Error(c, http.StatusNotFound, 73004, "个人文档不存在、已移入回收站，或当前无权添加。")
	case errors.Is(err, ErrAttachmentType):
		response.Error(c, http.StatusBadRequest, 73002, "该个人文档不能作为文章附件。目前仅支持 PDF 或 DOCX。")
	case errors.Is(err, ErrAssetUnavailable):
		response.Error(c, http.StatusServiceUnavailable, 10006, "个人文档存储暂不可用，请稍后重试。")
	default:
		writeAttachmentError(c, err, 0)
	}
}

func writePersonalAssetError(c *gin.Context, err error) {
	if writeReadProofError(c, err) {
		return
	}
	switch {
	case errors.Is(err, ErrAssetNotFound), errors.Is(err, ErrPermissionDenied):
		// Do not reveal whether an asset ID belongs to another user.
		response.Error(c, http.StatusNotFound, 73004, "个人附件不存在、已删除或当前无权访问。")
	case errors.Is(err, ErrAttachmentType):
		response.Error(c, http.StatusBadRequest, 73002, "该个人附件不是 PDF，暂不支持在线预览。")
	case errors.Is(err, ErrInvocationPresentation):
		response.Error(c, http.StatusBadRequest, 73002, "预览展示方式无效，请使用弹窗、抽屉、全屏或新标签页重新打开。")
	case errors.Is(err, ErrPluginDisabled):
		response.Error(c, http.StatusServiceUnavailable, 73001, "PDF 预览插件当前未启用。你仍可下载自己的个人附件后使用本地阅读器打开。")
	case errors.Is(err, ErrPluginAuthorization):
		message := "PDF 预览尚未获得读取你个人空间文件的授权。请在插件中心确认授权，或联系管理员授予 PDF Viewer 权限。"
		var authorizationErr *PDFViewerAuthorizationError
		if errors.As(err, &authorizationErr) && strings.TrimSpace(authorizationErr.Message) != "" {
			message = authorizationErr.Message
		}
		response.Error(c, http.StatusForbidden, 73003, message)
	case errors.Is(err, ErrAssetUnavailable):
		response.Error(c, http.StatusServiceUnavailable, 10006, "个人附件存储暂不可用，请稍后重试。")
	default:
		writeRichTextError(c, err)
	}
}

func writeAssetGovernanceError(c *gin.Context, err error) {
	if errors.Is(err, ErrAssetPurgePending) {
		response.Error(c, http.StatusServiceUnavailable, 73001, "清除尚未完成，附件保持不可用；请稍后重新确认并重试。")
		return
	}
	if writeReadProofError(c, err) {
		return
	}
	switch {
	case errors.Is(err, ErrPermissionDenied):
		response.Error(c, http.StatusForbidden, 73003, "无权执行资产治理；请确认当前权限并完成 MFA 验证。")
	case errors.Is(err, ErrAssetPurgeIneligible), errors.Is(err, ErrAssetReferenced):
		response.Error(c, http.StatusConflict, 73002, "该附件当前不满足清除条件：请确认它已在回收站或隔离状态，且不存在文章引用。")
	case errors.Is(err, ErrAssetNotFound):
		response.Error(c, http.StatusNotFound, 73004, "附件不存在，已删除，或当前无法执行治理操作。")
	case errors.Is(err, ErrAssetInvalid):
		response.Error(c, http.StatusBadRequest, 73002, "附件治理请求无效，请检查原因和附件标识后重试。")
	default:
		response.Error(c, http.StatusServiceUnavailable, 10006, "附件治理操作暂未完成。附件保持不可公开访问，请检查存储服务后重试。")
	}
}

func writeRichTextError(c *gin.Context, err error) {
	if writeReadProofError(c, err) {
		return
	}
	switch {
	case errors.Is(err, ErrArticleFactsConflict), errors.Is(err, communityport.ErrGovernanceCommandConflict):
		response.ErrorDescriptor(c, apperror.ResourceConflict, nil)
	case errors.Is(err, ErrArticleFactsUnavailable), errors.Is(err, communityport.ErrGovernanceCommandUnavailable), errors.Is(err, identityport.ErrGovernanceAuthorityUnavailable):
		response.Error(c, 503, 50001, "当前文章治理校验暂不可用，请稍后重试。")
	case errors.Is(err, communityport.ErrGovernanceCommandDenied):
		response.Error(c, 403, 73003, "无权执行该文章操作；管理员请先完成当前 MFA 验证。")
	case errors.Is(err, identityport.ErrResourcePolicyUnknownAction):
		response.ErrorDescriptor(c, apperror.RequestInvalid, nil)
	case errors.Is(err, communityport.ErrAuthorCommandUnavailable), errors.Is(err, identityport.ErrPolicyDecisionMismatch):
		response.Error(c, 503, 50001, "当前文章操作校验暂不可用，请稍后重试")
	case errors.Is(err, communityport.ErrAuthorCommandDenied):
		response.ErrorDescriptor(c, apperror.PermissionDenied, nil)
	case errors.Is(err, communityport.ErrAuthorCommandInvalid):
		response.ErrorDescriptor(c, apperror.RequestInvalid, nil)
	case errors.Is(err, ErrPluginDisabled):
		response.Error(c, http.StatusForbidden, 73001, "图文文章功能当前未启用。")
	case errors.Is(err, ErrInvalidArticle):
		response.Error(c, http.StatusBadRequest, 73002, "图文文章请求无效，请检查标题、正文和发布状态后重试。")
	case errors.Is(err, ErrAssetInvalid):
		response.Error(c, http.StatusBadRequest, 73002, "文章图片请求无效，请重新选择图片后再试。")
	case errors.Is(err, ErrAssetTooLarge):
		response.Error(c, http.StatusRequestEntityTooLarge, 73002, "文章图片超过单文件大小限制，请压缩或裁剪后重试。")
	case errors.Is(err, ErrAssetQuotaExceeded):
		response.Error(c, http.StatusConflict, 73002, "个人空间剩余容量不足，无法保存文章图片。请清理文件或联系管理员扩容后重试。")
	case errors.Is(err, ErrAssetUnsupported):
		response.Error(c, http.StatusBadRequest, 73002, "图片格式不受支持，请上传 PNG、JPEG、GIF 或 WebP 图片。")
	case errors.Is(err, corestorage.ErrImageDimensions):
		response.Error(c, http.StatusBadRequest, 73002, richTextAssetDimensionMessage(err))
	case errors.Is(err, ErrPermissionDenied):
		response.Error(c, http.StatusForbidden, 73003, "无权操作该图文文章。")
	case errors.Is(err, ErrArticleNotFound), errors.Is(err, ErrAssetNotFound):
		response.Error(c, http.StatusNotFound, 73004, "图文文章或图片不存在，或当前无权访问。")
	default:
		response.WriteError(c, err)
	}
}

func writeReadProofError(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, ErrAssetBindingFactsUnavailable):
		response.Error(c, http.StatusServiceUnavailable, 73001, "附件校验暂不可用，请稍后重试。")
		return true
	case errors.Is(err, identityport.ErrUserSessionPrincipalUnavailable), errors.Is(err, identityport.ErrAdminSessionPrincipalUnavailable):
		response.ErrorDescriptor(c, apperror.AuthInvalidToken, nil)
		return true
	case errors.Is(err, identityport.ErrPolicyFactsChanged), errors.Is(err, identityport.ErrResourcePolicyFactsChanged):
		response.ErrorDescriptor(c, apperror.ResourceConflict, nil)
		return true
	}
	return false
}

func writeRichTextAssetUploadError(c *gin.Context, err error, maxBytes, providedBytes int64) {
	if errors.Is(err, corestorage.ErrInlineImageCleanupPending) {
		response.Error(c, http.StatusServiceUnavailable, 73001, "图片清理尚未完成，请稍后重试。")
		return
	}
	if writeReadProofError(c, err) {
		return
	}
	switch {
	case errors.Is(err, ErrPermissionDenied), errors.Is(err, communityport.ErrAuthorCommandDenied):
		response.ErrorDescriptor(c, apperror.PermissionDenied, nil)
	case errors.Is(err, ErrAssetUnavailable), errors.Is(err, communityport.ErrAuthorCommandUnavailable):
		response.Error(c, http.StatusServiceUnavailable, 73001, "图片上传校验暂不可用，请稍后重试。")
	case errors.Is(err, ErrAssetTooLarge):
		response.ErrorWithDetails(c, http.StatusRequestEntityTooLarge, 73002,
			fmt.Sprintf("文章图片文件过大：单个文件最大 %s，请压缩或裁剪后重试。", formatRichTextAssetBytes(maxBytes)),
			richTextAssetUploadDetails(maxBytes, providedBytes))
	case errors.Is(err, ErrAssetUnsupported):
		response.ErrorWithDetails(c, http.StatusBadRequest, 73002,
			"图片格式不受支持，请上传 PNG、JPEG、GIF 或 WebP 图片。",
			richTextAssetUploadDetails(maxBytes, providedBytes))
	case errors.Is(err, corestorage.ErrImageDimensions):
		response.ErrorWithDetails(c, http.StatusBadRequest, 73002,
			richTextAssetDimensionMessage(err), richTextAssetDimensionDetails(err, maxBytes, providedBytes))
	case errors.Is(err, ErrAssetQuotaExceeded):
		response.ErrorWithDetails(c, http.StatusConflict, 73002,
			"个人空间剩余容量不足，无法保存文章图片。请删除不需要的文件，或联系管理员提高空间配额后重试。",
			richTextAssetUploadDetails(maxBytes, providedBytes))
	case errors.Is(err, ErrAssetInvalid):
		response.Error(c, http.StatusBadRequest, 73002, "文章图片请求无效，请重新选择图片后再试。")
	default:
		response.WriteError(c, err)
	}
}

func richTextAssetUploadDetails(maxBytes, providedBytes int64) gin.H {
	details := gin.H{
		"accepted_types":            []string{"image/png", "image/jpeg", "image/gif", "image/webp"},
		"max_bytes":                 maxBytes,
		"auto_resize_max_dimension": corestorage.DefaultImageMaxDimension,
		"max_decoded_pixels":        corestorage.MaxDecodedImagePixels,
	}
	if providedBytes > 0 {
		details["provided_bytes"] = providedBytes
	}
	return details
}

func richTextAssetDimensionDetails(err error, maxBytes, providedBytes int64) gin.H {
	details := richTextAssetUploadDetails(maxBytes, providedBytes)
	var dimensions *corestorage.ImageDimensionError
	if errors.As(err, &dimensions) && dimensions != nil {
		details["width"] = dimensions.Width
		details["height"] = dimensions.Height
		details["max_decoded_pixels"] = dimensions.MaxPixels
	}
	return details
}

func richTextAssetDimensionMessage(err error) string {
	var dimensions *corestorage.ImageDimensionError
	if errors.As(err, &dimensions) && dimensions != nil && dimensions.Width > 0 && dimensions.Height > 0 {
		return fmt.Sprintf("图片分辨率为 %d × %d，超过 %d 万像素的安全处理上限。请裁剪或缩小图片后再上传；JPEG/PNG 的最长边超过 %dpx 时会自动压缩。", dimensions.Width, dimensions.Height, dimensions.MaxPixels/10_000, corestorage.DefaultImageMaxDimension)
	}
	return fmt.Sprintf("图片分辨率超过 %d 万像素的安全处理上限。请裁剪或缩小图片后再上传；JPEG/PNG 的最长边超过 %dpx 时会自动压缩。", corestorage.MaxDecodedImagePixels/10_000, corestorage.DefaultImageMaxDimension)
}

func formatRichTextAssetBytes(value int64) string {
	if value >= 1024*1024 && value%(1024*1024) == 0 {
		return fmt.Sprintf("%d MB", value/(1024*1024))
	}
	if value >= 1024 && value%1024 == 0 {
		return fmt.Sprintf("%d KB", value/1024)
	}
	return fmt.Sprintf("%d B", value)
}
