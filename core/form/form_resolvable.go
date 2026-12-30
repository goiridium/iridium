package form

import (
	"net/http"
	"reflect"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/iridium/id"
	"github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	routes2 "github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/wrapper"
)

// FormResolvableBase is the part of a routable form that doesn't depend on
// its model.
type FormResolvableBase struct {
	*id.FEIDable
	Slug           string
	RecordParamStr string
	// FieldIDPrefixStr starts the ids of the form's fields ("edit-"); see
	// SharePage. It is empty for a page's own form.
	FieldIDPrefixStr       string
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

type FormResolvable[T core.Model] struct {
	FormResolvableBase
	FormDefinition *FormDefinitionResolvable[T]
}

// formHandle is a routable form with its model type left out, for the code
// that resolves every form the same way.
type formHandle struct {
	*FormResolvableBase
	// resolveDefinition resolves the form's definition for the request.
	resolveDefinition func(ctx *ctxform.Erased) *anyFormDefinition
	// resolveDriver gives the request the form's model driver when it has
	// none yet, and reports whether the form has one.
	resolveDriver func(ctx *ctxform.Erased) (bool, error)
	// hasFillModel reports whether the form loads its record with FillModel.
	hasFillModel         func() bool
	requiresConfirmation func(ctx *ctxform.Erased) bool
	confirmationTitle    func(ctx *ctxform.Erased) string
	confirmationMessage  func(ctx *ctxform.Erased) string
	// resolveFill renders the form afresh, as its fill route does.
	resolveFill func(w http.ResponseWriter, r *http.Request) (*FormConcrete, error)
	// loadRequestRecord resolves the form's model driver for the request and
	// loads the record its route names into ctx.
	loadRequestRecord func(ctx *ctxform.Erased, w http.ResponseWriter, r *http.Request) error
}

func handleOf[T core.Model](v *FormResolvable[T]) *formHandle {
	if v == nil {
		return nil
	}
	typed := func(ctx *ctxform.Erased) *ctxform.FormSubmit[T] {
		return ctx.Typed.(*ctxform.FormSubmit[T])
	}
	return &formHandle{
		FormResolvableBase: &v.FormResolvableBase,
		resolveDefinition: func(ctx *ctxform.Erased) *anyFormDefinition {
			return eraseDefinition(v.FormDefinition.Resolve(typed(ctx)))
		},
		resolveDriver: func(ctx *ctxform.Erased) (bool, error) {
			fs := typed(ctx)
			if fs.Driver != nil {
				return true, nil
			}
			modelDriver, err := v.FormDefinition.ModelDriver.Resolve(&ctxdriver.Resolve{Context: fs.Context})
			if err != nil {
				return false, err
			}
			fs.Driver = modelDriver
			return modelDriver != nil, nil
		},
		hasFillModel: func() bool {
			return v.FormDefinition.FormHooksArr.FillModel != nil
		},
		requiresConfirmation: func(ctx *ctxform.Erased) bool {
			return v.FormDefinition.RequiresConfirmationBool.Get(typed(ctx))
		},
		confirmationTitle: func(ctx *ctxform.Erased) string {
			return v.FormDefinition.ConfirmationTitleStr.Get(typed(ctx))
		},
		confirmationMessage: func(ctx *ctxform.Erased) string {
			return v.FormDefinition.ConfirmationMessageStr.Get(typed(ctx))
		},
		resolveFill: func(w http.ResponseWriter, r *http.Request) (*FormConcrete, error) {
			return registry.ResolveConcreteWithRequest[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
				w, r, resolvers.FormResolverFill, v,
			)
		},
		loadRequestRecord: func(ctx *ctxform.Erased, w http.ResponseWriter, r *http.Request) error {
			fs := typed(ctx)
			d, err := v.FormDefinition.ModelDriver.Resolve(ctxdriver.NewResolveContext(w, r))
			if err != nil {
				return err
			}
			fs.Driver = d
			// A form with FillModel takes its record from it, as it does
			// when it renders and saves.
			if v.FormDefinition.FormHooksArr.FillModel != nil {
				return nil
			}
			if fs.TargetID == "" {
				fs.SetRecord(nil)
				return nil
			}
			model, targetID, err := driver.GetModelFromRequest(r, v.RecordParamStr, d)
			if err != nil {
				return err
			}
			fs.TargetID = targetID
			fs.SetRecord(model)
			return nil
		},
	}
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
		FormResolvableBase: FormResolvableBase{
			FEIDable:               formDefinition.FEIDable,
			Slug:                   formName,
			RecordParamStr:         "id",
			FormRoute:              formName + routes2.FormRoute,
			LiveRoute:              formName + routes2.FormLiveRoute,
			ActionRoute:            formName + routes2.FormActionRoute,
			FileUploadRoute:        formName + routes2.FormFileUploadRoute,
			ActionSlugResolverFn:   defaultFormActionSlugResolver,
			LiveSlugResolverFn:     defaultFormLiveSlugResolver,
			FormDataSlugResolverFn: defaultFormDataSlugResolver,
		},
		FormDefinition: formDefinition,
	}

	// Apply the default slug resolver to all fields
	x.FormDefinition.FieldArrResolutionMutations = append(x.FormDefinition.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.FieldNode().SetFormRoute(defaultFieldSlugResolver)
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
func (cf *FormResolvable[T]) Action(fn func(ctx *ctxform.FormSubmit[T]) error) *FormResolvable[T] {
	cf.FormDefinition.FormHooksArr.Action = fn
	return cf
}

// FillState registers a request-scoped initializer for the first draft
// render. Use the FormSubmit state methods to set values, clear fields, or
// establish collection identities.
func (cf *FormResolvable[T]) FillState(fn func(ctx *ctxform.FormSubmit[T]) error) *FormResolvable[T] {
	cf.FormDefinition.FillState(fn)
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
		resolvable.FieldNode().SetFormRoute(defaultFieldSlugResolver)
		return resolvable
	})
}

