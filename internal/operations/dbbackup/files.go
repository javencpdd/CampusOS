// Package dbbackup owns bounded PostgreSQL snapshots, never live restore.
package dbbackup

import (
	"archive/tar"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrUnavailable = errors.New("database_backup.unavailable")
var ErrConflict = errors.New("database_backup.conflict")
var ErrDenied = errors.New("database_backup.denied")
var ErrInvalid = errors.New("database_backup.invalid")
var ErrMFA = errors.New("database_backup.mfa_required")

const MaxDumpBytes int64 = 8 << 30
const archiveName = "database-backup.tar"
const previousName = "database-backup.previous.tar"

type Manifest struct {
	Contract        string    `json:"contract"`
	JobID           string    `json:"job_id"`
	CreatedAt       time.Time `json:"created_at"`
	DumpSHA256      string    `json:"dump_sha256"`
	DumpBytes       int64     `json:"dump_bytes"`
	SchemaSHA256    string    `json:"schema_sha256"`
	PostgreSQLMajor int       `json:"postgresql_major"`
	Scope           string    `json:"scope"`
}

type Policy struct {
	Revision        string `json:"revision"`
	Mode            string `json:"mode"`
	IntervalMinutes int    `json:"interval_minutes"`
	DailyAt         string `json:"daily_at"`
	Timezone        string `json:"timezone"`
	Owner           string `json:"-"`
	Approval        string `json:"-"`
	Epoch           string `json:"-"`
}
type storedPolicy struct {
	Policy
	Owner    string `json:"owner"`
	Approval string `json:"approval"`
	Epoch    string `json:"epoch"`
}
type Status struct {
	Running        bool       `json:"running"`
	JobID          string     `json:"job_id"`
	LastAttempt    *time.Time `json:"last_attempt,omitempty"`
	LastSuccess    *time.Time `json:"last_success,omitempty"`
	NextRun        *time.Time `json:"next_run,omitempty"`
	Error          string     `json:"error_code"`
	Trigger        string     `json:"trigger"`
	RequestKey     string     `json:"-"`
	PolicyRevision string     `json:"policy_revision"`
}
type storedStatus struct {
	Status
	RequestKey string `json:"request_key"`
}
type Files struct {
	root      *os.Root
	directory string
}

func NewFiles(directory string) (*Files, error) {
	if directory == "" {
		return nil, ErrUnavailable
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, ErrUnavailable
	}
	info, err := os.Lstat(directory)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, ErrUnavailable
	}
	if err = os.Chmod(directory, 0700); err != nil {
		return nil, ErrUnavailable
	}
	r, err := os.OpenRoot(directory)
	if err != nil {
		return nil, ErrUnavailable
	}
	f := &Files{root: r, directory: directory}
	name := ".probe-" + randomID()
	p, err := r.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		r.Close()
		return nil, ErrUnavailable
	}
	p.Close()
	r.Remove(name)
	return f, nil
}
func (f *Files) Close() error { return f.root.Close() }
func randomID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}
func regular(r *os.Root, name string) (*os.File, error) {
	i, err := r.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !i.Mode().IsRegular() {
		return nil, ErrInvalid
	}
	p, err := r.Open(name)
	if err != nil {
		return nil, err
	}
	a, err := p.Stat()
	if err != nil || !os.SameFile(i, a) {
		p.Close()
		return nil, ErrInvalid
	}
	return p, nil
}
func (f *Files) readJSON(name string, value any) error {
	p, err := regular(f.root, name)
	if err != nil {
		return err
	}
	defer p.Close()
	b, err := io.ReadAll(io.LimitReader(p, 16385))
	if err != nil || len(b) > 16384 {
		return ErrInvalid
	}
	return strictJSON(b, value)
}
func strictJSON(b []byte, value any) error {
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.DisallowUnknownFields()
	if d.Decode(value) != nil {
		return ErrInvalid
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return ErrInvalid
	}
	return nil
}
func (f *Files) writeJSON(name string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return f.atomic(name, func(out *os.File) error { _, e := out.Write(append(data, '\n')); return e })
}
func (f *Files) atomic(name string, write func(*os.File) error) error {
	if i, e := f.root.Lstat(name); e == nil && !i.Mode().IsRegular() {
		return ErrInvalid
	} else if e != nil && !os.IsNotExist(e) {
		return e
	}
	tmp := ".pending-" + randomID()
	p, err := f.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.root.Remove(tmp)
	err = write(p)
	if err == nil {
		err = p.Sync()
	}
	e := p.Close()
	if err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	if err = f.root.Rename(tmp, name); err != nil {
		return err
	}
	d, err := f.root.Open(".")
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
func defaultPolicy() Policy {
	return Policy{Revision: "initial", Mode: "manual", IntervalMinutes: 1440, DailyAt: "02:00", Timezone: "Asia/Shanghai"}
}
func (f *Files) policy() (Policy, error) {
	var s storedPolicy
	err := f.readJSON("policy.json", &s)
	if os.IsNotExist(err) {
		return defaultPolicy(), nil
	}
	if err != nil {
		return Policy{}, err
	}
	s.Policy.Owner, s.Policy.Approval, s.Policy.Epoch = s.Owner, s.Approval, s.Epoch
	if ValidatePolicy(s.Policy) != nil || s.Revision == "" {
		return Policy{}, ErrInvalid
	}
	return s.Policy, nil
}
func (f *Files) savePolicy(p Policy) error {
	return f.writeJSON("policy.json", storedPolicy{p, p.Owner, p.Approval, p.Epoch})
}
func (f *Files) status() (Status, error) {
	var s storedStatus
	err := f.readJSON("status.json", &s)
	if os.IsNotExist(err) {
		return Status{}, nil
	}
	s.Status.RequestKey = s.RequestKey
	return s.Status, err
}
func (f *Files) saveStatus(s Status) error {
	return f.writeJSON("status.json", storedStatus{s, s.RequestKey})
}
func slotName(slot string) (string, error) {
	switch slot {
	case "latest":
		return archiveName, nil
	case "previous":
		return previousName, nil
	}
	return "", ErrInvalid
}

// Two fixed immutable payload names. No paths from an HTTP client are used.
func (f *Files) OpenArchive(slot string) (*os.File, error) {
	name, err := slotName(slot)
	if err != nil {
		return nil, err
	}
	return regular(f.root, name)
}
func manifestReader(file *os.File) (Manifest, *tar.Reader, *io.SectionReader, error) {
	var m Manifest
	i, e := file.Stat()
	if e != nil || !i.Mode().IsRegular() || i.Size() < 1024 || i.Size() > MaxDumpBytes+(1<<20) {
		return m, nil, nil, ErrInvalid
	}
	sr := io.NewSectionReader(file, 0, i.Size())
	tr := tar.NewReader(sr)
	h, e := tr.Next()
	if e != nil || h.Name != "manifest.json" || h.Typeflag != tar.TypeReg || h.Size > 16384 || h.Size < 1 {
		return m, nil, nil, ErrInvalid
	}
	b, e := io.ReadAll(tr)
	if e != nil || strictJSON(b, &m) != nil {
		return m, nil, nil, ErrInvalid
	}
	if m.Contract != "campusos.database-backup/v1" || m.Scope != "database-only" || m.DumpBytes < 1 || m.DumpBytes > MaxDumpBytes || !hexValue(m.JobID, 16) || !hexValue(m.DumpSHA256, 32) || !hexValue(m.SchemaSHA256, 32) || m.CreatedAt.IsZero() || m.PostgreSQLMajor < 14 || m.PostgreSQLMajor > 99 {
		return m, nil, nil, ErrInvalid
	}
	h, e = tr.Next()
	if e != nil || h.Name != "database.dump" || h.Typeflag != tar.TypeReg || h.Size != m.DumpBytes {
		return m, nil, nil, ErrInvalid
	}
	return m, tr, sr, nil
}
func hexValue(v string, n int) bool {
	b, e := hex.DecodeString(v)
	return e == nil && len(b) == n && strings.ToLower(v) == v
}
func ReadManifest(file *os.File) (Manifest, error) { m, _, _, e := manifestReader(file); return m, e }
func verify(file *os.File, out io.Writer) (Manifest, error) {
	return verifyContext(context.Background(), file, out)
}
func verifyContext(ctx context.Context, file *os.File, out io.Writer) (Manifest, error) {
	m, tr, sr, e := manifestReader(file)
	if e != nil {
		return m, e
	}
	hash := sha256.New()
	n, e := io.Copy(io.MultiWriter(out, hash), contextReader{ctx, tr})
	if e != nil || n != m.DumpBytes || hex.EncodeToString(hash.Sum(nil)) != m.DumpSHA256 {
		return m, ErrInvalid
	}
	if _, e = tr.Next(); e != io.EOF {
		return m, ErrInvalid
	}
	buf := make([]byte, 32768)
	for {
		count, readErr := sr.Read(buf)
		for _, v := range buf[:count] {
			if v != 0 {
				return m, ErrInvalid
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return m, ErrInvalid
		}
	}
	return m, nil
}
func Verify(archive string) (Manifest, error) {
	p, e := os.Open(archive)
	if e != nil {
		return Manifest{}, ErrInvalid
	}
	defer p.Close()
	return verify(p, io.Discard)
}
func (f *Files) Info(slot string) *Manifest {
	p, e := f.OpenArchive(slot)
	if e != nil {
		return nil
	}
	defer p.Close()
	m, e := ReadManifest(p)
	if e != nil {
		return nil
	}
	return &m
}

type preparedArchive struct {
	name   string
	rotate bool
}

// Preparation can stream large files without holding Admin account/role locks.
func (f *Files) prepare(ctx context.Context, dump *os.File, m Manifest) (candidate *preparedArchive, err error) {
	tmp := ".archive-" + randomID()
	out, e := f.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	defer func() {
		if err != nil {
			f.root.Remove(tmp)
		}
	}()
	defer out.Close()
	tw := tar.NewWriter(out)
	raw, e := json.Marshal(m)
	if e != nil {
		return nil, e
	}
	e = tw.WriteHeader(&tar.Header{Name: "manifest.json", Mode: 0600, Typeflag: tar.TypeReg, Size: int64(len(raw))})
	if e == nil {
		_, e = tw.Write(raw)
	}
	if e == nil {
		e = tw.WriteHeader(&tar.Header{Name: "database.dump", Mode: 0600, Typeflag: tar.TypeReg, Size: m.DumpBytes})
	}
	if e == nil {
		_, e = dump.Seek(0, io.SeekStart)
	}
	if e == nil {
		_, e = io.Copy(tw, contextReader{ctx, dump})
	}
	if e == nil {
		e = tw.Close()
	}
	if e == nil {
		e = out.Sync()
	}
	if e != nil {
		return nil, e
	}
	if _, e = verifyContext(ctx, out, io.Discard); e != nil {
		return nil, e
	}
	rotate := false
	if old, e := f.OpenArchive("latest"); e == nil {
		_, e = verifyContext(ctx, old, io.Discard)
		old.Close()
		rotate = e == nil
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	return &preparedArchive{name: tmp, rotate: rotate}, nil
}
func (f *Files) install(candidate *preparedArchive) error {
	if candidate == nil || !strings.HasPrefix(candidate.name, ".archive-") || !hexValue(strings.TrimPrefix(candidate.name, ".archive-"), 16) {
		return ErrInvalid
	}
	if candidate.rotate {
		old, e := regular(f.root, archiveName)
		if e != nil {
			return e
		}
		old.Close()
		link := ".previous-" + randomID()
		defer f.root.Remove(link)
		if e = f.root.Link(archiveName, link); e != nil {
			return e
		}
		if i, e := f.root.Lstat(previousName); e == nil && !i.Mode().IsRegular() {
			return ErrInvalid
		} else if e != nil && !os.IsNotExist(e) {
			return e
		}
		if e = f.root.Rename(link, previousName); e != nil {
			return e
		}
	}
	if e := f.root.Rename(candidate.name, archiveName); e != nil {
		return e
	}
	d, e := f.root.Open(".")
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}

// Cleanup runs only while the database lease excludes every active backup job.
// It never walks other directories or removes unrecognized files.
func (f *Files) cleanPending() error {
	dir, e := f.root.Open(".")
	if e != nil {
		return e
	}
	defer dir.Close()
	entries, e := dir.ReadDir(4097)
	if e != nil && e != io.EOF {
		return e
	}
	if len(entries) > 4096 {
		return ErrUnavailable
	}
	for _, entry := range entries {
		for _, prefix := range []string{".dump-", ".archive-", ".pending-", ".previous-"} {
			if strings.HasPrefix(entry.Name(), prefix) && hexValue(strings.TrimPrefix(entry.Name(), prefix), 16) {
				info, e := f.root.Lstat(entry.Name())
				if e != nil {
					return e
				}
				if !info.Mode().IsRegular() {
					return ErrInvalid
				}
				if e = f.root.Remove(entry.Name()); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(b []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.reader.Read(b)
}

// Extract verifies the whole payload before publishing into an empty directory.
func Extract(archive, destination string) (Manifest, error) {
	var m Manifest
	if _, e := os.Lstat(destination); !os.IsNotExist(e) {
		return m, ErrInvalid
	}
	file, e := os.Open(archive)
	if e != nil {
		return m, e
	}
	defer file.Close()
	info, e := file.Stat()
	if e != nil || !info.Mode().IsRegular() || info.Size() > MaxDumpBytes+(1<<20) {
		return m, ErrInvalid
	}
	m, e = ReadManifest(file)
	if e != nil {
		return m, e
	}
	parent := filepath.Dir(destination)
	if e = os.MkdirAll(parent, 0700); e != nil {
		return m, e
	}
	stage, e := os.MkdirTemp(parent, ".database-backup-")
	if e != nil {
		return m, e
	}
	defer os.RemoveAll(stage)
	out, e := os.OpenFile(filepath.Join(stage, "database.dump"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return m, e
	}
	m, e = verify(file, out)
	if e == nil {
		e = out.Sync()
	}
	ce := out.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return m, e
	}
	if e = os.WriteFile(filepath.Join(stage, "manifest.json"), mustJSON(m), 0600); e != nil {
		return m, e
	}
	if _, e = os.Lstat(destination); !os.IsNotExist(e) {
		return m, ErrInvalid
	}
	if e = os.Rename(stage, destination); e != nil {
		return m, e
	}
	return m, nil
}
func mustJSON(v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	return append(b, '\n')
}
func ValidatePolicy(p Policy) error {
	if p.Mode != "manual" && p.Mode != "interval" && p.Mode != "daily" {
		return ErrInvalid
	}
	if p.IntervalMinutes < 60 || p.IntervalMinutes > 10080 {
		return ErrInvalid
	}
	if len(p.DailyAt) != 5 {
		return ErrInvalid
	}
	if _, e := time.Parse("15:04", p.DailyAt); e != nil {
		return ErrInvalid
	}
	if len(p.Timezone) > 80 || (!strings.Contains(p.Timezone, "/") && p.Timezone != "UTC") {
		return ErrInvalid
	}
	if _, e := time.LoadLocation(p.Timezone); e != nil {
		return ErrInvalid
	}
	return nil
}
func nextRun(p Policy, now time.Time) *time.Time {
	if p.Mode == "manual" {
		return nil
	}
	if p.Mode == "interval" {
		t := now.Add(time.Duration(p.IntervalMinutes) * time.Minute)
		return &t
	}
	loc, _ := time.LoadLocation(p.Timezone)
	clock, _ := time.Parse("15:04", p.DailyAt)
	local := now.In(loc)
	t := time.Date(local.Year(), local.Month(), local.Day(), clock.Hour(), clock.Minute(), 0, 0, loc)
	if !t.After(now) {
		t = t.AddDate(0, 0, 1)
	}
	return &t
}
