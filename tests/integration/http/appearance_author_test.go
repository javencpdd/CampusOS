package http_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

func TestImportStandaloneExample(t *testing.T) {
	t.Parallel()
	s := start(t)
	admin := s.owner(t)
	directory := "../../../examples/themes/river"
	read := func(path string) []byte {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	files := map[string][]byte{}
	for _, name := range []string{"manifest.json", "tokens.json", "layout.json", "surfaces.json"} {
		files[name] = read(filepath.Join(directory, name))
	}
	pack, err := theme.Assemble(files)
	if err != nil {
		t.Fatal(err)
	}
	example, err := theme.Parse(read(directory + ".json"))
	if err != nil || !reflect.DeepEqual(pack, example) {
		t.Fatal("editable example differs from portable package", err)
	}
	raw, err := theme.Encode(pack)
	if err != nil {
		t.Fatal(err)
	}
	approved := response[theme.Pack](t, admin, "POST", styleAdmin+"/inspect", api.Inspect{Source: string(raw)}, 200)
	if !reflect.DeepEqual(approved, pack) {
		t.Fatal("import changed package")
	}
	installed := response[api.Reference](t, admin, "POST", packsPath, api.Install{Edit: api.Edit{Pack: approved}, CommandID: uuid.New()}, 200)
	path := stylePublic + incarnation(installed.ID.String(), installed.Revision)
	published := response[theme.Pack](t, newBrowser(t, s.root), "GET", path, nil, 200)
	if !reflect.DeepEqual(published, pack) {
		t.Fatal("publication changed package")
	}
}
