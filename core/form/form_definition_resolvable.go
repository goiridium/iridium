package form

import (
	"maps"
	"net/url"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/tools"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

type FormDefinitionResolvable[T core.Model] struct {
	*traits2.Actionable
	*id.FEIdable
	FieldsArr                   tools.Resolvable[*ctxForm.FormSubmit[T], []field.IFormFieldResolvable[T]]
	FieldsMap                   tools.Resolvable[*ctxForm.FormSubmit[T], map[string]field.IFormFieldResolvable[T]]
	FieldRelationships          map[string]any
	FieldArrResolutionMutations []func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T]
	GridColumnsMap              tools.Resolvable[*ctxForm.FormSubmit[T], map[string]int]
	FormHooksArr                *FormLifecycleHooks[T]
	ModelDriver                 driver.IDriver[T]
	DisabledBool                tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	HideFooterBool              tools.Resolvable[*ctxForm.FormSubmit[T], bool]
}

func NewForm[T core.Model](driver driver.IDriver[T]) *FormDefinitionResolvable[T] {
	return &FormDefinitionResolvable[T]{
		FEIdable:                    id.NewFEIdable(),
		FieldsArr:                   tools.Resolvable[*ctxForm.FormSubmit[T], []field.IFormFieldResolvable[T]]{IsStatic: true, StaticValue: []field.IFormFieldResolvable[T]{}},
		FieldsMap:                   tools.Resolvable[*ctxForm.FormSubmit[T], map[string]field.IFormFieldResolvable[T]]{IsStatic: true, StaticValue: map[string]field.IFormFieldResolvable[T]{}},
		FieldArrResolutionMutations: make([]func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T], 0),
		FieldRelationships:          make(map[string]any),
		Actionable:                  traits2.NewActionable(),
		FormHooksArr:                NewFormLifecycleHooks[T](driver),
		ModelDriver:                 driver,
		HideFooterBool:              tools.Resolvable[*ctxForm.FormSubmit[T], bool]{IsStatic: true, StaticValue: false},
	}
}

// Schema declares the fields rendered by the form, in order.  This is the
// shape end users build when they call Form().Schema(FormInput("Name"), ...).
// Order here is render order; layout fields (FormGrid, FormRepeater) flatten
// their children into the same field map so live updates and validation can
// address them by their full path (e.g. "Nested::[0]::Whatever").
//
// Schema can be called more than once but each call replaces the previous
// schema — this is by design so a single resource can swap its form for
// different operations (create vs. edit) by branching before .Schema().
func (fd *FormDefinitionResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.FieldsArr, func(ctx *ctxForm.FormSubmit[T]) []field.IFormFieldResolvable[T] {
		for _, f := range fields {
			for _, x := range fd.FieldArrResolutionMutations {
				f = x(f)
			}
		}
		return fields

	})
	tools.SetFieldValue(&fd.FieldsMap, func(ctx *ctxForm.FormSubmit[T]) map[string]field.IFormFieldResolvable[T] {
		var fieldMap = make(map[string]field.IFormFieldResolvable[T], 0)
		for _, f := range fields {
			// Key on the data path so live-update lookups (which receive
			// the HTML form name from the browser) hit directly. When
			// the field is a presentational layout with no data segment
			// to contribute, fall back to the tree path so the layout
			// still has a unique handle.
			key := f.GetDataPathStr()
			if key == "" {
				key = f.GetTreePathStr()
			}
			fieldMap[key] = f
			// Add relationships
			if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
				fieldMap = tools.MergeMaps(fieldMap, layout.GetFieldMap(ctx))
			}
		}
		return fieldMap
	})
	// Apply the model driver to all fields
	fd.FieldArrResolutionMutations = append(fd.FieldArrResolutionMutations, func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T] {
		resolvable.ISetModelDriver(fd.ModelDriver)
		return resolvable
	})

	// Add in all sub actions - may need to be moved if field duplication via repeater introduces new fields! TODO
	for _, f := range fields {
		fd.Actionable.PrefixedSubActionable(routes2.FormActions, f.GetActionable())

		maps.Copy(fd.FieldRelationships, f.GetFieldRelationship())
	}
	return fd
}

