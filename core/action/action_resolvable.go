package action

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/interfaces"
	"github.com/asosick/iridium/core/util"

	"net/http"
)

type IResolvableAction interface {
	GetName() string
	GetSlug() string
	ISetSlug(slug string)
	Resolve(w http.ResponseWriter, r *http.Request) IActionConcrete
	HandleRegisterFunc(w http.ResponseWriter, r *http.Request)
}

type ActionResolvable[Context context.CustomContext] struct {
	name                     string
	slug                     string
	confirmation             util.Resolvable[Context, string]
	visible                  util.Resolvable[Context, bool]
	doesRequiresConfirmation util.Resolvable[Context, bool]
	HandlerFunc              func(ctx Context)
	RegisterFunc             func(w http.ResponseWriter, r *http.Request)
	getContextFunc           func(w http.ResponseWriter, r *http.Request) Context
	componententable         interfaces.Resolvable[components.ButtonConcrete, Context]
}

func (a *ActionResolvable[Context]) HandleRegisterFunc(w http.ResponseWriter, r *http.Request) {
	a.RegisterFunc(w, r)
}

func (a *ActionResolvable[Context]) Resolve(w http.ResponseWriter, r *http.Request) IActionConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*ActionResolvable[Context], *ActionConcrete, Context](
		w, r, resolvers.ActionResolverAction, a,
	)
	// ctx := a.getContextFunc(w, r)
	// if a.componententable == nil {
	// 	a.componententable = components.NewButtonResolvable[Context]("Button")
	// }
	// ca := &ActionCallable{
	// 	action: ActionConcrete{
	// 		Name:                 a.name,
	// 		Slug:                 a.slug,
	// 		Confirmation:         a.confirmation.Get(ctx),
	// 		Visible:              a.visible.Get(ctx),
	// 		RequiresConfirmation: a.doesRequiresConfirmation.Get(ctx),
	// 		ViewComponent:        a.componententable.ResolveToComponent(ctx),
	// 	},
	// 	RegisterFunction: a.RegisterFunc,
	// }
	// ca.action.Attributes = attributes.ActionAttributes(
	// 	ca.action.Slug, ca.action.RequiresConfirmation, ca.action.Confirmation, r,
	// )
	// return &ca.action
}

// Constructor
func NewActionResolvable[Context context.CustomContext](name string) *ActionResolvable[Context] {
	return &ActionResolvable[Context]{
		name:    name,
		slug:    name,
		visible: util.Resolvable[Context, bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods
func (a *ActionResolvable[Context]) Handler(
	f func(ctx Context),
) *ActionResolvable[Context] {
	a.HandlerFunc = f
	return a
}

func (a *ActionResolvable[Context]) ISetSlug(value string) {
	a.slug = value
}

func (a *ActionResolvable[Context]) Slug(value string) *ActionResolvable[Context] {
	a.slug = value
	return a
}
func (a *ActionResolvable[Context]) Confirmation(value string) *ActionResolvable[Context] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ActionResolvable[Context]) ConfirmationFn(value func(context *Context) string) *ActionResolvable[Context] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ActionResolvable[Context]) Visible(value bool) *ActionResolvable[Context] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ActionResolvable[Context]) VisibleFn(value func(context *Context) bool) *ActionResolvable[Context] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ActionResolvable[Context]) RequiresConfirmation() *ActionResolvable[Context] {
	util.SetFieldValue(&a.doesRequiresConfirmation, true)
	return a
}

func (a *ActionResolvable[Context]) RequiresConfirmationFn(value func(context *Context) bool) *ActionResolvable[Context] {
	util.SetFieldValue(&a.doesRequiresConfirmation, value)
	return a
}

func (a *ActionResolvable[Context]) Button(btn *components.ButtonResolvable[Context]) *ActionResolvable[Context] {
	a.componententable = btn
	return a
}

// func (a *ActionResolvable[Context]) Text(text string) *ActionResolvable[Context] {
// 	a.componententable = fieldset.NewTextResolvable[Context](text)
// 	return a
// }

// Getter methods
func (a *ActionResolvable[Context]) GetName() string {
	return a.name
}

func (a *ActionResolvable[Context]) GetSlug() string {
	return a.slug
}

func (a *ActionResolvable[Context]) GetConfirmation(ctx Context) string {
	return a.confirmation.Get(ctx)
}

func (a *ActionResolvable[Context]) GetVisible(ctx Context) bool {
	return a.visible.Get(ctx)
}

func (a *ActionResolvable[Context]) SetGetContextFunc(f func(w http.ResponseWriter, r *http.Request) Context) *ActionResolvable[Context] {
	a.getContextFunc = f
	return a
}

// Action Types
func NewRecordAction[T any](name string) *ActionResolvable[*context.RecordActionContext[T]] {
	action := NewActionResolvable[*context.RecordActionContext[T]](name)
	action.SetGetContextFunc(
		func(w http.ResponseWriter, r *http.Request) *context.RecordActionContext[T] {
			return context.NewRecordActionContext[T](r, w)
		},
	)
	action.RegisterFunc = func(w http.ResponseWriter, r *http.Request) {
		ctx := action.getContextFunc(w, r)
		action.HandlerFunc(ctx)
	}
	return action
}

func NewAction(name string) *ActionResolvable[*context.ActionContext] {
	action := NewActionResolvable[*context.ActionContext](name)
	action.SetGetContextFunc(
		func(w http.ResponseWriter, r *http.Request) *context.ActionContext {
			return context.NewActionContext(r, w)
		},
	)
	action.RegisterFunc = func(w http.ResponseWriter, r *http.Request) {
		ctx := context.NewActionContext(r, w)
		action.HandlerFunc(ctx)
	}
	return action
}
