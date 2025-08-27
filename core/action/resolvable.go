package action

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/attributes"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/util"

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
	name                     string
	label                    util.Resolvable[Context, string]
	icon                     util.Resolvable[Context, *icon.Icon]
	slug                     string
	url                      util.Resolvable[Context, string]
	confirmation             util.Resolvable[Context, string]
	style                    util.Resolvable[Context, components.ButtonStyle]
	visible                  util.Resolvable[Context, bool]
	doesRequiresConfirmation util.Resolvable[Context, bool]
	HandlerFunc              func(ctx *Context)
	RegisterFunc             func(w http.ResponseWriter, r *http.Request)
	getContextFunc           func(w http.ResponseWriter, r *http.Request) *Context
	// attributes               templ.AttributesMap
}

func (a *ResolvableAction[Context]) HandleRegisterFunc(w http.ResponseWriter, r *http.Request) {
	a.RegisterFunc(w, r)
}

func (a *ResolvableAction[Context]) Resolve(w http.ResponseWriter, r *http.Request) IConcreteAction {
	ctx := a.getContextFunc(w, r)
	ca := &CallableAction{
		action: ConcreteAction{
			Name:                 a.name,
			Label:                a.label.Get(ctx),
			Icon:                 a.icon.Get(ctx),
			Slug:                 a.slug,
			Url:                  a.url.Get(ctx),
			Style:                a.style.Get(ctx),
			Confirmation:         a.confirmation.Get(ctx),
			Visible:              a.visible.Get(ctx),
			RequiresConfirmation: a.doesRequiresConfirmation.Get(ctx),
			Button:               components.NewButton(a.name),
		},
		RegisterFunction: a.RegisterFunc,
	}
	ca.action.Attributes = attributes.ActionAttributes(
		ca.action.Slug, ca.action.RequiresConfirmation, ca.action.Confirmation, r,
	)
	return &ca.action
}

// Constructor
func newResolvableAction[Context any](name string) *ResolvableAction[Context] {
	return &ResolvableAction[Context]{
		name:    name,
		label:   util.Resolvable[Context, string]{StaticValue: name, IsStatic: true},
		slug:    name,
		visible: util.Resolvable[Context, bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods
func (a *ResolvableAction[Context]) Handler(
	f func(ctx *Context),
) *ResolvableAction[Context] {
	a.HandlerFunc = f
	return a
}

func (a *ResolvableAction[Context]) ISetSlug(value string) {
	a.slug = value
}

func (a *ResolvableAction[Context]) Label(value string) *ResolvableAction[Context] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ResolvableAction[Context]) LabelFn(value func(context *Context) string) *ResolvableAction[Context] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ResolvableAction[Context]) Icon(value *icon.Icon) *ResolvableAction[Context] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ResolvableAction[Context]) IconFn(value func(context *Context) *icon.Icon) *ResolvableAction[Context] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ResolvableAction[Context]) Slug(value string) *ResolvableAction[Context] {
	a.slug = value
	return a
}

func (a *ResolvableAction[Context]) Url(value string) *ResolvableAction[Context] {
	util.SetFieldValue(&a.url, value)
	return a
}

func (a *ResolvableAction[Context]) UrlFn(value func(context *Context) string) *ResolvableAction[Context] {
	util.SetFieldValue(&a.url, value)
	return a
}

func (a *ResolvableAction[Context]) Confirmation(value string) *ResolvableAction[Context] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ResolvableAction[Context]) ConfirmationFn(value func(context *Context) string) *ResolvableAction[Context] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ResolvableAction[Context]) Style(value components.ButtonStyle) *ResolvableAction[Context] {
	util.SetFieldValue(&a.style, value)
	return a
}

func (a *ResolvableAction[Context]) StyleFn(value func(context *Context) components.ButtonStyle) *ResolvableAction[Context] {
	util.SetFieldValue(&a.style, value)
	return a
}

func (a *ResolvableAction[Context]) Visible(value bool) *ResolvableAction[Context] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ResolvableAction[Context]) VisibleFn(value func(context *Context) bool) *ResolvableAction[Context] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ResolvableAction[Context]) RequiresConfirmation() *ResolvableAction[Context] {
	util.SetFieldValue(&a.doesRequiresConfirmation, true)
	return a
}

func (a *ResolvableAction[Context]) RequiresConfirmationFn(value func(context *Context) bool) *ResolvableAction[Context] {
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

func (a *ResolvableAction[Context]) GetIcon(ctx *Context) *icon.Icon {
	return a.icon.Get(ctx)
}

func (a *ResolvableAction[Context]) GetSlug() string {
	return a.slug
}

func (a *ResolvableAction[Context]) GetUrl(ctx *Context) string {
	return a.url.Get(ctx)
}

func (a *ResolvableAction[Context]) GetConfirmation(ctx *Context) string {
	return a.confirmation.Get(ctx)
}

func (a *ResolvableAction[Context]) GetColor(ctx *Context) components.ButtonStyle {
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

func NewAction(name string) *ResolvableAction[context.ActionContext] {
	action := newResolvableAction[context.ActionContext](name)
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
