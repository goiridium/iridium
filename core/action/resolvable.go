package action

import (
	"github.com/google/uuid"
	"iridium/core/context"
	"iridium/core/util"
	"net/http"
)

type ResolvableAction[T any] struct {
	name  util.Resolvable[T, string]
	label util.Resolvable[T, string]
	icon  util.Resolvable[T, string]
	slug  util.Resolvable[T, string]
	url   util.Resolvable[T, string]
	//method                   util.Resolvable[T, string]
	confirmation             util.Resolvable[T, string]
	color                    util.Resolvable[T, string]
	visible                  util.Resolvable[T, bool]
	doesRequiresConfirmation util.Resolvable[T, bool]
	handlerFunc              func(ctx *context.RecordActionContext[T])
}

func (a *ResolvableAction[T]) Resolve(ctx *T) *ConcreteAction {
	return &ConcreteAction{
		Label:                a.label.Get(ctx),
		Icon:                 a.icon.Get(ctx),
		Slug:                 a.slug.Get(ctx),
		Url:                  a.url.Get(ctx),
		Color:                a.color.Get(ctx),
		Confirmation:         a.confirmation.Get(ctx),
		Visible:              a.visible.Get(ctx),
		RequiresConfirmation: a.doesRequiresConfirmation.Get(ctx),
	}
}

// Constructor
func NewResolvableAction[T any](name string) *ResolvableAction[T] {
	return &ResolvableAction[T]{
		name: util.Resolvable[T, string]{StaticValue: name, IsStatic: true},
		// Set some defaults
		//method:  util.Resolvable[T, string]{StaticValue: "POST", IsStatic: true},
		slug:    util.Resolvable[T, string]{StaticValue: uuid.New().String(), IsStatic: true},
		visible: util.Resolvable[T, bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods - just one line each using the generic helper
func (a *ResolvableAction[T]) SetHandler(
	f func(ctx *context.RecordActionContext[T]),
) *ResolvableAction[T] {
	a.handlerFunc = f
	return a
}

func (a *ResolvableAction[T]) SetLabel(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ResolvableAction[T]) SetIcon(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ResolvableAction[T]) SetSlug(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.slug, value)
	return a
}

func (a *ResolvableAction[T]) SetUrl(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.url, value)
	return a
}

//func (a *ResolvableAction[T]) SetMethod(value any) *ResolvableAction[T] {
//	util.SetFieldValue(&a.method, value)
//	return a
//}

func (a *ResolvableAction[T]) SetConfirmation(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ResolvableAction[T]) SetColor(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.color, value)
	return a
}

func (a *ResolvableAction[T]) SetVisible(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ResolvableAction[T]) SetRequiresConfirmation(value any) *ResolvableAction[T] {
	util.SetFieldValue(&a.doesRequiresConfirmation, value)
	return a
}

// Getter methods
func (a *ResolvableAction[T]) GetLabel(ctx *T) string {
	return a.label.Get(ctx)
}

func (a *ResolvableAction[T]) GetIcon(ctx *T) string {
	return a.icon.Get(ctx)
}

func (a *ResolvableAction[T]) GetSlug(ctx ...*T) string {
	if len(ctx) == 0 {
		return a.slug.GetStatic()
	}
	return a.slug.Get(ctx[0])
}

func (a *ResolvableAction[T]) GetUrl(ctx *T) string {
	return a.url.Get(ctx)
}

//func (a *ResolvableAction[T]) GetMethod(ctx *T) string {
//	return a.method.Get(ctx)
//}

func (a *ResolvableAction[T]) GetConfirmation(ctx *T) string {
	return a.confirmation.Get(ctx)
}

func (a *ResolvableAction[T]) GetColor(ctx *T) string {
	return a.color.Get(ctx)
}

func (a *ResolvableAction[T]) GetVisible(ctx *T) bool {
	return a.visible.Get(ctx)
}

func (a *ResolvableAction[T]) GetRequiresConfirmation(ctx *T) bool {
	return a.doesRequiresConfirmation.Get(ctx)
}

func (a *ResolvableAction[T]) HandleAuto(loadRecord func(*http.Request) *T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := &context.RecordActionContext[T]{
			ActionContext: context.ActionContext{
				Request: r,
				Writer:  w,
			},
			Record: loadRecord(r),
		}
		if a.handlerFunc != nil {
			a.handlerFunc(ctx)
		}
	}
}
