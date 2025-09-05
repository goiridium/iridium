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
	Resolve(w http.ResponseWriter, r *http.Request) IActionConcrete
	HandleRegisterFunc(w http.ResponseWriter, r *http.Request)
}

type ActionResolvable[Context any] struct {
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

func (a *ActionResolvable[Context]) HandleRegisterFunc(w http.ResponseWriter, r *http.Request) {
	a.RegisterFunc(w, r)
}

func (a *ActionResolvable[Context]) Resolve(w http.ResponseWriter, r *http.Request) IActionConcrete {
	ctx := a.getContextFunc(w, r)
	ca := &ActionCallable{
		action: ActionConcrete{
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
func NewActionResolvable[Context any](name string) *ActionResolvable[Context] {
	return &ActionResolvable[Context]{
		name:    name,
		label:   util.Resolvable[Context, string]{StaticValue: name, IsStatic: true},
		slug:    name,
		visible: util.Resolvable[Context, bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods
func (a *ActionResolvable[Context]) Handler(
	f func(ctx *Context),
) *ActionResolvable[Context] {
	a.HandlerFunc = f
	return a
}

func (a *ActionResolvable[Context]) ISetSlug(value string) {
	a.slug = value
}

func (a *ActionResolvable[Context]) Label(value string) *ActionResolvable[Context] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ActionResolvable[Context]) LabelFn(value func(context *Context) string) *ActionResolvable[Context] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ActionResolvable[Context]) Icon(value *icon.Icon) *ActionResolvable[Context] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ActionResolvable[Context]) IconFn(value func(context *Context) *icon.Icon) *ActionResolvable[Context] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ActionResolvable[Context]) Slug(value string) *ActionResolvable[Context] {
	a.slug = value
	return a
}

func (a *ActionResolvable[Context]) Url(value string) *ActionResolvable[Context] {
	util.SetFieldValue(&a.url, value)
	return a
}

func (a *ActionResolvable[Context]) UrlFn(value func(context *Context) string) *ActionResolvable[Context] {
	util.SetFieldValue(&a.url, value)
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

func (a *ActionResolvable[Context]) Style(value components.ButtonStyle) *ActionResolvable[Context] {
	util.SetFieldValue(&a.style, value)
	return a
}

func (a *ActionResolvable[Context]) StyleFn(value func(context *Context) components.ButtonStyle) *ActionResolvable[Context] {
	util.SetFieldValue(&a.style, value)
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

// Getter methods
func (a *ActionResolvable[Context]) GetName() string {
	return a.name
}

func (a *ActionResolvable[Context]) GetLabel(ctx *Context) string {
	return a.label.Get(ctx)
}

func (a *ActionResolvable[Context]) GetIcon(ctx *Context) *icon.Icon {
	return a.icon.Get(ctx)
}

func (a *ActionResolvable[Context]) GetSlug() string {
	return a.slug
}

func (a *ActionResolvable[Context]) GetUrl(ctx *Context) string {
	return a.url.Get(ctx)
}

func (a *ActionResolvable[Context]) GetConfirmation(ctx *Context) string {
	return a.confirmation.Get(ctx)
}

func (a *ActionResolvable[Context]) GetColor(ctx *Context) components.ButtonStyle {
	return a.style.Get(ctx)
}

func (a *ActionResolvable[Context]) GetVisible(ctx *Context) bool {
	return a.visible.Get(ctx)
}

func (a *ActionResolvable[Context]) GetRequiresConfirmation(ctx *Context) bool {
	return a.doesRequiresConfirmation.Get(ctx)
}

func (a *ActionResolvable[Context]) SetGetContextFunc(f func(w http.ResponseWriter, r *http.Request) *Context) *ActionResolvable[Context] {
	a.getContextFunc = f
	return a
}

// Action Types
func NewRecordAction[T any](name string) *ActionResolvable[context.RecordActionContext[T]] {
	action := NewActionResolvable[context.RecordActionContext[T]](name)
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

func NewAction(name string) *ActionResolvable[context.ActionContext] {
	action := NewActionResolvable[context.ActionContext](name)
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
