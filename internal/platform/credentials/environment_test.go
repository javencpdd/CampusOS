package credentials

import "testing"

func TestTokenScope(t *testing.T) {
	called := 0
	get := func(key string) (string, bool) {
		called++
		if key != "APP_TOKEN_X_1" {
			t.Fatal("unexpected namespace")
		}
		return "local-test", true
	}
	for _, invalid := range []string{"hyphen-name", "bad/field", "a.b", " KEY"} {
		if _, err := Token(get, "APP_TOKEN_", invalid); err == nil {
			t.Fatal(invalid)
		}
	}
	if value, err := Token(get, "APP_TOKEN_", ""); err != nil || value != "" || called != 0 {
		t.Fatal("empty")
	}
	if value, err := Token(get, "APP_TOKEN_", "X_1"); err != nil || value != "local-test" || called != 1 {
		t.Fatal("lookup")
	}
}
