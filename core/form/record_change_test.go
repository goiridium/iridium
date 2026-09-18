package form_test

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/sse"
)

func TestWarnOnRecordChangeRequiresExplicitFEID(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).WarnOnRecordChange()
	_, err := bootstrap.ResolveConcreteWithContext[
		*form.FormDefinitionResolvable[TestForm],
		*form.FormDefinitionConcrete[TestForm],
		*ctxForm.FormSubmit[TestForm],
	](basicEmptyCtx(), resolvers.FormDefinitionResolver, definition)
	if err == nil || !strings.Contains(err.Error(), "requires an explicit FEID") {
		t.Fatalf("expected an explicit FEID error, got %v", err)
	}
}

func TestWarnOnRecordChangeAcceptsFEIDFn(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).
		FEIDFn(func(ctx *context.Context) string {
			return "customer-form"
		}).
		WarnOnRecordChange()
	concrete, err := bootstrap.ResolveConcreteWithContext[
		*form.FormDefinitionResolvable[TestForm],
		*form.FormDefinitionConcrete[TestForm],
		*ctxForm.FormSubmit[TestForm],
	](basicEmptyCtx(), resolvers.FormDefinitionResolver, definition)
	if err != nil {
		t.Fatal(err)
	}
	if !concrete.WarnOnRecordChangeBool {
		t.Fatal("expected FEIDFn to satisfy the explicit FEID requirement")
	}
}

func TestWarnOnRecordChangeAcceptsFEIDPrefix(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).
		FEIDPrefix("customer-form").
		WarnOnRecordChange()
	concrete, err := bootstrap.ResolveConcreteWithContext[
		*form.FormDefinitionResolvable[TestForm],
		*form.FormDefinitionConcrete[TestForm],
		*ctxForm.FormSubmit[TestForm],
	](basicEmptyCtx(), resolvers.FormDefinitionResolver, definition)
	if err != nil {
		t.Fatal(err)
	}
	if !concrete.WarnOnRecordChangeBool {
		t.Fatal("expected FEIDPrefix to satisfy the explicit FEID requirement")
	}
}

func TestRecordInvalidFromFormReadsStashedContextMetadata(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	previousBroker := sse.GlobalBroker
	t.Cleanup(func() {
		sse.GlobalBroker = previousBroker
	})
	broker := sse.NewBroker()
	sse.GlobalBroker = broker

	records := []TestForm{{Id: 42, Name: "Original"}}
	recordDriver := slicedriver.NewSliceDriver(&records, &sync.RWMutex{})
	expectedInstanceID := ""
	definition := form.NewForm[TestForm](recordDriver).
		FEID("customer-form").
		WarnOnRecordChange().
		DisableSuccessNotification().
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			var _ sse.FormAdvisorySource = ctx
			if ctx.RecordInstanceIDStr != expectedInstanceID {
				t.Fatalf("expected authenticated instance id on the context, got %q, want %q", ctx.RecordInstanceIDStr, expectedInstanceID)
			}
			if ctx.GetRecordID() != "42" {
				t.Fatalf("expected record id 42 from the context, got %q", ctx.GetRecordID())
			}
			sse.GlobalBroker.RecordInvalidFromForm(ctx, "customer-form",
				sse.RecordAdvisory{Title: "This event has changed", Message: "No longer editable."})
			return nil
		})
	resolvable := form.NewFormResolvable[TestForm]("customers/{id}", definition)

	initialRequest := httptest.NewRequest("GET", "/customers/42/form", nil)
	initialRequest.SetPathValue("id", "42")
	initial, cookies := renderStatefulFormRequest(t, resolvable, initialRequest)
	expectedInstanceID = initial.RecordInstanceIDStr
	recorder := httptest.NewRecorder()
	request := statefulFormRequest[TestForm](t, "POST", "/customers/42/action?feid=customer-form", initial, cookies, "record-invalid", nil, nil, nil)
	request.SetPathValue("id", "42")

	_, err := bootstrap.ResolveConcreteWithRequest[
		*form.FormResolvable[TestForm],
		*form.FormConcrete,
		*ctxForm.FormSubmit[TestForm],
	](recorder, request, resolvers.FormResolverAction, resolvable)
	if err != nil {
		t.Fatal(err)
	}

	var sawInvalid bool
	for {
		select {
		case msg := <-broker.Notifier:
			if !strings.Contains(msg.Content, "record-invalid-customer-form") {
				continue
			}
			sawInvalid = true
			if !strings.Contains(msg.Content, `"originInstance":"`+expectedInstanceID+`"`) {
				t.Fatalf("expected origin instance in broadcast, got %s", msg.Content)
			}
			if !strings.Contains(msg.Content, "This event has changed") || !strings.Contains(msg.Content, "No longer editable.") {
				t.Fatalf("expected advisory details in broadcast, got %s", msg.Content)
			}
		default:
			if !sawInvalid {
				t.Fatal("expected a record-invalid broadcast from the submit action")
			}
			return
		}
	}
}

