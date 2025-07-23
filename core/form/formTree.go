package form

import (
	"errors"
	"iridium/core/field"
	"strings"
)

type FormTree[Context any] struct {
	Root *FormNode[Context]
}

func NewFormTree[Context any](fields []field.ResolvableField[Context]) *FormTree[Context] {
	return &FormTree[Context]{
		Root: NewFormNode[Context](),
	}
}

func (ft *FormTree[Context]) Populate(fields []field.ResolvableField[Context]) {
	ft.populateNode(ft.Root, fields, "")
}

func (ft *FormTree[Context]) populateNode(node *FormNode[Context], fields []field.ResolvableField[Context], path string) {
	for _, f := range fields {
		fullPath := ""
		if path != "" {
			fullPath += path + "/"
		}
		childNode := &FormNode[Context]{
			Key:             f.GetKey(),
			FullPath:        fullPath + f.GetKey(),
			ParentNode:      node,
			SubFields:       make(map[string]*FormNode[Context]),
			ResolvableField: f,
		}
		node.SubFields[f.GetKey()] = childNode

		// Handle nested fields (like Grid with sub-fields)
		if layout, ok := f.(field.ResolvableFieldLayout[Context]); ok {
			ft.populateNode(childNode, layout.GetFields(), path+"/"+f.GetKey())
		}
	}
}

func (ft *FormTree[Context]) FlattenedPaths() map[string]field.ResolvableField[Context] {
	flat := make(map[string]field.ResolvableField[Context])
	var walk func(*FormNode[Context])
	walk = func(n *FormNode[Context]) {
		if n.FullPath != "root" && n.ResolvableField != nil {
			flat[n.FullPath] = n.ResolvableField
		}
		for _, child := range n.SubFields {
			walk(child)
		}
	}
	walk(ft.Root)
	return flat
}

// ResolveWithContext resolves the entire tree with proper context injection
func (ft *FormTree[Context]) ResolveWithContext(contextFactory func(*FormNode[Context]) *Context) []field.Field {
	return ft.resolveNode(ft.Root, contextFactory)
}

func (ft *FormTree[Context]) resolveNode(node *FormNode[Context], contextFactory func(*FormNode[Context]) *Context) []field.Field {
	var resolvedFields []field.Field

	for _, childNode := range node.SubFields {
		ctx := contextFactory(childNode)
		resolved := childNode.ResolvableField.Resolve(ctx)
		resolvedFields = append(resolvedFields, resolved)
	}

	return resolvedFields
}

func (ft *FormTree[Context]) Validate(contextFactory func(*FormNode[Context]) *Context) bool {
	for _, childNode := range ft.Root.SubFields {
		ctx := contextFactory(childNode)
		ok, _, _ := childNode.ResolvableField.Validate(ctx)
		if !ok {
			return false
		}
	}
	return true
}

type FormNode[Context any] struct {
	Key             string
	FullPath        string
	ParentNode      *FormNode[Context]
	SubFields       map[string]*FormNode[Context]
	ResolvableField field.ResolvableField[Context]
}

func NewFormNode[Context any]() *FormNode[Context] {
	return &FormNode[Context]{
		Key:             "root",
		ParentNode:      nil,
		SubFields:       make(map[string]*FormNode[Context]),
		ResolvableField: nil,
	}
}

// GetNode returns the actual node for more complex operations
func (fn *FormNode[Context]) GetNode(path string) (*FormNode[Context], error) {
	node, ok := fn.navigateTree(path)
	if !ok {
		return nil, errors.New("could not find field from specified path")
	}
	return node, nil
}

func (fn *FormNode[Context]) navigateTree(path string) (*FormNode[Context], bool) {
	if path == "" {
		return fn, true
	}

	cmds := strings.Split(path, "/")
	node := fn.ParentNode

	for _, cmd := range cmds {
		switch cmd {
		case "..":
			if node.ParentNode == nil {
				continue
			}
			node = node.ParentNode
		case ".", "":
			continue
		default:
			child, exists := node.SubFields[cmd]
			if !exists {
				return nil, false
			}
			node = child
		}
	}

	return node, true
}
