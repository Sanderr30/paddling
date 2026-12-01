package entity

import (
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
	PublishedAt *time.Time
	SourceID    *uuid.UUID
}

type NewsListQuery struct {
	All      bool
	Category string
	Limit    int32
	Offset   int32
}

type NewsValidationError string

func (e NewsValidationError) Error() string { return string(e) }

const (
	NewsInvalidLimit  NewsValidationError = "limit должен быть положительным целым числом"
	NewsInvalidOffset NewsValidationError = "Некорректное смещение страницы"
)

type NewsNotFound string

func (e NewsNotFound) Error() string { return string(e) }
