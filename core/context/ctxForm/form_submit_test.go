package ctxForm

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
)

func TestNewFormSubmitContextProvidesWritableData(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)

	ctx.Data.Set("Name", "Iridium")

	if got := ctx.Data.Get("Name"); got != "Iridium" {
		t.Fatalf("expected writable form data, got %q", got)
	}
}

func TestNewFormSubmitContextWithTargetIDProvidesWritableData(t *testing.T) {
	ctx := NewFormSubmitContextWithTargetID[struct{}](nil, nil, nil, "edit", "42", nil)

	ctx.Data.Set("Name", "Iridium")

	if got := ctx.Data.Get("Name"); got != "Iridium" {
		t.Fatalf("expected writable form data, got %q", got)
	}
}

func TestFormRouteParametersUseConfiguredTargetID(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	request.SetPathValue("campus", "2")
	ctx := NewFormSubmitContextWithTargetID[struct{}](request, nil, nil, "edit", "7", nil)
	ctx.RecordParamStr = "room"

	if got := ctx.Param("campus"); got != "2" {
		t.Fatalf("Param(campus) = %q, want 2", got)
	}
	if got := ctx.Param("room"); got != "7" {
		t.Fatalf("Param(room) = %q, want 7", got)
	}
	room, err := ctx.IntParam("room", 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if room != 7 {
		t.Fatalf("IntParam(room) = %d, want 7", room)
	}
}

func TestReplaceDataNormalisesNilValues(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)
	var replaced url.Values
	ctx.ReplaceDataFn = func(data url.Values) {
		replaced = data
	}

	ctx.ReplaceData(nil)
	ctx.Data.Set("Name", "Iridium")

	if replaced == nil {
		t.Fatal("expected lifecycle replacement data to be writable")
	}
	if got := replaced.Get("Name"); got != "Iridium" {
		t.Fatalf("expected context and lifecycle to share replacement data, got %q", got)
	}
}

func TestGetTypedSupportsNativeIntegerWidths(t *testing.T) {
	ctx := &Field[struct{}]{
		GetArrFn: func(path string, _ bool) ([]string, error) {
			if path == "Empty" {
				return []string{""}, nil
			}
			return []string{"255"}, nil
		},
	}

	unsigned, err := GetTyped[uint8](ctx, "Amount")
	if err != nil {
		t.Fatal(err)
	}
	if unsigned != 255 {
		t.Fatalf("expected uint8(255), got %d", unsigned)
	}

	nullable, err := GetTyped[*uint8](ctx, "Empty")
	if err != nil {
		t.Fatal(err)
	}
	if nullable != nil {
		t.Fatalf("expected nil *uint8, got %d", *nullable)
	}
}

type formSubmitTestModel struct {
	ID   uint
	Name string
}

type formSubmitTestDriver struct {
	record    *formSubmitTestModel
	findCalls int
}

func (d *formSubmitTestDriver) Query(context.Context, driver.Query) (*driver.Page[formSubmitTestModel], error) {
	return nil, errors.New("not implemented")
}

func (d *formSubmitTestDriver) FindByID(context.Context, string, ...string) (*formSubmitTestModel, error) {
	d.findCalls++
	copy := *d.record
	return &copy, nil
}

func (d *formSubmitTestDriver) Create(_ context.Context, models ...*formSubmitTestModel) ([]*formSubmitTestModel, error) {
	models[0].ID = 1
	models[0].Name = "created:" + models[0].Name
	d.record = models[0]
	return models, nil
}

func (d *formSubmitTestDriver) Update(_ context.Context, models ...*formSubmitTestModel) ([]*formSubmitTestModel, error) {
	models[0].Name = "updated:" + models[0].Name
	d.record = models[0]
	return models, nil
}

func (d *formSubmitTestDriver) Upsert(_ context.Context, models ...*formSubmitTestModel) ([]*formSubmitTestModel, error) {
	return models, nil
}

func (d *formSubmitTestDriver) Delete(context.Context, ...*formSubmitTestModel) error {
	return nil
}

