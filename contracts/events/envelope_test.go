package events

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/google/uuid"
)

func TestPublishedExample(t *testing.T) {
	data, err := os.ReadFile("thread-published.example.json")
	if err != nil {
		t.Fatal(err)
	}
	var item Envelope
	if err = json.Unmarshal(data, &item); err != nil {
		t.Fatal(err)
	}
	if item.Name != CommunityThreadPublished || !item.Name.Valid() || item.SchemaVersion != 1 || item.ResourceVersion != 1 ||
		item.CorrelationID == uuid.Nil || item.EventID == uuid.Nil || item.ResourceID == uuid.Nil || item.OccurredAt.IsZero() {
		t.Fatal("invalid example")
	}
	out, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if json.Unmarshal(data, &want) != nil || json.Unmarshal(out, &got) != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("example drifts from envelope")
	}
	if bytes.Contains(out, []byte("body")) || Name("unknown").Valid() {
		t.Fatal("unexpected event shape")
	}
}
