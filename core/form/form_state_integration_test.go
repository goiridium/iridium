package form_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
)

type initialArrayForm struct {
	Tags []string
}

func (initialArrayForm) GetID() uint { return 0 }

func TestInitialFormRenderIssuesAnEncryptedStateCheckpoint(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Operation(enum.FormOperationCreate.String()).
		Schema(components.NewInputResolvable[TestForm, string]("Name")).
		FillState(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			return ctx.SetStateValue("Name", formstate.Present("Alice"))
		})
	resolvable := form.NewFormResolvable("state-checkpoint", definition)
	request := httptest.NewRequest(http.MethodGet, "/state-checkpoint/form", nil)
	recorder := httptest.NewRecorder()

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		recorder, request, resolvers.FormResolverFill, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if concrete.StateTokenStr == "" || concrete.StateRevision != 1 {
		t.Fatalf("initial render did not issue revision one checkpoint: token=%q revision=%d", concrete.StateTokenStr, concrete.StateRevision)
	}
	if strings.Contains(concrete.StateTokenStr, "Alice") {
		t.Fatal("checkpoint exposed plaintext draft state")
	}
}

func TestInitialFormRenderRetainsModelArrayValues(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[initialArrayForm]()

	definition := form.NewForm[initialArrayForm](nil).
		Operation(enum.FormOperationCreate.String()).
		Schema(
			components.NewInputResolvable[initialArrayForm, string]("Tags[0]"),
			components.NewInputResolvable[initialArrayForm, string]("Tags[1]"),
		).
		FillModel(func(*ctxForm.FormSubmit[initialArrayForm]) (*initialArrayForm, error) {
			return &initialArrayForm{Tags: []string{"first", "second"}}, nil
		})
	resolvable := form.NewFormResolvable("array-initial", definition)

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[initialArrayForm], *form.FormConcrete, *ctxForm.FormSubmit[initialArrayForm]](
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/array-initial/form", nil),
		resolvers.FormResolverFill,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}

	values := make(map[string][]string, len(concrete.FieldsArr))
	for _, field := range concrete.FieldsArr {
		values[field.GetFormName()] = field.GetValue()
	}
	if !reflect.DeepEqual(values["Tags[0]"], []string{"first"}) || !reflect.DeepEqual(values["Tags[1]"], []string{"second"}) {
		t.Fatalf("initial array values were not retained: %#v", values)
	}
}

func TestInitialFormRenderAllowsFieldDefaultsForEmptyModelValues(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).
		Operation(enum.FormOperationCreate.String()).
		Schema(
			components.NewInputResolvable[TestForm, string]("Name").DefaultValue("definition default"),
		).
		FillModel(func(*ctxForm.FormSubmit[TestForm]) (*TestForm, error) {
			return &TestForm{}, nil
		})
	resolvable := form.NewFormResolvable("empty-model-default", definition)

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/empty-model-default/form", nil),
		resolvers.FormResolverFill,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}

	if got := concrete.FieldsArr[0].GetValue(); !reflect.DeepEqual(got, []string{"definition default"}) {
		t.Fatalf("empty model value should allow the field default, got %#v", got)
	}
}

// A model from FillModel shows as it is, even on a create form: its zero is a
// value, not a gap for the field default. A field that should take its
// default is left empty in the model (see fill_model_zero_test.go).
func TestInitialCreateRenderKeepsFillModelZeroValues(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).
		Operation(enum.FormOperationCreate.String()).
		Schema(
			components.NewInputResolvable[TestForm, int]("Age").DefaultValue(42),
		).
		FillModel(func(*ctxForm.FormSubmit[TestForm]) (*TestForm, error) {
			return &TestForm{Age: 0}, nil
		})
	resolvable := form.NewFormResolvable("zero-model-default", definition)

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/zero-model-default/form", nil),
		resolvers.FormResolverFill,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := concrete.FieldsArr[0].GetValue(); !reflect.DeepEqual(got, []string{"0"}) {
		t.Fatalf("a FillModel zero should show as 0, not the field default, got %#v", got)
	}
}

