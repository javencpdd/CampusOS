package schedule

import (
	"context"
	"errors"
	"fmt"
	"strings"

	academicterm "github.com/campusos/CampusOS/internal/modules/core/academicterm"
)

func (s *Service) Get(ctx context.Context, userID string) (*ScheduleResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	schedule, err := s.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

// GetTerm returns one semester-specific schedule JSON without changing the
// user's active schedule selection.
func (s *Service) GetTerm(ctx context.Context, userID string, termYear int, semester string) (*ScheduleResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if s.academicTerms != nil && s.termReferences != nil {
		schedule, err := s.loadManagedTermByBusinessKey(ctx, userID, termYear, semester)
		if err != nil {
			return nil, err
		}
		return s.response(schedule), nil
	}
	schedule, err := s.loadTerm(ctx, userID, termYear, semester, false)
	if err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

// GetTermByID reads a term selected from the governed term list. Closed terms
// are readable only after this user already has a durable term reference.
func (s *Service) GetTermByID(ctx context.Context, userID, academicTermID string) (*ScheduleResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if s.academicTerms == nil || s.termReferences == nil {
		return nil, fmt.Errorf("%w: governed term lookup is unavailable", ErrInvalidInput)
	}
	term, err := s.academicTerms.Get(ctx, strings.TrimSpace(academicTermID))
	if err != nil {
		return nil, err
	}
	ref, err := s.termReferences.Get(ctx, userID, term.ID)
	if err != nil {
		if errors.Is(err, ErrTermReferenceNotFound) {
			return nil, academicterm.ErrNotFound
		}
		return nil, err
	}
	schedule, err := s.loadReferencedTerm(ctx, userID, term, ref)
	if err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

// ListTerms lists the independent JSON schedules available to one user.
func (s *Service) ListTerms(ctx context.Context, userID string) (*TermsResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if s.academicTerms != nil && s.termReferences != nil {
		return s.listManagedTerms(ctx, userID)
	}
	if err := s.migrateLegacySchedule(ctx, userID); err != nil {
		return nil, err
	}
	return s.listTerms(ctx, userID)
}
