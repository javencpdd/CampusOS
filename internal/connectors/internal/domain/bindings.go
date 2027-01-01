package domain

import (
	"regexp"
	"slices"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const (
	MCP     = "mcp"
	Message = "message"
)

var channel = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)

func Valid(in api.Change) bool { return in.CommandID != uuid.Nil && in.ExpectedRevision >= 0 }
func ValidAccess(in api.Access) bool {
	if in.MachineID == uuid.Nil || in.MachineDigest == "" || in.Collection.ID == uuid.Nil || in.Collection.Revision < 1 {
		return false
	}
	switch in.Protocol {
	case MCP:
		return in.Channel == ""
	case Message:
		return !in.AllowRead && channel.MatchString(in.Channel)
	}
	return false
}

func Identified(in api.Access, list []identity.Machine) bool {
	return slices.ContainsFunc(list, func(m identity.Machine) bool { return m.ID == in.MachineID && m.Digest == in.MachineDigest })
}

func Current(in api.Binding, d api.Directory) bool {
	return in.Enabled && Identified(in.Access, d.Machines) && slices.ContainsFunc(d.Collections, func(c knowledge.Collection) bool { return c.Reference == in.Collection })
}

type Receipt struct {
	Binding       api.Reference
	RequestID     uuid.UUID
	Operation     string
	Digest        []byte
	Sources       []knowledge.Citation
	CorrelationID uuid.UUID
}
