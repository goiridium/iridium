package form

import (
	"net/http"
	"net/url"

	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/util"
)

type FormDefinition[T any] struct {
	*traits2.Actionable
	NameStr          string
	FieldsArr        []field.IFormFieldResolvable[T]
	GridColumnsMap   map[string]int
	FormHooksArr     FormLifecycleHooks[T]
	ActionCallbackFn func(ctx *context.FormSubmitContext[T], data url.Values) error
	DataCallbackFn   func(ctx *context.FormSubmitContext[T]) (url.Values, error)
	ModelDriver      driver.IDriver[T]
}

func NewForm[T any](name string) *FormDefinition[T] {
	return &FormDefinition[T]{
		NameStr:    name,
		FieldsArr:  make([]field.IFormFieldResolvable[T], 0),
		Actionable: traits2.NewActionable(),
		DataCallbackFn: func(ctx *context.FormSubmitContext[T]) (url.Values, error) {
			return url.Values{}, nil
		},
		ActionCallbackFn: func(ctx *context.FormSubmitContext[T], data url.Values) error {
			return nil
		},
	}
}

func (fd *FormDefinition[T]) GetFields() []field.IFormFieldResolvable[T] {
	return fd.FieldsArr
}

func (fd *FormDefinition[T]) Schema(fields ...field.IFormFieldResolvable[T]) *FormDefinition[T] {
	fd.FieldsArr = fields
	for _, f := range fields {
		fd.Actionable.PrefixedSubActionable(fd.NameStr+"/action/", f.GetActionable())
		f.ISetFormRoute(func(r *http.Request) (string, error) {
			return "/" + fd.NameStr, nil
		})
	}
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

func (fd *FormDefinition[T]) ActionCallback(fn func(ctx *context.FormSubmitContext[T], data url.Values) error) *FormDefinition[T] {
	fd.ActionCallbackFn = fn
	return fd
}

func (fd *FormDefinition[T]) DataCallback(fn func(ctx *context.FormSubmitContext[T]) (url.Values, error)) *FormDefinition[T] {
	fd.DataCallbackFn = fn
	return fd
}

// Lifecycle Manger Hooks
func (fd *FormDefinition[T]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.MutateFormDataBeforeFill = fn
	return fd
}

func (fd *FormDefinition[T]) AfterFill(fn func(ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.AfterFill = fn
	return fd
}

func (fd *FormDefinition[T]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.MutateFormDataBeforeValidation = fn
	return fd
}

func (fd *FormDefinition[T]) PrepareForValidation(fn func(ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.PrepareForValidation = fn
	return fd
}

func (fd *FormDefinition[T]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.AfterValidation = fn
	return fd
}

func (fd *FormDefinition[T]) MutateFormDataBeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.MutateFormDataBeforeSave = fn
	return fd
}

func (fd *FormDefinition[T]) BeforeSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.BeforeSave = fn
	return fd
}

func (fd *FormDefinition[T]) AfterSave(fn func(data url.Values, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.AfterSave = fn
	return fd
}

// Copy
func (fd *FormDefinition[T]) Copy() *FormDefinition[T] {
	var fields = make([]field.IFormFieldResolvable[T], len(fd.FieldsArr))
	actionable := traits2.NewActionable()
	for index, f := range fd.FieldsArr {
		copiedField := f.Copy()
		fields[index] = copiedField
		actionable.PrefixedSubActionable(fd.NameStr+"/action/", copiedField.GetActionable())
	}

	// Todo - implement copy
	return &FormDefinition[T]{
		NameStr:          fd.NameStr,
		Actionable:       actionable,
		FieldsArr:        fields,
		FormHooksArr:     fd.FormHooksArr,
		GridColumnsMap:   fd.GridColumnsMap,
		ActionCallbackFn: fd.ActionCallbackFn,
		DataCallbackFn:   fd.DataCallbackFn,
		ModelDriver:      fd.ModelDriver,
	}
}