// Columns sets a per-breakpoint grid column count for the form.  Keys are
// breakpoint names ("default", "sm", "md", "lg", "xl") and values are the
// number of columns the form's grid should expose at that breakpoint.
// Individual fields opt into multi-column spans via .ColumnSpan(n) /
// .ColumnSpanFull() — without that, every field renders one-per-row.
//
// Use FixedColumns when the breakpoint distinction doesn't matter.
func (fd *FormDefinitionResolvable[T]) Columns(columns map[string]int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, columns)
	return fd
}

// ColumnsFn is the deferred variant of Columns — the column count map is
// produced per-request, so it can branch on permissions, the user's
// preferences, the model being edited, etc.
func (fd *FormDefinitionResolvable[T]) ColumnsFn(fn func(ctx *ctxForm.FormSubmit[T]) map[string]int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, fn)
	return fd
}

// FixedColumns is a shorthand for "the same column count at every
// breakpoint".  Equivalent to Columns(map[string]int{"default": column,
// "sm": column, ...}) — handy when responsive layout isn't a concern.
func (fd *FormDefinitionResolvable[T]) FixedColumns(column int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, func(ctx *ctxForm.FormSubmit[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(column)
	})
	return fd
}

// FixedColumnsFn is the deferred variant of FixedColumns — the column
// count is produced per-request rather than fixed at build time.
func (fd *FormDefinitionResolvable[T]) FixedColumnsFn(fn func(ctx *ctxForm.FormSubmit[T]) int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, func(ctx *ctxForm.FormSubmit[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(fn(ctx))
	})
	return fd
}

func (fd *FormDefinitionResolvable[T]) FeId(id string) *FormDefinitionResolvable[T] {
	fd.FEIdable.FeId = id
	return fd
}

// Driver swaps the data driver this form reads/writes through.  Resources
// usually share one driver between table + form, but a form can override
// here when, say, a form needs to write through a different store than the
// table reads from (audit log, dual-write, etc.).  Reinstalls the lifecycle
// hooks so default Action / Fill point at the new driver.
func (fd *FormDefinitionResolvable[T]) Driver(driver driver.IDriver[T]) *FormDefinitionResolvable[T] {
	fd.ModelDriver = driver
	fd.FormHooksArr = NewFormLifecycleHooks[T](driver)
	return fd
}

// Action is a callback that will be called when the form is submitted. This is where you should use your driver
// to save the provided model, or update it, etc. You can do anything you want with the model data however, it does not need
// to be committed.
func (fd *FormDefinitionResolvable[T]) Action(fn func(model *T, ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.Action = fn
	return fd
}

// Fill is a callback that will be called to fill the form with data. It is not called during live or action requests.
// It will determine an initial model based on the context, or set by the FillModel to convert
// into url.Values in order to fill your form elements. Overriding this method gives you full control over where you get your inital model
// and how it's converted.
// Consider passing your default Model via FillModel instead of Fill to let Iridium handle the model -> url.Values conversion.
func (fd *FormDefinitionResolvable[T]) Fill(fn func(ctx *ctxForm.FormSubmit[T]) (url.Values, error)) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.Fill = fn
	return fd
}

// FillModel is a more convenient option instead of calling Fill.
// If you do not need full control over how a model is parsed into url.Values, and are happy just to provide the default model (T)
// to fill your initial values, you should use this method rather than Fill
func (fd *FormDefinitionResolvable[T]) FillModel(fn func(ctx *ctxForm.FormSubmit[T]) (*T, error)) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.FillModel = fn
	return fd
}

func (fd *FormDefinitionResolvable[T]) GetModelDriver() driver.IDriver[T] {
	return fd.ModelDriver
}

// ---------- Lifecycle hooks ----------
//
// The form lifecycle, in order, is:
//   Fill → MutateFormDataBeforeFill → (render) → AfterFill →
//   (user submits) → MutateFormDataBeforeValidation → (validate) →
//   BeforeAction → Action → AfterAction
//
// Every hook is optional.  Returning a non-nil error from any hook
// short-circuits the rest of the lifecycle and surfaces the error to the
// user.  See core/form/lifecycle.go for the canonical sequence.

