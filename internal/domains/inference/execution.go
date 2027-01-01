package inference

import "context"

func (m *Module) Initialize(ctx context.Context) error { return m.service.Initialize(ctx) }
func (m *Module) Recover(ctx context.Context) error    { return m.service.Recover(ctx) }
func (m *Module) Worker(ctx context.Context)           { m.service.Worker(ctx) }
