package richtext

import (
	"context"
	"encoding/json"
	"fmt"

	communityport "github.com/campusos/CampusOS/internal/modules/core/community/port"
	"github.com/campusos/CampusOS/internal/platform/transaction"
	"github.com/campusos/CampusOS/pkg/idgen"
	"math"
	"sort"
	"sync"
	"time"
)

type MemoryStore struct {
	assetBindingCounter   int64
	assetFacts            map[string]int64
	bindingFacts          map[string]int64
	articleVersionCounter int64
	mu                    sync.RWMutex
	articles              map[string]*Article
	assets                map[string]*Asset
	userAssets            map[string]*UserAsset
	attachments           map[string]*ArticleAttachment
	invocations           map[string]*PluginUIInvocation
	audits                []AssetLifecycleAudit
}

type memoryStoreSnapshot struct {
	AssetFacts        map[string]int64               `json:"asset_facts"`
	BindingFacts      map[string]int64               `json:"binding_facts"`
	ArticleFacts      map[string]articleHiddenFacts  `json:"article_facts"`
	Articles          map[string]*Article            `json:"articles"`
	Assets            map[string]*Asset              `json:"assets"`
	UserAssets        map[string]*UserAsset          `json:"user_assets"`
	Attachments       map[string]*ArticleAttachment  `json:"attachments"`
	Invocations       map[string]*PluginUIInvocation `json:"invocations"`
	InvocationDigests map[string]string              `json:"invocation_digests"`
	Audits            []AssetLifecycleAudit          `json:"audits"`
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		assetFacts:   make(map[string]int64),
		bindingFacts: make(map[string]int64), articles: make(map[string]*Article),
		assets:      make(map[string]*Asset),
		userAssets:  make(map[string]*UserAsset),
		attachments: make(map[string]*ArticleAttachment),
		invocations: make(map[string]*PluginUIInvocation),
	}
}

// Snapshot and Restore let the local profile exercise the same rollback
// contract as PostgreSQL when a RichText command fails after a Thread write.
func (s *MemoryStore) Snapshot() any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	digests := make(map[string]string, len(s.invocations))
	facts := make(map[string]articleHiddenFacts, len(s.articles))
	for id, a := range s.articles {
		facts[id] = articleHiddenFacts{Version: a.FactsVersion, Kind: a.UpdatedActorKind, ID: a.UpdatedActorID}
	}
	for id, v := range s.invocations {
		digests[id] = v.ContextDigest
	}
	payload, err := json.Marshal(memoryStoreSnapshot{AssetFacts: s.assetFacts, BindingFacts: s.bindingFacts, Articles: s.articles, ArticleFacts: facts, Assets: s.assets, UserAssets: s.userAssets, Attachments: s.attachments, Invocations: s.invocations, InvocationDigests: digests, Audits: s.audits})
	if err != nil {
		return []byte(nil)
	}
	return append([]byte(nil), payload...)
}

func (s *MemoryStore) Restore(value any) {
	payload, ok := value.([]byte)
	if !ok || len(payload) == 0 {
		return
	}
	snapshot := memoryStoreSnapshot{}
	if err := json.Unmarshal(payload, &snapshot); err != nil {
		return
	}
	if snapshot.Articles == nil {
		snapshot.Articles = make(map[string]*Article)
	}
	if snapshot.Assets == nil {
		snapshot.Assets = make(map[string]*Asset)
	}
	if snapshot.UserAssets == nil {
		snapshot.UserAssets = make(map[string]*UserAsset)
	}
	if snapshot.Attachments == nil {
		snapshot.Attachments = make(map[string]*ArticleAttachment)
	}
	if snapshot.Invocations == nil {
		snapshot.Invocations = make(map[string]*PluginUIInvocation)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.articles = snapshot.Articles
	for id, a := range s.articles {
		f := snapshot.ArticleFacts[id]
		a.FactsVersion, a.UpdatedActorKind, a.UpdatedActorID = f.Version, f.Kind, f.ID
		if f.Version > s.articleVersionCounter {
			s.articleVersionCounter = f.Version
		}
	}
	s.assets = snapshot.Assets
	s.userAssets = snapshot.UserAssets
	s.attachments = snapshot.Attachments
	s.assetFacts, s.bindingFacts = snapshot.AssetFacts, snapshot.BindingFacts
	s.restoreAssetBindingVersions()
	s.invocations = snapshot.Invocations
	for id, v := range s.invocations {
		v.ContextDigest = snapshot.InvocationDigests[id]
	}
	s.audits = append([]AssetLifecycleAudit(nil), snapshot.Audits...)
}

func (s *MemoryStore) CreateArticle(_ context.Context, article *Article) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	version, err := s.nextArticleVersion()
	if err != nil {
		return err
	}
	normalizeArticleActor(article)
	article.FactsVersion = version
	s.articles[article.ThreadID] = cloneArticle(article)
	return nil
}

