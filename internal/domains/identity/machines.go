package identity

import (
	"context"
	"os"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/identity/internal/machine"
)

type Machines struct{ directory *machine.Directory }

func LoadMachines(raw string) (*Machines, error) {
	d, err := machine.Load(raw, os.LookupEnv)
	if err != nil {
		return nil, err
	}
	return &Machines{directory: d}, nil
}
func (m *Machines) Machines() []api.Machine { return m.directory.Machines() }
func (m *Machines) ResolveMachine(ctx context.Context, token string) (api.Machine, error) {
	return m.directory.ResolveMachine(ctx, token)
}
