package form

import (
	"net/url"

	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/util"
	"github.com/iridiumgo/iridium/core/logger"
	util2 "github.com/iridiumgo/iridium/core/util"
)

type FormDefinition[T any] struct {
	*traits2.Actionable
	FieldsArr        []field.IFormFieldResolvable[T]
	FieldsMap        map[string]field.IFormFieldResolvable[T]
	GridColumnsMap   map[string]int
	FormHooksArr     FormLifecycleHooks[T]
	ActionCallbackFn func(ctx *context.FormSubmitContext[T], data url.Values) error
	DataCallbackFn   func(ctx *context.FormSubmitContext[T]) (url.Values, error)
	ModelDriver      driver.IDriver[T]
}

func NewForm[T any](name string) *FormDefinition[T] {
	return &FormDefinition[T]{
		FieldsArr:  make([]field.IFormFieldResolvable[T], 0),
		FieldsMap:  make(map[string]field.IFormFieldResolvable[T]),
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
		fd.FieldsMap[f.GetName()] = f
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			fd.FieldsMap = util2.MergeMaps(fd.FieldsMap, layout.GetFieldMap())
		}
		fd.Actionable.PrefixedSubActionable("/actions/", f.GetActionable())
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

func (fd *FormDefinition[T]) GetModelDriver() driver.IDriver[T] {
	return fd.ModelDriver
}

// FindFieldByKey will return a field from the from definition with a matching key. It will search nested fields.
// (This is for internal use - and could be sped up using a cached hashmap btw)
func (fd *FormDefinition[T]) findFieldByKey(key string) (field.IFormFieldResolvable[T], bool) {
	return fd.recursiveFieldSearch(key, fd.FieldsArr, true)
}
func (fd *FormDefinition[T]) findFieldByName(name string) (field.IFormFieldResolvable[T], bool) {
	return fd.recursiveFieldSearch(name, fd.FieldsArr, false)
}

func (fd *FormDefinition[T]) recursiveFieldSearch(key string, fields []field.IFormFieldResolvable[T], byKey bool) (field.IFormFieldResolvable[T], bool) {
	for _, f := range fields {
		if byKey {
			if f.GetId() == key {
				return f, true
			}
		} else {
			if f.GetName() == key {
				return f, true
			}
		}

		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			targetField, foundField := fd.recursiveFieldSearch(key, layout.GetFields(), byKey)
			if foundField {
				return targetField, true
			}
		}
	}
	return nil, false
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
		logger.Debug("Copying field %s", f.GetName())
		copiedField := f.Copy()
		fields[index] = copiedField
		actionable.PrefixedSubActionable("/actions/", copiedField.GetActionable())
	}

	// Todo - implement copy
	return &FormDefinition[T]{
		//NameStr:          fd.NameStr,
		Actionable:       actionable,
		FieldsArr:        fields,
		FormHooksArr:     fd.FormHooksArr,
		GridColumnsMap:   fd.GridColumnsMap,
		ActionCallbackFn: fd.ActionCallbackFn,
		DataCallbackFn:   fd.DataCallbackFn,
		ModelDriver:      fd.ModelDriver,
	}
}
