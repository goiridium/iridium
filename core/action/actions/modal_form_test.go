package actions_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// ModalFormUser is a tiny model used purely so the form has somewhere to
// decode into. No fields are exercised by the modal-chrome tests; it's
// here because every form is generic over a model type.
type ModalFormUser struct {
	Id   uint
	Name string
}

func (u ModalFormUser) GetID() uint { return u.Id }

var modalFormDriver *slicedriver.SliceDriver[ModalFormUser]

func init() {
	batch.RegisterUserType[ModalFormUser]()
}

func TestMain(m *testing.M) {
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	os.Exit(m.Run())
}

// ---------- ActionResolvable.ModalTitle/Description/SubmitLabel storage ----------

func TestActionModalSetters(t *testing.T) {
	t.Run("setters propagate to form regardless of call order", func(t *testing.T) {
		// Calling order doesn't matter: ModalForm before chrome setters,
		// or after, must yield the same chrome on the form.
		definition := newModalTestFormDefinition()
		a := newAction("notify").
			ModalForm(definition).
			ModalTitle("Hi").
			ModalDescription("Body").
			ModalSubmitLabel("Send")
		f := registeredModalTestForm(t, a)
		if f.Slug != "/modal" {
			t.Errorf("expected the internal modal form slug to be fixed, got %q", f.Slug)
		}

		header := f.ModalHeaderObj
		if header == nil {
			t.Fatal("expected form ModalHeaderObj to be populated after ModalForm + setters")
		}
		// ModalHeader carries Title and Description (what the wrapper view
		// renders). SubmitLabel lives on the form itself (SubmitLabelStr)
		// because it's a generic form concern, not modal-specific.
		if header.Title != "Hi" || header.Description != "Body" {
			t.Errorf("unexpected header contents: %+v", header)
		}
		if f.SubmitLabelStr != "Send" {
			t.Errorf("expected SubmitLabelStr='Send', got %q", f.SubmitLabelStr)
		}
	})

	t.Run("setting chrome before ModalForm still propagates", func(t *testing.T) {
		definition := newModalTestFormDefinition()
		a := newAction("notify").
			ModalTitle("First").
			ModalDescription("Second").
			ModalSubmitLabel("Third").
			ModalForm(definition)
		f := registeredModalTestForm(t, a)

		if f.ModalHeaderObj == nil {
			t.Fatal("expected chrome to propagate when set before ModalForm")
		}
		if f.ModalHeaderObj.Title != "First" {
			t.Errorf("expected Title='First', got %q", f.ModalHeaderObj.Title)
		}
		if f.ModalHeaderObj.Description != "Second" {
			t.Errorf("expected Description='Second', got %q", f.ModalHeaderObj.Description)
		}
		// Submit label routes to the form-level field, not the header.
		if f.SubmitLabelStr != "Third" {
			t.Errorf("expected SubmitLabelStr='Third', got %q", f.SubmitLabelStr)
		}
	})

	t.Run("ModalForm without any chrome setters yields empty-but-valid chrome", func(t *testing.T) {
		// We populate ModalHeaderObj on ModalForm() even when nothing's
		// been set so the form view can detect "this is in a modal" - the
		// view conditions on each field being non-empty for rendering, so
		// empty stays invisible.
		a := newAction("notify").ModalForm(newModalTestFormDefinition())
		f := registeredModalTestForm(t, a)
		if f.ModalHeaderObj == nil {
			t.Fatal("expected ModalForm() to install chrome (with empty fields)")
		}
		if f.ModalHeaderObj.Title != "" {
			t.Errorf("expected empty Title, got %q", f.ModalHeaderObj.Title)
		}
	})

	t.Run("registerable that doesn't implement ModalConfigurable is silently skipped", func(t *testing.T) {
		// Defensive: type-assertion failure is a no-op. Action lifecycle
		// shouldn't panic when the registerable isn't a form (or any
		// future registerable that doesn't opt into modal chrome).
		dummy := &fakeNonFormRegisterable{}
		// Compile-time check: fake intentionally does NOT implement
		// ModalConfigurable, so the cast in applyModalChromeIfRegistered
		// fails and the call must be a silent no-op.
		var _ net.NetRegisterable = dummy
		newAction("notify").
			ModalTitle("Hi").
			ModalForm(fakeModalFormDefinition{registerable: dummy})
		if dummy.slug == "" {
			// We did still hand the registerable a slug via SetSlug,
			// only the chrome forwarding is skipped. Slug-setting
			// happens lazily inside the actionable closure though, so
			// we can't assert it directly without registering routes -
			// this is just a no-panic smoke test.
		}
	})

	t.Run("later setter calls overwrite earlier ones on the form", func(t *testing.T) {
		// The second ModalTitle call should replace the first on the form.
		a := newAction("notify").ModalForm(newModalTestFormDefinition()).ModalTitle("v1")
		f := registeredModalTestForm(t, a)
		a.ModalTitle("v2")
		if f.ModalHeaderObj == nil || f.ModalHeaderObj.Title != "v2" {
			t.Errorf("expected Title='v2' after overwrite, got %+v", f.ModalHeaderObj)
		}
	})
}

