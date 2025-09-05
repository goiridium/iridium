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

type FormConcrete[T any] struct {
	Form                 tree.FormTree[T]
	FormLifeCycleManager tree.FormLifecycleManager[T]
	Operation            enum.FormOperation
	Route                string
	LiveRoute            string
	ActionRoute          string
	ActionCallback       func(ctx context.FormSubmitContext[T], data url.Values)
	DataCallback         func(ctx context.FormSubmitContext[T]) url.Values
	ResolveSlug          func(r *http.Request) (string, error)
}

func (cf *FormConcrete[T]) ResolveRR(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.IField {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIgnoreAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T](req, w, model, operation)
	err := cf.FormLifeCycleManager.RunFillLifecycle()
	if err != nil {
		logger.Assert("Failed to resolve fields: %s", err.Error())
		return []field.IField{}
	}
	return cf.Form.Schema.ResolveTree(cf.FormLifeCycleManager.FieldCtxBuilder)

}

func (cf *FormConcrete[T]) HandleLiveRequest(changedFieldName string, model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.IField {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, cf.FormLifeCycleManager.Data, operation, options.NewCustomFieldValidation(changedFieldName),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T](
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

func (cf *FormConcrete[T]) HandleActionRequest(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) ([]field.IField, bool) {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIncludeAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T](req, w, model, operation)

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

func (cf *FormConcrete[T]) SetFields(fields ...field.IFormFieldResolvable[context.FieldContext[T]]) *FormConcrete[T] {
	// for _, f := range fields {
	//	f.ISetFormRoute(func(r *http.Request) (string, error) {
	//		return cf.Route, nil
	//	})
	// }
	cf.Form = tree.NewTreeForm[T](fields...)
	cf.FormLifeCycleManager.FieldHooks = cf.Form.Schema.FlattenNodes()
	return cf
}

func NewConcreteForm[T any](name string) *FormConcrete[T] {
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	name = name + "/form"
	return &FormConcrete[T]{
		Form:                 tree.FormTree[T]{},
		FormLifeCycleManager: tree.FormLifecycleManager[T]{},
		Route:                name,
		LiveRoute:            name + "/live",
		ActionRoute:          name + "/action",
		ActionCallback: func(ctx context.FormSubmitContext[T], data url.Values) {

		},
		DataCallback: func(ctx context.FormSubmitContext[T]) url.Values {
			return make(url.Values)
		},
		ResolveSlug: func(r *http.Request) (string, error) {
			return name, nil
		},
	}
}

func (cf *FormConcrete[T]) SetActionCallback(fn func(ctx context.FormSubmitContext[T], data url.Values)) *FormConcrete[T] {
	cf.ActionCallback = fn
	return cf
}

func (cf *FormConcrete[T]) SetDataCallback(fn func(ctx context.FormSubmitContext[T]) url.Values) *FormConcrete[T] {
	cf.DataCallback = fn
	return cf
}

func (cf *FormConcrete[T]) SetResolveSlug(fn func(r *http.Request) (string, error)) *FormConcrete[T] {
	cf.ResolveSlug = fn
	return cf
}

func (cf *FormConcrete[T]) SetOperation(operation enum.FormOperation) *FormConcrete[T] {
	cf.Operation = operation
	return cf
}

// Lifecycle Manager
func (cf *FormConcrete[T]) SetLifeCycleManager(manager tree.FormLifecycleManager[T]) *FormConcrete[T] {
	cf.FormLifeCycleManager = manager
	return cf
}

//
// Form Hooks
//

func (cf *FormConcrete[T]) SetMutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *FormConcrete[T]) SetAfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *FormConcrete[T]) SetMutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *FormConcrete[T]) SetPrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *FormConcrete[T]) SetAfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *FormConcrete[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *FormConcrete[T]) SetBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *FormConcrete[T]) SetAfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormConcrete[T] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}
