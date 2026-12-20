package richtext

import (
	"context"
	"fmt"

	communityport "github.com/campusos/CampusOS/internal/modules/core/community/port"
	"github.com/campusos/CampusOS/internal/platform/transaction"
	"github.com/campusos/CampusOS/pkg/idgen"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
	"time"
)

type PgStore struct {
	pool *pgxpool.Pool
}

// createAttachmentSQL keeps all string-form IDs explicitly typed at the SQL
// boundary. IDs are strings in the domain model so that the API does not lose
// precision in JavaScript, while PostgreSQL stores them as bigint.
//
// In particular, $2 is also used in hashtextextended. Without the casts in
// the INSERT projection PostgreSQL infers it as text there and rejects the
// insert into article_content_id (bigint) at runtime.
const attachmentAdmissionLockSQL = `SELECT pg_advisory_xact_lock(hashtextextended('richtext-attachment:' || $1::text, 0))`

const createAttachmentSQL = `WITH budget AS (
			SELECT count(*)::int AS attachment_count,
				COALESCE(sum(u.size_bytes), 0)::bigint AS total_bytes,
				COALESCE(max(a.display_order), -1)::int AS max_display_order,
				bool_or(a.asset_id=$3::bigint) AS already_bound
			FROM richtext_article_attachments a
			JOIN user_assets u ON u.id=a.asset_id
			WHERE a.article_content_id=$2::bigint
		)
		INSERT INTO richtext_article_attachments
			(id, article_content_id, asset_id, display_name, display_order, created_at, updated_at)
		SELECT $1::bigint, $2::bigint, $3::bigint, $4, budget.max_display_order+1, $5, $6
		FROM budget
		WHERE budget.attachment_count < $7
			AND budget.total_bytes + $8 <= $9
			AND NOT COALESCE(budget.already_bound, false)
		RETURNING display_order`

func NewPgStore(pool *pgxpool.Pool) *PgStore {
	return &PgStore{pool: pool}
}

func (s *PgStore) db(ctx context.Context) transaction.Executor {
	return transaction.ExecutorFor(ctx, s.pool)
}

func (s *PgStore) CreateArticle(ctx context.Context, article *Article) error {
	normalizeArticleActor(article)
	contentJSON := normalizeJSON(article.ContentJSON)
	err := s.db(ctx).QueryRow(ctx, `INSERT INTO richtext_article_contents (
			id, thread_id, title, summary, cover_url, content_html, content_json, sanitized_html,
			status, created_by, updated_by, published_at, created_at, updated_at, updated_actor_kind, updated_actor_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9, $10, NULLIF($11, '')::bigint, $12, $13, $14, $15, $16) RETURNING facts_version`,
		article.ID, article.ThreadID, article.Title, article.Summary, article.CoverURL,
		article.ContentHTML, string(contentJSON), article.SanitizedHTML, article.Status,
		article.CreatedBy, article.UpdatedBy, article.PublishedAt, article.CreatedAt, article.UpdatedAt, article.UpdatedActorKind, article.UpdatedActorID).Scan(&article.FactsVersion)
	return err
}

func (s *PgStore) UpdateArticle(ctx context.Context, article *Article) error {
	return s.updateArticle(ctx, article, nil)
}

func (s *PgStore) updateArticle(ctx context.Context, article *Article, expected *int64) error {
	normalizeArticleActor(article)
	contentJSON := normalizeJSON(article.ContentJSON)
	query := `UPDATE richtext_article_contents SET
			title=$1,
			summary=$2,
			cover_url=$3,
			content_html=$4,
			content_json=$5::jsonb,
			sanitized_html=$6,
			status=$7,
			updated_by=NULLIF($8, '')::bigint,
			published_at=$9,
			updated_at=$10,
			updated_actor_kind=$12,
			updated_actor_id=$13
		WHERE thread_id=$11 AND deleted_at IS NULL`
	args := []any{
		article.Title, article.Summary, article.CoverURL, article.ContentHTML,
		string(contentJSON), article.SanitizedHTML, article.Status, article.UpdatedBy,
		article.PublishedAt, article.UpdatedAt, article.ThreadID, article.UpdatedActorKind, article.UpdatedActorID}
	if expected != nil {
		query += " AND facts_version=$14"
		args = append(args, *expected)
	}
	query += " RETURNING facts_version"
	err := s.db(ctx).QueryRow(ctx, query, args...).Scan(&article.FactsVersion)
	if err == pgx.ErrNoRows {
		if expected != nil {
			return ErrArticleFactsConflict
		}
		return ErrArticleNotFound
	}
	if err != nil {
		return err
	}
	return nil
}