func (s *MemoryStore) UpdateArticle(_ context.Context, article *Article) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.articles[article.ThreadID]
	if !ok {
		return ErrArticleNotFound
	}
	return s.updateArticleLocked(article, current)
}

func (s *MemoryStore) GetArticleByThreadID(_ context.Context, threadID string) (*Article, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	article, ok := s.articles[threadID]
	if !ok || article.Status == StatusDeleted {
		return nil, ErrArticleNotFound
	}
	return cloneArticle(article), nil
}

func (s *MemoryStore) GetArticleByContentID(_ context.Context, articleID string) (*Article, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, article := range s.articles {
		if article.ID == articleID && article.Status != StatusDeleted {
			return cloneArticle(article), nil
		}
	}
	return nil, ErrArticleNotFound
}

func (s *MemoryStore) SaveAsset(_ context.Context, asset *Asset) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.assets[asset.ID] = cloneAsset(asset)
	return nil
}

func (s *MemoryStore) ListAssets(_ context.Context, threadID string) ([]*Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []*Asset{}
	for _, asset := range s.assets {
		if asset.ThreadID == threadID {
			items = append(items, cloneAsset(asset))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	return items, nil
}

func (s *MemoryStore) ListAssetsByUploader(_ context.Context, uploaderID string) ([]*Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []*Asset{}
	for _, asset := range s.assets {
		if asset.UploaderID == uploaderID {
			items = append(items, cloneAsset(asset))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	if len(items) > 200 {
		items = items[:200]
	}
	return items, nil
}

func (s *MemoryStore) CreateUserAsset(_ context.Context, asset *UserAsset) error {
	if asset == nil || asset.ID == "" || asset.OwnerID == "" || asset.StorageObjectID == "" {
		return ErrAssetInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.userAssets[asset.ID]; exists {
		return ErrAssetInvalid
	}
	for _, existing := range s.userAssets {
		if existing.StorageObjectID == asset.StorageObjectID {
			return ErrAssetInvalid
		}
	}
	versions, err := s.nextAssetBindingVersions(1)
	if err != nil {
		return err
	}
	s.userAssets[asset.ID] = cloneUserAsset(asset)
	s.assetFacts[asset.ID] = versions[0]
	return nil
}

func (s *MemoryStore) GetUserAsset(_ context.Context, assetID string) (*UserAsset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.userAssets[assetID]
	if !ok {
		return nil, ErrAssetNotFound
	}
	return cloneUserAsset(item), nil
}

func (s *MemoryStore) ListUserAssetsByOwner(_ context.Context, ownerID string, statuses []string, queries ...AssetPageQuery) ([]*UserAsset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]*UserAsset, 0)
	query := assetPageQuery(queries)
	for _, item := range s.userAssets {
		if item.OwnerID == ownerID && containsAssetStatus(statuses, item.Status) {
			if query.BeforeID != "" && (item.UpdatedAt.After(query.BeforeTime) || (item.UpdatedAt.Equal(query.BeforeTime) && !assetIDGreater(query.BeforeID, item.ID))) {
				continue
			}
			items = append(items, cloneUserAsset(item))
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return assetIDGreater(items[i].ID, items[j].ID)
		}
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
	if len(items) > query.Limit {
		items = items[:query.Limit]
	}
	return items, nil
}

func (s *MemoryStore) TransitionUserAsset(_ context.Context, assetID, ownerID string, from []string, status string, audit AssetLifecycleAudit) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.userAssets[assetID]
	if !ok || item.OwnerID != ownerID || !containsAssetStatus(from, item.Status) {
		return ErrAssetNotFound
	}
	if item.Version == math.MaxInt64 {
		return ErrAssetBindingFactsUnavailable
	}
	versions, err := s.nextAssetBindingVersions(1)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	item.Status, item.Version, item.UpdatedAt = status, item.Version+1, now
	s.assetFacts[assetID] = versions[0]
	if status == AssetStatusTrashed {
		item.TrashedAt = &now
	}
	if status == AssetStatusActive {
		item.TrashedAt = nil
	}
	if status == AssetStatusDeleted {
		item.DeletedAt = &now
	}
	if audit.ID == "" {
		audit.ID = fmt.Sprintf("%d", idgen.New())
	}
	if audit.CreatedAt.IsZero() {
		audit.CreatedAt = now
	}
	if audit.ActorType == "" {
		audit.ActorType = "system"
	}
	audit.AssetID = assetID
	s.audits = append(s.audits, audit)
	return nil
}

func (s *MemoryStore) DeleteUserAsset(_ context.Context, assetID, ownerID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.userAssets[assetID]
	if !ok || item.OwnerID != ownerID {
		return ErrAssetNotFound
	}
	for _, attachment := range s.attachments {
		if attachment.AssetID == assetID {
			return ErrAssetReferenced
		}
	}
	delete(s.userAssets, assetID)
	delete(s.assetFacts, assetID)
	return nil
}

func (s *MemoryStore) CreateAttachment(_ context.Context, attachment *ArticleAttachment) error {
	if attachment == nil || attachment.ID == "" {
		return ErrAttachmentNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.attachments[attachment.ID]; ok {
		return ErrAttachmentNotFound
	}
	foundArticle := false
	for _, article := range s.articles {
		if article.ID == attachment.ArticleContentID {
			foundArticle = true
			break
		}
	}
	if !foundArticle {
		return ErrArticleNotFound
	}
	asset, ok := s.userAssets[attachment.AssetID]
	if !ok {
		return ErrAssetNotFound
	}
	count := 0
	var total int64
	nextOrder := 0
	for _, existing := range s.attachments {
		if existing.ArticleContentID != attachment.ArticleContentID {
			continue
		}
		if existing.AssetID == attachment.AssetID {
			return ErrAttachmentAlreadyBound
		}
		count++
		if existingAsset, exists := s.userAssets[existing.AssetID]; exists {
			total += existingAsset.SizeBytes
		}
		if existing.DisplayOrder >= nextOrder {
			nextOrder = existing.DisplayOrder + 1
		}
	}
	if count >= MaxArticleAttachmentCount {
		return ErrAttachmentLimit
	}
	if total+asset.SizeBytes > MaxArticleAttachmentTotalBytes {
		return ErrAttachmentTotalSize
	}
	versions, err := s.nextAssetBindingVersions(1)
	if err != nil {
		return err
	}
	attachment.DisplayOrder = nextOrder
	s.attachments[attachment.ID] = cloneAttachment(attachment)
	s.bindingFacts[attachment.ID] = versions[0]
	return nil
}

func (s *MemoryStore) attachmentLocked(articleID, attachmentID string) (*ArticleAttachment, bool) {
	item, ok := s.attachments[attachmentID]
	return item, ok && item.ArticleContentID == articleID
}

func (s *MemoryStore) GetAttachment(_ context.Context, articleID, attachmentID string) (*ArticleAttachment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.attachmentLocked(articleID, attachmentID)
	if !ok {
		return nil, ErrAttachmentNotFound
	}
	asset, ok := s.userAssets[item.AssetID]
	if !ok {
		return nil, ErrAssetNotFound
	}
	clone := cloneAttachment(item)
	clone.Asset = *cloneUserAsset(asset)
	return clone, nil
}

func (s *MemoryStore) ListAttachments(_ context.Context, articleID string) ([]ArticleAttachment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]ArticleAttachment, 0)
	for _, item := range s.attachments {
		if item.ArticleContentID != articleID {
			continue
		}
		asset, ok := s.userAssets[item.AssetID]
		if !ok {
			continue
		}
		clone := cloneAttachment(item)
		clone.Asset = *cloneUserAsset(asset)
		items = append(items, *clone)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].DisplayOrder < items[j].DisplayOrder })
	return items, nil
}