func TestInitialEditRenderPreservesZeroModelValues(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](nil).
		Operation(enum.FormOperationEdit.String()).
		Schema(
			components.NewInputResolvable[TestForm, int]("Age").DefaultValue(42),
		).
		FillModel(func(*ctxForm.FormSubmit[TestForm]) (*TestForm, error) {
			return &TestForm{Age: 0}, nil
		})
	resolvable := form.NewFormResolvable("zero-edit-model", definition)

	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/zero-edit-model/form", nil),
		resolvers.FormResolverFill,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := concrete.FieldsArr[0].GetValue(); !reflect.DeepEqual(got, []string{"0"}) {
		t.Fatalf("zero edit-model value should be preserved, got %#v", got)
	}
}

func TestLiveRequestRestoresCheckpointAppliesCompleteSubmissionAndRenewsRevision(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[TestForm]()

	var callbackValue string
	definition := form.NewForm[TestForm](driver).
		Operation(enum.FormOperationCreate.String()).
		Schema(components.NewInputResolvable[TestForm, string]("Name").
			Live().
			AfterStateUpdatedArr(func(value []string, _ *ctxForm.Field[TestForm]) ([]string, error) {
				callbackValue = value[0]
				return []string{"server:" + value[0]}, nil
			})).
		FillState(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			return ctx.SetStateValue("Name", formstate.Present("Alice"))
		})
	resolvable := form.NewFormResolvable("state-live", definition)

	initialRecorder := httptest.NewRecorder()
	initialRequest := httptest.NewRequest(http.MethodGet, "/state-live/form", nil)
	initial, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		initialRecorder, initialRequest, resolvers.FormResolverFill, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if initial.StateTokenStr == "" || initial.StateRevision != 1 {
		t.Fatalf("unexpected initial checkpoint: token=%t revision=%d", initial.StateTokenStr != "", initial.StateRevision)
	}

	cookies := (&http.Response{Header: initialRecorder.Header()}).Cookies()
	if len(cookies) == 0 {
		t.Fatal("initial render did not establish the protected form binding session")
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Touched: []string{"Name"},
	})
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {initial.StateTokenStr},
		"Name":              {"Bob"},
		form.MetaFieldName:  {string(meta)},
	}
	liveRequest := httptest.NewRequest(http.MethodPost, "/state-live/form/live", strings.NewReader(values.Encode()))
	liveRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	liveRequest.Header.Set("X-Iridium-Field", "Name")
	for _, cookie := range cookies {
		liveRequest.AddCookie(cookie)
	}
	liveRecorder := httptest.NewRecorder()
	live, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		liveRecorder, liveRequest, resolvers.FormResolverLive, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if callbackValue != "Bob" {
		t.Fatalf("live callback received %q, want Bob", callbackValue)
	}
	if live.StateRevision != 2 || live.StateTokenStr == "" || live.StateTokenStr == initial.StateTokenStr {
		t.Fatalf("live response did not issue the next checkpoint: tokenChanged=%t revision=%d", live.StateTokenStr != initial.StateTokenStr, live.StateRevision)
	}
	if len(live.FieldsArr) != 1 || live.FieldsArr[0].GetValue()[0] != "server:Bob" {
		t.Fatalf("live response did not render the accepted server value: %#v", live.FieldsArr)
	}
}

