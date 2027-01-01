package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	"github.com/campusos/CampusOS/internal/connectors/internal/domain"
	"github.com/campusos/CampusOS/internal/connectors/message"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
)

func (s Service) Tools(ctx context.Context, m identity.Machine) (api.Tools, error) {
	var out api.Tools
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		b, err := s.Store.Binding(ctx, m, domain.MCP)
		if err != nil {
			return err
		}
		if err := s.Library.PublicScope(ctx, b.Collection); err != nil {
			return err
		}
		out.AllowRead = b.AllowRead
		return nil
	})
	if err != nil {
		return api.Tools{}, err
	}
	return out, nil
}

type request struct {
	Key                                 uuid.UUID
	Protocol, Operation, Channel, Query string
	Source                              knowledge.Citation
}

// A receipt freezes the selection, never the content or the caller's
// authority. A replay must read every exact edition again under lock.
func (s Service) read(ctx context.Context, m identity.Machine, in request) ([]knowledge.Reading, error) {
	if in.Key == uuid.Nil {
		return nil, api.ErrInvalid
	}
	data, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(data)
	var out []knowledge.Reading
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		b, err := s.Store.Binding(ctx, m, in.Protocol)
		if err != nil {
			return err
		}
		if b.Channel != in.Channel || (in.Operation == "open" && !b.AllowRead) {
			return identity.ErrForbidden
		}
		r := domain.Receipt{Binding: b.Reference, RequestID: in.Key, Operation: in.Operation, Digest: digest[:], CorrelationID: trace.Correlation(ctx)}
		sources, replay, err := s.Store.Replay(ctx, r)
		if err != nil {
			return err
		}
		if !replay {
			if in.Operation == "open" {
				sources = []knowledge.Citation{in.Source}
			} else {
				sources, err = s.Library.FindPublic(ctx, b.Collection, in.Query)
				if err != nil {
					return err
				}
			}
		}
		out, err = s.Library.OpenPublic(ctx, b.Collection, sources)
		if err != nil || replay {
			return err
		}
		r.Sources = sources
		return s.Store.SaveReceipt(ctx, r)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s Service) Open(ctx context.Context, m identity.Machine, in api.Open) (knowledge.Reading, error) {
	v, err := s.read(ctx, m, request{Key: in.RequestID, Protocol: domain.MCP, Operation: "open", Source: in.Source})
	if err != nil {
		return knowledge.Reading{}, err
	}
	if len(v) != 1 || v[0].Source != in.Source {
		return knowledge.Reading{}, knowledge.ErrHidden
	}
	return v[0], nil
}

func (s Service) Search(ctx context.Context, m identity.Machine, in api.Search) (api.Matches, error) {
	return s.matches(ctx, m, request{Key: in.RequestID, Protocol: domain.MCP, Operation: "search", Query: in.Query})
}

func (s Service) Message(ctx context.Context, m identity.Machine, in api.Message) (api.Matches, error) {
	q, err := message.Parse(in.Text)
	if err != nil {
		return api.Matches{}, err
	}
	return s.matches(ctx, m, request{Key: in.RequestID, Protocol: domain.Message, Operation: "message", Channel: in.Channel, Query: q})
}

func (s Service) matches(ctx context.Context, m identity.Machine, in request) (api.Matches, error) {
	rows, err := s.read(ctx, m, in)
	if err != nil {
		return api.Matches{}, err
	}
	out := api.Matches{Items: []api.Item{}}
	for _, v := range rows {
		out.Items = append(out.Items, api.Item{Source: v.Source, Title: v.Title, Origin: v.Origin})
	}
	return out, nil
}
