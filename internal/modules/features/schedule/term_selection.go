package schedule

import (
	"context"
	"fmt"
	"strings"
	"time"

	academicterm "github.com/campusos/CampusOS/internal/modules/core/academicterm"
)

func (s *Service) defaultSchedule(ctx context.Context, userID string) (*Schedule, error) {
	if s.academicTerms != nil {
		term, err := s.academicTerms.DefaultOpen(ctx)
		if err != nil {
			return nil, err
		}
		schedule := s.defaultScheduleWithFirstWeek(userID, term.Year, term.Semester, term.FirstWeekStart)
		schedule.AcademicTermID, schedule.TermStatus, schedule.TermVersion = term.ID, term.Status, 0
		return schedule, nil
	}
	return s.defaultScheduleForTerm(userID, defaultTermYear(s.now()), defaultTermSemester(s.now())), nil
}

func (s *Service) defaultScheduleForTerm(userID string, termYear int, semester string) *Schedule {
	return s.defaultScheduleWithFirstWeek(userID, termYear, semester, mondayOf(s.now()).Format(dateLayout))
}

func (s *Service) emptyScheduleForTerm(userID string, termYear int, semester string) *Schedule {
	return s.defaultScheduleWithFirstWeek(userID, termYear, semester, "")
}

func (s *Service) defaultScheduleWithFirstWeek(userID string, termYear int, semester, firstWeekStart string) *Schedule {
	return &Schedule{
		UserID:         userID,
		TermYear:       termYear,
		Semester:       semester,
		FirstWeekStart: firstWeekStart,
		Settings: Settings{
			PeriodsPerDay: 12,
			ShowWeekend:   true,
		},
		Courses:   []Course{},
		UpdatedAt: s.now().UTC(),
	}
}

func termID(term *academicterm.Term) string {
	if term == nil {
		return ""
	}
	return term.ID
}

func termStatus(term *academicterm.Term) string {
	if term == nil {
		return ""
	}
	return term.Status
}

func (s *Service) resolveWritableTerm(ctx context.Context, termYear int, semester string) (int, string, *academicterm.Term, error) {
	if s.academicTerms == nil {
		year, normalized, err := s.normalizeTerm(termYear, semester)
		return year, normalized, nil, err
	}
	if termYear == 0 && strings.TrimSpace(semester) == "" {
		term, err := s.academicTerms.DefaultOpen(ctx)
		if err != nil {
			return 0, "", nil, err
		}
		return term.Year, term.Semester, &term, nil
	}
	if termYear == 0 || strings.TrimSpace(semester) == "" {
		return 0, "", nil, fmt.Errorf("%w: term_year and semester must be provided together", ErrInvalidInput)
	}
	year, normalized, err := s.normalizeTerm(termYear, semester)
	if err != nil {
		return 0, "", nil, err
	}
	term, err := s.academicTerms.FindOpen(ctx, year, normalized)
	if err != nil {
		return 0, "", nil, err
	}
	return year, normalized, &term, nil
}

func defaultTermYear(now time.Time) int {
	return now.In(time.Local).Year()
}

func defaultTermSemester(now time.Time) string {
	if now.In(time.Local).Month() >= time.August {
		return SemesterFall
	}
	return SemesterSpring
}

func normalizeSemester(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case SemesterSpring, "春", "春季", "春季学期":
		return SemesterSpring, nil
	case SemesterFall, "autumn", "秋", "秋季", "秋季学期":
		return SemesterFall, nil
	default:
		return "", fmt.Errorf("%w: semester must be spring or fall", ErrInvalidInput)
	}
}

func (s *Service) response(schedule *Schedule) *ScheduleResponse {
	return &ScheduleResponse{
		Schedule: schedule,
		Week:     weekInfo(schedule.FirstWeekStart, s.now()),
		Enabled:  s.enabled == nil || s.enabled(),
	}
}

func (s *Service) normalizeTerm(termYear int, semester string) (int, string, error) {
	if termYear == 0 {
		termYear = defaultTermYear(s.now())
	}
	if termYear < 2000 || termYear > 2200 {
		return 0, "", fmt.Errorf("%w: term_year must be between 2000 and 2200", ErrInvalidInput)
	}
	if strings.TrimSpace(semester) == "" {
		semester = defaultTermSemester(s.now())
	}
	normalized, err := normalizeSemester(semester)
	if err != nil {
		return 0, "", err
	}
	return termYear, normalized, nil
}

func termKey(termYear int, semester string) string {
	return fmt.Sprintf("%d-%s", termYear, semester)
}
