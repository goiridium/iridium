package utils

import (
	"bytes"
	"context"

	"github.com/a-h/templ"
)

func TemplStringCtx(ctx context.Context, t templ.Component) (string, error) {
	var b bytes.Buffer
	if err := t.Render(ctx, &b); err != nil {
		return "", err
	}
	return b.String(), nil
}

func TemplString(t templ.Component) (string, error) {
	return TemplStringCtx(context.Background(), t)
}
