package tree

import (
	"errors"
	"github.com/asosick/iridium/core/field"
	"strings"
)

type FormNode[Context any] struct {
	Key             string
	FullPath        string
	ParentNode      *FormNode[Context]
	SubFields       map[string]*FormNode[Context]
	ResolvableField field.ResolvableFormField[Context]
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
