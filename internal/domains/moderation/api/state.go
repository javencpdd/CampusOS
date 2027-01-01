package api

import identity "github.com/campusos/CampusOS/internal/domains/identity/api"

// Conflict is computed for the requesting principal, not supplied by clients.
func (r Record) Conflict(actor identity.Actor) bool {
	return actor.Is(identity.User) && (r.Subject.AuthorID == actor.ID || r.Reporter)
}

// CurrentRevision is the version tied to this case, not a fresh grant
// to read the subject. Verify it again with the community owner.
func (r Record) CurrentRevision() int64 {
	if r.AppliedRevision > 0 {
		return r.AppliedRevision
	}
	return r.Subject.Revision
}