// LoadsRecordByDefault implements net.RecordLoader.
func (cf *FormResolvable[T]) LoadsRecordByDefault() (model reflect.Type, param string, undecided bool) {
	operation := cf.FormDefinition.OperationStr
	undecided = cf.FormDefinition.ModelDriver.IsSet() && operation.Resolver == nil && operation.GetStatic() == ""
	return reflect.TypeFor[T](), cf.RecordParamStr, undecided
}

// SetRecordParam configures the named route value used to load this form's
// backing record.
func (cf *FormResolvableBase) SetRecordParam(name string) {
	cf.RecordParamStr = name
}

// SharePage gives the form ids of its own on a page that has another form,
// maybe one of the same definition: its fields' ids, and every id made from
// them, start with slug ("edit-FirstName"), and an element id the app didn't
// choose is drawn again. A form widget and a modal's form do it with their
// slugs; a page's own form keeps the plain ids.
func (cf *FormResolvableBase) SharePage(slug string) {
	cf.FieldIDPrefixStr = strings.Map(func(r rune) rune {
		if r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '-'
	}, strings.Trim(slug, "/")) + "-"
	cf.FEIDable.Redraw()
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
		resolvable.FieldNode().SetFormRoute(slugResolver)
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

// modalHeaderFor returns the modal header for a request: the static header,
// with the text an action worked out for this request (net.ModalChrome) in
// place of the static text.
func (cf *FormResolvableBase) modalHeaderFor(r *http.Request) *ModalHeader {
	chrome, ok := net.ModalChromeFrom(r)
	if cf.ModalHeaderObj == nil || !ok || (chrome.Title == nil && chrome.Description == nil) {
		return cf.ModalHeaderObj
	}
	header := *cf.ModalHeaderObj
	if chrome.Title != nil {
		header.Title = *chrome.Title
	}
	if chrome.Description != nil {
		header.Description = *chrome.Description
	}
	return &header
}

// resolveSubmitLabelFor is resolveSubmitLabel with the submit label an action
// worked out for the request, when it has one.
func (cf *FormResolvableBase) resolveSubmitLabelFor(r *http.Request, definitionLabel string) string {
	if chrome, ok := net.ModalChromeFrom(r); ok && chrome.SubmitLabel != nil {
		return *chrome.SubmitLabel
	}
	return cf.resolveSubmitLabel(definitionLabel)
}

// resolveSubmitLabel returns the effective submit label for a render, giving
// the route-level override (set by SubmitLabel or the action-modal flow's
// ModalSubmitLabel) precedence over the definition-level value.
func (cf *FormResolvableBase) resolveSubmitLabel(definitionLabel string) string {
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
func (cf *FormResolvableBase) resolveSubmitTooltip(definitionTooltip string) string {
	if cf.SubmitTooltipStr != "" {
		return cf.SubmitTooltipStr
	}
	return definitionTooltip
}

// SetSubmitLabel satisfies net.SubmitLabelConfigurable - the interface-
// driven mutator the action-modal flow uses to route ModalSubmitLabel
// through to the form without knowing the form's generic parameter T.
func (cf *FormResolvableBase) SetSubmitLabel(label string) {
	cf.SubmitLabelStr = label
}

// WithModalChrome marks this form for rendering inside a modal dialog
// and stores the title + description for the modal's header.
func (cf *FormResolvableBase) WithModalChrome(title, description string) {
	size := ""
	if cf.ModalHeaderObj != nil {
		size = cf.ModalHeaderObj.Size
	}
	cf.ModalHeaderObj = &ModalHeader{
		Title:       title,
		Description: description,
		Size:        size,
	}
	cf.FillViewOverride = viewname.FormViewModal
}

// SetModalSize stores the dialog width with the modal response markup.
func (cf *FormResolvableBase) SetModalSize(size config.ModalSize) {
	if cf.ModalHeaderObj == nil {
		cf.ModalHeaderObj = &ModalHeader{}
	}
	cf.ModalHeaderObj.Size = size.String()
	cf.FillViewOverride = viewname.FormViewModal
}

func (cf *FormResolvableBase) ResolveSlugs(ctx ctxbase.CustomContext) (actionRoute string, liveRoute string, dataRoute string, err error) {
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
	comp, err := registry.ResolveComponentFromResolvableWithRequest[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		w, r, resolvers.FormResolverFill, viewname.FormViewBase, cf,
	)
	return comp, err
}
func (cf *FormResolvable[T]) ResolveConcreteRaw(w http.ResponseWriter, r *http.Request) (*FormConcrete, error) {
	comp, err := registry.ResolveConcreteWithRequest[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		w, r, resolvers.FormResolverFill, cf,
	)
	return comp, err
}

func (cf *FormResolvable[T]) ResolveBase(ctx *ctxform.FormSubmit[T]) *FormConcrete {
	return registry.MustResolveConcreteWithContext[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		ctx, resolvers.FormResolverFill, cf,
	)
}

func (cf *FormResolvable[T]) ResolveLive(ctx *ctxform.FormSubmit[T]) *FormConcrete {
	return registry.MustResolveConcreteWithContext[*FormResolvable[T], *FormConcrete, *ctxform.FormSubmit[T]](
		ctx, resolvers.FormResolverLive, cf,
	)
}

func (cf *FormResolvable[T]) ResolveAction(ctx *ctxform.FormSubmit[T]) *templ.Component {
	return registry.MustResolveConcreteWithContext[*FormResolvable[T], *templ.Component, *ctxform.FormSubmit[T]](
		ctx, resolvers.FormResolverAction, cf,
	)
}
