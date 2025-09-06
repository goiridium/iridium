package form

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/form/options"
	"github.com/asosick/iridium/core/form/tree"
	"github.com/asosick/iridium/core/logger"
)

type FormResolvable[T any, Context context.CustomContext] struct {
	Form                 tree.FormTree[Context]
	FormLifeCycleManager tree.FormLifecycleManager[Context]
	Operation            enum.FormOperation
	Route                string
	LiveRoute            string
	ActionRoute          string
	ActionCallback       func(ctx context.FormSubmitContext[Context], data url.Values)
	DataCallback         func(ctx context.FormSubmitContext[Context]) url.Values
	ResolveSlug          func(r *http.Request) (string, error)
}

func (cf *FormResolvable[T, Context]) ResolveRR(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.IField {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIgnoreAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T, Context](req, w, model, operation)
	err := cf.FormLifeCycleManager.RunFillLifecycle()
	if err != nil {
		logger.Assert("Failed to resolve fields: %s", err.Error())
		return []field.IField{}
	}
	return cf.Form.Schema.ResolveTree(cf.FormLifeCycleManager.FieldCtxBuilder)

}

func (cf *FormResolvable[T, Context]) HandleLiveRequest(changedFieldName string, model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.IField {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, cf.FormLifeCycleManager.Data, operation, options.NewCustomFieldValidation(changedFieldName),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T, Context](
		req, w, model, operation,
	)
	logger.Warn("%s", changedFieldName)
	// TODO - ChangedFiled NameStr cannot be the path since its just the HX-trigger name which doesnt respect pathing.
	err := cf.FormLifeCycleManager.HandleStateUpdate(changedFieldName)
	if err != nil {
		logger.Assert("Failed to resolve fields after live request: %s", err.Error())
		return []field.IField{}
	}
	return cf.Form.Schema.ResolveTree(cf.FormLifeCycleManager.FieldCtxBuilder)
}

func (cf *FormResolvable[T, Context]) HandleActionRequest(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) ([]field.IField, bool) {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIncludeAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T, Context](req, w, model, operation)

	err := cf.FormLifeCycleManager.RunBeforeActionLifecycle()
	fields, passed := cf.Form.ResolveAndValidate(model, w, req, cf.FormLifeCycleManager.Data, operation)
	if !passed {
		return fields, false
	}
	err = cf.FormLifeCycleManager.RunAfterActionLifecycle()
	if err != nil {
		logger.Assert("Failed to resolve fields after action request: %s", err.Error())
		return fields, false
	}

	return fields, true
}

func (cf *FormResolvable[T, Context]) SetFields(fields ...field.IFormFieldResolvable[Context]) *FormResolvable[T, Context] {
	// for _, f := range fields {
	//	f.ISetFormRoute(func(r *http.Request) (string, error) {
	//		return cf.Route, nil
	//	})
	// }
	cf.Form = tree.NewTreeForm[Context](fields...)
	cf.FormLifeCycleManager.FieldHooks = cf.Form.Schema.FlattenNodes()
	return cf
}

func NewConcreteForm[T any, Context context.CustomContext](name string) *FormResolvable[T, Context] {
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	name = name + "/form"
	return &FormResolvable[T, Context]{
		Form:                 tree.FormTree[Context]{},
		FormLifeCycleManager: tree.FormLifecycleManager[T, Context]{},
		Route:                name,
		LiveRoute:            name + "/live",
		ActionRoute:          name + "/action",
		ActionCallback: func(ctx context.FormSubmitContext[T, Context], data url.Values) {

		},
		DataCallback: func(ctx context.FormSubmitContext[T, Context]) url.Values {
			return make(url.Values)
		},
		ResolveSlug: func(r *http.Request) (string, error) {
			return name, nil
		},
	}
}

func (cf *FormResolvable[T, Context]) SetActionCallback(fn func(ctx context.FormSubmitContext[T, Context], data url.Values)) *FormResolvable[T, Context] {
	cf.ActionCallback = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetDataCallback(fn func(ctx context.FormSubmitContext[T, Context]) url.Values) *FormResolvable[T, Context] {
	cf.DataCallback = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetResolveSlug(fn func(r *http.Request) (string, error)) *FormResolvable[T, Context] {
	cf.ResolveSlug = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetOperation(operation enum.FormOperation) *FormResolvable[T, Context] {
	cf.Operation = operation
	return cf
}

// Lifecycle Manager
func (cf *FormResolvable[T, Context]) SetLifeCycleManager(manager tree.FormLifecycleManager[T, Context]) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager = manager
	return cf
}

//
// Form Hooks
//

func (cf *FormResolvable[T, Context]) SetMutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetAfterFill(fn func(ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetMutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetPrepareForValidation(fn func(ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetAfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *FormResolvable[T, Context]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *FormResolvable[T, Context]) SetAfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T, Context]) error) *FormResolvable[T, Context] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}
