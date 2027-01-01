package documents

import (
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/documents/internal/postgres"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// AssetReferences reads retained originals for the local inspection command.
func AssetReferences(d *db.Database) assets.ReferencePage {
	return postgres.New(d).AssetReferences
}
