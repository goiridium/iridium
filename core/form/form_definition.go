package form

import (
	"net/url"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/util"
)

type FormDefinition[T any] struct {
	FieldsArr      []field.IFormFieldResolvable[T]
	GridColumnsMap map[string]int
	FormHooks      FormLifecycleHooks[T]
	ActionCallback func(ctx *context.FormSubmitContext[T], data url.Values) error
	DataCallback   func(ctx *context.FormSubmitContext[T]) (url.Values, error)
	ModelDriver    driver.IDriver[T]
}

func NewForm[T any]() *FormDefinition[T] {
	return &FormDefinition[T]{
		FieldsArr: make([]field.IFormFieldResolvable[T], 0),
	}
}

func (fd *FormDefinition[T]) GetFields() []field.IFormFieldResolvable[T] {
	return fd.FieldsArr
}

func (fd *FormDefinition[T]) Schema(fields ...field.IFormFieldResolvable[T]) *FormDefinition[T] {
	fd.FieldsArr = fields
	return fd
}

func (fd *FormDefinition[T]) Columns(columns map[string]int) *FormDefinition[T] {
	fd.GridColumnsMap = columns
	return fd
}

func (fd *FormDefinition[T]) FixedColumn(column int) *FormDefinition[T] {
	fd.GridColumnsMap = util.ColumnSpanFixed(column)
	return fd
}

func (fd *FormDefinition[T]) Driver(driver driver.IDriver[T]) *FormDefinition[T] {
	fd.ModelDriver = driver
	return fd
}

// Lifecycle Manger Hooks
func (fd *FormDefinition[T]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.MutateFormDataBeforeFill = fn
	return fd
}

func (fd *FormDefinition[T]) AfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.AfterFill = fn
	return fd
}

func (fd *FormDefinition[T]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.MutateFormDataBeforeValidation = fn
	return fd
}

func (fd *FormDefinition[T]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.PrepareForValidation = fn
	return fd
}

func (fd *FormDefinition[T]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.AfterValidation = fn
	return fd
}

func (fd *FormDefinition[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.MutateFormDataBeforeSave = fn
	return fd
}

func (fd *FormDefinition[T]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.BeforeSave = fn
	return fd
}

func (fd *FormDefinition[T]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooks.AfterSave = fn
	return fd
}

// Copy
func (fd *FormDefinition[T]) Copy() *FormDefinition[T] {
	var fields = make([]field.IFormFieldResolvable[T], len(fd.FieldsArr))
	for index, f := range fd.FieldsArr {
		fields[index] = f.Copy()
	}

	// Todo - implement copy
	return &FormDefinition[T]{
		FieldsArr:      fields,
		FormHooks:      fd.FormHooks,
		GridColumnsMap: fd.GridColumnsMap,
		ActionCallback: fd.ActionCallback,
		DataCallback:   fd.DataCallback,
		ModelDriver:    fd.ModelDriver,
	}
}
