package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

const example = "../../plugins/admin/review-hints/manifest.json"

func previewFile(t *testing.T, name string) coverage {
	t.Helper()
	var out bytes.Buffer
	if err := run([]string{"preview", name}, &out); err != nil {
		t.Fatal(err)
	}
	var result coverage
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestPreviewCoverage(t *testing.T) {
	report := previewFile(t, example)
	if report.SignatureVerified || report.Cases != 63 || report.WithHint != 29 ||
		!reflect.DeepEqual(report.FirstHits, []int{9, 3, 17}) || len(report.Shadowed) != 0 {
		t.Fatal("unexpected result for the reference rules")
	}
	seen := map[sdk.Filter]bool{}
	for _, item := range report.Examples {
		if seen[item.Filter] {
			t.Fatal("duplicate combination")
		}
		seen[item.Filter] = true
		switch {
		case item.State == "appealed":
			if item.Rule != 1 || item.Hint != "independent-review" {
				t.Fatal("appeal should win")
			}
		case item.State == "pending" && item.AgeBand == "over-24h":
			if item.Rule != 2 || item.Hint != "backlog" {
				t.Fatal("old pending case")
			}
		case item.CountBand == "five-plus":
			if item.Rule != 3 || item.Hint != "multiple-reports" {
				t.Fatal("report count")
			}
		default:
			if item.Rule != 0 || item.Hint != "" {
				t.Fatal("unmatched input returned a hint")
			}
		}
	}
	if len(seen) != 63 {
		t.Fatal("missing cases")
	}
}

func TestPreviewShadowingAndTrust(t *testing.T) {
	dir := t.TempDir()
	raw, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	m, err := sdk.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	m.Rules = append(m.Rules, sdk.Rule{When: sdk.Filter{State: "appealed", CountBand: "one"}, Hint: "backlog"})
	manifest, key, bundle := filepath.Join(dir, "test.json"), filepath.Join(dir, "key"), filepath.Join(dir, "example.cosadmin")
	raw, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, raw, 0600); err != nil {
		t.Fatal(err)
	}
	expected := previewFile(t, manifest)
	if !reflect.DeepEqual(expected.Shadowed, []int{4}) || expected.FirstHits[3] != 0 {
		t.Fatal("failed to detect an unreachable rule")
	}
	var out bytes.Buffer
	if err = run([]string{"keygen", "campus", key}, &out); err != nil {
		t.Fatal(err)
	}
	trust := strings.TrimSpace(strings.TrimPrefix(out.String(), keyEnv+"="))
	out.Reset()
	if err = run([]string{"pack", key, manifest, bundle}, &out); err != nil {
		t.Fatal(err)
	}
	t.Setenv(keyEnv, "")
	if err = run([]string{"preview", bundle}, &out); err == nil || out.Len() != 0 {
		t.Fatal("preview accepted an untrusted package")
	}
	t.Setenv(keyEnv, trust)
	expected.SignatureVerified = true
	if !reflect.DeepEqual(previewFile(t, bundle), expected) {
		t.Fatal("signed preview differs from unsigned rules")
	}
	if err = os.WriteFile(bundle, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err = run([]string{"preview", bundle}, &out); err == nil || out.Len() != 0 {
		t.Fatal("unsigned fallback on signed input")
	}
}

func TestPreviewRejectsPersonalTarget(t *testing.T) {
	raw, err := os.ReadFile(example)
	if err != nil {
		t.Fatal(err)
	}
	other := bytes.Replace(raw, []byte(`"target": "admin"`), []byte(`"target": "windows-user"`), 1)
	if bytes.Equal(raw, other) {
		t.Fatal("missing reference target")
	}
	for _, name := range []string{"manifest.json", "demo.cosuser"} {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, other, 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := run([]string{"preview", path}, &out); err == nil || out.Len() != 0 {
			t.Fatal("personal target returned a preview")
		}
	}
}
