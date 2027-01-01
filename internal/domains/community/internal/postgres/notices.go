package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
)

// Resolve one page in a single query. Suppress self-notifications, inactive
// reactions, mismatched versions, and any inaccessible parent or reply.
func (s *Store) NoticeFacts(ctx context.Context, keys []api.NoticeKey) (map[api.NoticeKey]api.Notice, error) {
	out := map[api.NoticeKey]api.Notice{}
	if len(keys) == 0 {
		return out, nil
	}
	kinds := make([]string, len(keys))
	ids := make([]uuid.UUID, len(keys))
	versions := make([]int64, len(keys))
	for i, k := range keys {
		kinds[i], ids[i], versions[i] = k.Kind, k.ResourceID, k.Revision
	}
	rows, err := s.db.SQL(ctx).Query(ctx, `WITH wanted AS (
 SELECT * FROM unnest($1::text[],$2::uuid[],$3::bigint[]) AS w(kind,id,revision)
 ), facts AS (
 SELECT w.kind,w.id,w.revision,t.author_id AS recipient,t.id AS thread_id,r.id AS reply_id,t.title
 FROM wanted w JOIN community.replies r ON w.kind='reply' AND r.id=w.id AND r.revision=w.revision
 JOIN community.threads t ON t.id=r.thread_id JOIN community.boards b ON b.id=t.board_id
 WHERE r.author_id<>t.author_id AND r.status='published' AND b.enabled AND t.visibility='members' AND t.status='published'
 UNION ALL
 SELECT w.kind,w.id,w.revision,COALESCE(r.author_id,t.author_id),t.id,r.id,t.title
 FROM wanted w JOIN community.likes l ON w.kind='like' AND l.id=w.id AND l.revision=w.revision AND l.active
 LEFT JOIN community.replies r ON r.id=l.reply_id
 JOIN community.threads t ON t.id=COALESCE(l.thread_id,r.thread_id) JOIN community.boards b ON b.id=t.board_id
 WHERE l.actor_id<>COALESCE(r.author_id,t.author_id) AND b.enabled AND t.status='published'
 AND t.visibility='members' AND (l.reply_id IS NULL OR r.status='published')
 UNION ALL
 SELECT w.kind,w.id,w.revision,t.author_id,t.id,NULL::uuid,t.title
 FROM wanted w JOIN community.threads t ON w.kind='aid' AND t.id=w.id AND t.revision=w.revision
 JOIN community.boards b ON b.id=t.board_id
 WHERE t.kind='mutualaid' AND t.visibility='members' AND t.status='published' AND b.enabled
 ) SELECT * FROM facts`, kinds, ids, versions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k api.NoticeKey
		var v api.Notice
		var reply *uuid.UUID
		if err = rows.Scan(&k.Kind, &k.ResourceID, &k.Revision, &v.RecipientID, &v.ThreadID, &reply, &v.Title); err != nil {
			return nil, err
		}
		if reply != nil {
			v.ReplyID = *reply
		}
		out[k] = v
	}
	return out, rows.Err()
}
