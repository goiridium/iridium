package action

import (
	"github.com/google/uuid"
	"iridium/core/context"
	"iridium/core/util"
	"net/http"
)

type ResolvableAction[M any] struct {
	name  string
	label util.Resolvable[context.RecordActionContext[M], string]
	icon  util.Resolvable[context.RecordActionContext[M], string]
	slug  util.Resolvable[context.RecordActionContext[M], string]
	url   util.Resolvable[context.RecordActionContext[M], string]
	//method                   util.Resolvable[context.RecordActionContext[M], string]
	confirmation             util.Resolvable[context.RecordActionContext[M], string]
	color                    util.Resolvable[context.RecordActionContext[M], string]
	visible                  util.Resolvable[context.RecordActionContext[M], bool]
	doesRequiresConfirmation util.Resolvable[context.RecordActionContext[M], bool]
	handlerFunc              func(ctx *context.RecordActionContext[M])
}

func (a *ResolvableAction[M]) Resolve(ctx *context.RecordActionContext[M]) ConcreteAction[M] {
	return ConcreteAction[M]{
		Name:                 a.name,
		Label:                a.label.Get(ctx),
		Icon:                 a.icon.Get(ctx),
		Slug:                 a.slug.Get(ctx),
		Url:                  a.url.Get(ctx),
		Color:                a.color.Get(ctx),
		Confirmation:         a.confirmation.Get(ctx),
		Visible:              a.visible.Get(ctx),
		RequiresConfirmation: a.doesRequiresConfirmation.Get(ctx),
		HandlerFunc:          a.handlerFunc,
	}
}

// Constructor
func NewResolvableAction[M any](name string) *ResolvableAction[M] {
	return &ResolvableAction[M]{
		name:  name,
		label: util.Resolvable[context.RecordActionContext[M], string]{StaticValue: name, IsStatic: true},
		// Set some defaults
		//method:  util.Resolvable[M, string]{StaticValue: "POST", IsStatic: true},
		slug:    util.Resolvable[context.RecordActionContext[M], string]{StaticValue: uuid.New().String(), IsStatic: true},
		visible: util.Resolvable[context.RecordActionContext[M], bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods - just one line each using the generic helper
func (a *ResolvableAction[M]) SetHandler(
	f func(ctx *context.RecordActionContext[M]),
) *ResolvableAction[M] {
	a.handlerFunc = f
	return a
}

func (a *ResolvableAction[M]) SetLabel(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ResolvableAction[M]) SetIcon(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ResolvableAction[M]) SetSlug(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.slug, value)
	return a
}

func (a *ResolvableAction[M]) SetUrl(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.url, value)
	return a
}

//func (a *ResolvableAction[M]) SetMethod(value any) *ResolvableAction[M] {
//	util.SetFieldValue(&a.method, value)
//	return a
//}

func (a *ResolvableAction[M]) SetConfirmation(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.confirmation, value)
	return a
}

func (a *ResolvableAction[M]) SetColor(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.color, value)
	return a
}

func (a *ResolvableAction[M]) SetVisible(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.visible, value)
	return a
}

func (a *ResolvableAction[M]) SetRequiresConfirmation(value any) *ResolvableAction[M] {
	util.SetFieldValue(&a.doesRequiresConfirmation, value)
	return a
}

// Getter methods
func (a *ResolvableAction[M]) GetName() string {
	return a.name
}

func (a *ResolvableAction[M]) GetLabel(ctx *context.RecordActionContext[M]) string {
	return a.label.Get(ctx)
}

func (a *ResolvableAction[M]) GetIcon(ctx *context.RecordActionContext[M]) string {
	return a.icon.Get(ctx)
}

func (a *ResolvableAction[M]) GetSlug(ctx ...*context.RecordActionContext[M]) string {
	if len(ctx) == 0 {
		return a.slug.GetStatic()
	}
	return a.slug.Get(ctx[0])
}

func (a *ResolvableAction[M]) GetUrl(ctx *context.RecordActionContext[M]) string {
	return a.url.Get(ctx)
}

//func (a *ResolvableAction[M]) GetMethod(ctx *M) string {
//	return a.method.Get(ctx)
//}

func (a *ResolvableAction[M]) GetConfirmation(ctx *context.RecordActionContext[M]) string {
	return a.confirmation.Get(ctx)
}

func (a *ResolvableAction[M]) GetColor(ctx *context.RecordActionContext[M]) string {
	return a.color.Get(ctx)
}

func (a *ResolvableAction[M]) GetVisible(ctx *context.RecordActionContext[M]) bool {
	return a.visible.Get(ctx)
}

func (a *ResolvableAction[M]) GetRequiresConfirmation(ctx *context.RecordActionContext[M]) bool {
	return a.doesRequiresConfirmation.Get(ctx)
}

func (a *ResolvableAction[M]) HandleAuto(loadRecord func(*http.Request) *M) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := &context.RecordActionContext[M]{
			ActionContext: context.ActionContext{
				Request: r,
				Writer:  w,
			},
			Record: loadRecord(r),
		}
		if a.handlerFunc != nil {
			a.handlerFunc(ctx)
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}
}
