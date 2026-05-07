package form

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/routes"
	routes2 "github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormResolvable[T core.Model] struct {
	*id.FEIdable
	Slug                   string
	FormDefinition         *FormDefinitionResolvable[T]
	OperationConst         enum.FormOperation
	FormRoute              string
	LiveRoute              string
	ActionRoute            string
	FileUploadRoute        string
	ActionSlugResolverFn   routes.SlugResolver
	LiveSlugResolverFn     routes.SlugResolver
	FormDataSlugResolverFn routes.SlugResolver
	// SubmitLabelStr is forwarded onto the resolved FormConcrete so the
	// rendered submit button can show a non-default label.  Generic —
	// any form may set this, modal or not.
	SubmitLabelStr string
	// ModalHeaderObj is set by the action-modal flow (see ActionResolvable
	// .ModalForm) and read by the modal-form WRAPPER view rather than the
	// form's own templ.  Nil for ordinary forms.
	ModalHeaderObj *ModalHeader
	// FillViewOverride lets a feature like the action-modal flow swap
	// the FILL route's view from the default (FormViewBase) to a wrapping
	// view (FormViewModal).  Empty string = use the default.  Live and
	// action routes always use FormViewBase regardless — so a modal-
	// wrapped form's chrome is rendered ONCE (initial fill) and HTMX
	// live/action responses only swap the inner <form>.
	FillViewOverride string
}

func NewResolvableForm[T core.Model](slugPrefix string, formDefinition *FormDefinitionResolvable[T]) *FormResolvable[T] {
	formName := slugPrefix
	if !strings.HasPrefix(formName, "/") {
		formName = "/" + formName
	}

	// Determine the callback for resolving slugs. If a slug contains a {id}, we need to capture that
	// otherwise just return this provided slug. This is overridable.
	defaultFieldSlugResolver := routes.DefaultSlugResolver(formName)
	defaultFormActionSlugResolver := routes.DefaultSlugResolver(formName + routes2.FormActionRoute)
	defaultFormLiveSlugResolver := routes.DefaultSlugResolver(formName + routes2.FormLiveRoute)
	defaultFormSlugResolver := routes.DefaultSlugResolver(formName)
	if strings.Contains(formName, routes2.DefaultIDRouteParam) {
		defaultFieldSlugResolver = routes.IdSlugResolver(formName)
		defaultFormLiveSlugResolver = routes.IdSlugResolver(formName + routes2.FormLiveRoute)
		defaultFormSlugResolver = routes.IdSlugResolver(formName)
		defaultFormActionSlugResolver = routes.IdSlugResolver(formName + routes2.FormActionRoute)
	}

	x := &FormResolvable[T]{
		FEIdable:               formDefinition.FEIdable,
		Slug:                   formName,
		FormDefinition:         formDefinition,
		FormRoute:              formName + routes2.FormRoute,
		LiveRoute:              formName + routes2.FormLiveRoute,
		ActionRoute:            formName + routes2.FormActionRoute,
		FileUploadRoute:        formName + routes2.FormFileUploadRoute,
		ActionSlugResolverFn:   defaultFormActionSlugResolver,
		LiveSlugResolverFn:     defaultFormLiveSlugResolver,
		FormDataSlugResolverFn: defaultFormSlugResolver,
	}

	// Apply the default slug resolver to all fields
	x.FormDefinition.FieldArrResolutionMutations = append(x.FormDefinition.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.ISetFormRoute(defaultFieldSlugResolver)
		return resolvable
	})
	return x
}

// Action registers the submit handler for the form. It runs after validation
// succeeds and receives the populated model along with the submission context.
// Return a non-nil error to reject the submission; the error is surfaced back
// to the user. If no Action is set, the framework falls back to the form's
// driver's default implementation
func (cf *FormResolvable[T]) Action(fn func(model *T, ctx *ctxForm.FormSubmit[T]) error) *FormResolvable[T] {
	cf.FormDefinition.FormHooksArr.Action = fn
	return cf
}

// Fill registers a hook that populates the initial form values on render
// (edit pages, prefilled create pages). Returning an error falls back to
// empty form values — the render is not aborted. If no Fill is set, the
// framework pulls the model from the driver by ID and maps its fields.
func (cf *FormResolvable[T]) Fill(fn func(ctx *ctxForm.FormSubmit[T]) (url.Values, error)) *FormResolvable[T] {
	cf.FormDefinition.FormHooksArr.Fill = fn
	return cf
}

func (cf *FormResolvable[T]) SetSlug(slug string) {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}

	// Determine the callback for resolving slugs. If a slug contains a {id}, we need to capture that
	// otherwise just return this provided slug. This is overridable.
	defaultFieldSlugResolver := routes.DefaultSlugResolver(slug)
	defaultFormActionSlugResolver := routes.DefaultSlugResolver(slug + routes2.FormActionRoute)
	defaultFormLiveSlugResolver := routes.DefaultSlugResolver(slug + routes2.FormLiveRoute)
	defaultFormDataSlugResolver := routes.DefaultSlugResolver(slug + routes2.FormRoute)
	if strings.Contains(slug, routes2.DefaultIDRouteParam) {
		defaultFieldSlugResolver = routes.IdSlugResolver(slug)
		defaultFormActionSlugResolver = routes.IdSlugResolver(slug + routes2.FormActionRoute)
		defaultFormLiveSlugResolver = routes.IdSlugResolver(slug + routes2.FormLiveRoute)
		defaultFormDataSlugResolver = routes.IdSlugResolver(slug + routes2.FormRoute)
	}

	cf.FormRoute = slug + routes2.FormRoute
	cf.LiveRoute = slug + routes2.FormLiveRoute
	cf.ActionRoute = slug + routes2.FormActionRoute
	cf.FileUploadRoute = slug + routes2.FormFileUploadRoute
	cf.ActionSlugResolverFn = defaultFormActionSlugResolver
	cf.LiveSlugResolverFn = defaultFormLiveSlugResolver
	cf.FormDataSlugResolverFn = defaultFormDataSlugResolver
	cf.FormDefinition.FieldArrResolutionMutations = append(cf.FormDefinition.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.ISetFormRoute(defaultFieldSlugResolver)
		return resolvable
	})
}

