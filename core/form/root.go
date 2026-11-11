package form

import (
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
)

type FormRoot struct {
	Root *FormNode
}

// NewFormTree builds the field tree of fields for the request ctx.
func NewFormTree[T core.Model](fields []field.IFormFieldResolvable[T], ctx *ctxForm.FormSubmit[T]) *FormRoot {
	return newFormTree(field.EraseFormFields(fields), ctx)
}

// newFormTree builds the field tree of fields; formCtx is the request's typed
// *ctxForm.FormSubmit[M].
func newFormTree(fields []*field.AnyFormField, formCtx any) *FormRoot {
	fr := &FormRoot{
		Root: NewRootNode(),
	}
	fr.Populate(fields, formCtx)
	return fr
}

func (ft *FormRoot) Populate(fields []*field.AnyFormField, formCtx any) {
	ft.populateNode(ft.Root, fields, formCtx)
}

func (ft *FormRoot) populateNode(node *FormNode, fields []*field.AnyFormField, formCtx any) {
	for _, f := range fields {
		// FullPath is keyed by the field's form identifier — the gorilla-
		// shaped data path for leaf fields and data-shaping layouts, and
		// the tree path for presentational layouts (which are data-
		// transparent and would otherwise collide with their data-shaping
		// ancestor when nested inside a repeater card).
		fullPath := f.Node().FormIdentifier()
		childNode := &FormNode{
			ID:              f.Node().IDStr,
			Name:            f.Node().Name,
			FullPath:        fullPath,
			ParentNode:      node,
			SubFields:       *collections.NewOrderedMap[string, *FormNode](),
			ResolvableField: f,
		}
		// Siblings are keyed by name, so a second field with the same name
		// would replace the first before FlattenNodes could report it.
		if existing, exists := node.SubFields.Get(f.Node().Name); exists {
			panic(fmt.Sprintf("form contains duplicate data paths:\n- %q and %q share data path %q",
				existing.ResolvableField.Node().TreePath(), f.Node().TreePath(), fullPath))
		}
		node.SubFields.Set(f.Node().Name, childNode)

		// Handle nested fields (like Grid with sub-fields)
		if children, isLayout := f.LayoutFields(formCtx); isLayout {
			ft.populateNode(childNode, children, formCtx)
		}
	}
}

func (ft *FormRoot) FlattenNodes() map[string]*FormNode {
	flat := make(map[string]*FormNode)
	var duplicates []string
	var walk func(*FormNode)
	walk = func(n *FormNode) {
		if n.FullPath != "root" && n.ResolvableField != nil {
			if existing, exists := flat[n.FullPath]; exists {
				duplicates = append(duplicates, fmt.Sprintf(
					"%q and %q share data path %q",
					existing.ResolvableField.Node().TreePath(),
					n.ResolvableField.Node().TreePath(),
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
