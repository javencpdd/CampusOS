package main

import (
	"bytes"
	"os"
	"testing"
)

func TestCheckedInTypesAndInvalidChanges(t *testing.T) {
	if err := run("../..", false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../contracts/events/envelope.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]string{{"uuid", "text"}, {"false", "true"}, {"community.thread.published", "unknown"}, {"\"const\": 1", "\"const\": 2"}} {
		if _, _, err := generate(bytes.Replace(data, []byte(pair[0]), []byte(pair[1]), 1)); err == nil {
			t.Errorf("accepted %q", pair)
		}
	}
}
