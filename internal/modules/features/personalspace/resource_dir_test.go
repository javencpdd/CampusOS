package space

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	identitydomain "github.com/campusos/CampusOS/internal/modules/core/identity/domain"
	"github.com/campusos/CampusOS/internal/platform/reliability"
	"github.com/campusos/CampusOS/internal/platform/transaction"
)

func TestOwnSpaceStylesUseInjectedRootAndIgnoreEnvironmentRedirection(t *testing.T) {
	root := t.TempDir()
	writeStyleVariantSource(t, root, styleVariantFiles())
	t.Setenv("RESOURCE_DIR", t.TempDir())
	repo := NewMemoryRepository()
	users := newFakeUserLookup(&identitydomain.User{ID: "1001", Username: "owner", Status: "active"})
	svc := NewServiceWithResourceDir(repo, users, root)
	events := reliability.NewMemoryStore()
	svc.SetReliability(reliability.NewService(transaction.NewMemory(repo, events), events))
	before, beforeEvents := repo.Snapshot(), events.Snapshot()
	t.Setenv("RESOURCE_DIR", t.TempDir())
	catalog, err := svc.ListOwnSpaceSourceStylePacks(context.Background(), spaceOwnerProof)
	if err != nil || catalog == nil || len(catalog.Items) != 1 || catalog.Items[0].Name != "variant-space" {
		t.Fatal(catalog, err)
	}
	raw, err := json.Marshal(catalog)
	if err != nil || strings.Contains(string(raw), root) || !reflect.DeepEqual(before, repo.Snapshot()) || !reflect.DeepEqual(beforeEvents, events.Snapshot()) {
		t.Fatal("injected catalog exposed paths or wrote state", string(raw), err)
	}
	ack, err := svc.ApplyOwnSpaceSourceStylePack(context.Background(), "variant-space", spaceOwnerProof)
	if err != nil || ack == nil || ack.OwnerID != "1001" {
		t.Fatal("authorized source application lost injected root", ack, err)
	}
}