func TestPanelMenuActionRegistersConcreteResolver(t *testing.T) {
	action := actions.NewMenuActionResolvable[*ctxPanel.PanelMenu, any]("Profile")
	concrete := action.Resolve(&ctxPanel.PanelMenu{Context: actionCtx()})

	if concrete == nil || concrete.GetButtonBlock() == nil {
		t.Fatal("expected panel menu action to resolve its button")
	}
}

// ---------- end-to-end: chrome flows through the form's lifecycle ----------

func TestModalFormRendersChrome(t *testing.T) {
	t.Run("chrome ends up on FormConcrete after RunLoadLifecycle", func(t *testing.T) {
		// This is the actual user-visible guarantee: by the time a form
		// is resolved into a FormConcrete (which is what the view
		// receives), the modal chrome it'll render with is in place.
		def := form.NewForm[ModalFormUser](modalFormDriver).
			Schema(components.NewInputResolvable[ModalFormUser, string]("Name"))
		a := newAction("notify").
			ModalTitle("Pick a name").
			ModalDescription("This is shown to admins.").
			ModalLG().
			ModalSubmitLabel("Save").
			ModalForm(def)
		f := registeredModalTestForm(t, a)

		ctx := newFormCtx()
		// The form's FILL resolver bakes ModalHeaderObj onto FormConcrete.
		concrete, err := f.ResolveConcreteRaw(ctx.Writer, ctx.Request)
		if err != nil {
			t.Fatal(err)
		}
		if concrete.ModalHeaderObj == nil {
			t.Fatal("expected FormConcrete.ModalHeaderObj to be set after fill")
		}
		if concrete.ModalHeaderObj.Title != "Pick a name" {
			t.Errorf("Title: expected %q, got %q", "Pick a name", concrete.ModalHeaderObj.Title)
		}
		if concrete.ModalHeaderObj.Description != "This is shown to admins." {
			t.Errorf("Description: expected %q, got %q", "This is shown to admins.", concrete.ModalHeaderObj.Description)
		}
		if concrete.ModalHeaderObj.Size != "lg" {
			t.Errorf("Size: expected %q, got %q", "lg", concrete.ModalHeaderObj.Size)
		}
		// Submit label lives on the form itself, not on ModalHeader -
		// generic form concern, see core/form/form_concrete.go.
		if concrete.SubmitLabelStr != "Save" {
			t.Errorf("SubmitLabelStr: expected %q, got %q", "Save", concrete.SubmitLabelStr)
		}
	})

	t.Run("ModalSize convenience methods all reach the returned form", func(t *testing.T) {
		cases := []struct {
			name string
			set  func(*actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any])
			want string
		}{
			{"Sm", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.ModalSM() }, "sm"},
			{"Md", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.ModalMD() }, "md"},
			{"Lg", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.ModalLG() }, "lg"},
			{"Xl", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.ModalXL() }, "xl"},
			{"Full", func(a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]) { a.ModalFull() }, "full"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				a := newAction("a").ModalForm(newModalTestFormDefinition())
				f := registeredModalTestForm(t, a)
				c.set(a)
				if got := f.ModalHeaderObj.Size; got != c.want {
					t.Errorf("expected modal response size %q, got %q", c.want, got)
				}
			})
		}
	})

	t.Run("forms not wrapped by a modal action have nil chrome (no regression)", func(t *testing.T) {
		// Standalone forms must NOT pick up chrome out of nowhere - this
		// is the unsupported-feature-still-works guarantee.
		def := form.NewForm[ModalFormUser](modalFormDriver).
			Schema(components.NewInputResolvable[ModalFormUser, string]("Name"))
		f := form.NewFormResolvable[ModalFormUser]("/standalone", def)
		ctx := newFormCtx()
		concrete, err := f.ResolveConcreteRaw(ctx.Writer, ctx.Request)
		if err != nil {
			t.Fatal(err)
		}
		if concrete.ModalHeaderObj != nil {
			t.Errorf("expected nil chrome on standalone form, got %+v", concrete.ModalHeaderObj)
		}
	})

	t.Run("modal form sets FillViewOverride; standalone form keeps the default", func(t *testing.T) {
		// Pinning the structural separation: modal-wrapped forms render
		// their FILL through FormViewModal (modal chrome lives in
		// view/core/modal/modal_form.templ), while non-modal forms keep
		// FormViewBase. If this drifts, modal chrome either disappears
		// (no override → bare form) or leaks onto every form (wrong
		// default).
		modalAction := newAction("modal-action").ModalTitle("Hi").ModalForm(newModalTestFormDefinition())
		fModal := registeredModalTestForm(t, modalAction)
		if fModal.FillViewOverride != "form::view:modal" {
			t.Errorf("expected modal form FillViewOverride='form::view:modal', got %q", fModal.FillViewOverride)
		}

		fPlain := form.NewFormResolvable("standalone", newModalTestFormDefinition())
		// No ModalForm() call - just a standalone form. Override must
		// remain empty so the default (FormViewBase) wins.
		if fPlain.FillViewOverride != "" {
			t.Errorf("expected standalone form FillViewOverride to be empty, got %q", fPlain.FillViewOverride)
		}
	})

	t.Run("ModalSubmitLabel propagates to form-level SubmitLabelStr (form view sees it without modal awareness)", func(t *testing.T) {
		// Submit-button label is a generic form concern - any form may
		// customize it. The modal flow piggy-backs on the form-level
		// SubmitLabelStr internally, so the form view doesn't have to
		// branch on ModalHeaderObj just to render the right button
		// text. This is the API guarantee that lets form.templ stay
		// modal-agnostic.
		a := newAction("notify").ModalSubmitLabel("Send notification").ModalForm(newModalTestFormDefinition())
		f := registeredModalTestForm(t, a)
		if f.SubmitLabelStr != "Send notification" {
			t.Errorf("expected SubmitLabelStr='Send notification', got %q", f.SubmitLabelStr)
		}
	})

	t.Run("SubmitLabel works on a non-modal form too", func(t *testing.T) {
		// Generic API check - submit label customization isn't gated
		// behind the modal flow.
		f := form.NewFormResolvable("standalone", newModalTestFormDefinition()).SubmitLabel("Save and continue")
		if f.SubmitLabelStr != "Save and continue" {
			t.Errorf("expected SubmitLabel to set SubmitLabelStr, got %q", f.SubmitLabelStr)
		}
	})
}

