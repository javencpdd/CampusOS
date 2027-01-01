package usecase

import (
	"context"
	"github.com/google/uuid"
	"time"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

// A keyword can only select the thread index. The source domain intersects
// current board access, tags and visibility before any text is returned.
func (s Service) PersonalSearch(ctx context.Context, a identity.Actor, in forum.CampusFilter) (forum.PostPage, error) {
	if in.Query == "" {
		return s.Forum.PersonalCampus(ctx, a, in.PersonalFilter)
	}
	q, err := domain.Search(api.Search{Area: domain.Threads, Query: in.Query}, false)
	if err != nil {
		return forum.PostPage{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	out := forum.PostPage{Items: []forum.PostItem{}}
	terms := domain.Terms(q.Query)
	err = s.DB.Within(ctx, func(tx context.Context) error {
		sel, err := s.Forum.PersonalSelection(tx, a, in.PersonalFilter)
		if err != nil {
			return err
		}
		scope := sel.Scope + "/search/" + q.Query
		pos, err := paging.Parse(scope, in.Cursor)
		if err != nil {
			return api.ErrInvalid
		}
		if len(sel.Boards) == 0 {
			return nil
		}
		for range 8 {
			batch, err := s.Store.Candidates(tx, terms, []uuid.UUID{}, sel.Boards, pos)
			if err != nil || len(batch) == 0 {
				return err
			}
			ids := make([]uuid.UUID, len(batch))
			for i, c := range batch {
				ids[i] = c.Citation.ID
			}
			fresh, err := s.Forum.PersonalBatch(tx, a, sel, ids)
			if err != nil {
				return err
			}
			live := make(map[uuid.UUID]forum.LivePost, len(fresh))
			for _, p := range fresh {
				live[p.ID] = p
			}
			for _, c := range batch {
				item, ok := currentMatch(c, live, q.Query)
				if ok {
					if len(out.Items) == sel.Limit {
						out.NextCursor = paging.Format(scope, pos.Time, pos.ID)
						return nil
					}
					out.Items = append(out.Items, item)
				}
				pos = paging.Position{Time: c.Time, ID: c.Key}
			}
			if len(batch) < domain.BatchSize {
				return nil
			}
		}
		// The scan budget can expire even with no hits. Continue after the last
		// inspected index key rather than leaking a source ID or dropping a page.
		out.NextCursor = paging.Format(scope, pos.Time, pos.ID)
		return nil
	})
	if err != nil {
		return forum.PostPage{}, err
	}
	return out, nil
}

func currentMatch(c domain.Candidate, live map[uuid.UUID]forum.LivePost, q string) (forum.PostItem, bool) {
	ref := c.Citation
	p, ok := live[ref.ID]
	if !ok || ref.Kind != domain.Threads || p.Revision != ref.Revision || p.BoardRevision != ref.ScopeRevision || p.Visibility != forum.Members || p.Archived {
		return forum.PostItem{}, false
	}
	hit, ok := domain.Match(api.Reading{Source: ref, Title: p.Title, Body: p.Body, Time: p.UpdatedAt, Origin: p.Board.Name}, q)
	if !ok {
		return forum.PostItem{}, false
	}
	p.Excerpt = hit.Summary
	return p.PostItem, true
}
