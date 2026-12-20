package richtext

import (
	"encoding/json"
	"time"
)

func normalizeJSON(input json.RawMessage) json.RawMessage {
	trimmed := string(input)
	if trimmed == "" || trimmed == "null" {
		return json.RawMessage(`{}`)
	}
	return input
}

func cloneArticle(article *Article) *Article {
	if article == nil {
		return nil
	}
	clone := *article
	clone.ContentJSON = append(json.RawMessage(nil), normalizeJSON(article.ContentJSON)...)
	clone.Attachments = make([]ArticleAttachment, len(article.Attachments))
	if article.Attachments == nil {
		clone.Attachments = nil
	}
	for i := range article.Attachments {
		clone.Attachments[i] = *cloneAttachment(&article.Attachments[i])
	}
	if article.PublishedAt != nil {
		at := *article.PublishedAt
		clone.PublishedAt = &at
	}
	clone.RenderHTML = RenderArticleHTML(clone.SanitizedHTML)
	return &clone
}

func cloneUserAsset(asset *UserAsset) *UserAsset {
	if asset == nil {
		return nil
	}
	clone := *asset
	if asset.TrashedAt != nil {
		value := *asset.TrashedAt
		clone.TrashedAt = &value
	}
	if asset.DeletedAt != nil {
		value := *asset.DeletedAt
		clone.DeletedAt = &value
	}
	return &clone
}

func cloneAttachment(item *ArticleAttachment) *ArticleAttachment {
	if item == nil {
		return nil
	}
	clone := *item
	clone.Asset = *cloneUserAsset(&item.Asset)
	return &clone
}

func cloneInvocation(item *PluginUIInvocation) *PluginUIInvocation {
	if item == nil {
		return nil
	}
	clone := *item
	if item.OpenedAt != nil {
		value := *item.OpenedAt
		clone.OpenedAt = &value
	}
	if item.RevokedAt != nil {
		value := *item.RevokedAt
		clone.RevokedAt = &value
	}
	return &clone
}

func cloneAsset(asset *Asset) *Asset {
	if asset == nil {
		return nil
	}
	clone := *asset
	if clone.CreatedAt.IsZero() {
		clone.CreatedAt = time.Now().UTC()
	}
	return &clone
}
