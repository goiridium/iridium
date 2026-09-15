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
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/core/routes"
	routes2 "github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type FormResolvable[T core.Model] struct {
	*id.FEIDable
	Slug                   string
	FormDefinition         *FormDefinitionResolvable[T]
	RecordParamStr         string
	FormRoute              string
	LiveRoute              string
	ActionRoute            string
	FileUploadRoute        string
	ActionSlugResolverFn   routes.SlugResolver
	LiveSlugResolverFn     routes.SlugResolver
	FormDataSlugResolverFn routes.SlugResolver
	SubmitLabelStr         string
	SubmitTooltipStr       string
	// ModalHeaderObj is set by the action-modal flow (see ActionResolvable
	// .ModalForm) and read by the modal-form WRAPPER view rather than the
	// form's own templ. Nil for ordinary forms.
	ModalHeaderObj *ModalHeader
	// FillViewOverride lets a feature like the action-modal flow swap
	// the FILL route's view from the default (FormViewBase) to a wrapping
	// view (FormViewModal). Empty string = use the default. Live and
	// action routes always use FormViewBase regardless - so a modal-
	// wrapped form's chrome is rendered ONCE (initial fill) and HTMX
	// live/action responses only swap the inner <form>.
	FillViewOverride string
}

func NewFormResolvable[T core.Model](slugPrefix string, formDefinition *FormDefinitionResolvable[T]) *FormResolvable[T] {
	RegisterFormResolver[T]()
	formDefinition = formDefinition.Copy()
	formName := slugPrefix
	if !strings.HasPrefix(formName, "/") {
		formName = "/" + formName
	}

	defaultFieldSlugResolver := routes.DefaultSlugResolver(formName)
	defaultFormActionSlugResolver := routes.DefaultSlugResolver(formName + routes2.FormActionRoute)
	defaultFormLiveSlugResolver := routes.DefaultSlugResolver(formName + routes2.FormLiveRoute)
	defaultFormDataSlugResolver := routes.DefaultSlugResolver(formName + routes2.FormRoute)

	x := &FormResolvable[T]{
		FEIDable:               formDefinition.FEIDable,
		Slug:                   formName,
		FormDefinition:         formDefinition,
		RecordParamStr:         "id",
		FormRoute:              formName + routes2.FormRoute,
		LiveRoute:              formName + routes2.FormLiveRoute,
		ActionRoute:            formName + routes2.FormActionRoute,
		FileUploadRoute:        formName + routes2.FormFileUploadRoute,
		ActionSlugResolverFn:   defaultFormActionSlugResolver,
		LiveSlugResolverFn:     defaultFormLiveSlugResolver,
		FormDataSlugResolverFn: defaultFormDataSlugResolver,
	}

	// Apply the default slug resolver to all fields
	x.FormDefinition.FieldArrResolutionMutations = append(x.FormDefinition.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.SetFormRoute(defaultFieldSlugResolver)
		return resolvable
	})
	return x
}

// NewModalFormRegisterable creates the routable form owned by a modal action.
func (fd *FormDefinitionResolvable[T]) NewModalFormRegisterable() net.NetRegisterable {
	return NewFormResolvable("modal", fd)
}

// Action registers the submit handler for the form. It runs after validation
// succeeds. Use ctx.FormModel to inspect the effective form state or ctx.Save
// to persist it. Return a non-nil error to reject the submission.
func (cf *FormResolvable[T]) Action(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormResolvable[T] {
	cf.FormDefinition.FormHooksArr.Action = fn
	return cf
}

// Fill registers a hook that populates the initial form values on render
// (edit pages, prefilled create pages). Returning an error falls back to
// empty form values - the render is not aborted. If no Fill is set, the
// framework pulls the model from the driver by ID and maps its fields.
func (cf *FormResolvable[T]) Fill(fn func(ctx *ctxForm.FormSubmit[T]) (url.Values, error)) *FormResolvable[T] {
	cf.FormDefinition.FormHooksArr.defaultFill = false
	cf.FormDefinition.FormHooksArr.Fill = fn
	return cf
}

func (cf *FormResolvable[T]) SetSlug(slug string) {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}

	defaultFieldSlugResolver := routes.DefaultSlugResolver(slug)
	defaultFormActionSlugResolver := routes.DefaultSlugResolver(slug + routes2.FormActionRoute)
	defaultFormLiveSlugResolver := routes.DefaultSlugResolver(slug + routes2.FormLiveRoute)
	defaultFormDataSlugResolver := routes.DefaultSlugResolver(slug + routes2.FormRoute)
	cf.Slug = slug
	cf.FormRoute = slug + routes2.FormRoute
	cf.LiveRoute = slug + routes2.FormLiveRoute
	cf.ActionRoute = slug + routes2.FormActionRoute
	cf.FileUploadRoute = slug + routes2.FormFileUploadRoute
	cf.ActionSlugResolverFn = defaultFormActionSlugResolver
	cf.LiveSlugResolverFn = defaultFormLiveSlugResolver
	cf.FormDataSlugResolverFn = defaultFormDataSlugResolver
	cf.FormDefinition.FieldArrResolutionMutations = append(cf.FormDefinition.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.SetFormRoute(defaultFieldSlugResolver)
		return resolvable
	})
}

