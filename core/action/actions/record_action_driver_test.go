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
	action.DriverFn(func(*ctxDriver.Resolve) (driver.IDriver[recordActionDriverModel], error) {
		return expected, nil
	})

	req := httptest.NewRequest("GET", "/record-actions/1", nil)
	ctx := ctxDriver.NewResolveContext(httptest.NewRecorder(), req)
	actual, err := requiredRecordActionDriver(ctx, action)
	if err != nil {
		t.Fatalf("resolve driver: %v", err)
	}
	if actual != expected {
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

func TestRecordActionMissingDriverErrorExplainsConfiguration(t *testing.T) {
	action := NewRecordActionResolvableDisparate[
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		*ctxPanel.PanelPageRecord[recordActionDriverModel],
		recordActionDriverModel,
	]("Next", resolvers.ActionResolverRecordAction, "/record-actions")

	req := httptest.NewRequest("GET", "/record-actions/1", nil)
	_, err := requiredRecordActionDriver(ctxDriver.NewResolveContext(httptest.NewRecorder(), req), action)
	if err == nil {
		t.Fatal("expected missing driver error")
	}
	for _, expected := range []string{"RecordAction(...)", ".Driver(...)", ".DriverFn(...)"} {
		if !strings.Contains(err.Error(), expected) {
			t.Fatalf("expected error to mention %s, got %q", expected, err)
		}
	}
}
