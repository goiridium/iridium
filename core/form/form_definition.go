package form

import (
	"net/url"

	"github.com/iridiumgo/iridium/core"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/util"
	util2 "github.com/iridiumgo/iridium/core/util"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

type FormDefinition[T core.Model] struct {
	*traits2.Actionable
	FieldsArr      []field.IFormFieldResolvable[T]
	FieldsMap      map[string]field.IFormFieldResolvable[T]
	GridColumnsMap map[string]int
	FormHooksArr   FormLifecycleHooks[T]
	ModelDriver    driver.IDriver[T]
	DisabledBool   bool
}

func NewForm[T core.Model](name string, driver driver.IDriver[T]) *FormDefinition[T] {
	return &FormDefinition[T]{
		FieldsArr:    make([]field.IFormFieldResolvable[T], 0),
		FieldsMap:    make(map[string]field.IFormFieldResolvable[T]),
		Actionable:   traits2.NewActionable(),
		FormHooksArr: NewFormLifecycleHooks[T](driver),
		ModelDriver:  driver,
	}
}

func (fd *FormDefinition[T]) GetFields() []field.IFormFieldResolvable[T] {
	return fd.FieldsArr
}

func (fd *FormDefinition[T]) Schema(fields ...field.IFormFieldResolvable[T]) *FormDefinition[T] {
	fd.FieldsArr = fields
	for _, f := range fields {
		fd.FieldsMap[f.GetFormPathNameStr()] = f
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			fd.FieldsMap = util2.MergeMaps(fd.FieldsMap, layout.GetFieldMap())
		}
		fd.Actionable.PrefixedSubActionable(routes2.FormActions, f.GetActionable())
	}
	return fd
}

func (fd *FormDefinition[T]) Columns(columns map[string]int) *FormDefinition[T] {
	fd.GridColumnsMap = columns
	return fd
}

func (fd *FormDefinition[T]) FixedColumns(column int) *FormDefinition[T] {
	fd.GridColumnsMap = util.ColumnSpanFixed(column)
	return fd
}

func (fd *FormDefinition[T]) Driver(driver driver.IDriver[T]) *FormDefinition[T] {
	fd.ModelDriver = driver
	fd.FormHooksArr = NewFormLifecycleHooks[T](driver)
	return fd
}

func (fd *FormDefinition[T]) ActionCallback(fn func(model *T, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.Action = fn
	return fd
}

func (fd *FormDefinition[T]) DataCallback(fn func(ctx *context.FormSubmitContext[T]) (url.Values, error)) *FormDefinition[T] {
	fd.FormHooksArr.DataSource = fn
	return fd
}

func (fd *FormDefinition[T]) GetModelDriver() driver.IDriver[T] {
	return fd.ModelDriver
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

func (fd *FormDefinition[T]) AfterValidation(fn func(isValid bool, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.AfterValidation = fn
	return fd
}

func (fd *FormDefinition[T]) BeforeAction(fn func(model *T, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.BeforeAction = fn
	return fd
}

func (fd *FormDefinition[T]) AfterAction(fn func(model *T, ctx *context.FormSubmitContext[T]) error) *FormDefinition[T] {
	fd.FormHooksArr.AfterAction = fn
	return fd
}

// Disabled will set all fields to Disabled and prevent any actions associated with this form or any of it's components from being
// registered.
func (fd *FormDefinition[T]) Disabled() *FormDefinition[T] {
	fd.DisabledBool = true
	fd.Actionable = traits2.NewActionable()
	for _, f := range fd.FieldsMap {
		f.IDisable()
	}
	return fd
}

// Copy
func (fd *FormDefinition[T]) Copy() *FormDefinition[T] {
	var fields = make([]field.IFormFieldResolvable[T], len(fd.FieldsArr))
	actionable := traits2.NewActionable()
	for index, f := range fd.FieldsArr {
		copiedField := f.Copy()
		fields[index] = copiedField
		if !fd.DisabledBool {
			actionable.PrefixedSubActionable(routes2.FormActions, copiedField.GetActionable())
		}
	}

	return &FormDefinition[T]{
		Actionable:     actionable,
		DisabledBool:   fd.DisabledBool,
		FieldsArr:      fields,
		FormHooksArr:   fd.FormHooksArr,
		GridColumnsMap: fd.GridColumnsMap,
		ModelDriver:    fd.ModelDriver,
	}
}