func TestWarnOnRecordChangeAddsMetadataToRecordForm(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	records := []TestForm{{Id: 42, Name: "Original"}}
	recordDriver := slicedriver.NewSliceDriver(&records, &sync.RWMutex{})
	definition := form.NewForm[TestForm](recordDriver).
		FEID("customer-form").
		WarnOnRecordChange()
	resolvable := form.NewFormResolvable[TestForm]("customers/{id}", definition)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/customers/42/form", nil)
	request.SetPathValue("id", "42")

	concrete, err := bootstrap.ResolveConcreteWithRequest[
		*form.FormResolvable[TestForm],
		*form.FormConcrete,
		*ctxForm.FormSubmit[TestForm],
	](recorder, request, resolvers.FormResolverFill, resolvable)
	if err != nil {
		t.Fatal(err)
	}
	if !concrete.WarnOnRecordChangeBool || concrete.RecordIDStr != "42" {
		t.Fatalf("unexpected record-change metadata: %#v", concrete)
	}
	if concrete.RecordObservedAtInt <= 0 || concrete.RecordInstanceIDStr == "" {
		t.Fatalf("expected observation time and instance id: %#v", concrete)
	}
}

func TestWarnOnRecordChangeBroadcastsOnlyForExistingRecords(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	previousBroker := sse.GlobalBroker
	t.Cleanup(func() {
		sse.GlobalBroker = previousBroker
	})
	broker := sse.NewBroker()
	sse.GlobalBroker = broker

	records := []TestForm{{Id: 42, Name: "Original"}}
	recordDriver := slicedriver.NewSliceDriver(&records, &sync.RWMutex{})
	definition := form.NewForm[TestForm](recordDriver).
		FEID("customer-form").
		WarnOnRecordChange().
		DisableSuccessNotification().
		Action(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			return nil
		})
	resolvable := form.NewFormResolvable[TestForm]("customers/{id}", definition)

	initialRequest := httptest.NewRequest("GET", "/customers/42/form", nil)
	initialRequest.SetPathValue("id", "42")
	initial, cookies := renderStatefulFormRequest(t, resolvable, initialRequest)
	recorder := httptest.NewRecorder()
	request := statefulFormRequest[TestForm](t, "POST", "/customers/42/action?feid=customer-form", initial, cookies, "record-existing", nil, nil, nil)
	request.SetPathValue("id", "42")

	_, err := bootstrap.ResolveConcreteWithRequest[
		*form.FormResolvable[TestForm],
		*form.FormConcrete,
		*ctxForm.FormSubmit[TestForm],
	](recorder, request, resolvers.FormResolverAction, resolvable)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(broker.Notifier); got != 1 {
		t.Fatalf("expected one existing-record broadcast, got %d", got)
	}

	createRequestInitial := httptest.NewRequest("GET", "/customers/form", nil)
	createResolvable := form.NewFormResolvable[TestForm]("customers", definition)
	createInitial, createCookies := renderStatefulFormRequest(t, createResolvable, createRequestInitial)
	createRecorder := httptest.NewRecorder()
	createRequest := statefulFormRequest[TestForm](t, "POST", "/customers/action?feid=customer-form", createInitial, createCookies, "record-create", nil, nil, nil)

	_, err = bootstrap.ResolveConcreteWithRequest[
		*form.FormResolvable[TestForm],
		*form.FormConcrete,
		*ctxForm.FormSubmit[TestForm],
	](createRecorder, createRequest, resolvers.FormResolverAction, createResolvable)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(broker.Notifier); got != 1 {
		t.Fatalf("create action must not broadcast a record change, got %d messages", got)
	}
}
