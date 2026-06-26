package wizard

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/tools"
)

// WizardStepResolvable is a single step inside a Wizard.  Each step
// has its own .Schema(...) of fields and a header marker (label,
// icon, optional description) shown in the wizard's step strip.
//
// Steps are rendered as siblings of the wizard's nav strip; only one
// step is visible at a time client-side.  All step fields participate
// in the same form lifecycle — submitting the wizard posts every
// field across every step, so step boundaries are presentational only.
type WizardStepResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	LabelStr       tools.Resolvable[*ctxForm.Field[T], string]
	DescriptionStr tools.Resolvable[*ctxForm.Field[T], string]
	IconObj        tools.Resolvable[*ctxForm.Field[T], *icon.Icon]
}

func NewWizardStepResolvable[T core.Model](name string) *WizardStepResolvable[T] {
	RegisterWizardStepResolvers[T]()
	return &WizardStepResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
	}
}

// Label sets the human-readable name of this step in the header strip.
// Defaults to the step's name argument when empty.
func (s *WizardStepResolvable[T]) Label(label string) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.LabelStr, label)
	return s
}

// LabelFn is the per-request variant of Label.
func (s *WizardStepResolvable[T]) LabelFn(fn func(ctx *ctxForm.Field[T]) string) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.LabelStr, fn)
	return s
}

// Description adds a small subtitle under the step label in the
// header.  Useful for telling users what the step is for at a glance
// without making them click into it.
func (s *WizardStepResolvable[T]) Description(description string) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.DescriptionStr, description)
	return s
}

// DescriptionFn is the per-request variant of Description.
func (s *WizardStepResolvable[T]) DescriptionFn(fn func(ctx *ctxForm.Field[T]) string) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.DescriptionStr, fn)
	return s
}

// Icon sets a leading icon shown in the step's marker — both as a
// visual aid in the header strip and in the marker circle.
func (s *WizardStepResolvable[T]) Icon(i *icon.Icon) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.IconObj, i)
	return s
}

// IconFn is the per-request variant of Icon.
func (s *WizardStepResolvable[T]) IconFn(fn func(ctx *ctxForm.Field[T]) *icon.Icon) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.IconObj, fn)
	return s
}

// Schema declares the fields shown when this step is the active one.
// Mix any normal form fields and layouts in here — they're part of
// the same form lifecycle as the rest of the wizard.
func (s *WizardStepResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *WizardStepResolvable[T] {
	s.SetSchemaArr(fields)
	return s
}

// SchemaColumnsFixed sets a fixed column count for the grid inside
// this step.  Step-local — different steps can have different column
// layouts (a wide review step, a narrow input step, etc.).
func (s *WizardStepResolvable[T]) SchemaColumnsFixed(columns int) *WizardStepResolvable[T] {
	tools.SetFieldValue(&s.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldUtil.ColumnSpanFixed(columns))
	return s
}

func (s *WizardStepResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*WizardStepResolvable[T], *WizardStepConcrete, *ctxForm.Field[T]](
		ctx, resolvers.WizardStepResolver, s,
	)
}

func (s *WizardStepResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &WizardStepResolvable[T]{
		BaseFormFieldLayoutResolvable: s.BaseFormFieldLayoutResolvable.Copy(),
		LabelStr:                      s.LabelStr,
		DescriptionStr:                s.DescriptionStr,
		IconObj:                       s.IconObj,
	}
}
