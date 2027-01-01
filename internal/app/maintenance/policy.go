package maintenance

import (
	"github.com/campusos/CampusOS/internal/connectors"
	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/inference"
	"github.com/campusos/CampusOS/internal/domains/knowledge"
	"github.com/campusos/CampusOS/internal/extensions"
	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/internal/platform/events"
)

func RecoveryPolicy() restore.Policy {
	return restore.Policy{
		Identity: identity.Quarantine, Events: events.Quarantine, Knowledge: knowledge.Quarantine,
		Inference: inference.Quarantine, Extensions: extensions.Quarantine, Connectors: connectors.Quarantine,
	}
}
