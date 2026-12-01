package httpapi

import (
	"fmt"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/validation"
)

func ValidationMessage(problems validation.Problems) string {
	messages := make([]string, len(problems))
	for i, problem := range problems {
		messages[i] = problemMessage(problem)
	}
	return strings.Join(messages, "; ")
}

func problemMessage(p validation.Problem) string {
	field := p.Field
	switch field {
	case "source_id":
		field = "sourceId"
	case "published_at":
		field = "publishedAt"
	case "base_url":
		field = "baseUrl"
	}
	switch p.Rule {
	case validation.Blank:
		return fmt.Sprintf("%s: Поле '%s' не может быть пустым", field, field)
	case validation.Missing:
		return fmt.Sprintf("%s: Поле '%s' обязательно", field, field)
	case validation.InvalidURL:
		return fmt.Sprintf("Невалидный URL: '%s'", p.Value)
	case validation.InvalidSlug:
		return fmt.Sprintf("Невалидный slug: '%s'", p.Value)
	case validation.InvalidCategory:
		return "Некорректная категория новости"
	case validation.InvalidLimit:
		return "limit должен быть положительным целым числом"
	case validation.InvalidOffset:
		return "Некорректное смещение страницы"
	default:
		return "Некорректные данные"
	}
}
