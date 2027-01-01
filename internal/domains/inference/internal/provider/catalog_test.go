package provider

import (
	"encoding/json"
	"strings"
	"testing"
)

const example = `{"version":1,"providers":[{"id":"school","label":"校园网关","protocol":"chat-completions","url":"https://campus.example/chat","credential":"CHAT"}],"models":[{"id":"draft","providerId":"school","label":"校园模型","remoteModel":"alpha-v1","capability":"text","maxOutputTokens":1024}]}`

func TestCatalogApprovalBindsIdentityAndDestination(t *testing.T) {
	load := func(s, value string) *Catalog {
		c, err := New(s, func(key string) (string, bool) {
			if key != "CAMPUSOS_MODEL_TOKEN_CHAT" && key != "CAMPUSOS_MODEL_TOKEN_NEW" {
				t.Fatal("unexpected reference")
			}
			return value, value != ""
		})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	first := load(example, "test-value")
	public, _ := json.Marshal(first.Targets())
	if strings.Contains(string(public), "test-value") || strings.Contains(string(public), "CHAT") || strings.Contains(string(public), "/chat") {
		t.Fatal("leaked operator configuration")
	}
	base := first.Targets()[0]
	if !base.Ready || base.Origin != "https://campus.example" || !base.Authenticated || base.Provider != "校园网关" || len(base.Digest) != 64 {
		t.Fatal(base)
	}
	for _, value := range []string{"coSd1_fixture", "cosa1_fixture"} {
		unavailable := load(example, value)
		if unavailable.Targets()[0].Ready || unavailable.entries[0].token != "" {
			t.Error("forum credential accepted as a model key")
		}
	}
	if load(example, "rotated").Targets()[0] != base {
		t.Fatal("rotation changed approval")
	}
	if t1 := load(example, "").Targets()[0]; t1.Ready || t1.Digest != base.Digest {
		t.Fatal("credential readiness")
	}
	for _, pair := range [][2]string{{"alpha-v1", "alpha-v2"}, {"/chat", "/other"}, {"CHAT", "NEW"}, {"school", "another"}, {"1024", "512"}} {
		if load(strings.ReplaceAll(example, pair[0], pair[1]), "test-value").Targets()[0].Digest == base.Digest {
			t.Error("stale approval", pair)
		}
	}
}

func TestMissingAndMalformedConfiguration(t *testing.T) {
	missing := func(string) (string, bool) { return "", false }
	if targets, err := New("", missing); err != nil || len(targets.Targets()) != 0 {
		t.Fatal(err)
	}
	for _, input := range []string{"[]", example + "{}", "null", "[{}]", strings.Replace(example, "https", "http", 1), strings.Replace(example, "credential", "token", 1), strings.Replace(example, "school", "Upper", 1), strings.Replace(example, "校园模型", " \n", 1),
		strings.Replace(example, `"version":1`, `"version":1,"version":1`, 1), strings.Replace(example, `"text"`, `"tools"`, 1),
		strings.Replace(example, "chat-completions", "exec", 1), strings.Replace(example, "CHAT", "SECRET!", 1),
		strings.Replace(example, "校园模型", `名字cosd1_abc`, 1),
		strings.Replace(example, "alpha-v1", `cosa1_test`, 1),
		strings.Replace(example, "/chat", `/cosd1_test`, 1),
		strings.Replace(example, "providerId", "ProviderId", 1), strings.Replace(example, "1024", "4096", 1),
	} {
		if _, err := New(input, missing); err != ErrCatalog {
			t.Fatalf("expected generic error, got %v", err)
		}
	}
}
