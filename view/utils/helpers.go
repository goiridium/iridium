package utils

import (
	"bytes"
	"context"

	"github.com/a-h/templ"
)

// TemplString returns the rendered string of a templ.Component. It uses the background context
// and does not use the request context!
func TemplString(t templ.Component) (string, error) {
	var b bytes.Buffer
	if err := t.Render(context.Background(), &b); err != nil {
		return "", err
	}
	return b.String(), nil
}
