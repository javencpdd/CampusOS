package dbbackup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sample(t *testing.T, f *Files, body string) (*os.File, Manifest) {
	t.Helper()
	out, e := f.root.OpenFile(".fixture-"+randomID(), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { out.Close(); f.root.Remove(filepath.Base(out.Name())) })
	if _, e = out.WriteString(body); e != nil {
		t.Fatal(e)
	}
	h := sha256.Sum256([]byte(body))
	return out, Manifest{Contract: "campusos.database-backup/v1", JobID: randomID(), CreatedAt: time.Now().UTC(), DumpBytes: int64(len(body)), DumpSHA256: hex.EncodeToString(h[:]), SchemaSHA256: strings.Repeat("a", 64), PostgreSQLMajor: 16, Scope: "database-only"}
}
func publishSample(t *testing.T, f *Files, body string) Manifest {
	t.Helper()
	dump, m := sample(t, f, body)
	candidate, e := f.prepare(context.Background(), dump, m)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.install(candidate); e != nil {
		t.Fatal(e)
	}
	return m
}
func TestAtomicArchivesRetainLastGoodAndRejectCorruption(t *testing.T) {
	dir := t.TempDir()
	f, e := NewFiles(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	first := publishSample(t, f, "owned-first-dump")
	second := publishSample(t, f, "owned-second-dump")
	if f.Info("latest").JobID != second.JobID || f.Info("previous").JobID != first.JobID {
		t.Fatal("archive rotation lost history")
	}
	dump, m := sample(t, f, "bad-candidate")
	m.DumpSHA256 = strings.Repeat("0", 64)
	if _, e = f.prepare(context.Background(), dump, m); e == nil {
		t.Fatal("hash mismatch accepted")
	}
	if f.Info("latest").JobID != second.JobID || f.Info("previous").JobID != first.JobID {
		t.Fatal("failure changed successful archives")
	}
	archive := filepath.Join(dir, archiveName)
	if _, e = Verify(archive); e != nil {
		t.Fatal(e)
	}
	destination := filepath.Join(t.TempDir(), "restored")
	if _, e = Extract(archive, destination); e != nil {
		t.Fatal(e)
	}
	data, _ := os.ReadFile(filepath.Join(destination, "database.dump"))
	if string(data) != "owned-second-dump" {
		t.Fatal("wrong extract")
	}
	if _, e = Extract(archive, destination); e == nil {
		t.Fatal("existing destination overwritten")
	}
	i, _ := os.Stat(archive)
	if i.Mode().Perm() != 0600 {
		t.Fatal("dump not private")
	}
	b, _ := os.ReadFile(archive)
	for _, mode := range []string{"appended", "changed", "truncated"} {
		t.Run(mode, func(t *testing.T) {
			bad := append([]byte(nil), b...)
			switch mode {
			case "appended":
				bad = append(bad, []byte("hidden payload")...)
			case "changed":
				bad[1536] ^= 1
			case "truncated":
				bad = bad[:len(bad)/2]
			}
			path := filepath.Join(t.TempDir(), "bad.tar")
			os.WriteFile(path, bad, 0600)
			if _, e := Verify(path); e == nil {
				t.Fatal("corrupt archive verified")
			}
			dest := filepath.Join(t.TempDir(), "unpublished")
			if _, e := Extract(path, dest); e == nil {
				t.Fatal("corrupt extraction accepted")
			}
			if _, e := os.Stat(dest); !os.IsNotExist(e) {
				t.Fatal("partial extraction published")
			}
		})
	}
}
func TestFixedSlotsAndSymlinksCannotEscapeBackupRoot(t *testing.T) {
	dir := t.TempDir()
	f, e := NewFiles(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	for _, slot := range []string{"../policy.json", "policy.json", "/etc/passwd", "latest/../previous", ""} {
		if _, e = f.OpenArchive(slot); e == nil {
			t.Fatal("arbitrary path accepted")
		}
	}
	outside := filepath.Join(t.TempDir(), "outside")
	os.WriteFile(outside, []byte("do-not-touch"), 0600)
	if e = os.Symlink(outside, filepath.Join(dir, archiveName)); e != nil {
		t.Skip("symlinks unavailable")
	}
	if _, e = f.OpenArchive("latest"); e == nil {
		t.Fatal("symlink opened")
	}
	dump, m := sample(t, f, "owned")
	candidate, e := f.prepare(context.Background(), dump, m)
	if e == nil {
		defer f.root.Remove(candidate.name)
		if e = f.install(candidate); e == nil {
			t.Fatal("symlink rotation accepted")
		}
	}
	b, _ := os.ReadFile(outside)
	if string(b) != "do-not-touch" {
		t.Fatal("outside file altered")
	}
}
func TestPolicyPrivacyAndScheduleCalculation(t *testing.T) {
	f, e := NewFiles(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	p := defaultPolicy()
	p.Owner, p.Approval, p.Epoch = "private-owner", "private-proof", "private-epoch"
	if e = f.savePolicy(p); e != nil {
		t.Fatal(e)
	}
	got, e := f.policy()
	if e != nil || got.Owner != p.Owner || got.Approval != p.Approval || got.Epoch != p.Epoch {
		t.Fatal("approval not persisted", e)
	}
	b, _ := json.Marshal(got)
	if strings.Contains(string(b), "private-") {
		t.Fatal("approval leaked")
	}
	now := time.Date(2026, 11, 16, 19, 0, 0, 0, time.UTC)
	if nextRun(p, now) != nil {
		t.Fatal("manual mode schedules itself")
	}
	p.Mode = "daily"
	next := nextRun(p, now)
	if next == nil || !next.Equal(time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)) {
		t.Fatal("timezone daily time incorrect", next)
	}
	p.Mode = "interval"
	p.IntervalMinutes = 60
	if next := nextRun(p, now); next == nil || !next.Equal(now.Add(time.Hour)) {
		t.Fatal("interval incorrect")
	}
	for _, mode := range []string{"invalid-mode", "short-interval", "clock", "zone"} {
		q := p
		switch mode {
		case "invalid-mode":
			q.Mode = "restore"
		case "short-interval":
			q.IntervalMinutes = 1
		case "clock":
			q.DailyAt = "27:00"
		case "zone":
			q.Timezone = "../../etc/passwd"
		}
		if ValidatePolicy(q) == nil {
			t.Fatal("invalid policy accepted", mode)
		}
	}
}

func TestCorruptCurrentCannotReplacePreviousGoodAndOnlyOwnedTempsAreCleaned(t *testing.T) {
	dir := t.TempDir()
	f, e := NewFiles(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	first := publishSample(t, f, "good-first")
	publishSample(t, f, "good-second")
	current := filepath.Join(dir, archiveName)
	body, _ := os.ReadFile(current)
	body[1536] ^= 1
	os.WriteFile(current, body, 0600)
	repaired := publishSample(t, f, "repair")
	if f.Info("latest").JobID != repaired.JobID || f.Info("previous").JobID != first.JobID {
		t.Fatal("corrupt current displaced a good predecessor")
	}
	orphan := ".dump-" + randomID()
	os.WriteFile(filepath.Join(dir, orphan), []byte("interrupted candidate"), 0600)
	os.WriteFile(filepath.Join(dir, ".dump-unrecognized"), []byte("keep"), 0600)
	if e = f.cleanPending(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dir, orphan)); !os.IsNotExist(e) {
		t.Fatal("owned orphan retained")
	}
	if _, e = os.Stat(filepath.Join(dir, ".dump-unrecognized")); e != nil {
		t.Fatal("foreign file deleted")
	}
	if f.Info("latest").JobID != repaired.JobID || f.Info("previous").JobID != first.JobID {
		t.Fatal("cleanup erased backups")
	}
}
