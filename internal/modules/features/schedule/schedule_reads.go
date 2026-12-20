package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"

	academicterm "github.com/campusos/CampusOS/internal/modules/core/academicterm"
)

func (s *Service) load(ctx context.Context, userID string) (*Schedule, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	if s.academicTerms != nil && s.termReferences != nil {
		termID, preferenceErr := s.termReferences.Preference(ctx, userID)
		if preferenceErr == nil {
			term, err := s.academicTerms.Get(ctx, termID)
			if err != nil {
				return nil, err
			}
			ref, err := s.termReferences.Get(ctx, userID, term.ID)
			if err != nil {
				return nil, err
			}
			return s.loadReferencedTerm(ctx, userID, term, ref)
		}
		if !errors.Is(preferenceErr, ErrTermReferenceNotFound) {
			return nil, preferenceErr
		}
		refs, err := s.termReferences.List(ctx, userID)
		if err != nil {
			return nil, err
		}
		if len(refs) == 0 {
			return s.defaultSchedule(ctx, userID)
		}
		term, err := s.academicTerms.Get(ctx, refs[0].AcademicTermID)
		if err != nil {
			return nil, err
		}
		return s.loadReferencedTerm(ctx, userID, term, refs[0])
	}
	if err := s.migrateLegacySchedule(ctx, userID); err != nil {
		return nil, err
	}
	index, err := s.readActiveTerm(userID)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		terms, listErr := s.listTerms(ctx, userID)
		if listErr != nil {
			return nil, listErr
		}
		if len(terms.Items) == 0 {
			return s.defaultSchedule(ctx, userID)
		}
		selected := terms.Items[0]
		return s.loadTerm(ctx, userID, selected.TermYear, selected.Semester, false)
	}
	return s.loadTerm(ctx, userID, index.TermYear, index.Semester, false)
}

func (s *Service) loadManagedTermByBusinessKey(ctx context.Context, userID string, termYear int, semester string) (*Schedule, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	termYear, semester, err := s.normalizeTerm(termYear, semester)
	if err != nil {
		return nil, err
	}
	refs, err := s.termReferences.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, ref := range refs {
		term, termErr := s.academicTerms.Get(ctx, ref.AcademicTermID)
		if termErr != nil {
			return nil, termErr
		}
		if term.Year == termYear && term.Semester == semester {
			return s.loadReferencedTerm(ctx, userID, term, ref)
		}
	}
	// Keep the old year/semester query compatible for open terms, but never
	// let it create a missing binding or expose an unconfigured JSON file.
	if _, err := s.academicTerms.FindOpen(ctx, termYear, semester); err != nil {
		return nil, err
	}
	return nil, academicterm.ErrNotFound
}

func (s *Service) loadReferencedTerm(ctx context.Context, userID string, term academicterm.Term, ref TermReference) (*Schedule, error) {
	schedule, err := s.loadTerm(ctx, userID, term.Year, term.Semester, false)
	if err != nil && ref.CurrentObjectID != "" && s.objects != nil {
		schedule, err = s.loadTermObject(ctx, userID, ref.CurrentObjectID)
	}
	if err != nil {
		if ref.CurrentObjectID != "" {
			return nil, fmt.Errorf("%w: the last committed schedule cannot be read", ErrObjectUnavailable)
		}
		return nil, err
	}
	if schedule.UserID != userID || schedule.TermYear != term.Year || schedule.Semester != term.Semester {
		return nil, fmt.Errorf("%w: schedule object does not match its governed term", ErrObjectUnavailable)
	}
	schedule.AcademicTermID = term.ID
	schedule.TermStatus = term.Status
	schedule.TermVersion = ref.Version
	if ref.FirstWeekStart != "" {
		schedule.FirstWeekStart = ref.FirstWeekStart
	}
	return schedule, nil
}

func (s *Service) loadTermObject(ctx context.Context, userID, objectID string) (*Schedule, error) {
	reader, err := s.objects.Open(ctx, userID, objectID)
	if err != nil {
		return nil, err
	}
	defer reader.Reader.Close()
	raw, err := io.ReadAll(io.LimitReader(reader.Reader, s.cfg.MaxImportBytes+1))
	if err != nil || int64(len(raw)) > s.cfg.MaxImportBytes {
		return nil, ErrObjectUnavailable
	}
	var schedule Schedule
	if err := json.Unmarshal(raw, &schedule); err != nil {
		return nil, ErrObjectUnavailable
	}
	if schedule.UserID == "" {
		schedule.UserID = userID
	}
	if err := s.normalize(&schedule); err != nil {
		return nil, ErrObjectUnavailable
	}
	return &schedule, nil
}

func (s *Service) listManagedTerms(ctx context.Context, userID string) (*TermsResponse, error) {
	refs, err := s.termReferences.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	preference, preferenceErr := s.termReferences.Preference(ctx, userID)
	if preferenceErr != nil && !errors.Is(preferenceErr, ErrTermReferenceNotFound) {
		return nil, preferenceErr
	}
	items := make([]TermSummary, 0, len(refs))
	for _, ref := range refs {
		term, termErr := s.academicTerms.Get(ctx, ref.AcademicTermID)
		if termErr != nil {
			return nil, termErr
		}
		schedule, scheduleErr := s.loadReferencedTerm(ctx, userID, term, ref)
		if scheduleErr != nil {
			return nil, scheduleErr
		}
		items = append(items, TermSummary{
			AcademicTermID: term.ID, TermStatus: term.Status, Version: ref.Version,
			TermYear: term.Year, Semester: term.Semester, FirstWeekStart: schedule.FirstWeekStart,
			CourseCount: len(schedule.Courses), UpdatedAt: schedule.UpdatedAt, Active: preference == term.ID,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].TermYear != items[j].TermYear {
			return items[i].TermYear > items[j].TermYear
		}
		return items[i].Semester == SemesterFall && items[j].Semester != SemesterFall
	})
	return &TermsResponse{Items: items}, nil
}

func (s *Service) loadTerm(_ context.Context, userID string, termYear int, semester string, create bool) (*Schedule, error) {
	if err := validateUserID(userID); err != nil {
		return nil, err
	}
	termYear, semester, err := s.normalizeTerm(termYear, semester)
	if err != nil {
		return nil, err
	}
	path, err := s.termSchedulePath(userID, termYear, semester)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if create {
				return s.emptyScheduleForTerm(userID, termYear, semester), nil
			}
			return nil, fmt.Errorf("%w: schedule term not found", ErrInvalidInput)
		}
		return nil, err
	}
	var schedule Schedule
	if err := json.Unmarshal(raw, &schedule); err != nil {
		return nil, fmt.Errorf("%w: schedule json is invalid", ErrInvalidInput)
	}
	if schedule.UserID == "" {
		schedule.UserID = userID
	}
	if err := s.normalize(&schedule); err != nil {
		return nil, err
	}
	if schedule.TermYear != termYear || schedule.Semester != semester {
		return nil, fmt.Errorf("%w: schedule term does not match file path", ErrInvalidInput)
	}
	return &schedule, nil
}
