package richtext

import (
	"context"
	"time"
)

type Store interface {
	AssetBindingAuthorityReader
	CreateArticle(ctx context.Context, article *Article) error
	UpdateArticle(ctx context.Context, article *Article) error
	GetArticleByThreadID(ctx context.Context, threadID string) (*Article, error)
	GetArticleByContentID(ctx context.Context, articleID string) (*Article, error)
	SaveAsset(ctx context.Context, asset *Asset) error
	ListAssets(ctx context.Context, threadID string) ([]*Asset, error)
	ListAssetsByUploader(ctx context.Context, uploaderID string) ([]*Asset, error)
	CreateUserAsset(ctx context.Context, asset *UserAsset) error
	GetUserAsset(ctx context.Context, assetID string) (*UserAsset, error)
	ListUserAssetsByOwner(ctx context.Context, ownerID string, statuses []string, queries ...AssetPageQuery) ([]*UserAsset, error)
	TransitionUserAsset(ctx context.Context, assetID, ownerID string, from []string, status string, audit AssetLifecycleAudit) error
	DeleteUserAsset(ctx context.Context, assetID, ownerID string) error
	CreateAttachment(ctx context.Context, attachment *ArticleAttachment) error
	GetAttachment(ctx context.Context, articleID, attachmentID string) (*ArticleAttachment, error)
	ListAttachments(ctx context.Context, articleID string) ([]ArticleAttachment, error)
	UpdateAttachmentDisplayName(ctx context.Context, articleID, attachmentID, displayName string) error
	RemoveAttachment(ctx context.Context, articleID, attachmentID string) error
	ReorderAttachments(ctx context.Context, articleID string, attachmentIDs []string) error
	AssetReferenceCount(ctx context.Context, assetID string) (int, error)
	AssetGovernanceSummary(ctx context.Context, now time.Time) (AssetGovernanceSummary, error)
	CreateInvocation(ctx context.Context, invocation *PluginUIInvocation) error
	GetInvocation(ctx context.Context, invocationID string) (*PluginUIInvocation, error)
	MarkInvocationOpened(ctx context.Context, invocationID, userID string) error
	PruneInvocations(ctx context.Context, before time.Time, limit int) (int64, error)
}