func (s *MemoryStore) UpdateAttachmentDisplayName(_ context.Context, articleID, attachmentID, displayName string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.attachmentLocked(articleID, attachmentID)
	if !ok {
		return ErrAttachmentNotFound
	}
	if item.DisplayName != displayName {
		versions, err := s.nextAssetBindingVersions(1)
		if err != nil {
			return err
		}
		s.bindingFacts[attachmentID] = versions[0]
	}
	item.DisplayName = displayName
	item.UpdatedAt = time.Now().UTC()
	return nil
}

func (s *MemoryStore) RemoveAttachment(_ context.Context, articleID, attachmentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.attachmentLocked(articleID, attachmentID); !ok {
		return ErrAttachmentNotFound
	}
	delete(s.attachments, attachmentID)
	delete(s.bindingFacts, attachmentID)
	for id, v := range s.invocations {
		if v.ArticleContentID == articleID && v.AttachmentID == attachmentID {
			delete(s.invocations, id)
		}
	}
	return nil
}

func (s *MemoryStore) ReorderAttachments(_ context.Context, articleID string, attachmentIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(attachmentIDs) == 0 {
		return ErrAttachmentNotFound
	}
	if len(attachmentIDs) > MaxArticleAttachmentCount {
		return ErrAttachmentLimit
	}
	count := 0
	for _, a := range s.attachments {
		if a.ArticleContentID == articleID {
			count++
		}
	}
	if count != len(attachmentIDs) {
		return ErrAttachmentNotFound
	}
	seen := map[string]bool{}
	changed := []string{}
	for order, id := range attachmentIDs {
		item, ok := s.attachmentLocked(articleID, id)
		if !ok || seen[id] {
			return ErrAttachmentNotFound
		}
		seen[id] = true
		if item.DisplayOrder != order {
			changed = append(changed, id)
		}
	}
	versions, err := s.nextAssetBindingVersions(len(changed))
	if err != nil {
		return err
	}
	for i, id := range changed {
		s.bindingFacts[id] = versions[i]
	}
	now := time.Now().UTC()
	for order, id := range attachmentIDs {
		s.attachments[id].DisplayOrder = order
		s.attachments[id].UpdatedAt = now
	}
	return nil
}

