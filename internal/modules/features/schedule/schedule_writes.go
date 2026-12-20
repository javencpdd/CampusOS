package schedule

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
)

func (s *Service) writeTerm(ctx context.Context, schedule *Schedule, expectedVersion int64) error {
	path, err := s.termSchedulePath(schedule.UserID, schedule.TermYear, schedule.Semester)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(schedule, "", "  ")
	if err != nil {
		return err
	}
	if _, err := s.storage.EnsureLayout(schedule.UserID); err != nil {
		return err
	}
	managed := s.objects != nil && s.termReferences != nil && strings.TrimSpace(schedule.AcademicTermID) != ""
	if !managed {
		return s.writeCompatibilityFile(ctx, schedule.UserID, path, raw)
	}
	if s.compatibility == nil {
		return fmt.Errorf("%w: quota compatibility ledger is unavailable", ErrObjectUnavailable)
	}
	previousSize, err := compatibilityFileSize(path)
	if err != nil {
		return err
	}
	// Reserve the exact delta of the retained JSON copy before reserving the
	// immutable Object. This keeps the ledger equal to physical bytes without a
	// per-save directory walk. The compatibility copy itself is written only
	// after the Object binding switches, so a stale concurrent writer cannot
	// overwrite a successful writer's readable fallback.
	if err := s.compatibility.ReplaceCompatibility(ctx, schedule.UserID, previousSize, int64(len(raw))); err != nil {
		return err
	}
	ledgerAdjusted := true
	defer func() {
		if ledgerAdjusted {
			_ = s.compatibility.ReplaceCompatibility(context.Background(), schedule.UserID, int64(len(raw)), previousSize)
		}
	}()
	object, err := s.objects.Put(ctx, schedule.UserID, corestorage.PutRequest{
		Namespace: "schedule", Purpose: "term-json", OriginalName: termKey(schedule.TermYear, schedule.Semester) + ".json",
		MimeType: "application/json", SizeHint: int64(len(raw)), Reader: bytes.NewReader(raw),
	})
	if err != nil {
		return err
	}
	ref, err := s.termReferences.Switch(ctx, TermReference{
		UserID: schedule.UserID, AcademicTermID: schedule.AcademicTermID,
		CurrentObjectID: object.ID, FirstWeekStart: schedule.FirstWeekStart,
	}, expectedVersion)
	if err != nil {
		_ = s.objects.Delete(context.Background(), schedule.UserID, object.ID, object.Version)
		return err
	}
	schedule.TermVersion = ref.Version
	if err := writeFileAtomically(path, raw, 0o644); err != nil {
		// The immutable Object/reference are already authoritative. Restore only
		// the ledger delta (the old compatibility file remains in place) and let
		// the next successful save or reconciliation refresh the mirror.
		return err
	}
	ledgerAdjusted = false
	return nil
}

// writeCompatibilityFile is limited to v14's retained JSON/index mirrors.
// Managed installations charge only the size delta to the persistent ledger;
// isolated legacy tests retain the earlier adapter quota check.
func (s *Service) writeCompatibilityFile(ctx context.Context, userID, path string, raw []byte) error {
	previousSize, err := compatibilityFileSize(path)
	if err != nil {
		return err
	}
	if s.compatibility == nil {
		if err := s.checkQuota(userID, int64(len(raw)), path); err != nil {
			return err
		}
		return writeFileAtomically(path, raw, 0o644)
	}
	if err := s.compatibility.ReplaceCompatibility(ctx, userID, previousSize, int64(len(raw))); err != nil {
		return err
	}
	if err := writeFileAtomically(path, raw, 0o644); err != nil {
		_ = s.compatibility.ReplaceCompatibility(context.Background(), userID, int64(len(raw)), previousSize)
		return err
	}
	return nil
}

func compatibilityFileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if info.IsDir() {
		return 0, fmt.Errorf("%w: schedule compatibility path is a directory", ErrInvalidInput)
	}
	return info.Size(), nil
}

func writeFileAtomically(path string, raw []byte, permission os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".schedule-*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	closed := false
	defer func() {
		if !closed {
			_ = temporary.Close()
		}
		_ = os.Remove(temporaryPath)
	}()
	if _, err := temporary.Write(raw); err != nil {
		return err
	}
	if err := temporary.Chmod(permission); err != nil {
		return err
	}
	if err := temporary.Sync(); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	closed = true
	return os.Rename(temporaryPath, path)
}