func TestFormSubmitRecordCachesAndRefreshes(t *testing.T) {
	dr := &formSubmitTestDriver{record: &formSubmitTestModel{ID: 7, Name: "first"}}
	ctx := NewFormSubmitContextWithTargetID[formSubmitTestModel](
		httptest.NewRequest("GET", "/records/7/edit", nil),
		httptest.NewRecorder(),
		(*formSubmitTestModel)(nil),
		"edit",
		"7",
		dr,
	)

	first, err := ctx.Record()
	if err != nil {
		t.Fatal(err)
	}
	dr.record = &formSubmitTestModel{ID: 7, Name: "second"}
	cached, err := ctx.Record()
	if err != nil {
		t.Fatal(err)
	}
	if cached != first || cached.Name != "first" || dr.findCalls != 1 {
		t.Fatalf("expected one cached lookup, got record %#v after %d calls", cached, dr.findCalls)
	}

	refreshed, err := ctx.RefreshRecord()
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.Name != "second" || dr.findCalls != 2 {
		t.Fatalf("expected an explicit refresh, got record %#v after %d calls", refreshed, dr.findCalls)
	}
}

func TestFormSubmitRecordResolverCachesAndRefreshesWithoutDriver(t *testing.T) {
	current := &formSubmitTestModel{ID: 7, Name: "first"}
	resolverCalls := 0
	ctx := NewFormSubmitContextWithTargetID(
		httptest.NewRequest("GET", "/records/7/edit", nil),
		httptest.NewRecorder(),
		(*formSubmitTestModel)(nil),
		"edit",
		"7",
		nil,
	)
	ctx.SetRecordResolver(func() (*formSubmitTestModel, error) {
		resolverCalls++
		copy := *current
		return &copy, nil
	})

	first, err := ctx.Record()
	if err != nil {
		t.Fatal(err)
	}
	current = &formSubmitTestModel{ID: 7, Name: "second"}
	cached, err := ctx.Record()
	if err != nil {
		t.Fatal(err)
	}
	if cached != first || cached.Name != "first" || resolverCalls != 1 {
		t.Fatalf("expected one cached resolver lookup, got record %#v after %d calls", cached, resolverCalls)
	}

	refreshed, err := ctx.RefreshRecord()
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.Name != "second" || resolverCalls != 2 {
		t.Fatalf("expected the custom resolver to refresh without a driver, got record %#v after %d calls", refreshed, resolverCalls)
	}
}

func TestFormSubmitRecordResolverTakesPrecedenceOverDriverModel(t *testing.T) {
	dr := &formSubmitTestDriver{record: &formSubmitTestModel{ID: 7, Name: "driver"}}
	ctx := NewFormSubmitContextWithTargetID(
		httptest.NewRequest("GET", "/records/7/edit", nil),
		httptest.NewRecorder(),
		dr.record,
		"edit",
		"7",
		dr,
	)
	ctx.SetRecordResolver(func() (*formSubmitTestModel, error) {
		return &formSubmitTestModel{ID: 7, Name: "fill-model"}, nil
	})

	record, err := ctx.Record()
	if err != nil {
		t.Fatal(err)
	}
	if record.Name != "fill-model" || dr.findCalls != 0 {
		t.Fatalf("expected the custom resolver to take precedence, got %#v after %d driver calls", record, dr.findCalls)
	}
}

func TestFormSubmitSaveCachesAuthoritativeRecord(t *testing.T) {
	dr := &formSubmitTestDriver{record: &formSubmitTestModel{ID: 7, Name: "old"}}
	ctx := NewFormSubmitContextWithTargetID(
		httptest.NewRequest("POST", "/records/7/edit", nil),
		httptest.NewRecorder(),
		dr.record,
		"edit",
		"7",
		dr,
	)
	ctx.SetFormModelResolver(func() (*formSubmitTestModel, error) {
		return &formSubmitTestModel{ID: 7, Name: "new"}, nil
	})

	saved, err := ctx.Save()
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "updated:new" {
		t.Fatalf("expected the driver-mutated model, got %#v", saved)
	}
	record, err := ctx.Record()
	if err != nil {
		t.Fatal(err)
	}
	if record != saved {
		t.Fatal("expected Save to replace the request record cache")
	}
}

func TestFormSubmitSaveCreatesRecordlessModel(t *testing.T) {
	dr := &formSubmitTestDriver{}
	ctx := NewFormSubmitContext(
		httptest.NewRequest("POST", "/records/create", nil),
		httptest.NewRecorder(),
		(*formSubmitTestModel)(nil),
		"create",
		dr,
	)
	ctx.SetFormModelResolver(func() (*formSubmitTestModel, error) {
		return &formSubmitTestModel{Name: "new"}, nil
	})

	saved, err := ctx.Save()
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID != 1 || saved.Name != "created:new" {
		t.Fatalf("expected the authoritative created model, got %#v", saved)
	}
	if ctx.TargetID != "1" {
		t.Fatalf("expected Save to retain the created record ID, got %q", ctx.TargetID)
	}
}
