package form

import (
	"errors"
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
)

type FormNode[T core.Model] struct {
	ID              string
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

func (fn *FormNode[T]) Resolve(context *ctxForm.Field[T]) (field.IField, bool) {
	field := fn.ResolvableField.Resolve(context)
	failedValidation := field.HasFailedValidation()
	return field, failedValidation
}

// GetNode returns the actual node for more complex operations
func (fn *FormNode[T]) GetNode(path string) (*FormNode[T], error) {
	node, err := fn.navigateTree(path)
	return node, err
}

// errMissingRow reports a path through a repeater row ("Lines/[2]/Text")
// that does not exist. Whether such a path resolves depends on the data, so
// it is a runtime condition, not a mistyped path.
var errMissingRow = errors.New("the repeater row does not exist")

// isRowSegment reports whether a path segment names a repeater row ("[2]").
func isRowSegment(segment string) bool {
	index, ok := strings.CutPrefix(segment, "[")
	if !ok {
		return false
	}
	index, ok = strings.CutSuffix(index, "]")
	if !ok || index == "" {
		return false
	}
	for _, digit := range index {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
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
				if isRowSegment(cmd) {
					return nil, fmt.Errorf("%w: %s", errMissingRow, cmd)
				}
				return nil, errors.New("could not find field: " + cmd)
			}
			node = child
		}
	}

	return node, nil
}
