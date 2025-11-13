package form

import (
	"errors"
	"strings"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
)

type FormNode[T any] struct {
	Id              string
	Name            string
	Order           int
	FullPath        string
	ParentNode      *FormNode[T]
	SubFields       collections.OrderedMap[string, *FormNode[T]]
	ResolvableField field.IFormFieldResolvable[T]
	NeedsValidation bool
}

func NewRootNode[T any]() *FormNode[T] {
	return &FormNode[T]{
		Name:            "root",
		ParentNode:      nil,
		SubFields:       *collections.NewOrderedMap[string, *FormNode[T]](),
		ResolvableField: nil,
	}
}

func (fn *FormNode[T]) Resolve(context *context.FieldContext[T]) (field.IFormField, bool) {
	field := fn.ResolvableField.Resolve(context)
	failedValidation := field.HasFailedValidation()
	return field, failedValidation
}

// GetNode returns the actual node for more complex operations
func (fn *FormNode[T]) GetNode(path string) (*FormNode[T], error) {
	node, ok := fn.navigateTree(path)
	if !ok {
		return nil, errors.New("could not find field from specified path")
	}
	return node, nil
}

func (fn *FormNode[T]) navigateTree(path string) (*FormNode[T], bool) {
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
		case "":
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
