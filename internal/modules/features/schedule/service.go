package schedule

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	academicterm "github.com/campusos/CampusOS/internal/modules/core/academicterm"
	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
)

const (
	defaultRootDir        = "data/personal-space"
	defaultQuotaBytes     = corestorage.DefaultQuotaBytes
	defaultMaxCourses     = 200
	defaultMaxImportBytes = int64(2 * 1024 * 1024)
	dateLayout            = "2006-01-02"
)

var (
	ErrPluginDisabled    = errors.New("personal-schedule plugin is disabled")
	ErrInvalidInput      = errors.New("invalid schedule input")
	ErrQuotaExceeded     = errors.New("schedule exceeds personal space quota")
	ErrUnsupported       = errors.New("unsupported schedule file")
	ErrObjectUnavailable = errors.New("schedule object is unavailable")
)

type Config struct {
	RootDir        string
	QuotaBytes     int64
	MaxCourses     int
	MaxImportBytes int64
}

type Service struct {
	cfg            Config
	storage        corestorage.Port
	academicTerms  academicterm.Port
	termReferences TermReferenceRepository
	objects        corestorage.ObjectPort
	compatibility  corestorage.CompatibilityLedger
	enabled        func() bool
	now            func() time.Time
}

func NewService(cfg Config) (*Service, error) {
	return newService(cfg, nil)
}

// NewServiceWithStorage binds schedule JSON files to the User Storage Core.
func NewServiceWithStorage(cfg Config, storage corestorage.Port) (*Service, error) {
	return NewServiceWithStorageAndTerms(cfg, storage, nil)
}

// NewServiceWithStorageAndTerms binds schedule persistence to the user
// storage adapter and, when supplied, makes AcademicTerm the sole authority
// for new schedule terms. A nil AcademicTerm port is retained only for
// isolated legacy tests and standalone compatibility tools.
func NewServiceWithStorageAndTerms(cfg Config, storage corestorage.Port, academicTerms academicterm.Port) (*Service, error) {
	if storage == nil {
		return nil, errors.New("user storage port is required")
	}
	cfg.RootDir = storage.Root()
	if quota, ok := storage.(corestorage.Quota); ok {
		cfg.QuotaBytes = quota.QuotaBytes("")
	}
	svc, err := newService(cfg, storage)
	if err != nil {
		return nil, err
	}
	svc.academicTerms = academicTerms
	return svc, nil
}

// SetObjectPort enables dual writing of an immutable schedule Object alongside
// the retained JSON compatibility file. Production module startup always
// supplies this port; the nil case is retained only for isolated legacy tests.
func (s *Service) SetObjectPort(objects corestorage.ObjectPort) {
	s.objects = objects
	if ledger, ok := objects.(corestorage.CompatibilityLedger); ok {
		s.compatibility = ledger
	} else {
		s.compatibility = nil
	}
}

func newService(cfg Config, storage corestorage.Port) (*Service, error) {
	cfg = cfg.withDefaults()
	root, err := filepath.Abs(filepath.Clean(cfg.RootDir))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	cfg.RootDir = root
	if storage == nil {
		storage, err = corestorage.NewLocalAdapterWithQuota(root, cfg.QuotaBytes)
		if err != nil {
			return nil, err
		}
	}
	return &Service{
		cfg:     cfg,
		storage: storage,
		enabled: func() bool { return true },
		now:     time.Now,
	}, nil
}

func NewDisabledService() *Service {
	return &Service{
		cfg:     Config{}.withDefaults(),
		enabled: func() bool { return false },
		now:     time.Now,
	}
}

func ConfigFromPluginConfig(raw, personalSpace map[string]interface{}) Config {
	cfg := Config{
		RootDir:        defaultRootDir,
		QuotaBytes:     defaultQuotaBytes,
		MaxCourses:     defaultMaxCourses,
		MaxImportBytes: defaultMaxImportBytes,
	}
	if value := stringConfig(personalSpace, "file_root"); value != "" {
		cfg.RootDir = corestorage.NormalizeRoot(value)
	}
	if value := int64Config(personalSpace, "default_quota_bytes"); value > 0 {
		cfg.QuotaBytes = value
	}
	if value := int64Config(personalSpace, "default_quota_mb"); value > 0 {
		cfg.QuotaBytes = value * 1024 * 1024
	}
	if value := int64Config(raw, "quota_bytes"); value > 0 {
		cfg.QuotaBytes = value
	}
	if value := int64Config(raw, "quota_mb"); value > 0 {
		cfg.QuotaBytes = value * 1024 * 1024
	}
	if value := intConfig(raw, "max_courses"); value > 0 {
		cfg.MaxCourses = value
	}
	if value := int64Config(raw, "max_import_bytes"); value > 0 {
		cfg.MaxImportBytes = value
	}
	if value := int64Config(raw, "max_import_mb"); value > 0 {
		cfg.MaxImportBytes = value * 1024 * 1024
	}
	return cfg.withDefaults()
}

func (cfg Config) withDefaults() Config {
	if strings.TrimSpace(cfg.RootDir) == "" {
		cfg.RootDir = defaultRootDir
	}
	cfg.RootDir = corestorage.NormalizeRoot(cfg.RootDir)
	if cfg.QuotaBytes <= 0 {
		cfg.QuotaBytes = defaultQuotaBytes
	}
	if cfg.MaxCourses <= 0 {
		cfg.MaxCourses = defaultMaxCourses
	}
	if cfg.MaxImportBytes <= 0 {
		cfg.MaxImportBytes = defaultMaxImportBytes
	}
	return cfg
}

func (s *Service) SetEnabledChecker(checker func() bool) {
	if checker == nil {
		s.enabled = func() bool { return true }
		return
	}
	s.enabled = checker
}

func (s *Service) Status() StatusResult {
	return StatusResult{
		Enabled:    s.enabled == nil || s.enabled(),
		PluginName: PluginName,
		Storage:    "personal-space-local-json",
	}
}

func (s *Service) ensureEnabled() error {
	if s.enabled != nil && !s.enabled() {
		return ErrPluginDisabled
	}
	return nil
}

func stringConfig(raw map[string]interface{}, key string) string {
	if raw == nil {
		return ""
	}
	value, ok := raw[key]
	if !ok {
		return ""
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func intConfig(raw map[string]interface{}, key string) int {
	if raw == nil {
		return 0
	}
	switch v := raw[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		parsed, _ := strconv.Atoi(strings.TrimSpace(v))
		return parsed
	default:
		return 0
	}
}

func int64Config(raw map[string]interface{}, key string) int64 {
	if raw == nil {
		return 0
	}
	switch v := raw[key].(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case string:
		parsed, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return parsed
	default:
		return 0
	}
}
