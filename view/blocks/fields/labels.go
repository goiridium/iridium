package fields

import (
	"maps"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/words"
)

// LabelID is the id of a field's label. Controls the label can't point at
// with for (the custom select's trigger, the file upload, a repeater's group)
// name it in aria-labelledby instead.
func LabelID(fieldID string) string {
	if fieldID == "" {
		return ""
	}
	return fieldID + "-label"
}

// LabelTargeter is implemented by field views whose control isn't a labelable
// element carrying the field's id. LabelTargetID returns the id the label's
// for should name, or "" for none.
type LabelTargeter interface {
	LabelTargetID() string
}

func labelTarget(field ViewFormField) string {
	if targeter, ok := field.(LabelTargeter); ok {
		return targeter.LabelTargetID()
	}
	return field.GetID()
}

// LabelTargetID: the select's field id is on a hidden input, which a label
// can't activate; its trigger names the label in aria-labelledby.
func (s *Select) LabelTargetID() string {
	return ""
}

// nameAttributes are the attributes that name a control. An app can set one in
// the Attributes of a field without a label.
var nameAttributes = []string{"aria-label", "aria-labelledby"}

type namedField interface {
	GetName() string
	GetLabel() string
}

// withName returns attrs with a name for the control of a field that shows no
// label: the field's name in words, as its default label is. A name already in
// attrs stays. attrs is copied, never changed.
func withName(field namedField, attrs templ.Attributes) templ.Attributes {
	if field.GetLabel() != "" {
		return attrs
	}
	for _, key := range nameAttributes {
		if _, named := attrs[key]; named {
			return attrs
		}
	}
	named := make(templ.Attributes, len(attrs)+1)
	maps.Copy(named, attrs)
	named["aria-label"] = words.Label(field.GetName())
	return named
}
