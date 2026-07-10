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
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/tools"
)

// WizardResolvable is the wizard container.  It accepts a list of step
// children via Schema(...) — each child must be a *WizardStepResolvable.
// Other field types as direct children are not supported (they'd render
// alongside step navigation in undefined ways).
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

// Schema declares the wizard's steps.  Each child should be a
// *WizardStepResolvable[T] — anything else gets rendered but won't
// participate in the step navigation.  Order is the user-facing
// step order (left-to-right in the header strip).
func (w *WizardResolvable[T]) Schema(steps ...field.IFormFieldResolvable[T]) *WizardResolvable[T] {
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

// BackLabel overrides the text on the Back button.  Defaults to "Back".
func (w *WizardResolvable[T]) BackLabel(label string) *WizardResolvable[T] {
	tools.SetFieldValue(&w.BackLabelStr, label)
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

// ColumnSpanFull makes the wizard span the full width of its parent
// grid — almost always what you want, since wizards take the whole
// form area by convention.
func (w *WizardResolvable[T]) ColumnSpanFull() *WizardResolvable[T] {
	tools.SetFieldValue(&w.ColumnSpanMap, map[string]int{})
	return w
}

// SchemaColumnsFixed sets a fixed column count for the inner grid
// inside each step.  Forwarded to the BaseFormFieldLayoutResolvable.
func (w *WizardResolvable[T]) SchemaColumnsFixed(columns int) *WizardResolvable[T] {
	tools.SetFieldValue(&w.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldUtil.ColumnSpanFixed(columns))
	return w
}
