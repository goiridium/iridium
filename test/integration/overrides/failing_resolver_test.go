package overrides_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	corePanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
)

// unresolved is the model whose email field and column, and its lists'
// fields, fail to resolve.
type unresolved struct {
	ID         uint
	Name       string
	Email      string
	Items      []unresolvedItem
	Attributes []collections.Pair[string, string]
}

type unresolvedItem struct {
	Label string
}

// serveUnresolved starts an app with one resource for the unresolved model:
// its table and its record pages. Nothing recovers a panic, so one reaches
// the test.
func serveUnresolved(t *testing.T) *http.ServeMux {
	t.Helper()
	rows := []unresolved{{
		ID: 1, Name: "Ada", Email: "ada@example.com",
		Items:      []unresolvedItem{{Label: "first"}},
		Attributes: []collections.Pair[string, string]{{Key: "colour", Value: "blue"}},
	}}
	d := slicedriver.New(&rows, nil)
	recordForm := func() *form.FormDefinitionResolvable[unresolved] {
		return form.New[unresolved](d).
			Schema(fields.NewInput[unresolved]("Name"), fields.NewInput[unresolved]("Email")).
			Action(func(*ctxform.FormSubmit[unresolved]) error { return nil })
	}

	cfg := iridiumconfig.New()
	// Test-only keys - never use these values in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = iridiumconfig.EnvTest

	mux := http.NewServeMux()
	app, err := iridium.NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.
		RegisterPanels(corePanel.New(mux).
			ID("unresolved").
			Path("unresolved").
			PanelItems(resource.New[unresolved]("People").Pages(
				pages.NewPanelTablePage[unresolved]("", "", table.New[unresolved](d).Columns(
					columns.NewText[unresolved]("Name"),
					columns.NewText[unresolved]("Email"),
				)),
				pages.NewPanelFormRecordPage[unresolved]("edit", "{id}/edit", recordForm()),
				pages.NewPanelFormRecordPage[unresolved]("view", "{id}/view", recordForm().Disabled()).
					Operation(enum.FormOperationView.String()),
				pages.NewPanelFormRecordPage[unresolved]("details", "{id}/details", form.New[unresolved](d).Schema(
					display.NewText[unresolved]("Email"),
					display.NewRepeater[unresolved]("Items").Schema(display.NewText[unresolved]("Label")),
					display.NewKeyValue[unresolved]("Attributes"),
				)).Operation(enum.FormOperationView.String()),
			))).
		Initialize(mux)
	return mux
}

// A resolver can fail: the docs' override that wraps Iridium's returns the
// error of the one it wraps, and an app's own can fail on its own. The
// registry logs the error and leaves no field or column, and the request
// fails as it does for a callback's error: a page load is answered with the
// error page, not a panic over the field or column that isn't there. A
// display field resolves through a form field's resolver (a display text
// through the custom field's, a display repeater through the repeater's),
// so its fails the same way.
func TestAFailingResolverFailsThePagesRequest(t *testing.T) {
	type M = unresolved
	bootstrap.OverrideResolver(resolvers.InputResolver,
		func(ctx *ctxform.Field[M], v *fields.InputResolvable[M]) (*fields.InputConcrete, error) {
			own, ok := bootstrap.ResolverFor[*fields.InputResolvable[M], *fields.InputConcrete, *ctxform.Field[M]](resolvers.InputResolver)
			if !ok {
				return nil, errors.New("no input resolver to wrap")
			}
			if ctx.FieldPath() == "Email" {
				return nil, errors.New("the email input's resolver failed")
			}
			return own(ctx, v)
		})
	bootstrap.OverrideResolver(resolvers.TextColumnResolver,
		func(ctx *ctxdriver.Column, v *columns.TextColumnResolvable[M]) (*columns.TextColumnConcrete[M], error) {
			own, ok := bootstrap.ResolverFor[*columns.TextColumnResolvable[M], *columns.TextColumnConcrete[M], *ctxdriver.Column](resolvers.TextColumnResolver)
			if !ok {
				return nil, errors.New("no text column resolver to wrap")
			}
			if v.GetKey() == "Email" {
				return nil, errors.New("the email column's resolver failed")
			}
			return own(ctx, v)
		})

	bootstrap.OverrideResolver(resolvers.CustomResolver,
		func(ctx *ctxform.Field[M], v *fields.CustomResolvable[M]) (*fields.CustomConcrete, error) {
			own, ok := bootstrap.ResolverFor[*fields.CustomResolvable[M], *fields.CustomConcrete, *ctxform.Field[M]](resolvers.CustomResolver)
			if !ok {
				return nil, errors.New("no custom field resolver to wrap")
			}
			if ctx.FieldPath() == "Email" {
				return nil, errors.New("the email display's resolver failed")
			}
			return own(ctx, v)
		})
	bootstrap.OverrideResolver(resolvers.RepeaterResolver,
		func(*ctxform.Field[M], *repeater.RepeaterResolvable[M]) (*repeater.RepeaterConcrete, error) {
			return nil, errors.New("the repeater's resolver failed")
		})
	bootstrap.OverrideResolver(resolvers.KeyValueResolver,
		func(*ctxform.Field[M], *repeater.KeyValueResolvable[M]) (*repeater.KeyValueConcrete, error) {
			return nil, errors.New("the key-value list's resolver failed")
		})

	mux := serveUnresolved(t)
	for _, path := range []string{"/unresolved/people", "/unresolved/people/1/edit", "/unresolved/people/1/view", "/unresolved/people/1/details"} {
		recorder := httptest.NewRecorder()
		if err := serveRecovering(mux, recorder, httptest.NewRequest(http.MethodGet, path, nil)); err != nil {
			t.Errorf("GET %s panicked: %v", path, err)
			continue
		}
		if recorder.Code != http.StatusInternalServerError {
			t.Errorf("GET %s: %d, want the error page's 500", path, recorder.Code)
		}
	}
}

// serveRecovering serves r, and returns what it panicked with, if it did.
func serveRecovering(handler http.Handler, w http.ResponseWriter, r *http.Request) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%v", recovered)
		}
	}()
	handler.ServeHTTP(w, r)
	return nil
}
