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

type ConcreteForm[T any] struct {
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

func (cf *ConcreteForm[T]) ResolveRR(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.Field {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIgnoreAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T](req, w, model, operation)
	err := cf.FormLifeCycleManager.RunFillLifecycle()
	if err != nil {
		logger.Assert("Failed to resolve fields: %s", err.Error())
		return []field.Field{}
	}
	return cf.Form.Schema.ResolveTree(cf.FormLifeCycleManager.FieldCtxBuilder)

}

func (cf *ConcreteForm[T]) HandleLiveRequest(changedFieldName string, model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) []field.Field {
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
		return []field.Field{}
	}
	return cf.Form.Schema.ResolveTree(cf.FormLifeCycleManager.FieldCtxBuilder)
}

func (cf *ConcreteForm[T]) HandleActionRequest(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) ([]field.Field, bool) {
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

func (cf *ConcreteForm[T]) SetFields(fields ...field.ResolvableFormField[context.FieldContext[T]]) *ConcreteForm[T] {
	// for _, f := range fields {
	//	f.ISetFormRoute(func(r *http.Request) (string, error) {
	//		return cf.Route, nil
	//	})
	// }
	cf.Form = tree.NewTreeForm[T](fields...)
	cf.FormLifeCycleManager.FieldHooks = cf.Form.Schema.FlattenNodes()
	return cf
}

func NewConcreteForm[T any](name string) *ConcreteForm[T] {
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	name = name + "/form"
	return &ConcreteForm[T]{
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

func (cf *ConcreteForm[T]) SetActionCallback(fn func(ctx context.FormSubmitContext[T], data url.Values)) *ConcreteForm[T] {
	cf.ActionCallback = fn
	return cf
}

func (cf *ConcreteForm[T]) SetDataCallback(fn func(ctx context.FormSubmitContext[T]) url.Values) *ConcreteForm[T] {
	cf.DataCallback = fn
	return cf
}

func (cf *ConcreteForm[T]) SetResolveSlug(fn func(r *http.Request) (string, error)) *ConcreteForm[T] {
	cf.ResolveSlug = fn
	return cf
}

func (cf *ConcreteForm[T]) SetOperation(operation enum.FormOperation) *ConcreteForm[T] {
	cf.Operation = operation
	return cf
}

// Lifecycle Manager
func (cf *ConcreteForm[T]) SetLifeCycleManager(manager tree.FormLifecycleManager[T]) *ConcreteForm[T] {
	cf.FormLifeCycleManager = manager
	return cf
}

//
// Form Hooks
//

func (cf *ConcreteForm[T]) SetMutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeFill = fn
	return cf
}

func (cf *ConcreteForm[T]) SetAfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterFill = fn
	return cf
}

func (cf *ConcreteForm[T]) SetMutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeValidation = fn
	return cf
}

func (cf *ConcreteForm[T]) SetPrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.PrepareForValidation = fn
	return cf
}

func (cf *ConcreteForm[T]) SetAfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterValidation = fn
	return cf
}

func (cf *ConcreteForm[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.MutateFormDataBeforeSave = fn
	return cf
}

func (cf *ConcreteForm[T]) SetBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.BeforeSave = fn
	return cf
}

func (cf *ConcreteForm[T]) SetAfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *ConcreteForm[T] {
	cf.FormLifeCycleManager.FormHooks.AfterSave = fn
	return cf
}
