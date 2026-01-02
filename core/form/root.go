package form

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
)

type FormRoot[T core.Model] struct {
	Root *FormNode[T]
}

func NewFormTree[T core.Model](fields []field.IFormFieldResolvable[T], ctx *ctxPage.FormSubmitContext[T]) *FormRoot[T] {
	fr := &FormRoot[T]{
		Root: NewRootNode[T](),
	}
	fr.Populate(fields, ctx)
	return fr
}

func (ft *FormRoot[T]) Populate(fields []field.IFormFieldResolvable[T], ctx *ctxPage.FormSubmitContext[T]) {
	ft.populateNode(ft.Root, fields, ctx)
}

func (ft *FormRoot[T]) populateNode(node *FormNode[T], fields []field.IFormFieldResolvable[T], ctx *ctxPage.FormSubmitContext[T]) {
	for _, f := range fields {
		childNode := &FormNode[T]{
			Id:              f.GetId(),
			Name:            f.GetName(),
			FullPath:        f.GetFormPathNameStr(),
			ParentNode:      node,
			SubFields:       *collections.NewOrderedMap[string, *FormNode[T]](),
			ResolvableField: f,
		}
		node.SubFields.Set(f.GetName(), childNode)

		// Handle nested fields (like Grid with sub-fields)
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			ft.populateNode(childNode, layout.GetFields(ctx), ctx)
		}
	}
}

func (ft *FormRoot[T]) FlattenNodes() map[string]*FormNode[T] {
	flat := make(map[string]*FormNode[T])
	var walk func(*FormNode[T])
	walk = func(n *FormNode[T]) {
		if n.FullPath != "root" && n.ResolvableField != nil {
			flat[n.FullPath] = n
		}
		for _, child := range n.SubFields.Values() {
			walk(child)
		}
	}
	walk(ft.Root)
	return flat
}
