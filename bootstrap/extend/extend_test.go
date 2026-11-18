package extend_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/extend"
	"github.com/goiridium/iridium/core/context/ctxBase"
)

// A component written outside Iridium: a builder, the concrete it resolves
// to, and a view. This file may import only what such a package can.
type badge struct{ label string }

type badgeConcrete struct{ Label string }

const (
	badgeResolver = "extend_test.badge"
	badgeView     = "extend_test.badge.view"
)

func registerBadge() {
	extend.RegisterContextResolver(badgeResolver, func(_ *ctxBase.Context, b *badge) (*badgeConcrete, error) {
		return &badgeConcrete{Label: strings.ToUpper(b.label)}, nil
	})
	extend.RegisterContextFactory(badgeResolver, func(w http.ResponseWriter, r *http.Request, _ *badge) (*ctxBase.Context, error) {
		ctx := ctxBase.NewContext(r, w)
		return &ctx, nil
	})
	bootstrap.RegisterNamedView(badgeView, func(c *badgeConcrete) (templ.Component, error) {
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<b>"+c.Label+"</b>")
			return err
		}), nil
	})
}

func render(t *testing.T, component templ.Component) string {
	t.Helper()
	var out bytes.Buffer
	if err := component.Render(context.Background(), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	return out.String()
}

func TestAPackageOutsideIridiumCanAddAComponent(t *testing.T) {
	registerBadge()
	w, r := httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil)

	ctx := ctxBase.NewContext(r, w)
	concrete := extend.MustResolveConcreteWithContext[*badge, *badgeConcrete, *ctxBase.Context](
		&ctx, badgeResolver, &badge{label: "new"})
	if concrete == nil || concrete.Label != "NEW" {
		t.Fatalf("resolved with a context: got %+v, want Label NEW", concrete)
	}
	if got := render(t, extend.MustResolveTypedView(badgeView, concrete)); got != "<b>NEW</b>" {
		t.Fatalf("its view rendered %q, want <b>NEW</b>", got)
	}

	fromRequest := extend.MustResolveConcreteWithRequest[*badge, *badgeConcrete, *ctxBase.Context](
		w, r, badgeResolver, &badge{label: "req"})
	if fromRequest == nil || fromRequest.Label != "REQ" {
		t.Fatalf("resolved with a request: got %+v, want Label REQ", fromRequest)
	}

	component := extend.MustResolveComponentFromResolvableWithRequest[*badge, *badgeConcrete, *ctxBase.Context](
		w, r, badgeResolver, badgeView, &badge{label: "one step"})
	if got := render(t, component); got != "<b>ONE STEP</b>" {
		t.Fatalf("resolved and rendered in one step: got %q, want <b>ONE STEP</b>", got)
	}
}
