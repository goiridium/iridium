package action

import (
	"github.com/google/uuid"
	"iridium/core/util"
)

type ResolvableAction[Context any] struct {
	name  string
	label util.Resolvable[Context, string]
	icon  util.Resolvable[Context, string]
	slug  util.Resolvable[Context, string]
	url   util.Resolvable[Context, string]
	//method                   util.Resolvable[Context, string]
	confirmation             util.Resolvable[Context, string]
	color                    util.Resolvable[Context, string]
	visible                  util.Resolvable[Context, bool]
	doesRequiresConfirmation util.Resolvable[Context, bool]
	handlerFunc              func(ctx *Context)
}

func (a *ResolvableAction[Context]) Resolve(ctx *Context) ConcreteAction[Context] {
	return ConcreteAction[Context]{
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
func NewResolvableAction[Context any](name string) *ResolvableAction[Context] {
	return &ResolvableAction[Context]{
		name:  name,
		label: util.Resolvable[Context, string]{StaticValue: name, IsStatic: true},
		// Set some defaults
		//method:  util.Resolvable[M, string]{StaticValue: "POST", IsStatic: true},
		slug:    util.Resolvable[Context, string]{StaticValue: uuid.New().String(), IsStatic: true},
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

func (a *ResolvableAction[Context]) SetLabel(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.label, value)
	return a
}

func (a *ResolvableAction[Context]) SetIcon(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.icon, value)
	return a
}

func (a *ResolvableAction[Context]) SetSlug(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.slug, value)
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

func (a *ResolvableAction[Context]) SetColor(value any) *ResolvableAction[Context] {
	util.SetFieldValue(&a.color, value)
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

func (a *ResolvableAction[Context]) GetSlug(ctx ...*Context) string {
	if len(ctx) == 0 {
		return a.slug.GetStatic()
	}
	return a.slug.Get(ctx[0])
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

func (a *ResolvableAction[Context]) GetColor(ctx *Context) string {
	return a.color.Get(ctx)
}

func (a *ResolvableAction[Context]) GetVisible(ctx *Context) bool {
	return a.visible.Get(ctx)
}

func (a *ResolvableAction[Context]) GetRequiresConfirmation(ctx *Context) bool {
	return a.doesRequiresConfirmation.Get(ctx)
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
