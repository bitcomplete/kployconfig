package kployconfig

import (
	"fmt"
	"strings"
)

// ValidationError locates one validation failure by a dotted field
// path (e.g. "preview.ingress[0].service.port").
type ValidationError struct {
	Path    string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Message)
}

// ValidationErrors aggregates field-level failures from Validate or Load.
type ValidationErrors []ValidationError

func (es ValidationErrors) Error() string {
	switch len(es) {
	case 0:
		return ""
	case 1:
		return es[0].Error()
	}
	msgs := make([]string, len(es))
	for i, e := range es {
		msgs[i] = e.Error()
	}
	return fmt.Sprintf("%d validation errors:\n  - %s", len(es), strings.Join(msgs, "\n  - "))
}
