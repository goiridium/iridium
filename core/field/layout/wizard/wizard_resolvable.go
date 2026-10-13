// Package wizard implements a multi-step "stepper" form layout — a
// container that breaks a long form into a sequence of named steps the
// user navigates through with Back / Next buttons.  Inspired by
// Filament's Wizard component.
//
// The layout is purely presentational: every step's fields are part of
// the same form lifecycle (validation, live updates, submit) and round-
// trip onto the same underlying model.  The wizard just controls which
// step's section is currently visible.  Submitting the form on the
// final step posts every field across every step in one go — there's
// no per-step round-trip.
//
// Navigation is client-side (Alpine).  Back / Next move the active
// step; Submit only fires from the final step (the wizard hides the
// form's footer until then so users can't skip ahead).  Per-step
// validation gating is a v2 feature — for v1 the entire form
// validates on submit, the same way every other Iridium form does.
package wizard

import (
	"fmt"
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/tools"
)

// WizardResolvable is the wizard container.  It accepts a list of step
// children via Schema(...) — each child must be a *WizardStepResolvable;
// Schema panics on anything else.
//
// The wizard uses the same BaseFormFieldLayoutResolvable plumbing as
// tabs / cards / fieldsets, which gives it columns, attributes, and the
// hidden / visible toggles for free.
type WizardResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	// SkippableBool, when true, lets the user click any step's marker in
	// the header to jump directly to it without filling earlier steps.
	// Default false — the user must walk through Back / Next.  Keeping
	// this off enforces the "guided" experience that's usually the
	// reason for using a wizard in the first place.
	SkippableBool tools.Resolvable[*ctxForm.Field[T], bool]
	// SubmitLabelStr customizes the text on the wizard's submit button
	// (which only appears on the final step).  Empty falls back to the
	// form's own submit label.
	SubmitLabelStr tools.Resolvable[*ctxForm.Field[T], string]
	// NextLabelStr / BackLabelStr customize the navigation button text.
	// Defaults are "Next" and "Back" — override for translation or
	// domain-specific phrasing ("Continue" / "Previous").
	NextLabelStr tools.Resolvable[*ctxForm.Field[T], string]
	BackLabelStr tools.Resolvable[*ctxForm.Field[T], string]
}

func NewWizardResolvable[T core.Model](name string) *WizardResolvable[T] {
	RegisterWizardResolvers[T]()
	return &WizardResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

// Schema declares the wizard's steps.  Order is the user-facing step order
// (left-to-right in the header strip).  A wizard only accepts steps (created
// with WizardStep(...)) as direct children: the view renders nothing else,
// so any other child panics at boot with a clear message instead of
// silently disappearing from the form.
func (w *WizardResolvable[T]) Schema(steps ...field.IFormFieldResolvable[T]) *WizardResolvable[T] {
	for _, step := range steps {
		if _, ok := step.(*WizardStepResolvable[T]); !ok {
			panic(fmt.Sprintf(
				"Wizard %q: schema only accepts WizardStep elements (WizardStep(...)); got %T. "+
					"Wrap your fields in a WizardStep before adding them to the wizard.",
				w.GetName(), step,
			))
		}
	}
	w.SetSchemaArr(steps)
	return w
}

// Skippable allows the user to click any step in the header strip to
// jump directly to it (forward AND backward).  Off by default —
// wizards usually exist to enforce a guided sequence, so keeping
// non-linear navigation opt-in matches the typical use case.
func (w *WizardResolvable[T]) Skippable() *WizardResolvable[T] {
	tools.SetFieldValue(&w.SkippableBool, true)
	return w
}

// SkippableFn is the per-request variant of Skippable.
func (w *WizardResolvable[T]) SkippableFn(fn func(ctx *ctxForm.Field[T]) bool) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SkippableBool, fn)
	return w
}

// SubmitLabel overrides the text on the submit button shown on the
// final step.  Empty string defers to the form's own submit label.
func (w *WizardResolvable[T]) SubmitLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SubmitLabelStr, label)
	return w
}

// SubmitLabelFn is the per-request variant of SubmitLabel.
func (w *WizardResolvable[T]) SubmitLabelFn(fn func(ctx *ctxForm.Field[T]) string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SubmitLabelStr, fn)
	return w
}

// NextLabel overrides the text on the Next button.  Defaults to "Next".
func (w *WizardResolvable[T]) NextLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.NextLabelStr, label)
	return w
}

// NextLabelFn is the per-request variant of NextLabel.
func (w *WizardResolvable[T]) NextLabelFn(fn func(ctx *ctxForm.Field[T]) string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.NextLabelStr, fn)
	return w
}

