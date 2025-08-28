package tree

import (
	"errors"
	"strings"

	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
)

type FormNode[Context any] struct {
	Key             string
	Order           int
	FullPath        string
	ParentNode      *FormNode[Context]
	SubFields       collections.OrderedMap[string, *FormNode[Context]]
	ResolvableField field.ResolvableFormField[Context]
	NeedsValidation bool
}

func NewRootNode[Context any]() *FormNode[Context] {
	return &FormNode[Context]{
		Key:             "root",
		ParentNode:      nil,
		SubFields:       *collections.NewOrderedMap[string, *FormNode[Context]](),
		ResolvableField: nil,
	}
}

func (fn *FormNode[Context]) Resolve(context *Context) field.FormField {
	return fn.ResolvableField.Resolve(context, fn.NeedsValidation)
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
	logger.Error("Walking with path: %s\n", path)
	logger.Error("Parent name is %s\n", node.Key)
	logger.Error("Walking with cmds: %v\n", cmds)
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
			child, exists := node.SubFields.Get(cmd)
			if !exists {
				return nil, false
			}
			node = child
		}
	}

	return node, true
}
