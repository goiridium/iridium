package ctxform

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/formstate"
)

func TestNewFormSubmitContextProvidesStateMutation(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)

	if err := ctx.SetStateValue("Name", formstate.Present("Iridium")); err != nil {
		t.Fatal(err)
	}

	if got, _ := ctx.State().Get("Name"); len(got.Values()) != 1 || got.Values()[0] != "Iridium" {
		t.Fatalf("expected writable form state, got %#v", got)
	}
}

func TestNewFormSubmitContextWithTargetIDProvidesStateMutation(t *testing.T) {
	ctx := NewFormSubmitContextWithTargetID[struct{}](nil, nil, nil, "edit", "42", nil)

	if err := ctx.SetStateValue("Name", formstate.Present("Iridium")); err != nil {
		t.Fatal(err)
	}

	if got, _ := ctx.State().Get("Name"); len(got.Values()) != 1 || got.Values()[0] != "Iridium" {
		t.Fatalf("expected writable form state, got %#v", got)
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

func TestFormSubmitStateIsImmutableToReadersAndSeparatesNullFromEmpty(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)
	if err := ctx.ClearState("name"); err != nil {
		t.Fatal(err)
	}
	if value, ok := ctx.State().Get("name"); !ok || !value.IsPresent() || len(value.Values()) != 0 {
		t.Fatalf("expected state snapshot to expose explicit empty value: %#v, present=%v", value, ok)
	}
	if err := ctx.SetStateValue("nullable", formstate.Null()); err != nil {
		t.Fatal(err)
	}
	view := ctx.State()
	values := view.Values()
	values["name"] = formstate.Present("changed copied value")
	name, ok := ctx.State().Get("name")
	if !ok || len(name.Values()) != 0 {
		t.Fatalf("state view exposed mutable storage: %#v, present=%v", name, ok)
	}
	if got := ctx.FormValues()["nullable"]; len(got) != 1 || got[0] != "" {
		t.Fatalf("expected integration representation for null, got %#v", got)
	}
}

func TestFormSubmitStateAttachmentCannotBeReplacedAfterLock(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)
	first := formstate.New()
	second := formstate.New()
	ctx.SetState(first)
	ctx.LockStateAttachment()
	ctx.SetState(second)

	if ctx.StatePointer() != first {
		t.Fatal("locked form state attachment was replaced")
	}
}

func TestFormSubmitCloneForStateIsolatedFromOriginal(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)
	first := formstate.New()
	second := formstate.New()
	ctx.SetState(first)
	clone := ctx.CloneForState(second)
	clone.LockStateAttachment()
	clone.SetState(first)

	if ctx.StatePointer() != first {
		t.Fatal("cloning a form context changed the original state")
	}
	if clone.StatePointer() != second {
		t.Fatal("clone did not retain its isolated state")
	}
}

func TestGetAsSupportsNativeIntegerWidths(t *testing.T) {
	ctx := &Field[struct{}]{
		GetArrFn: func(path string, _ bool) ([]string, error) {
			if path == "Empty" {
				return []string{""}, nil
			}
			return []string{"255"}, nil
		},
	}

	unsigned, err := ctx.GetAs[uint8]("Amount")
	if err != nil {
		t.Fatal(err)
	}
	if unsigned != 255 {
		t.Fatalf("expected uint8(255), got %d", unsigned)
	}

	nullable, err := ctx.GetAs[*uint8]("Empty")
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
	ctx.SetFormModelResolver(func() (*formSubmitTestModel, []any, error) {
		return &formSubmitTestModel{ID: 7, Name: "new"}, nil, nil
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

// Another person can delete a record after a save's request loaded it and
// before the save writes it. The driver's not-found error went back as it
// was, so the person was told of a server failure (500), logged as one, where
// a request for a record that's already gone is answered with 404.
func TestFormSubmitSaveOfARecordGoneSinceItsLoadAnswers404(t *testing.T) {
	rows := []formSubmitTestModel{{ID: 7, Name: "old"}}
	dr := slicedriver.New(&rows, nil)
	ctx := NewFormSubmitContextWithTargetID(
		httptest.NewRequest("POST", "/records/7/edit", nil),
		httptest.NewRecorder(),
		&formSubmitTestModel{ID: 7, Name: "old"},
		"edit",
		"7",
		dr,
	)
	ctx.SetFormModelResolver(func() (*formSubmitTestModel, []any, error) {
		return &formSubmitTestModel{ID: 7, Name: "new"}, nil, nil
	})
	rows = rows[:0]

	_, err := ctx.Save()
	if !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("Save() = %v, want an error wrapping driver.ErrNotFound", err)
	}
	var declared interface{ HTTPStatus() int }
	if !errors.As(err, &declared) || declared.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("Save() = %v, which doesn't answer 404", err)
	}
	var named interface{ TranslationKey() string }
	if !errors.As(err, &named) || named.TranslationKey() != "errors.record_gone" {
		t.Errorf("Save() = %v, which doesn't say that the record is gone", err)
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
	ctx.SetFormModelResolver(func() (*formSubmitTestModel, []any, error) {
		return &formSubmitTestModel{Name: "new"}, nil, nil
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
	if identity := ctx.State().Identity(); identity.RecordID != "1" {
		t.Fatalf("expected the draft identity to transition to the created record, got %#v", identity)
	}
	if idValue, ok := ctx.State().Get("ID"); !ok || idValue.Kind() != formstate.KindPresent || len(idValue.Values()) != 1 || idValue.Values()[0] != "1" {
		t.Fatalf("expected the created record ID in form state, got %#v", idValue)
	}
	if ctx.State().Dirty() {
		t.Fatal("expected the post-save draft to establish a clean baseline")
	}
}
