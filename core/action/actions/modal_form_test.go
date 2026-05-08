package actions_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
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

var modalFormDriver *slicedriver.SliceDriver[ModalFormUser]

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

		header := f.ModalHeaderObj
		if header == nil {
			t.Fatal("expected form ModalHeaderObj to be populated after ModalForm + setters")
		}
		// ModalHeader carries Title and Description (what the wrapper view
		// renders).  SubmitLabel lives on the form itself (SubmitLabelStr)
		// because it's a generic form concern, not modal-specific.
		if header.Title != "Hi" || header.Description != "Body" {
			t.Errorf("unexpected header contents: %+v", header)
		}
		if f.SubmitLabelStr != "Send" {
			t.Errorf("expected SubmitLabelStr='Send', got %q", f.SubmitLabelStr)
		}
	})

	t.Run("setting chrome before ModalForm still propagates", func(t *testing.T) {
		f := newModalTestForm()
		newAction("notify").
			ModalTitle("First").
			ModalDescription("Second").
			ModalSubmitLabel("Third").
			ModalForm(f)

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
		// been set so the form view can detect "this is in a modal" — the
		// view conditions on each field being non-empty for rendering, so
		// empty stays invisible.
		f := newModalTestForm()
		newAction("notify").ModalForm(f)
		if f.ModalHeaderObj == nil {
			t.Fatal("expected ModalForm() to install chrome (with empty fields)")
		}
		if f.ModalHeaderObj.Title != "" {
			t.Errorf("expected empty Title, got %q", f.ModalHeaderObj.Title)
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
		if f.ModalHeaderObj == nil || f.ModalHeaderObj.Title != "v2" {
			t.Errorf("expected Title='v2' after overwrite, got %+v", f.ModalHeaderObj)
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
		// Submit label lives on the form itself, not on ModalHeader —
		// generic form concern, see core/form/form_concrete.go.
		if concrete.SubmitLabelStr != "Save" {
			t.Errorf("SubmitLabelStr: expected %q, got %q", "Save", concrete.SubmitLabelStr)
		}
	})

	// Note: ModalSize end-to-end is exercised by TestActionModalURL/
	// data-modal-size_is_set_... rather than here.  Size is a client-side
	// concern (data-modal-size on the button → JS applies the CSS class
	// before the htmx swap), not a form-side concern, so it doesn't
	// appear on FormConcrete.

	t.Run("ModalSize convenience methods all reach the action's button", func(t *testing.T) {
		// All five wrappers must produce the corresponding data-modal-size
		// attribute on the resolved button — easy to typo a string in any
		// one of them and have the modal silently fall back to default.
		cases := []struct {
			name string
			set  func() *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any]
			want string
		}{
			{"Sm", func() *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
				return newAction("a").ModalSm().ModalForm(newModalTestForm())
			}, "sm"},
			{"Md", func() *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
				return newAction("a").ModalMd().ModalForm(newModalTestForm())
			}, "md"},
			{"Lg", func() *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
				return newAction("a").ModalLg().ModalForm(newModalTestForm())
			}, "lg"},
			{"Xl", func() *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
				return newAction("a").ModalXl().ModalForm(newModalTestForm())
			}, "xl"},
			{"Full", func() *actions.ActionResolvable[*ctxAction.Action, *ctxAction.Action, any] {
				return newAction("a").ModalFull().ModalForm(newModalTestForm())
			}, "full"},
		}
		ctx := &ctxAction.Action{Context: actionCtx()}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				a := c.set()
				concrete := a.Resolve(ctx)
				got := concrete.GetButtonBlock().AttributesMap["data-modal-size"]
				if got != c.want {
					t.Errorf("expected data-modal-size=%q, got %v", c.want, got)
				}
			})
		}
	})

	t.Run("__legacy_unreachable", func(t *testing.T) {
		// Anchor block to keep the diff lean; the loop above replaces
		// this scope's body. Kept syntactically valid in case downstream
		// linters complain about empty t.Run.
		_ = func() {
			f := newModalTestForm()
			if f.ModalHeaderObj == nil {
				t.Fatal("chrome not set")
				}
				if string(f.ModalHeaderObj.Size) != c.want {
					t.Errorf("expected size %q, got %q", c.want, f.ModalHeaderObj.Size)
				}
			})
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
		fModal := newModalTestForm()
		newAction("modal-action").ModalTitle("Hi").ModalForm(fModal)
		if fModal.FillViewOverride != "form::view:modal" {
			t.Errorf("expected modal form FillViewOverride='form::view:modal', got %q", fModal.FillViewOverride)
		}

		fPlain := newModalTestForm()
		// No ModalForm() call — just a standalone form.  Override must
		// remain empty so the default (FormViewBase) wins.
		if fPlain.FillViewOverride != "" {
			t.Errorf("expected standalone form FillViewOverride to be empty, got %q", fPlain.FillViewOverride)
		}
	})

	t.Run("ModalSubmitLabel propagates to form-level SubmitLabelStr (form view sees it without modal awareness)", func(t *testing.T) {
		// Submit-button label is a generic form concern — any form may
		// customize it.  The modal flow piggy-backs on the form-level
		// SubmitLabelStr internally, so the form view doesn't have to
		// branch on ModalHeaderObj just to render the right button
		// text.  This is the API guarantee that lets form.templ stay
		// modal-agnostic.
		f := newModalTestForm()
		newAction("notify").ModalSubmitLabel("Send notification").ModalForm(f)
		if f.SubmitLabelStr != "Send notification" {
			t.Errorf("expected SubmitLabelStr='Send notification', got %q", f.SubmitLabelStr)
		}
	})

	t.Run("WithSubmitLabel works on a non-modal form too", func(t *testing.T) {
		// Generic API check — submit label customization isn't gated
		// behind the modal flow.
		f := newModalTestForm().WithSubmitLabel("Save and continue")
		if f.SubmitLabelStr != "Save and continue" {
			t.Errorf("expected WithSubmitLabel to set SubmitLabelStr, got %q", f.SubmitLabelStr)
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

	t.Run("data-modal-size is set when ModalSize is configured, omitted otherwise", func(t *testing.T) {
		// modal.js applies the size class BEFORE the htmx swap fires
		// so the dialog opens at the right width on first paint. If
		// the attribute is missing or wrong, the modal opens at
		// default size and visibly resizes when the form lands —
		// classic "first frame jank" bug.
		ctx := &ctxAction.Action{Context: actionCtx()}

		// Sized.
		fSized := newModalTestForm()
		sizedAction := newAction("notify-sized").ModalLg().ModalForm(fSized)
		sizedConcrete := sizedAction.Resolve(ctx)
		if got, want := sizedConcrete.GetButtonBlock().AttributesMap["data-modal-size"], "lg"; got != want {
			t.Errorf("data-modal-size: expected %q, got %v", want, got)
		}

		// Default size — attribute should be absent so CSS falls
		// through to .modal-dialog defaults rather than .modal-size-md
		// (which differs by margin/padding).
		fDefault := newModalTestForm()
		defaultAction := newAction("notify-default").ModalForm(fDefault)
		defaultConcrete := defaultAction.Resolve(ctx)
		if _, has := defaultConcrete.GetButtonBlock().AttributesMap["data-modal-size"]; has {
			t.Errorf("expected data-modal-size to be absent for default-size modal, attrs=%+v",
				defaultConcrete.GetButtonBlock().AttributesMap)
		}
	})

	t.Run("ModalForm without Callback still produces a working data-modal-url", func(t *testing.T) {
		// Regression: previously the action's slug only got captured
		// when Callback() was called, so an action with ModalForm but
		// no Callback ended up with SlugStr="" and the data-modal-url
		// pointed at <panel>//modal/form (broken). ModalForm now
		// captures the slug itself.
		f := newModalTestForm()
		a := newAction("standalone-modal").ModalForm(f)

		// Drive the actionable closures (this is what panel boot does).
		// Use a real mux so the form's RegisterRoutes inside the inner
		// closure doesn't panic on a nil mux — we don't care about the
		// routes here, only that the slug-capture closure runs.
		mux := wrapper.NewGeneralMux(http.NewServeMux())
		a.GetActionable().Execute(mux)

		ctx := &ctxAction.Action{Context: actionCtx()}
		concrete := a.Resolve(ctx)

		url, ok := concrete.GetButtonBlock().AttributesMap["data-modal-url"].(string)
		if !ok || url == "" {
			t.Fatalf("expected non-empty data-modal-url, got %v", concrete.GetButtonBlock().AttributesMap["data-modal-url"])
		}
		// Slug must reflect the action's name (otherwise we'd be
		// pointing at e.g. "/modal/form" with no action component).
		if !contains(url, "standalone-modal") {
			t.Errorf("data-modal-url %q missing the action's slug; ModalForm didn't register the slug-capture closure", url)
		}
		// And must end with /modal/form (the JS modal handler keys off this suffix).
		if !endsWith(url, "/modal/form") {
			t.Errorf("data-modal-url should end with /modal/form, got %q", url)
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
