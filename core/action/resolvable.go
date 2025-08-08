package action

import (
	"github.com/asosick/iridium/core/attributes"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
	"github.com/asosick/iridium/view/components/fields"
	"net/http"
)

type IResolvableAction interface {
	GetName() string
	GetSlug() string
	ISetSlug(slug string)
	Resolve(w http.ResponseWriter, r *http.Request) IConcreteAction
	HandleRegisterFunc(w http.ResponseWriter, r *http.Request)
}

type ResolvableAction[Context any] struct {
	name  string
	label util.Resolvable[Context, string]
	icon  util.Resolvable[Context, string]
	slug  string
	url   util.Resolvable[Context, string]
	//method                   util.Resolvable[Context, string]
	confirmation             util.Resolvable[Context, string]
	style                    util.Resolvable[Context, fields.ButtonStyle]
	visible                  util.Resolvable[Context, bool]
	doesRequiresConfirmation util.Resolvable[Context, bool]
	handlerFunc              func(ctx *Context)
	RegisterFunc             func(w http.ResponseWriter, r *http.Request)
	getContextFunc           func(w http.ResponseWriter, r *http.Request) *Context
	//attributes               templ.Attributes
}

func (a *ResolvableAction[Context]) HandleRegisterFunc(w http.ResponseWriter, r *http.Request) {
	a.RegisterFunc(w, r)
}

func (a *ResolvableAction[Context]) Resolve(w http.ResponseWriter, r *http.Request) IConcreteAction {
	ctx := a.getContextFunc(w, r)
	ca := &ConcreteAction[Context]{
		Name:                 a.name,
		Label:                a.label.Get(ctx),
		Icon:                 a.icon.Get(ctx),
		Slug:                 a.slug,
		Url:                  a.url.Get(ctx),
		Style:                a.style.Get(ctx),
		Confirmation:         a.confirmation.Get(ctx),
		Visible:              a.visible.Get(ctx),
		RequiresConfirmation: a.doesRequiresConfirmation.Get(ctx),
		HandlerFunc:          a.handlerFunc,
	}
	ca.Attributes = attributes.ActionAttributes(ca.Slug, ca.RequiresConfirmation, ca.Confirmation, r)
	return ca
}

// Constructor
func newResolvableAction[Context any](name string) *ResolvableAction[Context] {
	return &ResolvableAction[Context]{
		name:  name,
		label: util.Resolvable[Context, string]{StaticValue: name, IsStatic: true},
		// Set some defaults
		//method:  util.Resolvable[M, string]{StaticValue: "POST", IsStatic: true},
		slug:    name,
		visible: util.Resolvable[Context, bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods - just one line each using the generic helper
func (a *ResolvableAction[Context]) SetHandler(
	f func(ctx *Context),
) *ResolvableAction[Context] {
	a.handlerFunc = f
	return a
}

func (a *ResolvableAction[Context]) ISetSlug(value string) {
	a.slug = value
}

func (a *ResolvableAction[Context]) SetLabel(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ResolvableAction[Context]) SetIcon(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ResolvableAction[Context]) SetSlug(value string) *ResolvableAction[Context] {
	a.slug = value
	return a
}

func (a *ResolvableAction[Context]) SetUrl(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.url, value)
	return a
}

//func (a *ResolvableAction[Context]) SetMethod(value any) *ResolvableAction[Context] {
//	util.SetFieldValue(&a.method, value)
//	return a
//}

func (a *ResolvableAction[Context]) SetConfirmation(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ResolvableAction[Context]) SetStyle(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.style, value)
	return a
}

func (a *ResolvableAction[Context]) SetVisible(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ResolvableAction[Context]) SetRequiresConfirmation(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.doesRequiresConfirmation, value)
	return a
}

// Getter methods
func (a *ResolvableAction[Context]) GetName() string {
	return a.name
}

func (a *ResolvableAction[Context]) GetLabel(ctx *Context) string {
	return a.label.Get(ctx)
}

func (a *ResolvableAction[Context]) GetIcon(ctx *Context) string {
	return a.icon.Get(ctx)
}

//func (a *ResolvableAction[Context]) GetSlug(ctx ...*Context) string {
//	if len(ctx) == 0 {
//		return a.slug.GetStatic()
//	}
//	return a.slug.Get(ctx[0])
//}

func (a *ResolvableAction[Context]) GetSlug() string {
	return a.slug
}

func (a *ResolvableAction[Context]) GetUrl(ctx *Context) string {
	return a.url.Get(ctx)
}

//func (a *ResolvableAction[Context]) GetMethod(ctx *M) string {
//	return a.method.Get(ctx)
//}

func (a *ResolvableAction[Context]) GetConfirmation(ctx *Context) string {
	return a.confirmation.Get(ctx)
}

func (a *ResolvableAction[Context]) GetColor(ctx *Context) fields.ButtonStyle {
	return a.style.Get(ctx)
}

func (a *ResolvableAction[Context]) GetVisible(ctx *Context) bool {
	return a.visible.Get(ctx)
}

func (a *ResolvableAction[Context]) GetRequiresConfirmation(ctx *Context) bool {
	return a.doesRequiresConfirmation.Get(ctx)
}

func (a *ResolvableAction[Context]) SetGetContextFunc(f func(w http.ResponseWriter, r *http.Request) *Context) *ResolvableAction[Context] {
	a.getContextFunc = f
	return a
}

// Action Types
func NewRecordAction[T any](name string) *ResolvableAction[context.RecordActionContext[T]] {
	action := newResolvableAction[context.RecordActionContext[T]](name)
	action.SetGetContextFunc(func(w http.ResponseWriter, r *http.Request) *context.RecordActionContext[T] {
		return context.NewRecordActionContext[T](r, w)
	})
	action.RegisterFunc = func(w http.ResponseWriter, r *http.Request) {
		ctx := action.getContextFunc(w, r)
		action.handlerFunc(ctx)
	}
	return action
}

func NewAction(name string) *ResolvableAction[context.ActionContext] {
	action := newResolvableAction[context.ActionContext](name)
	action.SetGetContextFunc(func(w http.ResponseWriter, r *http.Request) *context.ActionContext {
		return context.NewActionContext(r, w)
	})
	action.RegisterFunc = func(w http.ResponseWriter, r *http.Request) {
		ctx := context.NewActionContext(r, w)
		action.handlerFunc(ctx)
	}
	return action
}

//
//func (a *ResolvableAction[Context]) HandleAuto(loadRecord func(*http.Request) *M) http.HandlerFunc {
//	return func(w http.ResponseWriter, r *http.Request) {
//		ctx := &Context{
//			ActionContext: Context{
//				Request: r,
//				Writer:  w,
//			},
//			Record: loadRecord(r),
//		}
//		if a.handlerFunc != nil {
//			a.handlerFunc(ctx)
//			w.WriteHeader(http.StatusOK)
//			return
//		}
//		w.WriteHeader(http.StatusInternalServerError)
//	}
//}
