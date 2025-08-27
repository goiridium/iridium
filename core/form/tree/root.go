package tree

import (
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/field"
)

/*
	Lifecycle:







*/

type FormRoot[Context any] struct {
	Root *FormNode[Context]
}

func NewFormTree[Context any](fields []field.ResolvableFormField[Context]) *FormRoot[Context] {
	return &FormRoot[Context]{
		Root: NewFormNode[Context](),
	}
}

func (ft *FormRoot[Context]) Populate(fields []field.ResolvableFormField[Context]) {
	ft.populateNode(ft.Root, fields, "")
}

func (ft *FormRoot[Context]) populateNode(node *FormNode[Context], fields []field.ResolvableFormField[Context], path string) {
	for _, f := range fields {
		fullPath := ""
		if path != "" {
			fullPath += path + "."
		}
		childNode := &FormNode[Context]{
			Key:             f.GetKey(),
			FullPath:        fullPath + f.GetKey(),
			ParentNode:      node,
			SubFields:       *collections.NewOrderedMap[string, *FormNode[Context]](),
			ResolvableField: f,
		}
		node.SubFields.Set(f.GetKey(), childNode)

		// Handle nested fields (like Grid with sub-fields)
		if layout, ok := f.(field.ResolvableFieldLayout[Context]); ok {
			ft.populateNode(childNode, layout.GetFields(), path+f.GetKey())
		}
	}
}

func (ft *FormRoot[Context]) FlattenedPaths() map[string]field.ResolvableFormField[Context] {
	flat := make(map[string]field.ResolvableFormField[Context])
	var walk func(*FormNode[Context])
	walk = func(n *FormNode[Context]) {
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

func (ft *FormRoot[Context]) FlattenNodes() map[string]*FormNode[Context] {
	flat := make(map[string]*FormNode[Context])
	var walk func(*FormNode[Context])
	walk = func(n *FormNode[Context]) {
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

// ResolveWithContext resolves the entire tree with proper context injection
func (ft *FormRoot[Context]) ResolveWithContext(contextFactory func(*FormNode[Context]) *Context) []field.Field {
	return ft.resolveNode(ft.Root, contextFactory, true)
}

func (ft *FormRoot[Context]) ResolveWithContextNoValidation(contextFactory func(*FormNode[Context]) *Context) []field.Field {
	return ft.resolveNode(ft.Root, contextFactory, false)
}

func (ft *FormRoot[Context]) resolveNode(node *FormNode[Context], contextFactory func(*FormNode[Context]) *Context, withValidation bool) []field.Field {
	var resolvedFields []field.Field

	// There is a bug here with layouts. I feel it.
	for _, childNode := range node.SubFields.Values() {
		ctx := contextFactory(childNode)
		if childNode.SubFields.Len() > 0 {
			resolvedFields = append(resolvedFields, ft.resolveNode(childNode, contextFactory, withValidation)...)
			return resolvedFields
		}
		resolved := childNode.ResolvableField.Resolve(ctx, withValidation)
		resolvedFields = append(resolvedFields, resolved)
	}

	return resolvedFields
}

// func (ft *FormRoot[Context]) developForm(node *FormNode[Context], contextFactory func(*FormNode[Context]) *Context, withValidation bool) []field.Field {
//	var resolvedFields []field.Field
//
//	// There is a bug here with layouts. I feel it.
//	for _, childNode := range node.SubFields.Values() {
//		if childNode.SubFields.Len() > 0 {
//			ft.resolveNode(childNode, contextFactory, withValidation)
//		}
//		ctx := contextFactory(childNode)
//		childNode.ResolvableField.GetAfterStateHydrated()(ctx)
//	}
//
//	return resolvedFields
// }

func (ft *FormRoot[Context]) Validate(contextFactory func(*FormNode[Context]) *Context) bool {
	for _, childNode := range ft.Root.SubFields.Values() {
		ctx := contextFactory(childNode)
		ok, _, _ := childNode.ResolvableField.Validate(ctx)
		if !ok {
			return false
		}
	}
	return true
}