// BackLabel overrides the text on the Back button.  Defaults to "Back".
func (w *WizardResolvable[T]) BackLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.BackLabelStr, label)
	return w
}

// BackLabelFn is the per-request variant of BackLabel.
func (w *WizardResolvable[T]) BackLabelFn(fn func(ctx *ctxForm.Field[T]) string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.BackLabelStr, fn)
	return w
}

func (w *WizardResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*WizardResolvable[T], *WizardConcrete, *ctxForm.Field[T]](
		ctx, resolvers.WizardResolver, w,
	)
}

func (w *WizardResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &WizardResolvable[T]{
		BaseFormFieldLayoutResolvable: w.BaseFormFieldLayoutResolvable.Copy(),
		SkippableBool:                 w.SkippableBool,
		SubmitLabelStr:                w.SubmitLabelStr,
		NextLabelStr:                  w.NextLabelStr,
		BackLabelStr:                  w.BackLabelStr,
	}
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// SchemaColumnsFixed allows you to set a fixed column span for your layout's grid (which contains your fields).
func (rg *WizardResolvable[T]) SchemaColumnsFixed(columns int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldUtil.ColumnSpanFixed(columns))
	return rg
}

// SchemaColumnsFixedFn is a callback wrapper for SchemaColumnsFixed
func (rg *WizardResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxForm.Field[T]) int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
	return rg
}

// SchemaColumns allows you to provide a map of column spans for different screen sizes for your layout's grid (which contains your fields).
// This is based on tailwind breakpoints.
func (rg *WizardResolvable[T]) SchemaColumns(spans map[string]int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// SchemaColumnsFn is a callback wrapper for SchemaColumns
func (rg *WizardResolvable[T]) SchemaColumnsFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// ColumnSpanFixed allows you to set a fixed column span for your layout, as a field's ColumnSpanFixed does. This is for
// the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the
// SchemaColumns methods.
func (rg *WizardResolvable[T]) ColumnSpanFixed(columns int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldUtil.ColumnSpanFixed(columns))
	return rg
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (rg *WizardResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxForm.Field[T]) int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
	return rg
}

// ColumnsFixed is the former name of ColumnSpanFixed.
//
// Deprecated: use ColumnSpanFixed, as fields do.
func (rg *WizardResolvable[T]) ColumnsFixed(columns int) *WizardResolvable[T] {
	return rg.ColumnSpanFixed(columns)
}

// ColumnsFixedFn is the former name of ColumnSpanFixedFn.
//
// Deprecated: use ColumnSpanFixedFn, as fields do.
func (rg *WizardResolvable[T]) ColumnsFixedFn(spans func(ctx *ctxForm.Field[T]) int) *WizardResolvable[T] {
	return rg.ColumnSpanFixedFn(spans)
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *WizardResolvable[T]) ColumnSpan(spans map[string]int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *WizardResolvable[T]) ColumnSpanFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *WizardResolvable[T]) ColumnSpanFull() *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// Attributes adds custom HTML attributes to the layout's outer element (a tab's
// button, a wizard step's section). A class joins the element's own classes. A
// layout with an Alpine component of its own (a card, a repeater, tabs, a
// wizard) drops an x-data given here, and asserts.
func (rg *WizardResolvable[T]) Attributes(attributes templ.Attributes) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *WizardResolvable[T]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) templ.Attributes) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *WizardResolvable[T]) Hidden() *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *WizardResolvable[T]) HiddenFn(value func(ctx *ctxForm.Field[T]) bool) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the layout visible. By default, all layouts are visible. See Hidden for the inverse.
func (ir *WizardResolvable[T]) Visible(con ...bool) *WizardResolvable[T] {
	if len(con) > 0 {
		tools.SetFieldValue(&ir.HiddenBool, !con[0])
		return ir
	}
	tools.SetFieldValue(&ir.HiddenBool, false)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *WizardResolvable[T]) VisibleFn(value func(ctx *ctxForm.Field[T]) bool) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, func(ctx *ctxForm.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

// Disabled disables this layout. When a layout is disabled, every form
// component nested underneath it is disabled too (they can not be interacted
// with and are not submitted with the form).
func (ir *WizardResolvable[T]) Disabled() *WizardResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, true)
	return ir
}

// DisabledFn is a callback wrapper for Disabled, resolving the disabled state
// per request. When it resolves true, all descendant components are disabled.
func (ir *WizardResolvable[T]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, value)
	return ir
}

// END GENERATED METHODS
