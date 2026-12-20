package schedule

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
)

func (s *Service) schedulePath(userID string) (string, error) {
	return s.legacySchedulePath(userID)
}

func (s *Service) legacySchedulePath(userID string) (string, error) {
	return s.storage.Path(userID, corestorage.FileDir, "schedule", "schedule.json")
}

func (s *Service) termsDir(userID string) (string, error) {
	return s.storage.Path(userID, corestorage.FileDir, "schedule", "terms")
}

func (s *Service) indexPath(userID string) (string, error) {
	return s.storage.Path(userID, corestorage.FileDir, "schedule", "index.json")
}

func (s *Service) termSchedulePath(userID string, termYear int, semester string) (string, error) {
	termYear, semester, err := s.normalizeTerm(termYear, semester)
	if err != nil {
		return "", err
	}
	return s.storage.Path(userID, corestorage.FileDir, "schedule", "terms", termKey(termYear, semester)+".json")
}

func (s *Service) readActiveTerm(userID string) (*scheduleIndex, error) {
	path, err := s.indexPath(userID)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var index scheduleIndex
	if err := json.Unmarshal(raw, &index); err != nil {
		return nil, fmt.Errorf("%w: schedule index json is invalid", ErrInvalidInput)
	}
	if index.UserID == "" {
		index.UserID = userID
	}
	if index.UserID != userID {
		return nil, fmt.Errorf("%w: schedule index user does not match", ErrInvalidInput)
	}
	termYear, semester, err := s.normalizeTerm(index.TermYear, index.Semester)
	if err != nil {
		return nil, err
	}
	index.TermYear = termYear
	index.Semester = semester
	return &index, nil
}

func (s *Service) writeActiveTerm(ctx context.Context, schedule *Schedule) error {
	path, err := s.indexPath(schedule.UserID)
	if err != nil {
		return err
	}
	index := scheduleIndex{
		UserID:    schedule.UserID,
		TermYear:  schedule.TermYear,
		Semester:  schedule.Semester,
		UpdatedAt: s.now().UTC(),
	}
	raw, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	if _, err := s.storage.EnsureLayout(schedule.UserID); err != nil {
		return err
	}
	return s.writeCompatibilityFile(ctx, schedule.UserID, path, raw)
}

func (s *Service) listTerms(_ context.Context, userID string) (*TermsResponse, error) {
	index, indexErr := s.readActiveTerm(userID)
	if indexErr != nil && !errors.Is(indexErr, os.ErrNotExist) {
		return nil, indexErr
	}
	dir, err := s.termsDir(userID)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &TermsResponse{Items: []TermSummary{}}, nil
		}
		return nil, err
	}
	items := make([]TermSummary, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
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
		expectedPath, err := s.termSchedulePath(userID, schedule.TermYear, schedule.Semester)
		if err != nil {
			return nil, err
		}
		if !samePath(expectedPath, filepath.Join(dir, entry.Name())) {
			return nil, fmt.Errorf("%w: schedule term file name does not match content", ErrInvalidInput)
		}
		items = append(items, TermSummary{
			TermYear:       schedule.TermYear,
			Semester:       schedule.Semester,
			FirstWeekStart: schedule.FirstWeekStart,
			CourseCount:    len(schedule.Courses),
			UpdatedAt:      schedule.UpdatedAt,
			Active:         index != nil && index.TermYear == schedule.TermYear && index.Semester == schedule.Semester,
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

func (s *Service) migrateLegacySchedule(ctx context.Context, userID string) error {
	legacyPath, err := s.legacySchedulePath(userID)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(legacyPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var schedule Schedule
	if err := json.Unmarshal(raw, &schedule); err != nil {
		return fmt.Errorf("%w: legacy schedule json is invalid", ErrInvalidInput)
	}
	if schedule.UserID == "" {
		schedule.UserID = userID
	}
	if err := s.normalize(&schedule); err != nil {
		return err
	}
	if schedule.UserID != userID {
		return fmt.Errorf("%w: legacy schedule user does not match", ErrInvalidInput)
	}
	termPath, err := s.termSchedulePath(userID, schedule.TermYear, schedule.Semester)
	if err != nil {
		return err
	}
	if _, err := os.Stat(termPath); errors.Is(err, os.ErrNotExist) {
		migrated, err := json.MarshalIndent(&schedule, "", "  ")
		if err != nil {
			return err
		}
		// Keep the original legacy JSON untouched. v14 adoption is additive: a
		// recovery or later administrator-approved adoption must still be able to
		// verify the original bytes and hash.
		if _, err := s.storage.EnsureLayout(userID); err != nil {
			return err
		}
		if err := s.writeCompatibilityFile(ctx, userID, termPath, migrated); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if _, err := s.readActiveTerm(userID); errors.Is(err, os.ErrNotExist) {
		if err := s.writeActiveTerm(ctx, &schedule); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return nil
}

func (s *Service) userDir(userID string) (string, error) {
	if err := validateUserID(userID); err != nil {
		return "", err
	}
	target, err := s.storage.Path(userID)
	if err != nil {
		return "", fmt.Errorf("%w: invalid storage path", ErrInvalidInput)
	}
	return target, nil
}

func (s *Service) checkQuota(userID string, newSize int64, schedulePath string) error {
	usage, err := s.storage.Usage(userID)
	if err != nil {
		return err
	}
	if info, statErr := os.Stat(schedulePath); statErr == nil {
		usage -= info.Size()
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return statErr
	}
	quotaBytes := s.cfg.QuotaBytes
	if quota, ok := s.storage.(corestorage.Quota); ok {
		quotaBytes = quota.QuotaBytes(userID)
	}
	if usage+newSize > quotaBytes {
		return ErrQuotaExceeded
	}
	return nil
}

func samePath(a, b string) bool {
	aAbs, aErr := filepath.Abs(filepath.Clean(a))
	bAbs, bErr := filepath.Abs(filepath.Clean(b))
	return aErr == nil && bErr == nil && aAbs == bAbs
}

func validateUserID(userID string) error {
	if strings.TrimSpace(userID) == "" {
		return fmt.Errorf("%w: user_id is required", ErrInvalidInput)
	}
	if _, err := strconv.ParseInt(userID, 10, 64); err != nil {
		return fmt.Errorf("%w: invalid user_id", ErrInvalidInput)
	}
	return nil
}
