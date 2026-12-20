package schedule

import (
	"context"
	"errors"
	"fmt"
	"strings"

	academicterm "github.com/campusos/CampusOS/internal/modules/core/academicterm"
)

// ActivateTerm selects an existing term or creates an empty term JSON. The
// first-week date remains user-configurable after the selection is made.
func (s *Service) ActivateTerm(ctx context.Context, userID string, termYear int, semester string) (*ScheduleResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	termYear, semester, term, err := s.resolveWritableTerm(ctx, termYear, semester)
	if err != nil {
		return nil, err
	}
	if term != nil {
		return s.activateOpenTerm(ctx, userID, *term)
	}
	return s.activateLegacyTerm(ctx, userID, termYear, semester)
}

// ActivateTermByID supports the governed picker. An archived term is not a
// creation target, but the owner may select it as their current view when a
// previously committed reference exists.
func (s *Service) ActivateTermByID(ctx context.Context, userID, academicTermID string) (*ScheduleResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if s.academicTerms == nil || s.termReferences == nil {
		return nil, fmt.Errorf("%w: governed term selection is unavailable", ErrInvalidInput)
	}
	term, err := s.academicTerms.Get(ctx, strings.TrimSpace(academicTermID))
	if err != nil {
		return nil, err
	}
	if term.Status == academicterm.StatusOpen {
		return s.activateOpenTerm(ctx, userID, term)
	}
	ref, err := s.termReferences.Get(ctx, userID, term.ID)
	if err != nil {
		if errors.Is(err, ErrTermReferenceNotFound) {
			return nil, academicterm.ErrClosed
		}
		return nil, err
	}
	if err := s.termReferences.SetPreference(ctx, userID, term.ID); err != nil {
		return nil, err
	}
	schedule, err := s.loadReferencedTerm(ctx, userID, term, ref)
	if err != nil {
		return nil, err
	}
	if err := s.writeActiveTerm(ctx, schedule); err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

func (s *Service) activateOpenTerm(ctx context.Context, userID string, term academicterm.Term) (*ScheduleResponse, error) {
	if s.termReferences != nil {
		if ref, err := s.termReferences.Get(ctx, userID, term.ID); err == nil {
			if err := s.termReferences.SetPreference(ctx, userID, term.ID); err != nil {
				return nil, err
			}
			schedule, err := s.loadReferencedTerm(ctx, userID, term, ref)
			if err != nil {
				return nil, err
			}
			if err := s.writeActiveTerm(ctx, schedule); err != nil {
				return nil, err
			}
			return s.response(schedule), nil
		} else if !errors.Is(err, ErrTermReferenceNotFound) {
			return nil, err
		}
	}
	schedule, err := s.loadTerm(ctx, userID, term.Year, term.Semester, true)
	if err != nil {
		return nil, err
	}
	if schedule.FirstWeekStart == "" {
		schedule.FirstWeekStart = term.FirstWeekStart
	}
	schedule.AcademicTermID, schedule.TermStatus, schedule.TermVersion = term.ID, term.Status, 0
	if err := s.normalize(schedule); err != nil {
		return nil, err
	}
	if err := s.writeTerm(ctx, schedule, 0); err != nil {
		return nil, err
	}
	if err := s.writeActiveTerm(ctx, schedule); err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

func (s *Service) activateLegacyTerm(ctx context.Context, userID string, termYear int, semester string) (*ScheduleResponse, error) {
	schedule, err := s.loadTerm(ctx, userID, termYear, semester, true)
	if err != nil {
		return nil, err
	}
	if schedule.FirstWeekStart == "" {
		schedule.FirstWeekStart = mondayOf(s.now()).Format(dateLayout)
	}
	if err := s.normalize(schedule); err != nil {
		return nil, err
	}
	if err := s.writeTerm(ctx, schedule, 0); err != nil {
		return nil, err
	}
	if err := s.writeActiveTerm(ctx, schedule); err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

func (s *Service) Save(ctx context.Context, userID string, req UpsertRequest) (*ScheduleResponse, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	termYear, semester, term, err := s.resolveWritableTerm(ctx, req.TermYear, req.Semester)
	if err != nil {
		return nil, err
	}
	firstWeekStart := strings.TrimSpace(req.FirstWeekStart)
	var existing *Schedule
	var loadErr error
	if term != nil && s.termReferences != nil {
		if ref, refErr := s.termReferences.Get(ctx, userID, term.ID); refErr == nil {
			existing, loadErr = s.loadReferencedTerm(ctx, userID, *term, ref)
		} else if !errors.Is(refErr, ErrTermReferenceNotFound) {
			return nil, refErr
		}
	} else {
		existing, loadErr = s.loadTerm(ctx, userID, termYear, semester, false)
	}
	if loadErr == nil && existing != nil {
		// The platform term establishes the date for new schedules. A user may
		// not silently rewrite an already-created term's calendar through Save
		// or the raw JSON editor.
		firstWeekStart = existing.FirstWeekStart
	} else if firstWeekStart == "" && term != nil {
		firstWeekStart = term.FirstWeekStart
	}
	schedule := &Schedule{
		UserID:         userID,
		AcademicTermID: termID(term),
		TermStatus:     termStatus(term),
		TermYear:       termYear,
		Semester:       semester,
		FirstWeekStart: firstWeekStart,
		Settings:       req.Settings,
		Courses:        req.Courses,
		Metadata:       req.Metadata,
		UpdatedAt:      s.now().UTC(),
	}
	if err := s.normalize(schedule); err != nil {
		return nil, err
	}
	if err := s.writeTerm(ctx, schedule, req.ExpectedVersion); err != nil {
		return nil, err
	}
	if err := s.writeActiveTerm(ctx, schedule); err != nil {
		return nil, err
	}
	return s.response(schedule), nil
}

func (s *Service) Import(ctx context.Context, userID, filename string, size int64, data []byte, replace bool, termYear int, semester string, expectedVersion int64) (*ImportResult, error) {
	if err := s.ensureEnabled(); err != nil {
		return nil, err
	}
	if size > s.cfg.MaxImportBytes || int64(len(data)) > s.cfg.MaxImportBytes {
		return nil, fmt.Errorf("%w: file is too large", ErrInvalidInput)
	}
	courses, warnings, err := ParseImport(filename, data)
	if err != nil {
		return nil, err
	}
	termYear, semester, term, err := s.resolveWritableTerm(ctx, termYear, semester)
	if err != nil {
		return nil, err
	}
	var current *Schedule
	if term != nil && s.termReferences != nil {
		if ref, refErr := s.termReferences.Get(ctx, userID, term.ID); refErr == nil {
			current, err = s.loadReferencedTerm(ctx, userID, *term, ref)
		} else if errors.Is(refErr, ErrTermReferenceNotFound) {
			current = s.emptyScheduleForTerm(userID, termYear, semester)
		} else {
			return nil, refErr
		}
	} else {
		current, err = s.loadTerm(ctx, userID, termYear, semester, true)
	}
	if err != nil {
		return nil, err
	}
	if current.FirstWeekStart == "" {
		if term != nil {
			current.FirstWeekStart = term.FirstWeekStart
		} else {
			current.FirstWeekStart = mondayOf(s.now()).Format(dateLayout)
		}
	}
	if term != nil {
		current.AcademicTermID, current.TermStatus = term.ID, term.Status
	}
	if replace {
		current.Courses = courses
	} else {
		current.Courses = append(current.Courses, courses...)
	}
	current.UpdatedAt = s.now().UTC()
	if err := s.normalize(current); err != nil {
		return nil, err
	}
	if err := s.writeTerm(ctx, current, expectedVersion); err != nil {
		return nil, err
	}
	if err := s.writeActiveTerm(ctx, current); err != nil {
		return nil, err
	}
	return &ImportResult{
		Imported: len(courses),
		Replaced: replace,
		Warnings: warnings,
		Schedule: s.response(current),
	}, nil
}
