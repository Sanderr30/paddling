package entity

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

type News struct {
	ID          uuid.UUID
	Title       string
	URL         string
	Category    string
	PublishedAt time.Time
	Summary     string
	ImageURL    *string
	Published   bool
}

// NewsEdit holds only the fields that can be changed by an editor.
type NewsEdit struct {
	Title    string
	Category string
	Summary  string
	ImageURL *string
}

type NewsIngest struct {
	NewsEdit
	URL         string
	PublishedAt time.Time
	SourceID    uuid.UUID
}

type NewsListQuery struct {
	All      bool
	Category string
	Limit    int32
	Offset   int32
}

var ErrNewsNotFound = errors.New("news not found")

// NewsNotFound identifies the missing source or article involved in an operation.
type NewsNotFound struct {
	ID    uuid.UUID
	Cause error
}

func (e NewsNotFound) Error() string {
	return e.Cause.Error() + ": " + e.ID.String()
}

func (e NewsNotFound) Unwrap() error {
	return e.Cause
}