// MutateFormDataBeforeFill runs after the initial url.Values has been
// produced (by Fill / FillModel / driver default) but BEFORE the field
// resolvers project it onto the rendered form.  Use this to derive
// computed defaults, redact, or rename keys without rewriting Fill.
func (fd *FormDefinitionResolvable[T]) MutateFormDataBeforeFill(fn func(data url.Values, ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.MutateFormDataBeforeFill = fn
	return fd
}

// AfterFill runs once the form has been populated with its initial values
// and is about to be rendered.  Useful for last-mile decisions like
// disabling fields based on the loaded model, or emitting analytics.
func (fd *FormDefinitionResolvable[T]) AfterFill(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.AfterFill = fn
	return fd
}

// MutateFormDataBeforeValidation runs on submit, after the request body has
// been parsed but BEFORE field-level validators see it.  Mirror of
// MutateFormDataBeforeFill on the inbound path — coerce, normalize, or
// trim values here so validators see canonical data.
func (fd *FormDefinitionResolvable[T]) MutateFormDataBeforeValidation(fn func(data url.Values, ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.MutateFormDataBeforeValidation = fn
	return fd
}

// BeforeAction runs after validation has succeeded and the model has been
// populated, but BEFORE the form's Action callback (or the driver's
// default writer) fires.  Returning an error here aborts the write — use
// it for cross-field checks that don't fit a single field's validator.
func (fd *FormDefinitionResolvable[T]) BeforeAction(fn func(model *T, ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.BeforeAction = fn
	return fd
}

// AfterAction runs once the form's Action has succeeded.  Returning an
// error here doesn't roll back the write (the action already committed) —
// it just surfaces the error to the user.  Common uses: enqueueing
// background work, cache invalidation, audit logging.
func (fd *FormDefinitionResolvable[T]) AfterAction(fn func(model *T, ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.AfterAction = fn
	return fd
}

// Disabled will set all fields to Disabled and prevent any actions associated with this form or any of it's components from being
// registered.
func (fd *FormDefinitionResolvable[T]) Disabled() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.DisabledBool, true)
	fd.Actionable = traits2.NewActionable()
	return fd
}

// DisabledFn is the per-request variant of Disabled — same semantics, but
// the boolean is computed on each render so a form can be disabled for
// some users (e.g. read-only roles) and not others.
func (fd *FormDefinitionResolvable[T]) DisabledFn(disabled func(ctx *ctxForm.FormSubmit[T]) bool) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.DisabledBool, disabled)
	fd.Actionable = traits2.NewActionable()
	return fd
}

// HideFooter suppresses the form's footer (submit button + any registered
// footer slots).  Useful for view-style pages where the form is rendered
// for display only — pair with Disabled() to make that intent explicit.
func (fd *FormDefinitionResolvable[T]) HideFooter() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.HideFooterBool, true)
	return fd
}

// HideFooterFn is the per-request variant of HideFooter.
func (fd *FormDefinitionResolvable[T]) HideFooterFn(fn func(ctx *ctxForm.FormSubmit[T]) bool) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.HideFooterBool, fn)
	return fd
}

// Copy
func (fd *FormDefinitionResolvable[T]) Copy() *FormDefinitionResolvable[T] {
	// var fields = make([]field.IFormFieldResolvable[T], len(fd.FieldsArr))
	// actionable := traits2.NewActionable()
	// for index, f := range fd.FieldsArr {
	//	copiedField := f.Copy()
	//	fields[index] = copiedField
	//	if !fd.DisabledBool {
	//		actionable.PrefixedSubActionable(routes2.FormActions, copiedField.GetActionable())
	//	}
	// }

	return &FormDefinitionResolvable[T]{
		FEIdable:                    fd.FEIdable,
		Actionable:                  fd.Actionable,
		DisabledBool:                fd.DisabledBool,
		FieldsArr:                   fd.FieldsArr,
		FieldsMap:                   fd.FieldsMap,
		FieldRelationships:          fd.FieldRelationships,
		FieldArrResolutionMutations: fd.FieldArrResolutionMutations,
		FormHooksArr:                fd.FormHooksArr,
		GridColumnsMap:              fd.GridColumnsMap,
		ModelDriver:                 fd.ModelDriver,
	}
}

func (fd *FormDefinitionResolvable[T]) Resolve(ctx *ctxForm.FormSubmit[T]) *FormDefinitonConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*FormDefinitionResolvable[T], *FormDefinitonConcrete[T], *ctxForm.FormSubmit[T]](
		ctx, resolvers.FormDefinitionResolver, fd,
	)
}
