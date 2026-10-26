package form

import (
	"errors"
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
)

// FormNode is a field in a form's field tree. Its field is seen without its
// model type, so the tree and the lifecycle that walks it are compiled once
// for every model.
type FormNode struct {
	ID              string
	Name            string
	FullPath        string
	ParentNode      *FormNode
	SubFields       collections.OrderedMap[string, *FormNode]
	ResolvableField *field.AnyFormField
}

func NewRootNode() *FormNode {
	return &FormNode{
		Name:            "root",
		ParentNode:      nil,
		SubFields:       *collections.NewOrderedMap[string, *FormNode](),
		ResolvableField: nil,
	}
}

// Resolve resolves the node's field with fieldCtx, the field's typed
// *ctxForm.Field[M].
func (fn *FormNode) Resolve(fieldCtx any) (field.IField, bool) {
	field := fn.ResolvableField.Resolve(fieldCtx)
	failedValidation := field.HasFailedValidation()
	return field, failedValidation
}

// GetNode returns the actual node for more complex operations
func (fn *FormNode) GetNode(path string) (*FormNode, error) {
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

func (fn *FormNode) navigateTree(path string) (*FormNode, error) {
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
