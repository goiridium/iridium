package core

import (
	"github.com/a-h/templ"
	"iridium/core/context"
	"net/http"
)

type Form[T any] interface {
	GetSchema() *FormTree[context.FieldContext[T]]
	GetFlatSchema() map[string]ResolvableField[context.FieldContext[T]]
	Fill(data map[string]string) *BaseForm[T]
	Resolve(model T, req *http.Request) []Field
	RenderComponents(model T, req *http.Request) []templ.Component
	GetHeaderActions() []*CoreAction[T]
}

type BaseForm[T any] struct {
	Schema        *FormTree[context.FieldContext[T]]
	HeaderActions []*CoreAction[T]
	State         map[string]string
}

func NewForm[T any](fields ...ResolvableField[context.FieldContext[T]]) *BaseForm[T] {
	formTree := NewFormTree(fields)
	formTree.Populate(fields)
	return &BaseForm[T]{
		Schema: formTree,
		State:  make(map[string]string),
	}
}

func (f *BaseForm[T]) Fill(data map[string]string) *BaseForm[T] {
	// TODO - check if field is defined in our form before filling in info
	f.State = make(map[string]string)
	for key, value := range data {
		f.State[key] = value
	}
	return f
}

func (f *BaseForm[T]) GetSchema() *FormTree[context.FieldContext[T]] {
	return f.Schema
}

func (f *BaseForm[T]) GetFlatSchema() map[string]ResolvableField[context.FieldContext[T]] {
	return f.Schema.FlattenedPaths()
}

func (f *BaseForm[T]) Resolve(model T, req *http.Request) []Field {
	return f.Schema.ResolveWithContext(func(node *FormNode[context.FieldContext[T]]) *context.FieldContext[T] {
		return &context.FieldContext[T]{
			Set: func(path string, value string) {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return
				}
				f.State[targetNode.FullPath] = value
			},
			Get: func(path string) any {
				targetNode, err := node.GetNode(path)
				if err != nil {
					return nil
				}

				if val, exists := f.State[targetNode.FullPath]; exists {
					return val
				}

				return targetNode.ResolvableField.IGetDefaultValue()
			},
			Request: req,
			Model:   model,
		}
	})
}

func (f *BaseForm[T]) RenderComponents(model T, req *http.Request) []templ.Component {
	resolvedFields := f.Resolve(model, req)
	var components []templ.Component

	for _, field := range resolvedFields {
		components = append(components, field.Component())
	}

	return components
}

func (f *BaseForm[T]) GetHeaderActions() []*CoreAction[T] {
	return f.HeaderActions
}

func (f *BaseForm[T]) SetHeaderActions(actions ...*CoreAction[T]) *BaseForm[T] {
	f.HeaderActions = actions
	return f
}
