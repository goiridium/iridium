package tree

import (
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
)

type FormRoot[Context context.CustomContext] struct {
	Root *FormNode[Context]
}

func NewFormTree[Context context.CustomContext](fields []field.IFormFieldResolvable[Context]) *FormRoot[Context] {
	fr := &FormRoot[Context]{
		Root: NewRootNode[Context](),
	}
	fr.Populate(fields)
	return fr
}

func (ft *FormRoot[Context]) Populate(fields []field.IFormFieldResolvable[Context]) {
	ft.populateNode(ft.Root, fields, "")
}

func (ft *FormRoot[Context]) populateNode(node *FormNode[Context], fields []field.IFormFieldResolvable[Context], path string) {
	for _, f := range fields {
		fullPath := ""
		if path != "" {
			fullPath += path + "+"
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
		if layout, ok := f.(field.IFormFieldLayoutResolvable[Context]); ok {
			ft.populateNode(childNode, layout.GetFields(), fullPath+f.GetKey())
		}
	}
}

func (ft *FormRoot[Context]) FlattenedPaths() map[string]field.IFormFieldResolvable[Context] {
	flat := make(map[string]field.IFormFieldResolvable[Context])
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

// Will resolve all the fields apart of the tree into a list of renderable fields.

func (ft *FormRoot[Context]) ResolveTree(contextFactory func(*FormNode[Context]) Context) []field.IField {
	var resolvedFields []field.IField

	for _, childNode := range ft.Root.SubFields.Values() {
		ctx := contextFactory(childNode)
		resolved := childNode.Resolve(ctx)
		resolvedFields = append(resolvedFields, resolved)
	}

	return resolvedFields
}

func (ft *FormRoot[Context]) Validate(contextFactory func(*FormNode[Context]) Context) bool {
	// for _, childNode := range ft.Root.SubFields.Values() {
	// 	ctx := contextFactory(childNode)
	// 	ok, _, _ := childNode.ResolvableField.Validate(ctx)
	// 	if !ok {
	// 		return false
	// 	}
	// }
	return true
}
