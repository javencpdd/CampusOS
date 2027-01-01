package webhook

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEndpointBoundToOperator(t *testing.T) {
	const config = `[{"id":"00dafbe1-fba3-4984-a647-db0a017de695","label":"通知","url":"https://delivery.example/school","credential":"AB","idempotent":true}]`
	secret := strings.Repeat("Z", 44)
	read := func(k string) (string, bool) { return secret, k == "CAMPUSOS_WEBHOOK_KEY_AB" }
	unset, err := New("", read)
	if err != nil || unset.Endpoints() == nil || len(unset.Endpoints()) != 0 {
		t.Fatal("not disabled")
	}
	valid, err := New(config, read)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(valid.Endpoints())
	if strings.Contains(string(data), secret) || strings.Contains(string(data), "credential") {
		t.Fatal("unexpected key in catalog")
	}
	for _, fragment := range []string{"null", "{}", "[] []", strings.Replace(config, "AB", "NO", 1),
		strings.Replace(config, "https:", "http:", 1), strings.Replace(config, "school", "school?key=x", 1),
		strings.Replace(config, "通知", "通知\u202e", 1), strings.Replace(config, "idempotent", "other", 1),
		config[:len(config)-1] + "," + config[1:]} {
		if c, err := New(fragment, read); err == nil || c != nil {
			t.Fatal("invalid configuration was accepted")
		}
	}
	for _, change := range [][2]string{{"true", "false"}, {"school", "site"}, {"通知", "新通知"}} {
		c, err := New(strings.Replace(config, change[0], change[1], 1), read)
		if err != nil || c.Endpoints()[0].Digest == valid.Endpoints()[0].Digest {
			t.Fatal(change)
		}
	}
}
