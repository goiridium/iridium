package form

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/tools"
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
// *ctxform.Field[M]. A field whose resolver failed is nil: the request fails
// (tools.ResolverFailed) and is answered with an error.
func (fn *FormNode) Resolve(fieldCtx any) (field.IField, bool) {
	resolved := fn.ResolvableField.Resolve(fieldCtx)
	if tools.NoConcrete(resolved) {
		ctx, _ := fieldCtx.(ctxbase.CustomContext)
		tools.ResolverFailed(ctx, fn.FullPath)
		return nil, false
	}
	return resolved, resolved.HasFailedValidation()
}

// isRepeater reports whether the node's field is a layout of rows, as a
// repeater or a key-value list is: each row adds a segment to the data paths
// beneath it ("Lines[0]"), and the layout itself adds none.
func (fn *FormNode) isRepeater() bool {
	place := fn.ResolvableField.Node()
	return place.IsDataShaping() && place.DataSegmentStr == ""
}

// GetNode returns the actual node for more complex operations
func (fn *FormNode) GetNode(path string) (*FormNode, error) {
	node, err := fn.navigateTree(path)
	return node, err
}

// errMissingRow reports a path through a repeater row ("Lines/[2]/Text")
// that does not exist. Whether such a path resolves depends on the data, so
// it is a runtime condition, not a mistyped path.
// It wraps ctxform.ErrNoField.
var errMissingRow = fmt.Errorf("the repeater row does not exist: %w", ctxform.ErrNoField)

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
				return nil, fmt.Errorf("could not find field: %s (%w)", cmd, ctxform.ErrNoField)
			}
			node = child
		}
	}

	return node, nil
}

// pathTo returns the path from fn, a field, to target, a field of the same
// form, as navigateTree reads it: out of fn's layouts to the form's top with
// "..", then down through target's layouts by name.
func (fn *FormNode) pathTo(target *FormNode) string {
	var down []string
	for n := target; n != nil && n.ParentNode != nil; n = n.ParentNode {
		down = append(down, n.Name)
	}
	slices.Reverse(down)
	var up []string
	for n := fn.ParentNode; n != nil && n.ParentNode != nil; n = n.ParentNode {
		up = append(up, "..")
	}
	return strings.Join(append(up, down...), "/")
}
