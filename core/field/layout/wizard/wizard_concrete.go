package wizard

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/internal/words"
)

// WizardConcrete is the resolved wizard ready for the view.  Its
// .Fields slice holds *WizardStepConcrete entries (WizardResolvable.Schema
// rejects any other child).
type WizardConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	SkippableBool  bool
	SubmitLabelStr string
	NextLabelStr   string
	BackLabelStr   string
}

func (w *WizardConcrete) Component() templ.Component {
	if w.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.Wizard, w)
}

// ShowsFormSubmit marks a wizard as a layout that can show the form's submit
// (blocks.ISubmitLayout).
func (w *WizardConcrete) ShowsFormSubmit() {}

// GetSteps returns the wizard's visible children typed as steps.  Non-step
// entries are filtered out so the view doesn't have to type-assert
// inline, and a hidden step is left out of the step list altogether. A step
// without SchemaColumns of its own takes the wizard's.
func (w *WizardConcrete) GetSteps() []*WizardStepConcrete {
	out := make([]*WizardStepConcrete, 0, len(w.Fields))
	for _, f := range w.Fields {
		if step, ok := f.(*WizardStepConcrete); ok && !step.HiddenBool {
			// The wizard's SchemaColumns lay out every step that sets none.
			if len(step.GridColumnMap) == 0 && len(w.GridColumnMap) > 0 {
				step.GridColumnMap = w.GridColumnMap
			}
			out = append(out, step)
		}
	}
	return out
}

// WizardStepConcrete is the resolved form of a single wizard step —
// its label, optional description and icon for the header marker,
// plus the inner form fields that render when the step is active.
type WizardStepConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	LabelStr       string
	DescriptionStr string
	IconObj        *icon.Icon
}

func (s *WizardStepConcrete) Component() templ.Component {
	if s.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.WizardStep, s)
}

// GetLabel falls back to the step's name in words when no explicit label
// was set, so the header strip has no blank entries.
func (s *WizardStepConcrete) GetLabel() string {
	if s.LabelStr != "" {
		return s.LabelStr
	}
	return words.Label(s.NameStr)
}

func (s *WizardStepConcrete) GetDescription() string { return s.DescriptionStr }
func (s *WizardStepConcrete) GetIcon() *icon.Icon    { return s.IconObj }
