package form_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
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

func (d *lifecycleRecordDriver) FindByID(string, ...string) (*TestForm, error) {
	if d.updated == nil {
		return nil, errors.New("record not found")
	}
	copy := *d.updated
	return &copy, nil
}

func (d *lifecycleRecordDriver) Create(models ...*TestForm) ([]*TestForm, error) {
	d.updated = models[0]
	return models, nil
}

func (d *lifecycleRecordDriver) Update(models ...*TestForm) ([]*TestForm, error) {
	copy := *models[0]
	copy.Name = "stored:" + copy.Name
	d.updated = &copy
	return []*TestForm{d.updated}, nil
}

func (d *lifecycleRecordDriver) Upsert(models ...*TestForm) ([]*TestForm, error) {
	return nil, errors.New("default form persistence must not use upsert")
}

func (d *lifecycleRecordDriver) Delete(...*TestForm) error {
	return nil
}

func TestDefaultSaveMergesFormFieldsAndRefreshesAfterActionModel(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	dr := &lifecycleRecordDriver{}
	backing := &TestForm{Id: 7, Name: "old", Age: 42}
	var afterActionModel *TestForm
	var afterActionRecord *TestForm

	ctx := ctxForm.NewFormSubmitContextWithTargetID(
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

	manager := form.NewFormLifecycleManager(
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
	if backing.Name != "old" || backing.Age != 42 {
		t.Fatalf("expected FormModel to leave the backing snapshot untouched, got %#v", backing)
	}
}
