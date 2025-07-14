package core

import (
	"github.com/a-h/templ"
	"reflect"
)

type Column interface {
	GetKey() string
	GetLabel() string
	GetSortable() bool
	GetSearchable() bool
	GetWidth() string
	GetAttributes() templ.Attributes
	Component(value string) templ.Component
}

type BaseColumn struct {
	Key        string
	Label      string
	Sortable   bool
	Searchable bool
	Width      string
	Attributes templ.Attributes
}

func NewColumn(key string) *BaseColumn {
	return &BaseColumn{
		Key:        key,
		Label:      key,
		Sortable:   true,
		Searchable: false,
		Width:      "w-4",
	}
}

func (bc *BaseColumn) GetKey() string {
	return bc.Key
}

func (bc *BaseColumn) GetLabel() string {
	return bc.Label
}

func (bc *BaseColumn) GetSortable() bool {
	return bc.Sortable
}

func (bc *BaseColumn) GetSearchable() bool {
	return bc.Searchable
}

func (bc *BaseColumn) GetWidth() string {
	return bc.Width
}

func (bc *BaseColumn) GetAttributes() templ.Attributes {
	return bc.Attributes
}

func (c *BaseColumn) extractValue(data interface{}) interface{} {
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	field := v.FieldByName(c.Key)
	if !field.IsValid() {
		return ""
	}

	return field.Interface()
}
