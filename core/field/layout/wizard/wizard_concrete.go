package wizard

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

// WizardConcrete is the resolved wizard ready for the view.  Its
// .Fields slice holds *WizardStepConcrete entries — anything else
// shouldn't appear here in well-formed schemas (the resolvable rejects
// non-step children at validation time, but the view treats unknowns
// as inert).
type WizardConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	SkipableBool   bool
	SubmitLabelStr string
	NextLabelStr   string
	BackLabelStr   string
}

func (w *WizardConcrete) Component() templ.Component {
	if w.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.Wizard, w)
}

// GetSteps returns the wizard's children typed as steps.  Non-step
// entries are filtered out so the view doesn't have to type-assert
// inline.
func (w *WizardConcrete) GetSteps() []*WizardStepConcrete {
	out := make([]*WizardStepConcrete, 0, len(w.Fields))
	for _, f := range w.Fields {
		if step, ok := f.(*WizardStepConcrete); ok {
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
	return bootstrap.MustResolveTypedView(views.WizardStep, s)
}

// GetLabel falls back to the step's name when no explicit label was
// set — keeps the header strip from showing blank entries when the
// user only supplied a name.
func (s *WizardStepConcrete) GetLabel() string {
	if s.LabelStr != "" {
		return s.LabelStr
	}
	return s.NameStr
}

func (s *WizardStepConcrete) GetDescription() string { return s.DescriptionStr }
func (s *WizardStepConcrete) GetIcon() *icon.Icon    { return s.IconObj }
