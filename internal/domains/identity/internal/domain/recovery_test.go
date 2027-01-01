package domain

import "testing"

func TestContactInput(t *testing.T) {
	got, err := Mailbox(" Reader+box@School.EXAMPLE ")
	if err != nil || got != "Reader+box@school.example" || MaskAddress(got) != "R***@school.example" {
		t.Fatal("mailbox parsing")
	}
	for _, in := range []string{"", "user", "reader@here", "a@", "a@b.example\n", "Name <test@example.test>", "user1@example.test,other@example.test", "测试@example.test", "user@[127.0.0.1]"} {
		if _, err := Mailbox(in); err == nil {
			t.Fatalf("unexpected address: %q", in)
		}
	}
}