// SetRecordParam configures the named route value used to load this form's
// backing record.
func (cf *FormResolvable[T]) SetRecordParam(name string) {
	cf.RecordParamStr = name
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
		resolvable.SetFormRoute(slugResolver)
		return resolvable
	})
	cf.ActionSlugResolverFn = fn(cf.ActionRoute)
	cf.LiveSlugResolverFn = fn(cf.LiveRoute)
	cf.FormDataSlugResolverFn = fn(cf.FormRoute)
	return cf
}

// SubmitLabel customizes the text on the form's submit button. Empty
// string = default ("Submit"). Generic enough for any form; the
// action-modal flow piggy-backs on this for ModalSubmitLabel.
func (cf *FormResolvable[T]) SubmitLabel(label string) *FormResolvable[T] {
	cf.SubmitLabelStr = label
	return cf
}

// resolveSubmitLabel returns the effective submit label for a render, giving
// the route-level override (set by SubmitLabel or the action-modal flow's
// ModalSubmitLabel) precedence over the definition-level value.
func (cf *FormResolvable[T]) resolveSubmitLabel(definitionLabel string) string {
	if cf.SubmitLabelStr != "" {
		return cf.SubmitLabelStr
	}
	return definitionLabel
}

// SubmitTooltip adds supporting text to the submit button on hover or focus.
func (cf *FormResolvable[T]) SubmitTooltip(tooltip string) *FormResolvable[T] {
	cf.SubmitTooltipStr = tooltip
	return cf
}

// resolveSubmitTooltip returns the effective submit tooltip for a render, giving
// the route-level override precedence over the definition-level value.
func (cf *FormResolvable[T]) resolveSubmitTooltip(definitionTooltip string) string {
	if cf.SubmitTooltipStr != "" {
		return cf.SubmitTooltipStr
	}
	return definitionTooltip
}

// SetSubmitLabel satisfies net.SubmitLabelConfigurable - the interface-
// driven mutator the action-modal flow uses to route ModalSubmitLabel
// through to the form without knowing the form's generic parameter T.
func (cf *FormResolvable[T]) SetSubmitLabel(label string) {
	cf.SubmitLabelStr = label
}

// WithModalChrome marks this form for rendering inside a modal dialog
// and stores the title + description for the modal's header.
func (cf *FormResolvable[T]) WithModalChrome(title, description string) {
	size := ""
	if cf.ModalHeaderObj != nil {
		size = cf.ModalHeaderObj.Size
	}
	cf.ModalHeaderObj = &ModalHeader{
		Title:       title,
		Description: description,
		Size:        size,
	}
	cf.FillViewOverride = views.FormViewModal
}

// SetModalSize stores the dialog width with the modal response markup.
func (cf *FormResolvable[T]) SetModalSize(size config.ModalSize) {
	if cf.ModalHeaderObj == nil {
		cf.ModalHeaderObj = &ModalHeader{}
	}
	cf.ModalHeaderObj.Size = size.String()
	cf.FillViewOverride = views.FormViewModal
}

func (cf *FormResolvable[T]) ResolveSlugs(ctx context.CustomContext) (actionRoute string, liveRoute string, dataRoute string, err error) {
	actionRoute, err = cf.ActionSlugResolverFn(ctx)
	if err != nil {
		return "", "", "", err
	}
	liveRoute, err = cf.LiveSlugResolverFn(ctx)
	if err != nil {
		return "", "", "", err
	}
	dataRoute, err = cf.FormDataSlugResolverFn(ctx)
	if err != nil {
		return "", "", "", err
	}
	return actionRoute, liveRoute, dataRoute, nil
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
