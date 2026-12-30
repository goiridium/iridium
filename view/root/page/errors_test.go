package page

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

func errorPages() map[string]templ.Component {
	return map[string]templ.Component{
		"400": BadRequestPage(),
		"401": UnauthorizedPage(),
		"403": ForbiddenPage(),
		"404": NotFoundPage(),
		"500": InternalServerErrorPage(),
		"503": ServiceUnavailablePage(),
	}
}

func renderErrorPage(t *testing.T, status string, page templ.Component) (out string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("the %s page panicked: %v", status, r)
			out = "panicked " + status
		}
	}()
	var buf bytes.Buffer
	if err := page.Render(context.Background(), &buf); err != nil {
		t.Fatalf("render the %s page: %v", status, err)
	}
	return buf.String()
}

// The error pages render the shared error view. The 401 page asked for it
// with a value where the view takes a pointer, so it never resolved, and
// every page then rendered the nil component it got back on any resolution
// failure: a nil-pointer panic halfway through the response, whenever the
// ErrorPages middleware answered a full page load with 401.
func TestErrorPagesRender(t *testing.T) {
	t.Run("error view fails", func(t *testing.T) {
		registry.RegisterNamedView(viewname.ErrorView, func(*ErrorPageData) (templ.Component, error) {
			return nil, errors.New("error view unavailable")
		})
		for status, page := range errorPages() {
			if out := renderErrorPage(t, status, page); out == "" {
				t.Errorf("the %s page rendered nothing", status)
			}
		}
	})
	t.Run("error view works", func(t *testing.T) {
		registry.RegisterNamedView(viewname.ErrorView, func(u *ErrorPageData) (templ.Component, error) {
			return ErrorPage(u), nil
		})
		for status, page := range errorPages() {
			if out := renderErrorPage(t, status, page); !strings.Contains(out, status) {
				t.Errorf("the %s page does not show its status: %q", status, out)
			}
		}
	})
}