// The action's resolved button owns the HTMX request that loads its form.
// This keeps request options such as hx-include composable on the trigger.
func TestActionModalURL(t *testing.T) {
	t.Run("action with ModalForm gets modal HTMX attributes", func(t *testing.T) {
		modalAction := newAction("notify").
			ModalTitle("Hi").
			Attributes(map[string]any{"hx-include": "#notification-context"}).
			ModalForm(newModalTestFormDefinition())
		plainAction := newAction("ping").
			Callback(func(ctx *ctxAction.Action) error { return nil })

		// Resolve via the action's own resolver path so we exercise the
		// real attribute-generation branch (Registerable != nil).
		// Use a real request so GetPanelPath() inside the resolver
		// doesn't panic on a nil Request - this matches what production
		// hands the resolver.
		ctx := &ctxAction.Action{
			Context: actionCtx(),
		}

		modalConcrete := modalAction.Resolve(ctx)
		attrs := modalConcrete.GetButtonBlock().AttributesMap
		modalURL, hasModalURL := attrs["hx-get"]
		if !hasModalURL {
			t.Fatalf("expected modal action to have hx-get; got %+v", attrs)
		}
		urlStr, _ := modalURL.(string)
		if !endsWith(urlStr, "/modal/form") {
			t.Errorf("hx-get should end with /modal/form, got %q", urlStr)
		}
		if got := attrs["hx-target"]; got != "#modal-content" {
			t.Errorf("expected hx-target=#modal-content, got %v", got)
		}
		if got := attrs["hx-swap"]; got != "innerHTML" {
			t.Errorf("expected hx-swap=innerHTML, got %v", got)
		}
		if got := attrs["hx-include"]; got != "#notification-context" {
			t.Errorf("expected caller hx-include to be preserved, got %v", got)
		}
		plainConcrete := plainAction.Resolve(ctx)
		if _, has := plainConcrete.GetButtonBlock().AttributesMap["hx-target"]; has {
			t.Errorf("plain action should not target the modal, but did: %+v", plainConcrete.GetButtonBlock().AttributesMap)
		}
	})

	t.Run("modal size is not duplicated onto the request trigger", func(t *testing.T) {
		ctx := &ctxAction.Action{Context: actionCtx()}
		sizedAction := newAction("notify-sized").ModalLG().ModalForm(newModalTestFormDefinition())
		sizedConcrete := sizedAction.Resolve(ctx)
		if _, has := sizedConcrete.GetButtonBlock().AttributesMap["data-modal-size"]; has {
			t.Errorf("expected modal size to live in the response, attrs=%+v", sizedConcrete.GetButtonBlock().AttributesMap)
		}
	})

	t.Run("ModalForm without Callback still produces a working hx-get", func(t *testing.T) {
		// Regression: previously the action's slug only got captured
		// when Callback() was called, so an action with ModalForm but
		// no Callback ended up with SlugStr="" and the modal request URL
		// pointed at <panel>//modal/form (broken). ModalForm now
		// captures the slug itself.
		a := newAction("Standalone Modal").ModalForm(newModalTestFormDefinition())

		// Drive the actionable closures (this is what panel boot does).
		// Use a real mux so the form's RegisterRoutes inside the inner
		// closure doesn't panic on a nil mux - we don't care about the
		// routes here, only that the slug-capture closure runs.
		mux := wrapper.NewGeneralMux(http.NewServeMux())
		a.GetActionable().Execute(mux)

		ctx := &ctxAction.Action{Context: actionCtx()}
		concrete := a.Resolve(ctx)

		url, ok := concrete.GetButtonBlock().AttributesMap["hx-get"].(string)
		if !ok || url == "" {
			t.Fatalf("expected non-empty hx-get, got %v", concrete.GetButtonBlock().AttributesMap["hx-get"])
		}
		// Slug must reflect the action's name (otherwise we'd be
		// pointing at e.g. "/modal/form" with no action component).
		if !contains(url, "standalone-modal") {
			t.Errorf("hx-get %q missing the action's slug; ModalForm didn't register the slug-capture closure", url)
		}
		if !endsWith(url, "/modal/form") {
			t.Errorf("hx-get should end with /modal/form, got %q", url)
		}
	})
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func endsWith(s, suffix string) bool {
	if len(suffix) > len(s) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}

// ---------- helpers ----------

// newAction builds an ActionResolvable in the simplest configuration we
// can - a panel-page-level action over the `any` model. All the modal
// wiring under test lives on ActionResolvable itself and is independent of
// which specific routing/button context we pick.
func newAction(name string) *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
	return actions.NewActionResolvable[*ctxAction.Action, any](name, "", "")
}