func (s *PgStore) GetArticleByThreadID(ctx context.Context, threadID string) (*Article, error) {
	if a, ok := s.sourceReadArticle(ctx, threadID); ok {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if a == nil {
			return nil, ErrArticleNotFound
		}
		return a, nil
	}
	return s.getArticle(ctx, `thread_id=$1 AND deleted_at IS NULL`, threadID, false)
}

func (s *PgStore) GetArticleByContentID(ctx context.Context, articleID string) (*Article, error) {
	return s.getArticle(ctx, `id=$1 AND deleted_at IS NULL`, articleID, false)
}

func (s *PgStore) getArticle(ctx context.Context, where string, value string, lock bool) (*Article, error) {
	query := `SELECT id, thread_id, title, summary, cover_url, content_html, content_json,
			sanitized_html, status, created_by, COALESCE(updated_by::text, ''), published_at, created_at, updated_at, facts_version, updated_actor_kind, updated_actor_id
		FROM richtext_article_contents
		WHERE ` + where
	if lock {
		query += " FOR UPDATE"
	}
	row := s.db(ctx).QueryRow(ctx, query, value)
	return scanSourceArticle(row)
}

func scanSourceArticle(row interface{ Scan(...any) error }) (*Article, error) {
	article := &Article{}
	var contentJSON []byte
	err := row.Scan(&article.ID, &article.ThreadID, &article.Title, &article.Summary, &article.CoverURL,
		&article.ContentHTML, &contentJSON, &article.SanitizedHTML, &article.Status, &article.CreatedBy,
		&article.UpdatedBy, &article.PublishedAt, &article.CreatedAt, &article.UpdatedAt, &article.FactsVersion, &article.UpdatedActorKind, &article.UpdatedActorID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	article.ContentJSON = normalizeJSON(contentJSON)
	article.RenderHTML = RenderArticleHTML(article.SanitizedHTML)
	return article, nil
}

func (s *PgStore) SaveAsset(ctx context.Context, asset *Asset) error {
	_, err := s.db(ctx).Exec(ctx, `INSERT INTO richtext_article_assets (
			id, thread_id, article_content_id, uploader_id, file_url, file_name, file_size, mime_type, width, height, created_at
		) VALUES ($1, NULLIF($2, '')::bigint, NULLIF($3, '')::bigint, $4, $5, $6, $7, $8, $9, $10, $11)`,
		asset.ID, asset.ThreadID, asset.ArticleContentID, asset.UploaderID, asset.FileURL,
		asset.FileName, asset.FileSize, asset.MimeType, asset.Width, asset.Height, asset.CreatedAt)
	return err
}

func (s *PgStore) ListAssets(ctx context.Context, threadID string) ([]*Asset, error) {
	rows, err := s.db(ctx).Query(ctx, `SELECT id, COALESCE(thread_id::text, ''), COALESCE(article_content_id::text, ''),
			uploader_id, file_url, file_name, file_size, mime_type, width, height, created_at
		FROM richtext_article_assets
		WHERE thread_id=$1
		ORDER BY created_at DESC`, threadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []*Asset{}
	for rows.Next() {
		item := &Asset{}
		if err := rows.Scan(&item.ID, &item.ThreadID, &item.ArticleContentID, &item.UploaderID,
			&item.FileURL, &item.FileName, &item.FileSize, &item.MimeType, &item.Width, &item.Height,
			&item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ListAssetsByUploader is an owner-scoped media inventory. It intentionally
// returns only persisted asset metadata and public URLs, never a storage path.
func (s *PgStore) ListAssetsByUploader(ctx context.Context, uploaderID string) ([]*Asset, error) {
	rows, err := s.db(ctx).Query(ctx, `SELECT id, COALESCE(thread_id::text, ''), COALESCE(article_content_id::text, ''),
			uploader_id, file_url, file_name, file_size, mime_type, width, height, created_at
		FROM richtext_article_assets
		WHERE uploader_id=$1::bigint
		ORDER BY created_at DESC
		LIMIT 200`, uploaderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []*Asset{}
	for rows.Next() {
		item := &Asset{}
		if err := rows.Scan(&item.ID, &item.ThreadID, &item.ArticleContentID, &item.UploaderID,
			&item.FileURL, &item.FileName, &item.FileSize, &item.MimeType, &item.Width, &item.Height,
			&item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PgStore) CreateUserAsset(ctx context.Context, asset *UserAsset) error {
	if asset == nil {
		return ErrAssetInvalid
	}
	_, err := s.db(ctx).Exec(ctx, `INSERT INTO user_assets
		(id, owner_user_id, kind, original_name, storage_object_id, mime_type, size_bytes, status, version, created_at, updated_at, trashed_at, deleted_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		asset.ID, asset.OwnerID, asset.Kind, asset.OriginalName, asset.StorageObjectID, asset.MimeType, asset.SizeBytes,
		asset.Status, asset.Version, asset.CreatedAt, asset.UpdatedAt, asset.TrashedAt, asset.DeletedAt)
	return err
}

func scanUserAsset(row pgx.Row) (*UserAsset, error) {
	item := &UserAsset{}
	err := row.Scan(&item.ID, &item.OwnerID, &item.Kind, &item.OriginalName, &item.StorageObjectID, &item.MimeType,
		&item.SizeBytes, &item.Status, &item.Version, &item.CreatedAt, &item.UpdatedAt, &item.TrashedAt, &item.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, ErrAssetNotFound
	}
	return item, err
}

const userAssetColumns = `id::text, owner_user_id::text, kind, original_name, storage_object_id::text, mime_type,
	size_bytes, status, version, created_at, updated_at, trashed_at, deleted_at`

func userAssetColumnsFor(alias string) string {
	return alias + `.id::text, ` + alias + `.owner_user_id::text, ` + alias + `.kind, ` + alias + `.original_name, ` +
		alias + `.storage_object_id::text, ` + alias + `.mime_type, ` + alias + `.size_bytes, ` + alias + `.status, ` +
		alias + `.version, ` + alias + `.created_at, ` + alias + `.updated_at, ` + alias + `.trashed_at, ` + alias + `.deleted_at`
}

func (s *PgStore) GetUserAsset(ctx context.Context, assetID string) (*UserAsset, error) {
	return scanUserAsset(s.db(ctx).QueryRow(ctx, `SELECT `+userAssetColumns+` FROM user_assets WHERE id=$1`, assetID))
}

func (s *PgStore) ListUserAssetsByOwner(ctx context.Context, ownerID string, statuses []string, queries ...AssetPageQuery) ([]*UserAsset, error) {
	if len(statuses) == 0 {
		return []*UserAsset{}, nil
	}
	query := assetPageQuery(queries)
	var beforeTime any
	var beforeID any
	if query.BeforeID != "" {
		beforeTime, beforeID = query.BeforeTime, query.BeforeID
	}
	rows, err := s.db(ctx).Query(ctx, `SELECT `+userAssetColumns+` FROM user_assets
		WHERE owner_user_id=$1 AND status = ANY($2)
		AND ($3::timestamptz IS NULL OR (updated_at, id) < ($3::timestamptz, $4::bigint))
		ORDER BY user_assets.updated_at DESC, user_assets.id DESC LIMIT $5`, ownerID, statuses, beforeTime, beforeID, query.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]*UserAsset, 0)
	for rows.Next() {
		item, scanErr := scanUserAsset(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *PgStore) TransitionUserAsset(ctx context.Context, assetID, ownerID string, from []string, status string, audit AssetLifecycleAudit) error {
	if len(from) == 0 || strings.TrimSpace(assetID) == "" || strings.TrimSpace(ownerID) == "" || strings.TrimSpace(status) == "" {
		return ErrAssetInvalid
	}
	if audit.ID == "" {
		audit.ID = fmt.Sprintf("%d", idgen.New())
	}
	if audit.CreatedAt.IsZero() {
		audit.CreatedAt = time.Now().UTC()
	}
	if audit.ActorType == "" {
		audit.ActorType = "system"
	}
	legacyID, actorKind, actorRef := audit.ActorID, "legacy_unknown", audit.ActorID
	if audit.ActorType == "user" && audit.ActorID != "" {
		actorKind = "user"
	}
	if audit.ActorType == "admin" {
		legacyID, actorKind = "", "admin"
	}
	tag, err := s.db(ctx).Exec(ctx, `WITH updated AS (
		UPDATE user_assets SET
			status=$1::varchar,
			version=version+1,
			updated_at=$2,
			trashed_at=CASE WHEN $1::varchar='trashed' THEN $2 WHEN $1::varchar='active' THEN NULL ELSE trashed_at END,
			deleted_at=CASE WHEN $1::varchar='deleted' THEN $2 ELSE deleted_at END
		WHERE id=$3 AND owner_user_id=$4 AND status = ANY($5)
		RETURNING id
	)
	INSERT INTO asset_lifecycle_audits (id, asset_id, actor_user_id, actor_type, action, reason, created_at, actor_kind, actor_ref_id)
	SELECT $6, id, NULLIF($7, '')::bigint, $8, $9, NULLIF($10, ''), $2, $11, $12 FROM updated`,
		status, audit.CreatedAt, assetID, ownerID, from, audit.ID, legacyID, audit.ActorType, audit.Action, audit.Reason, actorKind, actorRef)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAssetNotFound
	}
	return nil
}

func (s *PgStore) DeleteUserAsset(ctx context.Context, assetID, ownerID string) error {
	tag, err := s.db(ctx).Exec(ctx, `DELETE FROM user_assets WHERE id=$1 AND owner_user_id=$2`, assetID, ownerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAssetNotFound
	}
	return nil
}

func (s *PgStore) CreateAttachment(ctx context.Context, attachment *ArticleAttachment) error {
	if attachment == nil {
		return ErrAttachmentNotFound
	}
	return transaction.NewPostgreSQL(s.pool).Within(ctx, func(ctx context.Context) error {
		// Acquire the lock in a separate statement. Under READ COMMITTED the
		// following INSERT then sees commits made by the previous lock holder;
		// putting the lock in an INSERT CTE would retain a pre-wait snapshot.
		if _, err := s.db(ctx).Exec(ctx, attachmentAdmissionLockSQL, attachment.ArticleContentID); err != nil {
			return err
		}
		return s.createAttachmentLocked(ctx, attachment)
	})
}

func (s *PgStore) createAttachmentLocked(ctx context.Context, attachment *ArticleAttachment) error {
	err := s.db(ctx).QueryRow(ctx, createAttachmentSQL, attachment.ID, attachment.ArticleContentID, attachment.AssetID, attachment.DisplayName,
		attachment.CreatedAt, attachment.UpdatedAt, MaxArticleAttachmentCount, attachment.Asset.SizeBytes, MaxArticleAttachmentTotalBytes).
		Scan(&attachment.DisplayOrder)
	if err == nil {
		return nil
	}
	if err != pgx.ErrNoRows {
		return err
	}
	items, listErr := s.ListAttachments(ctx, attachment.ArticleContentID)
	if listErr != nil {
		return listErr
	}
	var total int64
	for _, item := range items {
		if item.AssetID == attachment.AssetID {
			return ErrAttachmentAlreadyBound
		}
		total += item.Asset.SizeBytes
	}
	if len(items) >= MaxArticleAttachmentCount {
		return ErrAttachmentLimit
	}
	if total+attachment.Asset.SizeBytes > MaxArticleAttachmentTotalBytes {
		return ErrAttachmentTotalSize
	}
	return ErrAttachmentNotFound
}

func scanAttachment(row pgx.Row) (*ArticleAttachment, error) {
	item := &ArticleAttachment{}
	err := row.Scan(&item.ID, &item.ArticleContentID, &item.AssetID, &item.DisplayName, &item.DisplayOrder,
		&item.CreatedAt, &item.UpdatedAt, &item.Asset.ID, &item.Asset.OwnerID, &item.Asset.Kind, &item.Asset.OriginalName,
		&item.Asset.StorageObjectID, &item.Asset.MimeType, &item.Asset.SizeBytes, &item.Asset.Status, &item.Asset.Version,
		&item.Asset.CreatedAt, &item.Asset.UpdatedAt, &item.Asset.TrashedAt, &item.Asset.DeletedAt)
	if err == pgx.ErrNoRows {
		return nil, ErrAttachmentNotFound
	}
	return item, err
}

const attachmentColumns = `a.id::text, a.article_content_id::text, a.asset_id::text, a.display_name, a.display_order,
	a.created_at, a.updated_at, `

func attachmentQuery(where string) string {
	return `SELECT ` + attachmentColumns + userAssetColumnsFor("u") + ` FROM richtext_article_attachments a
		JOIN user_assets u ON u.id=a.asset_id ` + where
}

func (s *PgStore) GetAttachment(ctx context.Context, articleID, attachmentID string) (*ArticleAttachment, error) {
	return scanAttachment(s.db(ctx).QueryRow(ctx, attachmentQuery(`WHERE a.article_content_id=$1 AND a.id=$2`), articleID, attachmentID))
}

func (s *PgStore) ListAttachments(ctx context.Context, articleID string) ([]ArticleAttachment, error) {
	rows, err := s.db(ctx).Query(ctx, attachmentQuery(`WHERE a.article_content_id=$1 ORDER BY a.display_order, a.id`), articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]ArticleAttachment, 0)
	for rows.Next() {
		item, scanErr := scanAttachment(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}

func (s *PgStore) UpdateAttachmentDisplayName(ctx context.Context, articleID, attachmentID, displayName string) error {
	tag, err := s.db(ctx).Exec(ctx, `UPDATE richtext_article_attachments
		SET display_name=$1, updated_at=NOW()
		WHERE article_content_id=$2 AND id=$3`, displayName, articleID, attachmentID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAttachmentNotFound
	}
	return nil
}

func (s *PgStore) RemoveAttachment(ctx context.Context, articleID, attachmentID string) error {
	return transaction.NewPostgreSQL(s.pool).Within(ctx, func(ctx context.Context) error {
		var locked string
		err := s.db(ctx).QueryRow(ctx, `SELECT id::text FROM richtext_article_attachments WHERE article_content_id=$1 AND id=$2 FOR UPDATE`, articleID, attachmentID).Scan(&locked)
		if err == pgx.ErrNoRows {
			return ErrAttachmentNotFound
		}
		if err != nil {
			return err
		}
		// The row lock serializes concurrent FK checks during context issuance.
		// Removing a binding invalidates every preview of that exact binding.
		if _, err = s.db(ctx).Exec(ctx, `DELETE FROM plugin_ui_invocations WHERE article_content_id=$1 AND attachment_id=$2`, articleID, attachmentID); err != nil {
			return err
		}
		_, err = s.db(ctx).Exec(ctx, `DELETE FROM richtext_article_attachments WHERE article_content_id=$1 AND id=$2`, articleID, attachmentID)
		return err
	})
}

func (s *PgStore) ReorderAttachments(ctx context.Context, articleID string, attachmentIDs []string) error {
	if len(attachmentIDs) == 0 {
		return ErrAttachmentNotFound
	}
	// First move the selected rows away from the unique order range, then
	// write final stable positions.  Both phases share the command transaction.
	for index, id := range attachmentIDs {
		tag, err := s.db(ctx).Exec(ctx, `UPDATE richtext_article_attachments SET display_order=$1, updated_at=NOW()
			WHERE article_content_id=$2 AND id=$3`, 1000000+index, articleID, id)
		if err != nil || tag.RowsAffected() == 0 {
			if err != nil {
				return err
			}
			return ErrAttachmentNotFound
		}
	}
	for index, id := range attachmentIDs {
		if _, err := s.db(ctx).Exec(ctx, `UPDATE richtext_article_attachments SET display_order=$1, updated_at=NOW()
			WHERE article_content_id=$2 AND id=$3`, index, articleID, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *PgStore) AssetReferenceCount(ctx context.Context, assetID string) (int, error) {
	var count int
	err := s.db(ctx).QueryRow(ctx, `SELECT
		(SELECT count(*) FROM richtext_article_attachments WHERE asset_id=$1) +
		(SELECT count(*) FROM richtext_article_assets WHERE asset_id=$1)`, assetID).Scan(&count)
	return count, err
}

func (s *PgStore) AssetGovernanceSummary(ctx context.Context, now time.Time) (AssetGovernanceSummary, error) {
	summary := AssetGovernanceSummary{GeneratedAt: now.UTC()}
	rows, err := s.db(ctx).Query(ctx, `SELECT status, count(*)::bigint, COALESCE(sum(size_bytes), 0)::bigint
		FROM user_assets GROUP BY status ORDER BY status`)
	if err != nil {
		return AssetGovernanceSummary{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var item AssetStatusSummary
		if err := rows.Scan(&item.Status, &item.Count, &item.SizeBytes); err != nil {
			return AssetGovernanceSummary{}, err
		}
		summary.Statuses = append(summary.Statuses, item)
	}
	if err := rows.Err(); err != nil {
		return AssetGovernanceSummary{}, err
	}
	rows, err = s.db(ctx).Query(ctx, `SELECT action, count(*)::bigint FROM asset_lifecycle_audits GROUP BY action ORDER BY action`)
	if err != nil {
		return AssetGovernanceSummary{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var item AssetActionSummary
		if err := rows.Scan(&item.Action, &item.Count); err != nil {
			return AssetGovernanceSummary{}, err
		}
		summary.Actions = append(summary.Actions, item)
	}
	if err := rows.Err(); err != nil {
		return AssetGovernanceSummary{}, err
	}
	if err := s.db(ctx).QueryRow(ctx, `SELECT count(*) FROM plugin_ui_invocations WHERE expires_at <= $1 OR revoked_at IS NOT NULL`, summary.GeneratedAt).Scan(&summary.ExpiredInvocations); err != nil {
		return AssetGovernanceSummary{}, err
	}
	return summary, nil
}

const createInvocationSQL = `INSERT INTO plugin_ui_invocations
	(id, user_id, plugin_key, surface_id, context_kind, article_content_id, asset_id, attachment_id, personal_document_id, presentation, purpose, context_digest, expires_at, opened_at, revoked_at, created_at)
	VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')::bigint,NULLIF($7,'')::bigint,NULLIF($8,'')::bigint,NULLIF($9,'')::bigint,$10,$11,$16,$12,$13,$14,$15)`

const getInvocationSQL = `SELECT id::text,user_id::text,plugin_key,surface_id,context_kind,COALESCE(article_content_id::text,''),COALESCE(asset_id::text,''),COALESCE(attachment_id::text,''),
	COALESCE(personal_document_id::text,''),presentation,purpose,expires_at,opened_at,revoked_at,created_at,context_digest FROM plugin_ui_invocations WHERE id=$1`

func (s *PgStore) CreateInvocation(ctx context.Context, item *PluginUIInvocation) error {
	if item == nil {
		return ErrInvocationNotFound
	}
	_, err := s.db(ctx).Exec(ctx, createInvocationSQL,
		item.ID, item.UserID, item.PluginKey, item.SurfaceID, item.ContextKind, item.ArticleContentID, item.AssetID, item.AttachmentID, item.PersonalDocumentID, item.Presentation, item.Purpose,
		item.ExpiresAt, item.OpenedAt, item.RevokedAt, item.CreatedAt, item.ContextDigest)
	return err
}

func (s *PgStore) GetInvocation(ctx context.Context, invocationID string) (*PluginUIInvocation, error) {
	item := &PluginUIInvocation{}
	err := s.db(ctx).QueryRow(ctx, getInvocationSQL, invocationID).
		Scan(&item.ID, &item.UserID, &item.PluginKey, &item.SurfaceID, &item.ContextKind, &item.ArticleContentID, &item.AssetID, &item.AttachmentID, &item.PersonalDocumentID, &item.Presentation, &item.Purpose, &item.ExpiresAt, &item.OpenedAt, &item.RevokedAt, &item.CreatedAt, &item.ContextDigest)
	if err == pgx.ErrNoRows {
		return nil, ErrInvocationNotFound
	}
	return item, err
}

func (s *PgStore) MarkInvocationOpened(ctx context.Context, invocationID, userID string) error {
	tag, err := s.db(ctx).Exec(ctx, `UPDATE plugin_ui_invocations SET opened_at=COALESCE(opened_at,NOW())
		WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL AND expires_at > NOW()`, invocationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrInvocationExpired
	}
	return nil
}

func (s *PgStore) LockArticleForAuthorCommand(ctx context.Context, id string) (*Article, error) {
	if _, ok := transaction.FromContext(ctx); !ok {
		return nil, communityport.ErrAuthorCommandUnavailable
	}
	return s.getArticle(ctx, `thread_id=$1 AND deleted_at IS NULL`, id, true)
}
