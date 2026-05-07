package actions_test

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// ModalFormUser is a tiny model used purely so the form has somewhere to
// decode into.  No fields are exercised by the modal-chrome tests; it's
// here because every form is generic over a model type.
type ModalFormUser struct {
	Id   uint
	Name string
}

func (u ModalFormUser) GetId() uint { return u.Id }

var modalFormDriver *arraydriver.ArrayDriver[ModalFormUser]

func init() {
	batch.RegisterUserType[ModalFormUser]()
}

// ---------- ActionResolvable.ModalTitle/Description/SubmitLabel storage ----------

func TestActionModalSetters(t *testing.T) {
	t.Run("setters propagate to form regardless of call order", func(t *testing.T) {
		// Calling order doesn't matter: ModalForm before chrome setters,
		// or after, must yield the same chrome on the form.
		f := newModalTestForm()
		newAction("notify").
			ModalForm(f).
			ModalTitle("Hi").
			ModalDescription("Body").
			ModalSubmitLabel("Send")

		chrome := f.ModalChromeObj
		if chrome == nil {
			t.Fatal("expected form ModalChromeObj to be populated after ModalForm + setters")
		}
		if chrome.Title != "Hi" || chrome.Description != "Body" || chrome.SubmitLabel != "Send" {
			t.Errorf("unexpected chrome contents: %+v", chrome)
		}
	})

	t.Run("setting chrome before ModalForm still propagates", func(t *testing.T) {
		f := newModalTestForm()
		newAction("notify").
			ModalTitle("First").
			ModalDescription("Second").
			ModalSubmitLabel("Third").
			ModalForm(f)

		if f.ModalChromeObj == nil {
			t.Fatal("expected chrome to propagate when set before ModalForm")
		}
		if f.ModalChromeObj.Title != "First" {
			t.Errorf("expected Title='First', got %q", f.ModalChromeObj.Title)
		}
		if f.ModalChromeObj.Description != "Second" {
			t.Errorf("expected Description='Second', got %q", f.ModalChromeObj.Description)
		}
		if f.ModalChromeObj.SubmitLabel != "Third" {
			t.Errorf("expected SubmitLabel='Third', got %q", f.ModalChromeObj.SubmitLabel)
		}
	})

	t.Run("ModalForm without any chrome setters yields empty-but-valid chrome", func(t *testing.T) {
		// We populate ModalChromeObj on ModalForm() even when nothing's
		// been set so the form view can detect "this is in a modal" — the
		// view conditions on each field being non-empty for rendering, so
		// empty stays invisible.
		f := newModalTestForm()
		newAction("notify").ModalForm(f)
		if f.ModalChromeObj == nil {
			t.Fatal("expected ModalForm() to install chrome (with empty fields)")
		}
		if f.ModalChromeObj.Title != "" {
			t.Errorf("expected empty Title, got %q", f.ModalChromeObj.Title)
		}
	})

	t.Run("registerable that doesn't implement ModalConfigurable is silently skipped", func(t *testing.T) {
		// Defensive: type-assertion failure is a no-op.  Action lifecycle
		// shouldn't panic when the registerable isn't a form (or any
		// future registerable that doesn't opt into modal chrome).
		dummy := &fakeNonFormRegisterable{}
		// Compile-time check: fake intentionally does NOT implement
		// ModalConfigurable, so the cast in applyModalChromeIfRegistered
		// fails and the call must be a silent no-op.
		var _ net.NetRegisterable = dummy
		newAction("notify").
			ModalTitle("Hi").
			ModalForm(dummy)
		if dummy.slug == "" {
			// We did still hand the registerable a slug via SetSlug,
			// only the chrome forwarding is skipped.  Slug-setting
			// happens lazily inside the actionable closure though, so
			// we can't assert it directly without registering routes —
			// this is just a no-panic smoke test.
		}
	})

	t.Run("later setter calls overwrite earlier ones on the form", func(t *testing.T) {
		// The second ModalTitle call should replace the first on the form.
		f := newModalTestForm()
		a := newAction("notify").ModalForm(f).ModalTitle("v1")
		a.ModalTitle("v2")
		if f.ModalChromeObj == nil || f.ModalChromeObj.Title != "v2" {
			t.Errorf("expected Title='v2' after overwrite, got %+v", f.ModalChromeObj)
		}
	})
}

// ---------- end-to-end: chrome flows through the form's lifecycle ----------