// SlugResolver will apply the callback to resolve the slug. It apply its to all fields as well since they need to be
// able to parse slugs
// Example: /admin/{id}/action needs to be parsed into /admin/2/action based on the request so that Iridium can get the model
// and ensure that fields will post to /admin/2/action instead of /admin/{id}/action.
// Otherwise, if it's a create page for example, the slugResolver doesn't have to do any parsing of the incoming URL, since
// /admin/user/create does not yet have an id.
func (cf *FormResolvable[T]) SlugResolver(fn routes.SlugResolverConfig) *FormResolvable[T] {
	slugResolver := fn(cf.Slug)
	cf.FormDefinition.FieldArrResolutionMutations = append(cf.FormDefinition.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.ISetFormRoute(slugResolver)
		return resolvable
	})
	cf.ActionSlugResolverFn = slugResolver
	return cf
}

func (cf *FormResolvable[T]) Operation(operation enum.FormOperation) *FormResolvable[T] {
	cf.OperationConst = operation
	return cf
}

// WithSubmitLabel customizes the text on the form's submit button.  Empty
// string = default ("Submit").  Generic enough for any form; the
// action-modal flow piggy-backs on this for ModalSubmitLabel.
func (cf *FormResolvable[T]) WithSubmitLabel(label string) *FormResolvable[T] {
	cf.SubmitLabelStr = label
	return cf
}

// WithModalChrome marks this form for rendering inside a modal dialog
// and stores the title + description that the modal-form WRAPPER view
// (view/core/modal/modal_form.templ) will render above the form.  The
// form's own templ is unaware of any of this — it just renders a normal
// form.  Called by ActionResolvable.ModalForm; standalone forms ignore
// it entirely.
//
// Implements net.ModalConfigurable so the action package (which can't
// import form to avoid an import cycle) can drive this via interface
// assertion.  The signature still takes 4 strings for that interface's
// stability — `submitLabel` and `size` route to OTHER fields, not into
// ModalHeader:
//
//   - submitLabel → FormResolvable.SubmitLabelStr (generic form
//     concern; modal isn't special — any form can override its submit
//     label, and the form view reads SubmitLabelStr regardless).
//   - size → no Go-side state.  The action puts data-modal-size on its
//     button so the front-end JS can apply the size class BEFORE the
//     htmx swap fires (avoids first-frame reflow). Server-side has no
//     reason to remember it.  See action_resolvers.go.
//
// Side-effects on the form:
//   - Sets ModalHeaderObj{Title, Description} for the wrapper view.
//   - Sets SubmitLabelStr from submitLabel.
//   - Sets FillViewOverride to FormViewModal so the FILL route renders
//     wrapped HTML; live + action keep using the bare form view.
func (cf *FormResolvable[T]) WithModalChrome(title, description, submitLabel, size string) {
	cf.ModalHeaderObj = &ModalHeader{
		Title:       title,
		Description: description,
	}
	cf.SubmitLabelStr = submitLabel
	cf.FillViewOverride = views.FormViewModal
	_ = size // routed client-side via data-modal-size; see comment above.
}

func (cf *FormResolvable[T]) ResolveSlugs(ctx context.CustomSlugContext) (actionRoute string, liveRoute string, dataRoute string) {
	actionRoute, err := cf.ActionSlugResolverFn(ctx)
	if err != nil {
		return "", "", ""
	}
	liveRoute, err = cf.LiveSlugResolverFn(ctx)
	if err != nil {
		return "", "", ""
	}
	dataRoute, err = cf.FormDataSlugResolverFn(ctx)
	if err != nil {
		return "", "", ""
	}
	return
}

func (cf *FormResolvable[T]) RegisterRoutes(mux wrapper.IMux) {
	RegisterRoutes[T](cf, mux)
}

func (cf *FormResolvable[T]) GetActionable() *traits.Actionable {
	return cf.FormDefinition.Actionable
}

// Resolvers

func (cf *FormResolvable[T]) ResolveComponentRaw(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	comp, err := bootstrap.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		w, r, resolvers.FormResolverFill, views.FormViewBase, cf,
	)
	return comp, err
}
func (cf *FormResolvable[T]) ResolveConcreteRaw(w http.ResponseWriter, r *http.Request) (*FormConcrete, error) {
	comp, err := bootstrap.ResolveConcreteWithRequest[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		w, r, resolvers.FormResolverFill, cf,
	)
	return comp, err
}

func (cf *FormResolvable[T]) ResolveBase(ctx *ctxForm.FormSubmit[T]) *FormConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		ctx, resolvers.FormResolverFill, cf,
	)
}

func (cf *FormResolvable[T]) ResolveLive(ctx *ctxForm.FormSubmit[T]) *FormConcrete {
	return bootstrap.MustResolveConcreteWithContext[*FormResolvable[T], *FormConcrete, *ctxForm.FormSubmit[T]](
		ctx, resolvers.FormResolverLive, cf,
	)
}

func (cf *FormResolvable[T]) ResolveAction(ctx *ctxForm.FormSubmit[T]) *templ.Component {
	return bootstrap.MustResolveConcreteWithContext[*FormResolvable[T], *templ.Component, *ctxForm.FormSubmit[T]](
		ctx, resolvers.FormResolverAction, cf,
	)
}
