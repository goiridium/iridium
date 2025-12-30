package form

import (
	"errors"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
)

type FormNode[T core.Model] struct {
	Id              string
	Name            string
	FullPath        string
	ParentNode      *FormNode[T]
	SubFields       collections.OrderedMap[string, *FormNode[T]]
	ResolvableField field.IFormFieldResolvable[T]
}

func NewRootNode[T core.Model]() *FormNode[T] {
	return &FormNode[T]{
		Name:            "root",
		ParentNode:      nil,
		SubFields:       *collections.NewOrderedMap[string, *FormNode[T]](),
		ResolvableField: nil,
	}
}

func (fn *FormNode[T]) Resolve(context *ctxPage.FieldContext[T]) (field.IFormField, bool) {
	field := fn.ResolvableField.Resolve(context)
	failedValidation := field.HasFailedValidation()
	return field, failedValidation
}

// GetNode returns the actual node for more complex operations
func (fn *FormNode[T]) GetNode(path string) (*FormNode[T], error) {
	node, err := fn.navigateTree(path)
	return node, err
}

func (fn *FormNode[T]) navigateTree(path string) (*FormNode[T], error) {
	if path == "" {
		return fn, errors.New("you can not navigate to an empty path")
	}
	if path == "." {
		return fn, nil
	}

	cmds := strings.Split(path, "/")
	node := fn.ParentNode
	for _, cmd := range cmds {
		switch cmd {
		case "..":
			if node.ParentNode == nil { // We are at form root if true
				continue
			}
			node = node.ParentNode
		case ".":
			fallthrough
		case "":
			continue
		default:
			child, exists := node.SubFields.Get(cmd)
			if !exists {
				return nil, errors.New("could not find field: " + cmd)
			}
			node = child
		}
	}

	return node, nil
}
