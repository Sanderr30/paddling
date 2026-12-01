package entity

import (
	"errors"

	"github.com/google/uuid"
)

type Source struct {
	ID      uuid.UUID
	Name    string
	Slug    string
	BaseURL string
	Active  bool
}

var (
	ErrSourceNotFound = errors.New("source not found")
	ErrSourceSlugUsed = errors.New("source slug already in use")
	ErrSourceURLUsed  = errors.New("source URL already in use")
)
