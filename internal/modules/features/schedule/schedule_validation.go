package schedule

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/campusos/CampusOS/pkg/idgen"
)

func (s *Service) normalize(schedule *Schedule) error {
	if schedule == nil {
		return fmt.Errorf("%w: schedule is required", ErrInvalidInput)
	}
	if err := validateUserID(schedule.UserID); err != nil {
		return err
	}
	if schedule.TermYear == 0 {
		schedule.TermYear = defaultTermYear(s.now())
	}
	if schedule.TermYear < 2000 || schedule.TermYear > 2200 {
		return fmt.Errorf("%w: term_year must be between 2000 and 2200", ErrInvalidInput)
	}
	if strings.TrimSpace(schedule.Semester) == "" {
		schedule.Semester = defaultTermSemester(s.now())
	} else {
		semester, err := normalizeSemester(schedule.Semester)
		if err != nil {
			return err
		}
		schedule.Semester = semester
	}
	if strings.TrimSpace(schedule.FirstWeekStart) == "" {
		schedule.FirstWeekStart = mondayOf(s.now()).Format(dateLayout)
	}
	if _, err := time.ParseInLocation(dateLayout, schedule.FirstWeekStart, time.Local); err != nil {
		return fmt.Errorf("%w: first_week_start must be YYYY-MM-DD", ErrInvalidInput)
	}
	if schedule.Settings.PeriodsPerDay <= 0 {
		schedule.Settings.PeriodsPerDay = 12
	}
	if schedule.Settings.PeriodsPerDay > 24 {
		return fmt.Errorf("%w: periods_per_day cannot exceed 24", ErrInvalidInput)
	}
	if len(schedule.Settings.PeriodLabels) > 24 {
		return fmt.Errorf("%w: period_labels cannot exceed 24", ErrInvalidInput)
	}
	if len(schedule.Courses) > s.cfg.MaxCourses {
		return fmt.Errorf("%w: too many courses", ErrInvalidInput)
	}
	seen := map[string]struct{}{}
	for i := range schedule.Courses {
		course := &schedule.Courses[i]
		course.Name = strings.TrimSpace(course.Name)
		course.Teacher = strings.TrimSpace(course.Teacher)
		course.Location = strings.TrimSpace(course.Location)
		course.Note = strings.TrimSpace(course.Note)
		course.Color = normalizeColor(course.Color, i)
		if course.ID == "" {
			course.ID = strconv.FormatInt(idgen.New(), 10)
		}
		if _, ok := seen[course.ID]; ok {
			course.ID = strconv.FormatInt(idgen.New(), 10)
		}
		seen[course.ID] = struct{}{}
		if course.Name == "" {
			return fmt.Errorf("%w: course name is required", ErrInvalidInput)
		}
		if course.Weekday < 1 || course.Weekday > 7 {
			return fmt.Errorf("%w: course weekday must be 1-7", ErrInvalidInput)
		}
		if course.StartPeriod < 1 || course.EndPeriod < course.StartPeriod || course.EndPeriod > 24 {
			return fmt.Errorf("%w: invalid course period range", ErrInvalidInput)
		}
		course.Weeks = normalizeWeeks(course.Weeks)
	}
	sort.SliceStable(schedule.Courses, func(i, j int) bool {
		if schedule.Courses[i].Weekday != schedule.Courses[j].Weekday {
			return schedule.Courses[i].Weekday < schedule.Courses[j].Weekday
		}
		if schedule.Courses[i].StartPeriod != schedule.Courses[j].StartPeriod {
			return schedule.Courses[i].StartPeriod < schedule.Courses[j].StartPeriod
		}
		return schedule.Courses[i].Name < schedule.Courses[j].Name
	})
	return nil
}

func weekInfo(firstWeekStart string, now time.Time) WeekInfo {
	start, err := time.ParseInLocation(dateLayout, firstWeekStart, time.Local)
	if err != nil {
		start = mondayOf(now)
	}
	today := dateOnly(now)
	diff := int(today.Sub(start).Hours() / 24)
	current := diff/7 + 1
	if current < 1 {
		current = 1
	}
	weekStart := start.AddDate(0, 0, (current-1)*7)
	weekEnd := weekStart.AddDate(0, 0, 6)
	return WeekInfo{
		CurrentWeek: current,
		WeekStart:   weekStart.Format(dateLayout),
		WeekEnd:     weekEnd.Format(dateLayout),
		Today:       today.Format(dateLayout),
	}
}

func mondayOf(value time.Time) time.Time {
	day := dateOnly(value)
	weekday := int(day.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return day.AddDate(0, 0, -(weekday - 1))
}

func dateOnly(value time.Time) time.Time {
	year, month, day := value.In(time.Local).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

func normalizeWeeks(weeks []int) []int {
	seen := map[int]struct{}{}
	out := make([]int, 0, len(weeks))
	for _, week := range weeks {
		if week < 1 || week > 60 {
			continue
		}
		if _, ok := seen[week]; ok {
			continue
		}
		seen[week] = struct{}{}
		out = append(out, week)
	}
	sort.Ints(out)
	return out
}

var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func normalizeColor(value string, index int) string {
	value = strings.TrimSpace(value)
	if colorPattern.MatchString(value) {
		return value
	}
	palette := []string{"#2563eb", "#16a34a", "#d97706", "#dc2626", "#7c3aed", "#0891b2", "#be123c", "#4d7c0f"}
	return palette[index%len(palette)]
}
