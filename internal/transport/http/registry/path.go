package registry

import "github.com/google/uuid"

// PathID enforces the canonical UUID form advertised by the HTTP contract.
func (c *Call) PathID(key string) (uuid.UUID, error) {
	raw := c.Request.PathValue(key)
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil || id.String() != raw {
		return uuid.Nil, NotFound
	}
	return id, nil
}
