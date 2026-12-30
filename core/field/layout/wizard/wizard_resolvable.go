// Package wizard implements a multi-step "stepper" form layout — a
// container that breaks a long form into a sequence of named steps the
// user navigates through with Back / Next buttons.
//
// The layout is purely presentational: every step's fields are part of
// the same form lifecycle (validation, live updates, submit) and round-
// trip onto the same underlying model.  The wizard just controls which
// step's section is currently visible.  Submitting the form on the
// final step posts every field across every step in one go — there's
// no per-step round-trip.
//
// Navigation is client-side (Alpine).  Back / Next move the active
// step.  The one wizard directly in a form's schema has the form's
// Submit on its final step, in place of the form's footer, so users
// can't skip ahead.  Elsewhere (in a tab, a card, a repeater's row, or
// beside another wizard) a wizard only has Back / Next, and the form
// keeps its footer.  Per-step validation gating is a v2 feature — for v1
// the entire form validates on submit, the same way every other Iridium
// form does.
package wizard

import (
	"fmt"
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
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
	SkippableBool tools.Resolvable[*ctxform.Field[T], bool]
	// SubmitLabelStr customizes the text on the submit button, which only
	// appears on the final step of a wizard that has the form's submit.
	// Empty falls back to the form's own submit label.
	SubmitLabelStr tools.Resolvable[*ctxform.Field[T], string]
	// NextLabelStr / BackLabelStr customize the navigation button text.
	// Defaults are "Next" and "Back" — override for translation or
	// domain-specific phrasing ("Continue" / "Previous").
	NextLabelStr tools.Resolvable[*ctxform.Field[T], string]
	BackLabelStr tools.Resolvable[*ctxform.Field[T], string]
}

func NewWizard[T core.Model](name string) *WizardResolvable[T] {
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
				w.Name, step,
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
func (w *WizardResolvable[T]) Skippable(on ...bool) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SkippableBool, len(on) == 0 || on[0])
	return w
}

// SkippableFn is the per-request variant of Skippable.
func (w *WizardResolvable[T]) SkippableFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SkippableBool, fn)
	return w
}

// SubmitLabel overrides the text on the submit button shown on the
// final step.  Empty string defers to the form's own submit label. A
// wizard that isn't the form's only one, directly in its schema, has no
// submit: the form's footer does.
func (w *WizardResolvable[T]) SubmitLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SubmitLabelStr, label)
	return w
}

// SubmitLabelFn is the per-request variant of SubmitLabel.
func (w *WizardResolvable[T]) SubmitLabelFn(fn func(ctx *ctxform.Field[T]) (string, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&w.SubmitLabelStr, fn)
	return w
}

// NextLabel overrides the text on the Next button.  Defaults to "Next".
func (w *WizardResolvable[T]) NextLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.NextLabelStr, label)
	return w
}

// NextLabelFn is the per-request variant of NextLabel.
func (w *WizardResolvable[T]) NextLabelFn(fn func(ctx *ctxform.Field[T]) (string, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&w.NextLabelStr, fn)
	return w
}

// BackLabel overrides the text on the Back button.  Defaults to "Back".
func (w *WizardResolvable[T]) BackLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.BackLabelStr, label)
	return w
}

// BackLabelFn is the per-request variant of BackLabel.
func (w *WizardResolvable[T]) BackLabelFn(fn func(ctx *ctxform.Field[T]) (string, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&w.BackLabelStr, fn)
	return w
}

func (w *WizardResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*WizardResolvable[T], *WizardConcrete, *ctxform.Field[T]](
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
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// SchemaColumnsFixed allows you to set a fixed column span for your layout's grid (which contains your fields).
func (rg *WizardResolvable[T]) SchemaColumnsFixed(columns int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldutil.ColumnSpanFixed(columns))
	return rg
}

// SchemaColumnsFixedFn is a callback wrapper for SchemaColumnsFixed
func (rg *WizardResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return rg
}

// SchemaColumns allows you to provide a map of column spans for different screen sizes for your layout's grid (which contains your fields).
// This is based on tailwind breakpoints.
func (rg *WizardResolvable[T]) SchemaColumns(spans map[string]int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// SchemaColumnsFn is a callback wrapper for SchemaColumns
func (rg *WizardResolvable[T]) SchemaColumnsFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// ColumnSpanFixed allows you to set a fixed column span for your layout, as a field's ColumnSpanFixed does. This is for
// the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the
// SchemaColumns methods.
func (rg *WizardResolvable[T]) ColumnSpanFixed(columns int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldutil.ColumnSpanFixed(columns))
	return rg
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (rg *WizardResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return rg
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *WizardResolvable[T]) ColumnSpan(spans map[string]int) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *WizardResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *WizardResolvable[T]) ColumnSpanFull(on ...bool) *WizardResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int(nil))
		return rg
	}
	tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the layout spans the whole grid when it returns true, and
// one column otherwise.
func (rg *WizardResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return rg
}

// Attributes adds custom HTML attributes to the layout's outer element (a tab's
// button, a wizard step's section). A class joins the element's own classes. A
// grid or fieldset keeps an x-data given here; a layout with an Alpine
// component of its own (a card, a repeater, tabs, a wizard) drops it, and
// asserts.
func (rg *WizardResolvable[T]) Attributes(attributes templ.Attributes) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *WizardResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *WizardResolvable[T]) Hidden(on ...bool) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *WizardResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the layout visible. By default, all layouts are visible. See Hidden for the inverse.
func (ir *WizardResolvable[T]) Visible(on ...bool) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *WizardResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// Disabled disables this layout. When a layout is disabled, every form
// component nested underneath it is disabled too (they can not be interacted
// with and are not submitted with the form).
func (ir *WizardResolvable[T]) Disabled(on ...bool) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, len(on) == 0 || on[0])
	return ir
}

// DisabledFn is a callback wrapper for Disabled, resolving the disabled state
// per request. When it resolves true, all descendant components are disabled.
func (ir *WizardResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *WizardResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, value)
	return ir
}

// END GENERATED METHODS
