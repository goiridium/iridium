package fields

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
