package core

import (
	"errors"
	"strings"
)

type FormTree[Context any] struct {
	Root *FormNode[Context]
}

func NewFormTree[Context any](fields []ResolvableField[Context]) *FormTree[Context] {
	return &FormTree[Context]{
		Root: NewFormNode[Context](),
	}
}

func (ft *FormTree[Context]) Populate(fields []ResolvableField[Context]) {
	ft.populateNode(ft.Root, fields, "")
}

func (ft *FormTree[Context]) populateNode(node *FormNode[Context], fields []ResolvableField[Context], path string) {
	for _, field := range fields {
		childNode := &FormNode[Context]{
			Key:             field.GetKey(),
			FullPath:        path + "/" + field.GetKey(),
			ParentNode:      node,
			SubFields:       make(map[string]*FormNode[Context]),
			ResolvableField: field,
		}
		node.SubFields[field.GetKey()] = childNode

		// Handle nested fields (like Grid with sub-fields)
		if layout, ok := field.(ResolvableFieldLayout[Context]); ok {
			ft.populateNode(childNode, layout.GetFields(), path+"/"+field.GetKey())
		}
	}
}

func (ft *FormTree[Context]) FlattenedPaths() map[string]ResolvableField[Context] {
	flat := make(map[string]ResolvableField[Context])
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
func (ft *FormTree[Context]) ResolveWithContext(contextFactory func(*FormNode[Context]) *Context) []Field {
	return ft.resolveNode(ft.Root, contextFactory)
}

func (ft *FormTree[Context]) resolveNode(node *FormNode[Context], contextFactory func(*FormNode[Context]) *Context) []Field {
	var resolvedFields []Field

	for _, childNode := range node.SubFields {
		ctx := contextFactory(childNode)
		resolved := childNode.ResolvableField.Resolve(ctx)
		resolvedFields = append(resolvedFields, resolved)
	}

	return resolvedFields
}

type FormNode[Context any] struct {
	Key             string
	FullPath        string
	ParentNode      *FormNode[Context]
	SubFields       map[string]*FormNode[Context]
	ResolvableField ResolvableField[Context]
}

func NewFormNode[Context any]() *FormNode[Context] {
	return &FormNode[Context]{
		Key:             "root",
		ParentNode:      nil,
		SubFields:       make(map[string]*FormNode[Context]),
		ResolvableField: nil,
	}
}

func (fn *FormNode[Context]) Set(path string, value string) error {
	node, ok := fn.navigateTree(path)
	if !ok {
		return errors.New("could not find field from specified path")
	}
	node.ResolvableField.ISetDefaultValue(value)
	return nil
}

func (fn *FormNode[Context]) Get(path string) (string, error) {
	node, ok := fn.navigateTree(path)
	if !ok {
		return "", errors.New("could not find field from specified path")
	}
	// Return the actual value, not just the key
	if node.ResolvableField != nil {
		return node.ResolvableField.GetKey(), nil
	}
	return "", nil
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
	node := fn

	for _, cmd := range cmds {
		switch cmd {
		case "..":
			if node.ParentNode == nil {
				return nil, false
			}
			node = node.ParentNode
		case ".", "":
			// Stay at current node
			continue
		default:
			// Navigate to child
			child, exists := node.SubFields[cmd]
			if !exists {
				return nil, false
			}
			node = child
		}
	}

	return node, true
}
