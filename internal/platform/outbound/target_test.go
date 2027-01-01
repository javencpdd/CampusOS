package outbound

import "testing"

func TestFixedDestinations(t *testing.T) {
	for _, in := range []string{"https://models.example/one", "http://127.0.0.1:1234/api", "http://[::1]:1234/v1/chat/completions"} {
		if _, err := Target(in); err != nil {
			t.Fatal(in, err)
		}
	}
	for _, in := range []string{"http://campus.example", "http://localhost:8080/", "ftp://host/path", "https://user:secret@portal.example", "https://portal.example/x?token=value", "https://portal.example/#", "http://[::1]:0", "https://unterminated:", "file:///local", "/relative", "https://test.example/%20", "https://test.example/a b"} {
		if _, err := Target(in); err == nil {
			t.Fatal(in)
		}
	}
}
