package paging

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPositionsAreBoundToSelection(t *testing.T) {
	id := uuid.New()
	instant := time.Now().UTC().Truncate(time.Microsecond)
	cursor := Format("case/list", instant, id)
	p, err := Parse("case/list", cursor)
	if err != nil || p.ID != id || !p.Time.Equal(instant) {
		t.Fatal(p, err)
	}
	for _, invalid := range []string{cursor + "=", cursor + "\n", Format("other", instant, id), Format("case/list", instant, uuid.Nil)} {
		if _, err := Parse("case/list", invalid); err == nil {
			t.Fatalf("accepted %q", invalid)
		}
	}
}