func TestModalFormRendersChrome(t *testing.T) {
	t.Run("chrome ends up on FormConcrete after RunLoadLifecycle", func(t *testing.T) {
		// This is the actual user-visible guarantee: by the time a form
		// is resolved into a FormConcrete (which is what the view
		// receives), the modal chrome it'll render with is in place.
		def := form.NewForm[ModalFormUser](modalFormDriver).
			Schema(components.NewInputResolvable[ModalFormUser, string]("Name"))
		f := form.NewResolvableForm[ModalFormUser]("/modal-flow", def)

		newAction("notify").
			ModalTitle("Pick a name").
			ModalDescription("This is shown to admins.").
			ModalSubmitLabel("Save").
			ModalForm(f)

		ctx := newFormCtx()
		ctx.Data = url.Values{}
		// The form's FILL resolver bakes ModalChromeObj onto FormConcrete.
		concrete, err := f.ResolveConcreteRaw(ctx.Writer, ctx.Request)
		if err != nil {
			t.Fatal(err)
		}
		if concrete.ModalChromeObj == nil {
			t.Fatal("expected FormConcrete.ModalChromeObj to be set after fill")
		}
		if concrete.ModalChromeObj.Title != "Pick a name" {
			t.Errorf("Title: expected %q, got %q", "Pick a name", concrete.ModalChromeObj.Title)
		}
		if concrete.ModalChromeObj.Description != "This is shown to admins." {
			t.Errorf("Description: expected %q, got %q", "This is shown to admins.", concrete.ModalChromeObj.Description)
		}
		if concrete.ModalChromeObj.SubmitLabel != "Save" {
			t.Errorf("SubmitLabel: expected %q, got %q", "Save", concrete.ModalChromeObj.SubmitLabel)
		}
	})

	t.Run("forms not wrapped by a modal action have nil chrome (no regression)", func(t *testing.T) {
		// Standalone forms must NOT pick up chrome out of nowhere — this
		// is the unsupported-feature-still-works guarantee.
		def := form.NewForm[ModalFormUser](modalFormDriver).
			Schema(components.NewInputResolvable[ModalFormUser, string]("Name"))
		f := form.NewResolvableForm[ModalFormUser]("/standalone", def)
		ctx := newFormCtx()
		ctx.Data = url.Values{}
		concrete, err := f.ResolveConcreteRaw(ctx.Writer, ctx.Request)
		if err != nil {
			t.Fatal(err)
		}
		if concrete.ModalChromeObj != nil {
			t.Errorf("expected nil chrome on standalone form, got %+v", concrete.ModalChromeObj)
		}
	})
}

// ---------- data-modal-url generation ----------

// The action's resolved button must carry a data-modal-url attribute
// pointing at <panel>/<action-slug>/modal/form so the front-end click-handler
// (modal.js) can fetch the form HTML and pop the modal.  If this URL is
// wrong the modal silently never opens — exactly the kind of soft failure
// users have already hit on this feature.
func TestActionModalURL(t *testing.T) {
	t.Run("action with ModalForm gets data-modal-url; ones without don't", func(t *testing.T) {
		f := newModalTestForm()
		modalAction := newAction("notify").
			ModalTitle("Hi").
			ModalForm(f)
		plainAction := newAction("ping").
			Callback(func(ctx *ctxAction.Action) {})

		// Resolve via the action's own resolver path so we exercise the
		// real attribute-generation branch (Registerable != nil).
		// Use a real request so GetPanelPath() inside the resolver
		// doesn't panic on a nil Request — this matches what production
		// hands the resolver.
		ctx := &ctxAction.Action{
			Context: actionCtx(),
		}

		modalConcrete := modalAction.Resolve(ctx)
		modalURL, hasModalURL := modalConcrete.GetButtonBlock().AttributesMap["data-modal-url"]
		if !hasModalURL {
			t.Fatalf("expected modal action to have data-modal-url attribute; got %+v", modalConcrete.GetButtonBlock().AttributesMap)
		}
		// The URL should end with "/modal/form" — that's the convention
		// modal.js relies on, and changing it requires updating the JS.
		urlStr, _ := modalURL.(string)
		if !endsWith(urlStr, "/modal/form") {
			t.Errorf("data-modal-url should end with /modal/form, got %q", urlStr)
		}

		plainConcrete := plainAction.Resolve(ctx)
		if _, has := plainConcrete.GetButtonBlock().AttributesMap["data-modal-url"]; has {
			t.Errorf("plain action should not have data-modal-url, but did: %+v", plainConcrete.GetButtonBlock().AttributesMap)
		}
	})
}

func endsWith(s, suffix string) bool {
	if len(suffix) > len(s) {
		return false
	}
	return s[len(s)-len(suffix):] == suffix
}

// ---------- helpers ----------

// newAction builds an ActionResolvable in the simplest configuration we
// can — a panel-page-level action over the `any` model.  All the modal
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
// ModalConfigurable — used to verify the action skips chrome forwarding
// gracefully when handed something that isn't a form.
type fakeNonFormRegisterable struct {
	slug string
}

func (f *fakeNonFormRegisterable) RegisterRoutes(_ wrapper.IMux) {}
func (f *fakeNonFormRegisterable) SetSlug(s string)              { f.slug = s }
func (f *fakeNonFormRegisterable) GetActionable() *traits.Actionable {
	return traits.NewActionable()
}

func newModalTestForm() *form.FormResolvable[ModalFormUser] {
	def := form.NewForm[ModalFormUser](modalFormDriver)
	return form.NewResolvableForm[ModalFormUser]("/modal-test-form", def)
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