func (s *MemoryStore) AssetReferenceCount(_ context.Context, assetID string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, attachment := range s.attachments {
		if attachment.AssetID == assetID {
			count++
		}
	}
	return count, nil
}

func (s *MemoryStore) AssetGovernanceSummary(_ context.Context, now time.Time) (AssetGovernanceSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	statusCounts := map[string]AssetStatusSummary{}
	for _, item := range s.userAssets {
		current := statusCounts[item.Status]
		current.Status = item.Status
		current.Count++
		current.SizeBytes += item.SizeBytes
		statusCounts[item.Status] = current
	}
	actionCounts := map[string]AssetActionSummary{}
	for _, item := range s.audits {
		current := actionCounts[item.Action]
		current.Action = item.Action
		current.Count++
		actionCounts[item.Action] = current
	}
	summary := AssetGovernanceSummary{GeneratedAt: now.UTC()}
	for _, item := range statusCounts {
		summary.Statuses = append(summary.Statuses, item)
	}
	for _, item := range actionCounts {
		summary.Actions = append(summary.Actions, item)
	}
	for _, item := range s.invocations {
		if !item.ExpiresAt.After(summary.GeneratedAt) || item.RevokedAt != nil {
			summary.ExpiredInvocations++
		}
	}
	sort.Slice(summary.Statuses, func(i, j int) bool { return summary.Statuses[i].Status < summary.Statuses[j].Status })
	sort.Slice(summary.Actions, func(i, j int) bool { return summary.Actions[i].Action < summary.Actions[j].Action })
	return summary, nil
}

func containsAssetStatus(values []string, candidate string) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func (s *MemoryStore) CreateInvocation(_ context.Context, item *PluginUIInvocation) error {
	if item == nil || item.ID == "" {
		return ErrInvocationNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.invocations[item.ID]; ok {
		return ErrInvocationNotFound
	}
	s.invocations[item.ID] = cloneInvocation(item)
	return nil
}

func (s *MemoryStore) GetInvocation(_ context.Context, invocationID string) (*PluginUIInvocation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.invocations[invocationID]
	if !ok {
		return nil, ErrInvocationNotFound
	}
	return cloneInvocation(item), nil
}

func (s *MemoryStore) MarkInvocationOpened(_ context.Context, invocationID, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.invocations[invocationID]
	if !ok || item.UserID != userID || item.RevokedAt != nil || !item.ExpiresAt.After(time.Now().UTC()) {
		return ErrInvocationExpired
	}
	if item.OpenedAt == nil {
		now := time.Now().UTC()
		item.OpenedAt = &now
	}
	return nil
}

func (s *MemoryStore) LockArticleForAuthorCommand(ctx context.Context, id string) (*Article, error) {
	if !transaction.Active(ctx) {
		return nil, communityport.ErrAuthorCommandUnavailable
	}
	return s.GetArticleByThreadID(ctx, id)
}
