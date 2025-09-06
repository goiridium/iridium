package tree

import (
	"errors"
	"strings"

	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/logger"
)

type FormNode[Context context.CustomContext] struct {
	Key             string
	Order           int
	FullPath        string
	ParentNode      *FormNode[Context]
	SubFields       collections.OrderedMap[string, *FormNode[Context]]
	ResolvableField field.IFormFieldResolvable[Context]
	NeedsValidation bool
}

func NewRootNode[Context context.CustomContext]() *FormNode[Context] {
	return &FormNode[Context]{
		Key:             "root",
		ParentNode:      nil,
		SubFields:       *collections.NewOrderedMap[string, *FormNode[Context]](),
		ResolvableField: nil,
	}
}

func (fn *FormNode[Context]) Resolve(context Context) field.IFormField {
	return fn.ResolvableField.Resolve(context)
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
		logger.Error("You can not navigate to an empty path.")
		return fn, false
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
			child, exists := node.SubFields.Get(cmd)
			if !exists {
				return nil, false
			}
			node = child
		}
	}

	return node, true
}