func TestLiveStructuralCommandAddsFirstEmptyRepeaterItem(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Operation(enum.FormOperationCreate.String()).
		Schema(repeater.NewRepeaterResolvable[TestForm]("Items").
			Deletable().
			Schema(components.NewInputResolvable[TestForm, string]("Name")))
	resolvable := form.NewFormResolvable("state-add-empty", definition)

	initialRecorder := httptest.NewRecorder()
	initial, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		initialRecorder,
		httptest.NewRequest(http.MethodGet, "/state-add-empty/form", nil),
		resolvers.FormResolverFill,
		resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if initial.StateRevision != 1 || initial.StateTokenStr == "" {
		t.Fatalf("unexpected initial checkpoint: revision=%d token=%t", initial.StateRevision, initial.StateTokenStr != "")
	}

	cookies := (&http.Response{Header: initialRecorder.Header()}).Cookies()
	if len(cookies) == 0 {
		t.Fatal("initial render did not establish the protected form binding session")
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{{
			Type: formstate.StructuralCommandAdd,
			Path: "Items",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {initial.StateTokenStr},
		form.MetaFieldName:  {string(meta)},
	}
	liveRequest := httptest.NewRequest(http.MethodPost, "/state-add-empty/form/live", strings.NewReader(values.Encode()))
	liveRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	liveRequest.Header.Set("X-Iridium-Field", "Items")
	for _, cookie := range cookies {
		liveRequest.AddCookie(cookie)
	}

	live, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(), liveRequest, resolvers.FormResolverLive, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if live.StateRevision != 2 || live.StateTokenStr == "" {
		t.Fatalf("live response did not renew the checkpoint: revision=%d token=%t", live.StateRevision, live.StateTokenStr != "")
	}

	var items *repeater.RepeaterConcrete
	for _, resolved := range live.FieldsArr {
		if candidate, ok := resolved.(*repeater.RepeaterConcrete); ok {
			items = candidate
			break
		}
	}
	if items == nil {
		t.Fatal("live response did not render the repeater")
	}
	ids := items.RepeaterStateItemIDs()
	if len(ids) != 1 || ids[0] == "" {
		t.Fatalf("first add did not create a server-owned item identity: %v", ids)
	}
}

func TestLiveStructuralCommandRemovesRepeaterItem(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Operation(enum.FormOperationCreate.String()).
		Schema(repeater.NewRepeaterResolvable[TestForm]("Items").
			Reorderable().
			Deletable().
			Schema(components.NewInputResolvable[TestForm, string]("Name"))).
		FillState(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			if err := ctx.SetStateCollection("Items", []string{"item-a", "item-b"}); err != nil {
				return err
			}
			if err := ctx.SetStateValue("Items[0].Name", formstate.Present("first")); err != nil {
				return err
			}
			return ctx.SetStateValue("Items[1].Name", formstate.Present("second"))
		})
	resolvable := form.NewFormResolvable("state-remove", definition)

	initialRecorder := httptest.NewRecorder()
	initialRequest := httptest.NewRequest(http.MethodGet, "/state-remove/form", nil)
	initial, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		initialRecorder, initialRequest, resolvers.FormResolverFill, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	cookies := (&http.Response{Header: initialRecorder.Header()}).Cookies()
	if len(cookies) == 0 {
		t.Fatal("initial render did not establish the protected form binding session")
	}

	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{
			{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: "item-a"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {initial.StateTokenStr},
		"Items[0].Name":     {"first"},
		"Items[1].Name":     {"second"},
		form.MetaFieldName:  {string(meta)},
	}
	liveRequest := httptest.NewRequest(http.MethodPost, "/state-remove/form/live", strings.NewReader(values.Encode()))
	liveRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	liveRequest.Header.Set("X-Iridium-Field", "Items")
	for _, cookie := range cookies {
		liveRequest.AddCookie(cookie)
	}
	liveRecorder := httptest.NewRecorder()
	live, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		liveRecorder, liveRequest, resolvers.FormResolverLive, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if live.StateRevision != 2 || live.StateTokenStr == "" {
		t.Fatalf("live response did not renew the checkpoint: revision=%d token=%t", live.StateRevision, live.StateTokenStr != "")
	}
	var items *repeater.RepeaterConcrete
	for _, resolved := range live.FieldsArr {
		if candidate, ok := resolved.(*repeater.RepeaterConcrete); ok {
			items = candidate
			break
		}
	}
	if items == nil {
		t.Fatal("live response did not render the repeater")
	}
	if ids := items.RepeaterStateItemIDs(); !reflect.DeepEqual(ids, []string{"item-b"}) {
		t.Fatalf("remove did not persist the collection identity: %v", ids)
	}

	meta, err = json.Marshal(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{
			{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: "item-b"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	values = url.Values{
		form.StateFieldName: {live.StateTokenStr},
		"Items[0].Name":     {"second"},
		form.MetaFieldName:  {string(meta)},
	}
	liveRequest = httptest.NewRequest(http.MethodPost, "/state-remove/form/live", strings.NewReader(values.Encode()))
	liveRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	liveRequest.Header.Set("X-Iridium-Field", "Items")
	for _, cookie := range cookies {
		liveRequest.AddCookie(cookie)
	}
	live, err = bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		httptest.NewRecorder(), liveRequest, resolvers.FormResolverLive, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if live.StateRevision != 3 || live.StateTokenStr == "" {
		t.Fatalf("final remove did not renew the checkpoint: revision=%d token=%t", live.StateRevision, live.StateTokenStr != "")
	}
	items = nil
	for _, resolved := range live.FieldsArr {
		if candidate, ok := resolved.(*repeater.RepeaterConcrete); ok {
			items = candidate
			break
		}
	}
	if items == nil {
		t.Fatal("final remove did not render the repeater")
	}
	if ids := items.RepeaterStateItemIDs(); len(ids) != 0 {
		t.Fatalf("remove-to-empty did not clear the collection identity: %v", ids)
	}
}

func TestLiveStructuralCommandReordersRepeaterItems(t *testing.T) {
	previousConfig := config.Config
	previousStore := auth.Store
	t.Cleanup(func() {
		config.Config = previousConfig
		auth.Store = previousStore
	})

	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[TestForm]()

	definition := form.NewForm[TestForm](driver).
		Operation(enum.FormOperationCreate.String()).
		Schema(repeater.NewRepeaterResolvable[TestForm]("Items").
			Reorderable().
			Schema(components.NewInputResolvable[TestForm, string]("Name"))).
		FillState(func(ctx *ctxForm.FormSubmit[TestForm]) error {
			if err := ctx.SetStateCollection("Items", []string{"item-a", "item-b"}); err != nil {
				return err
			}
			if err := ctx.SetStateValue("Items[0].Name", formstate.Present("first")); err != nil {
				return err
			}
			return ctx.SetStateValue("Items[1].Name", formstate.Present("second"))
		})
	resolvable := form.NewFormResolvable("state-reorder", definition)

	initialRecorder := httptest.NewRecorder()
	initialRequest := httptest.NewRequest(http.MethodGet, "/state-reorder/form", nil)
	initial, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		initialRecorder, initialRequest, resolvers.FormResolverFill, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	cookies := (&http.Response{Header: initialRecorder.Header()}).Cookies()
	if len(cookies) == 0 {
		t.Fatal("initial render did not establish the protected form binding session")
	}

	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version: formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{
			{Type: formstate.StructuralCommandReorder, Path: "Items", Order: []string{"item-b", "item-a"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {initial.StateTokenStr},
		// Reordering the cards keeps each card's value with its stable item ID,
		// so the positional controls arrive in the opposite order.
		"Items[0].Name":     {"second"},
		"Items[1].Name":     {"first"},
		form.MetaFieldName:  {string(meta)},
	}
	liveRequest := httptest.NewRequest(http.MethodPost, "/state-reorder/form/live", strings.NewReader(values.Encode()))
	liveRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	liveRequest.Header.Set("X-Iridium-Field", "Items")
	for _, cookie := range cookies {
		liveRequest.AddCookie(cookie)
	}
	liveRecorder := httptest.NewRecorder()
	live, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[TestForm], *form.FormConcrete, *ctxForm.FormSubmit[TestForm]](
		liveRecorder, liveRequest, resolvers.FormResolverLive, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	if live.StateRevision != 2 || live.StateTokenStr == "" {
		t.Fatalf("live response did not renew the checkpoint: revision=%d token=%t", live.StateRevision, live.StateTokenStr != "")
	}
	var items *repeater.RepeaterConcrete
	for _, resolved := range live.FieldsArr {
		if candidate, ok := resolved.(*repeater.RepeaterConcrete); ok {
			items = candidate
			break
		}
	}
	if items == nil {
		t.Fatal("live response did not render the repeater")
	}
	if ids := items.RepeaterStateItemIDs(); !reflect.DeepEqual(ids, []string{"item-b", "item-a"}) {
		t.Fatalf("reorder did not persist the collection identity: %v", ids)
	}
}
