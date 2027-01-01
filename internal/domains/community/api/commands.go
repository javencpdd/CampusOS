package api

import (
	"errors"

	"github.com/google/uuid"
)

type Visibility string

const (
	Members Visibility = "members"
	Owner   Visibility = "owner"
)

type NewThread struct {
	CommandID  uuid.UUID  `json:"commandId"`
	BoardID    uuid.UUID  `json:"boardId"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	Visibility Visibility `json:"visibility"`
	Tags       []string   `json:"tags,omitempty"`
}

type Board struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Reference struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision"`
}

var (
	ErrInvalid  = errors.New("invalid community input")
	ErrNotFound = errors.New("content unavailable")
	ErrConflict = errors.New("community state changed")
)
