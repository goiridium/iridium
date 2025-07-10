package core

import (
	"github.com/google/uuid"
	"iridium/core/util"
	"net/http"
)

type ActionContext struct {
	Request *http.Request
	Writer  http.ResponseWriter
	// Session *SessionData
}

func (a *ActionContext) GetRequest() *http.Request {
	return a.Request
}

func (a *ActionContext) GetWriter() http.ResponseWriter {
	return a.Writer
}

func (a *ActionContext) HXRedirect(url string) {
	a.Writer.Header().Set("HX-Redirect", url)
}

type RecordActionContext[T any] struct {
	ActionContext
	Record *T
}

func (a *RecordActionContext[T]) GetRecord() *T {
	return a.Record
}

// Core action struct with Field types
type CoreAction[T any] struct {
	label util.Resolvable[T, string]
	icon  util.Resolvable[T, string]
	slug  util.Resolvable[T, string]
	url   util.Resolvable[T, string]
	//method                   util.Resolvable[T, string]
	confirmation             util.Resolvable[T, string]
	color                    util.Resolvable[T, string]
	visible                  util.Resolvable[T, bool]
	doesRequiresConfirmation util.Resolvable[T, bool]
	handlerFunc              func(ctx *RecordActionContext[T])
}

// Generic helper function to set field values
func setFieldValue[T any, V any](field *util.Resolvable[T, V], value any) {
	switch v := value.(type) {
	case V:
		*field = util.Resolvable[T, V]{StaticValue: v, IsStatic: true}
	case func(*T) V:
		*field = util.Resolvable[T, V]{Resolver: v, IsStatic: false}
	}
}

// Constructor
func NewCoreAction[T any]() *CoreAction[T] {
	return &CoreAction[T]{
		// Set some defaults
		//method:  util.Resolvable[T, string]{StaticValue: "POST", IsStatic: true},
		slug:    util.Resolvable[T, string]{StaticValue: uuid.New().String(), IsStatic: true},
		visible: util.Resolvable[T, bool]{StaticValue: true, IsStatic: true},
	}
}

// Setter methods - just one line each using the generic helper
func (a *CoreAction[T]) SetHandler(
	f func(ctx *RecordActionContext[T]),
) *CoreAction[T] {
	a.handlerFunc = f
	return a
}

func (a *CoreAction[T]) SetLabel(value any) *CoreAction[T] {
	setFieldValue(&a.label, value)
	return a
}

func (a *CoreAction[T]) SetIcon(value any) *CoreAction[T] {
	setFieldValue(&a.icon, value)
	return a
}

func (a *CoreAction[T]) SetSlug(value any) *CoreAction[T] {
	setFieldValue(&a.slug, value)
	return a
}

func (a *CoreAction[T]) SetUrl(value any) *CoreAction[T] {
	setFieldValue(&a.url, value)
	return a
}

//func (a *CoreAction[T]) SetMethod(value any) *CoreAction[T] {
//	setFieldValue(&a.method, value)
//	return a
//}

func (a *CoreAction[T]) SetConfirmation(value any) *CoreAction[T] {
	setFieldValue(&a.confirmation, value)
	return a
}

func (a *CoreAction[T]) SetColor(value any) *CoreAction[T] {
	setFieldValue(&a.color, value)
	return a
}

func (a *CoreAction[T]) SetVisible(value any) *CoreAction[T] {
	setFieldValue(&a.visible, value)
	return a
}

func (a *CoreAction[T]) SetRequiresConfirmation(value any) *CoreAction[T] {
	setFieldValue(&a.doesRequiresConfirmation, value)
	return a
}

// Getter methods
func (a *CoreAction[T]) GetLabel(ctx *T) string {
	return a.label.Get(ctx)
}

func (a *CoreAction[T]) GetIcon(ctx *T) string {
	return a.icon.Get(ctx)
}

func (a *CoreAction[T]) GetSlug(ctx ...*T) string {
	if len(ctx) == 0 {
		return a.slug.GetStatic()
	}
	return a.slug.Get(ctx[0])
}

func (a *CoreAction[T]) GetUrl(ctx *T) string {
	return a.url.Get(ctx)
}

//func (a *CoreAction[T]) GetMethod(ctx *T) string {
//	return a.method.Get(ctx)
//}

func (a *CoreAction[T]) GetConfirmation(ctx *T) string {
	return a.confirmation.Get(ctx)
}

func (a *CoreAction[T]) GetColor(ctx *T) string {
	return a.color.Get(ctx)
}

func (a *CoreAction[T]) GetVisible(ctx *T) bool {
	return a.visible.Get(ctx)
}

func (a *CoreAction[T]) GetRequiresConfirmation(ctx *T) bool {
	return a.doesRequiresConfirmation.Get(ctx)
}

func (a *CoreAction[T]) HandleAuto(loadRecord func(*http.Request) *T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := &RecordActionContext[T]{
			ActionContext: ActionContext{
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
