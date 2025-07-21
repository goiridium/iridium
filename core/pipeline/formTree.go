package pipeline

import (
	"errors"
	"iridium/core"
	"strings"
)

type FormTree[Context any] struct {
	Root *FormNode[Context]
}

func NewFormTree[Context any](fields []core.ResolvableField[Context]) *FormTree[Context] {
	return &FormTree[Context]{
		Root: &FormNode[Context]{},
	}
}

func (ft *FormTree[Context]) Populate(fields []core.ResolvableField[Context]) {
	node := ft.Root
	for _, field := range fields {
		node.SubFields[field.GetKey()] = &FormNode[Context]{
			Key:             field.GetKey(),
			ParentNode:      node,
			SubFields:       make(map[string]*FormNode[Context]),
			ResolvableFiled: field,
		}
	}
}

//func (ft *FormNode[Context]) SetSubFields(fields []core.ResolvableField[Context]) {
//	for _, field := range fields {
//		if field.
//		ft.SubFields[field.GetKey()] = &FormNode[Context]{
//			Key:        field.GetKey(),
//			ParentNode: ft,
//			SubFields:  make(map[string]*FormNode[Context]),
//		}
//	}
//}

type FormNode[Context any] struct {
	Key             string
	ParentNode      *FormNode[Context]
	SubFields       map[string]*FormNode[Context]
	ResolvableFiled core.ResolvableField[Context]
}

func NewFormNode[Context any]() *FormNode[Context] {
	return &FormNode[Context]{
		Key:             "root",
		ParentNode:      nil,
		SubFields:       make(map[string]*FormNode[Context]),
		ResolvableFiled: nil,
	}
}

func (fn *FormNode[Context]) Set(path string, value string) error {
	node, ok := fn.navigateTree(path)
	if ok != true {
		return errors.New("could not find field form specified path")
	}
	node.ResolvableFiled.ISetDefaultValue(value)
	return nil
}

func (fn *FormNode[Context]) Get(path string) (string, error) {
	node, ok := fn.navigateTree(path)
	if ok != true {
		return "", errors.New("could not find field from specified path")
	}
	return node.ResolvableFiled.GetKey(), nil
}

func (fn *FormNode[Context]) navigateTree(path string) (*FormNode[Context], bool) {
	cmds := strings.Split(path, "/")
	node := fn
	var ok bool
	for _, cmd := range cmds {
		switch cmd {
		case "..":
			if node.ParentNode == nil {
				ok = false
				break
			}
			node = node.ParentNode
			continue
		case ".":
			continue
		default:
			if node.ParentNode == nil {
				ok = false
				break
			}
			node, ok = node.ParentNode.SubFields[cmd]
			if ok != true {
				break
			}
			continue
		}
	}
	if ok != true {
		return nil, false
	}
	return node, true
}
