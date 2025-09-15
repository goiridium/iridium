package form

import (
	"errors"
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

type FormResolvable[T any] struct {
	Form                 tree.FormTree[T]
	FormLifeCycleManager tree.FormLifecycleManager[T]
	Operation            enum.FormOperation
	Route                string
	LiveRoute            string
	ActionRoute          string
	ActionCallback       func(ctx *context.FormSubmitContext[T], data url.Values)
	DataCallback         func(ctx *context.FormSubmitContext[T]) url.Values
	ResolveSlug          func(r *http.Request) (string, error)
}

func (cf *FormResolvable[T]) ResolveRR(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) (field.FormResolutionResult, error) {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIgnoreAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T](req, w, model, operation)
	err := cf.FormLifeCycleManager.RunFillLifecycle()
	if err != nil {
		logger.Assert("Failed to resolve fields: %s", err.Error())
		return field.FormResolutionResult{}, errors.New("Failed to resolve fields")
	}
	treeCtx := &tree.TreeRootContext[T]{
		Context:        context.NewContext(req, w),
		ContextFactory: cf.FormLifeCycleManager.FieldCtxBuilder,
	}
	return cf.Form.Schema.ResolveTree(treeCtx), nil

}

func (cf *FormResolvable[T]) HandleLiveRequest(changedFieldName string, model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) (field.FormResolutionResult, error) {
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
		return field.FormResolutionResult{}, errors.New("Failed to resolve fields")
	}
	treeCtx := &tree.TreeRootContext[T]{
		Context:        context.NewContext(req, w),
		ContextFactory: cf.FormLifeCycleManager.FieldCtxBuilder,
	}
	return cf.Form.Schema.ResolveTree(treeCtx), nil
}

func (cf *FormResolvable[T]) HandleActionRequest(model *T, w http.ResponseWriter, req *http.Request, data url.Values, operation enum.FormOperation) (field.FormResolutionResult, error) {
	cf.FormLifeCycleManager.Data = data
	cf.FormLifeCycleManager.FieldCtxBuilder = tree.CreateContext(
		model, w, req, data, operation, options.NewIncludeAllFieldValidation(),
	)
	cf.FormLifeCycleManager.FormCtx = context.NewFormSubmitContext[T](req, w, model, operation)

	err := cf.FormLifeCycleManager.RunBeforeActionLifecycle()
	result := cf.Form.Resolve(
		model, w, req, cf.FormLifeCycleManager.Data, operation, options.NewIncludeAllFieldValidation(),
	)
	if !result.AllValidationPassed {
		return result, nil
	}
	err = cf.FormLifeCycleManager.RunAfterActionLifecycle()
	if err != nil {
		logger.Assert("Failed to resolve fields after action request: %s", err.Error())
		return result, errors.New("Failed to resolve fields")
	}

	return result, nil
}

func (cf *FormResolvable[T]) SetFields(fields ...field.IFormFieldResolvable[T]) *FormResolvable[T] {
	// for _, f := range fields {
	//	f.ISetFormRoute(func(r *http.Request) (string, error) {
	//		return cf.Route, nil
	//	})
	// }
	cf.Form = tree.NewTreeForm[T](fields...)
	cf.FormLifeCycleManager.FieldHooks = cf.Form.Schema.FlattenNodes()
	return cf
}

func NewConcreteForm[T any](name string) *FormResolvable[T] {
	if !strings.HasPrefix(name, "/") {
		name = "/" + name
	}
	name = name + "/form"
	return &FormResolvable[T]{
		Form:                 tree.FormTree[T]{},
		FormLifeCycleManager: tree.FormLifecycleManager[T]{},
		Route:                name,
		LiveRoute:            name + "/live",
		ActionRoute:          name + "/action",
		ActionCallback: func(ctx *context.FormSubmitContext[T], data url.Values) {

		},
		DataCallback: func(ctx *context.FormSubmitContext[T]) url.Values {
			return make(url.Values)
		},
		ResolveSlug: func(r *http.Request) (string, error) {
			return name, nil
		},
	}
}

func (cf *FormResolvable[T]) SetActionCallback(fn func(ctx *context.FormSubmitContext[T], data url.Values)) *FormResolvable[T] {
	cf.ActionCallback = fn
	return cf
}

func (cf *FormResolvable[T]) SetDataCallback(fn func(ctx *context.FormSubmitContext[T]) url.Values) *FormResolvable[T] {
	cf.DataCallback = fn
	return cf
}

func (cf *FormResolvable[T]) SetResolveSlug(fn func(r *http.Request) (string, error)) *FormResolvable[T] {
	cf.ResolveSlug = fn
	return cf
}

func (cf *FormResolvable[T]) SetOperation(operation enum.FormOperation) *FormResolvable[T] {
	cf.Operation = operation
	return cf
}

// Lifecycle Manager
func (cf *FormResolvable[T]) SetLifeCycleManager(manager tree.FormLifecycleManager[T]) *FormResolvable[T] {
	cf.FormLifeCycleManager = manager
	return cf
}
