package form

import (
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
)

type FormRoot[T core.Model] struct {
	Root *FormNode[T]
}

func NewFormTree[T core.Model](fields []field.IFormFieldResolvable[T], ctx *ctxForm.FormSubmit[T]) *FormRoot[T] {
	fr := &FormRoot[T]{
		Root: NewRootNode[T](),
	}
	fr.Populate(fields, ctx)
	return fr
}

func (ft *FormRoot[T]) Populate(fields []field.IFormFieldResolvable[T], ctx *ctxForm.FormSubmit[T]) {
	ft.populateNode(ft.Root, fields, ctx)
}

func (ft *FormRoot[T]) populateNode(node *FormNode[T], fields []field.IFormFieldResolvable[T], ctx *ctxForm.FormSubmit[T]) {
	for _, f := range fields {
		// FullPath is keyed by the field's form identifier — the gorilla-
		// shaped data path for leaf fields and data-shaping layouts, and
		// the tree path for presentational layouts (which are data-
		// transparent and would otherwise collide with their data-shaping
		// ancestor when nested inside a repeater card).
		fullPath := field.FormIdentifierFor(f)
		childNode := &FormNode[T]{
			ID:              f.GetID(),
			Name:            f.GetName(),
			FullPath:        fullPath,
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
	var duplicates []string
	var walk func(*FormNode[T])
	walk = func(n *FormNode[T]) {
		if n.FullPath != "root" && n.ResolvableField != nil {
			if existing, exists := flat[n.FullPath]; exists {
				duplicates = append(duplicates, fmt.Sprintf(
					"%q and %q share data path %q",
					existing.ResolvableField.GetTreePathStr(),
					n.ResolvableField.GetTreePathStr(),
					n.FullPath,
				))
			} else {
				flat[n.FullPath] = n
			}
		}
		for _, child := range n.SubFields.Values() {
			walk(child)
		}
	}
	walk(ft.Root)
	if len(duplicates) > 0 {
		panic("form contains duplicate data paths:\n- " + strings.Join(duplicates, "\n- "))
	}
	return flat
}
