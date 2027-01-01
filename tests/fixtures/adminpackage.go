package fixtures

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

// Publisher is ephemeral. No private signing fixture lives in the repository.
type Publisher struct {
	Trust string
	key   ed25519.PrivateKey
}

func NewPublisher(t testing.TB) Publisher {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return Publisher{"campus=" + base64.StdEncoding.EncodeToString(pub), key}
}

func (p Publisher) Bundle(t testing.TB, version string, alter ...func(*sdk.Manifest)) string {
	t.Helper()
	_, source, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(source), "../../plugins/admin/review-hints/manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := sdk.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	m.Version = version
	for _, f := range alter {
		f(&m)
	}
	raw, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := sdk.Sign(raw, p.key)
	if err != nil {
		t.Fatal(err)
	}
	return string(bundle)
}

type PreviewCase struct {
	sdk.Filter
	Rule int    `json:"rule"`
	Hint string `json:"hint"`
}

// Verify all synthetic combinations in the browser against the signed rules
// selected by the actual Go matcher. No queue item enters this fixture.
func (p Publisher) Preview(t testing.TB, bundle string) []PreviewCase {
	t.Helper()
	keys, err := sdk.Trust(p.Trust)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := sdk.Verify([]byte(bundle), keys)
	if err != nil {
		t.Fatal(err)
	}
	var examples []PreviewCase
	for _, row := range sdk.Examples() {
		item := PreviewCase{Filter: row}
		if i, ok := sdk.FirstRule(pkg.Manifest.Rules, row); ok {
			item.Rule, item.Hint = i+1, pkg.Manifest.Rules[i].Hint
		}
		examples = append(examples, item)
	}
	return examples
}
