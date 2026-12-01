package validation

import "strings"

type Rule string

const (
	Blank           Rule = "blank"
	Missing         Rule = "missing"
	InvalidURL      Rule = "invalid URL"
	InvalidSlug     Rule = "invalid slug"
	InvalidCategory Rule = "invalid category"
	InvalidLimit    Rule = "invalid limit"
	InvalidOffset   Rule = "invalid offset"
)

type Problem struct {
	Field string
	Rule  Rule
	Value string
}

type Problems []Problem

func (p Problems) Error() string {
	issues := make([]string, len(p))
	for i, issue := range p {
		issues[i] = issue.Field + ": " + string(issue.Rule)
	}
	return strings.Join(issues, "; ")
}
