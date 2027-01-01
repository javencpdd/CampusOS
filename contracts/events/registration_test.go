package events

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
)

func TestRegistrationExample(t *testing.T) {
	data, err := os.ReadFile("registration-updated.example.json")
	if err != nil {
		t.Fatal(err)
	}
	var item Envelope
	if err = json.Unmarshal(data, &item); err != nil || item.Name != IdentityRegistrationUpdated || !item.Name.Valid() ||
		item.SchemaVersion != 1 || item.ResourceVersion != 2 || item.ResourceID == uuid.Nil || item.EventID == uuid.Nil ||
		item.CorrelationID == uuid.Nil || item.OccurredAt.IsZero() {
		t.Fatalf("invalid registration event: %v", err)
	}
}
