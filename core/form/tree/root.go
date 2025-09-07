package tree

import (
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

type FormRoot[T any] struct {
	Root *FormNode[T]
}

func NewFormTree[T any](fields []field.IFormFieldResolvable[T]) *FormRoot[T] {
	fr := &FormRoot[T]{
		Root: NewRootNode[T](),
	}
	fr.Populate(fields)
	return fr
}

func (ft *FormRoot[T]) Populate(fields []field.IFormFieldResolvable[T]) {
	ft.populateNode(ft.Root, fields, "")
}

func (ft *FormRoot[T]) populateNode(node *FormNode[T], fields []field.IFormFieldResolvable[T], path string) {
	for _, f := range fields {
		fullPath := ""
		if path != "" {
			fullPath += path + "+"
		}
		childNode := &FormNode[T]{
			Key:             f.GetKey(),
			FullPath:        fullPath + f.GetKey(),
			ParentNode:      node,
			SubFields:       *collections.NewOrderedMap[string, *FormNode[T]](),
			ResolvableField: f,
		}
		node.SubFields.Set(f.GetKey(), childNode)

		// Handle nested fields (like Grid with sub-fields)
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			ft.populateNode(childNode, layout.GetFields(), fullPath+f.GetKey())
		}
	}
}

func (ft *FormRoot[T]) FlattenedPaths() map[string]field.IFormFieldResolvable[T] {
	flat := make(map[string]field.IFormFieldResolvable[T])
	var walk func(*FormNode[T])
	walk = func(n *FormNode[T]) {
		if n.FullPath != "root" && n.ResolvableField != nil {
			flat[n.FullPath] = n.ResolvableField
		}
		for _, child := range n.SubFields.Values() {
			walk(child)
		}
	}
	walk(ft.Root)
	return flat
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

// Will resolve all the fields apart of the tree into a list of renderable fields.

func (ft *FormRoot[T]) ResolveTree(ctx *TreeRootContext[T]) []field.IField {
	return bootstrap.ResolveNamedResolverWithContext[*FormRoot[T], []field.IField, *TreeRootContext[T]](
		ctx, resolvers.FormTreeRootResolver, ft,
	)
}

func (ft *FormRoot[T]) Validate(contextFactory func(*FormNode[T]) *context.FieldContext[T]) bool {
	// for _, childNode := range ft.Root.SubFields.Values() {
	// 	ctx := contextFactory(childNode)
	// 	ok, _, _ := childNode.ResolvableField.Validate(ctx)
	// 	if !ok {
	// 		return false
	// 	}
	// }
	return true
}
