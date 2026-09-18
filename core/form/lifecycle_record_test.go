package form_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	driver2 "github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
)

type lifecycleRecordDriver struct {
	updated *TestForm
}

func (d *lifecycleRecordDriver) Query(context.Context, driver2.Query) (*driver2.Page[TestForm], error) {
	return nil, errors.New("not implemented")
}

func (d *lifecycleRecordDriver) FindByID(context.Context, string, ...string) (*TestForm, error) {
	if d.updated == nil {
		return nil, errors.New("record not found")
	}
	copy := *d.updated
	return &copy, nil
}

func (d *lifecycleRecordDriver) Create(_ context.Context, models ...*TestForm) ([]*TestForm, error) {
	d.updated = models[0]
	return models, nil
}

func (d *lifecycleRecordDriver) Update(_ context.Context, models ...*TestForm) ([]*TestForm, error) {
	copy := *models[0]
	copy.Name = "stored:" + copy.Name
	d.updated = &copy
	return []*TestForm{d.updated}, nil
}

func (d *lifecycleRecordDriver) Upsert(_ context.Context, models ...*TestForm) ([]*TestForm, error) {
	return nil, errors.New("default form persistence must not use upsert")
}

func (d *lifecycleRecordDriver) Delete(context.Context, ...*TestForm) error {
	return nil
}

func TestDefaultSaveMergesFormFieldsAndRefreshesAfterActionModel(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	dr := &lifecycleRecordDriver{}
	backing := &TestForm{Id: 7, Name: "old", Age: 42}
	var afterActionModel *TestForm
	var afterActionRecord *TestForm

	ctx := ctxForm.NewFormSubmitContextWithTargetID[TestForm](
		httptest.NewRequest("POST", "/records/7/edit", nil),
		httptest.NewRecorder(),
		backing,
		"edit",
		"7",
		dr,
	)
	definition := form.NewForm[TestForm](dr).
		Schema(components.NewInputResolvable[TestForm, string]("Name")).
		AfterAction(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			model, recordErr := ctx.Record()
			if recordErr != nil {
				return recordErr
			}
			afterActionModel = model
			afterActionRecord = model
			return nil
		}).
		Resolve(ctx)

	manager := newLifecycleManager(
		definition,
		url.Values{"Name": {""}, "Age": {"999"}},
		ctx,
		options.NewIncludeAllFieldValidation(),
	)
	results, err := manager.RunActionLifecycle()
	if err != nil {
		t.Fatal(err)
	}
	if !results.AllValidationPassed {
		t.Fatal("expected the single exposed field to validate")
	}
	if dr.updated == nil || dr.updated.Age != 42 {
		t.Fatalf("expected omitted fields to survive Save, got %#v", dr.updated)
	}
	if dr.updated.Name != "stored:" {
		t.Fatalf("expected an intentional empty value and driver mutation, got %#v", dr.updated)
	}
	if afterActionModel != dr.updated || afterActionRecord != dr.updated {
		t.Fatal("expected AfterAction to receive the authoritative saved record")
	}
	if value, ok := ctx.State().Get("Name"); !ok || len(value.Values()) != 1 || value.Values()[0] != "stored:" {
		t.Fatalf("expected the draft to reconcile the driver's normalized value, got %#v", value)
	}
	if value := ctx.FormValues().Get("Name"); value != "stored:" {
		t.Fatalf("expected the browser projection to use the normalized value, got %#v", value)
	}
	if backing.Name != "old" || backing.Age != 42 {
		t.Fatalf("expected FormModel to leave the backing snapshot untouched, got %#v", backing)
	}
}

func TestDriverConfigurationPreservesLifecycleHooks(t *testing.T) {
	for name, configure := range map[string]func(*form.FormDefinitionResolvable[TestForm]){
		"Driver": func(definition *form.FormDefinitionResolvable[TestForm]) {
			definition.Driver(&lifecycleRecordDriver{})
		},
		"DriverFn": func(definition *form.FormDefinitionResolvable[TestForm]) {
			definition.DriverFn(func(*ctxDriver.Resolve) (driver2.IDriver[TestForm], error) {
				return &lifecycleRecordDriver{}, nil
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			called := false
			definition := form.NewForm[TestForm](nil).Action(func(*ctxForm.FormSubmit[TestForm]) error {
				called = true
				return nil
			})
			configure(definition)

			ctx := ctxForm.NewFormSubmitContext[TestForm](
				httptest.NewRequest("POST", "/records", nil),
				httptest.NewRecorder(),
				nil,
				"create",
				nil,
			)
			if err := definition.FormHooksArr.Action(ctx); err != nil {
				t.Fatal(err)
			}
			if !called {
				t.Fatal("driver configuration replaced the configured action hook")
			}
		})
	}
}

func TestActionUsesFillModelAsDriverlessRecordResolver(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	backing := &TestForm{Id: 7, Name: "old", Age: 42}
	var submitted *TestForm
	ctx := ctxForm.NewFormSubmitContextWithTargetID(
		httptest.NewRequest("POST", "/records/7/edit", nil),
		httptest.NewRecorder(),
		(*TestForm)(nil),
		"edit",
		"7",
		nil,
	)
	definition := form.NewForm[TestForm](nil).
		FillModel(func(ctx *ctxForm.FormSubmit[TestForm]) (*TestForm, error) {
			copy := *backing
			return &copy, nil
		}).
		Schema(components.NewInputResolvable[TestForm, string]("Name")).
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			submitted = model
			return nil
		}).
		Resolve(ctx)

	manager := newLifecycleManager(
		definition,
		url.Values{"Name": {"new"}},
		ctx,
		options.NewIncludeAllFieldValidation(),
	)
	results, err := manager.RunActionLifecycle()
	if err != nil {
		t.Fatal(err)
	}
	if !results.AllValidationPassed {
		t.Fatal("expected the form to validate")
	}
	if submitted == nil || submitted.Name != "new" || submitted.Age != 42 {
		t.Fatalf("expected the submitted state to merge onto the FillModel record, got %#v", submitted)
	}
}

func TestFillResolverUsesFillModelWithoutDriver(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).
		FillModel(func(ctx *ctxForm.FormSubmit[TestForm]) (*TestForm, error) {
			return &TestForm{Id: 7, Name: "from-fill-model"}, nil
		}).
		Schema(components.NewInputResolvable[TestForm, string]("Name"))
	resolvable := form.NewFormResolvable("records/{id}", definition)
	request := httptest.NewRequest("GET", "/records/7/edit", nil)
	request.SetPathValue("id", "7")

	concrete, err := bootstrap.ResolveConcreteWithRequest[
		*form.FormResolvable[TestForm],
		*form.FormConcrete,
		*ctxForm.FormSubmit[TestForm],
	](httptest.NewRecorder(), request, resolvers.FormResolverFill, resolvable)
	if err != nil {
		t.Fatal(err)
	}
	if len(concrete.FieldsArr) != 1 {
		t.Fatalf("expected the driverless FillModel form to resolve, got %#v", concrete.FieldsArr)
	}
}
