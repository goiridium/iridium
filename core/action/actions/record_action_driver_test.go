package actions

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
)

type recordActionDriverModel struct {
	ID uint
}

func (m recordActionDriverModel) GetID() uint {
	return m.ID
}

func TestRecordActionDriverIsOptionalAtConstruction(t *testing.T) {
	action := NewRecordActionResolvableDisparate[
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		recordActionDriverModel,
	]("Next", resolvers.ActionResolverRecordAction, "/record-actions")

	models := []recordActionDriverModel{{ID: 1}}
	expected := slicedriver.NewSliceDriver(&models, nil)
	action.DriverFn(func(*ctxDriver.Resolve) driver.IDriver[recordActionDriverModel] {
		return expected
	})

	req := httptest.NewRequest("GET", "/record-actions/1", nil)
	ctx := ctxDriver.NewResolveContext(httptest.NewRecorder(), req)
	if actual := requiredRecordActionDriver(ctx, action); actual != expected {
		t.Fatal("expected DriverFn to provide the record action driver")
	}
}

func TestRecordActionRejectsMultipleConstructorDrivers(t *testing.T) {
	models := []recordActionDriverModel{{ID: 1}}
	d := slicedriver.NewSliceDriver(&models, nil)

	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("expected multiple constructor drivers to panic")
		}
	}()

	NewRecordActionResolvableDisparate[
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		recordActionDriverModel,
	]("Next", resolvers.ActionResolverRecordAction, "/record-actions", d, d)
}

func TestRecordActionMissingDriverPanicExplainsConfiguration(t *testing.T) {
	action := NewRecordActionResolvableDisparate[
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		recordActionDriverModel,
	]("Next", resolvers.ActionResolverRecordAction, "/record-actions")

	defer func() {
		recovered := recover()
		message, ok := recovered.(string)
		if !ok {
			t.Fatalf("expected string panic, got %T", recovered)
		}
		for _, expected := range []string{"RecordAction(...)", ".Driver(...)", ".DriverFn(...)"} {
			if !strings.Contains(message, expected) {
				t.Fatalf("expected panic to mention %s, got %q", expected, message)
			}
		}
	}()

	req := httptest.NewRequest("GET", "/record-actions/1", nil)
	requiredRecordActionDriver(ctxDriver.NewResolveContext(httptest.NewRecorder(), req), action)
}