// actionCtx builds a context.Context with a real Request/Writer pair so
// that resolver code that calls ctx.GetPanelPath() / ctx.GetRequest()
// inside the action attribute generation doesn't panic on a nil Request.
func actionCtx() context.Context {
	return context.NewContext(
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
	)
}

// fakeNonFormRegisterable satisfies NetRegisterable but NOT
// ModalConfigurable - used to verify the action skips chrome forwarding
// gracefully when handed something that isn't a form.
type fakeNonFormRegisterable struct {
	slug string
}

type fakeModalFormDefinition struct {
	registerable net.NetRegisterable
}

func (f fakeModalFormDefinition) NewModalFormRegisterable() net.NetRegisterable {
	return f.registerable
}

func (f *fakeNonFormRegisterable) RegisterRoutes(_ wrapper.IMux) {}
func (f *fakeNonFormRegisterable) SetSlug(s string)              { f.slug = s }
func (f *fakeNonFormRegisterable) GetActionable() *traits.Actionable {
	return traits.NewActionable()
}

func newModalTestFormDefinition() *form.FormDefinitionResolvable[ModalFormUser] {
	return form.NewForm[ModalFormUser](modalFormDriver)
}

func registeredModalTestForm(
	t *testing.T,
	a *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any],
) *form.FormResolvable[ModalFormUser] {
	t.Helper()
	f, ok := a.Registerable.(*form.FormResolvable[ModalFormUser])
	if !ok {
		t.Fatalf("expected a registered modal form, got %T", a.Registerable)
	}
	return f
}

func newFormCtx() *ctxForm.FormSubmit[ModalFormUser] {
	return ctxForm.NewFormSubmitContext[ModalFormUser](
		httptest.NewRequest("GET", "/", nil),
		httptest.NewRecorder(),
		&ModalFormUser{},
		enum.FormOperationCreate,
		modalFormDriver,
	)
}

// keep options import live for future expansion of the run-lifecycle path
var _ = options.NewIgnoreAllFieldValidation
