package table_test

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
)

type driverErrorModel struct {
	ID   uint
	Name string
}

// Table pages and table widgets render through TableResolvable.ResolveRaw /
// TableInstance.Component. When the table could not be resolved (a DriverFn
// rejecting a bad route parameter, or a driver query error) the instance is
// nil. The view registry must turn that into the inline rendering error so the
// rest of the page still renders.
func TestTableRenderWithFailingDriverShowsRenderingError(t *testing.T) {
	defaults.RegisterDefaultViews()

	definition := table.NewTable[driverErrorModel](nil).
		FEID("channels").
		Columns(tableComponents.NewTextColumnResolvable[driverErrorModel]("Name")).
		DriverFn(func(*ctxDriver.TableResolve) (driver.IDriver[driverErrorModel], error) {
			return nil, errors.New("scope 99 does not exist")
		})
	resolvable := table.NewTableResolvable("/channels", definition)

	var out bytes.Buffer
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("rendering a table whose driver failed panicked: %v", r)
			}
		}()
		component := resolvable.ResolveRaw(httptest.NewRecorder(), httptest.NewRequest("GET", "/channels", nil))
		if err := component.Render(context.Background(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
	}()
	if !strings.Contains(out.String(), "error rendering this component") {
		t.Fatalf("expected the rendering error component, got %q", out.String())
	}

	// A nil instance (e.g. from a table widget whose table failed) must render
	// the same fallback rather than panicking.
	var nilInstance *table.TableInstance[driverErrorModel]
	out.Reset()
	if err := nilInstance.Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render nil instance: %v", err)
	}
	if !strings.Contains(out.String(), "error rendering this component") {
		t.Fatalf("expected the rendering error component for a nil instance, got %q", out.String())
	}
}
