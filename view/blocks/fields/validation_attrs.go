package fields

import (
	"strings"

	"github.com/a-h/templ"
)

type validatedField interface {
	GetID() string
	GetValidationMessages() []string
}

// ValidationMessageID is the id of the element holding a field's validation
// messages, which its control names in aria-describedby.
func ValidationMessageID(fieldID string) string {
	if fieldID == "" {
		return ""
	}
	return fieldID + "-error"
}

// validationAttrs marks the control of a field with validation messages as
// invalid and ties the messages to it, so assistive technology announces
// them with the control.
func validationAttrs(field validatedField) templ.Attributes {
	id := ValidationMessageID(field.GetID())
	if id == "" || len(field.GetValidationMessages()) == 0 {
		return nil
	}
	return templ.Attributes{"aria-invalid": "true", "aria-describedby": id}
}

// withValidationAttrs returns attrs with the field's validation attributes
// added, keeping any aria-describedby the attributes already name. attrs is
// copied, never changed: attribute maps can be shared between renders.
func withValidationAttrs(field validatedField, attrs templ.Attributes) templ.Attributes {
	extra := validationAttrs(field)
	if extra == nil {
		return attrs
	}
	merged := make(templ.Attributes, len(attrs)+len(extra))
	for key, value := range attrs {
		merged[key] = value
	}
	if existing, ok := attrs["aria-describedby"].(string); ok && strings.TrimSpace(existing) != "" {
		extra["aria-describedby"] = strings.TrimSpace(existing) + " " + extra["aria-describedby"].(string)
	}
	for key, value := range extra {
		merged[key] = value
	}
	return merged
}

// controlAttrs returns the attributes of a field's control: its own, in attrs,
// with a name when it has no label and with its validation state.
func controlAttrs(field interface {
	validatedField
	namedField
}, attrs templ.Attributes) templ.Attributes {
	return withValidationAttrs(field, withName(field, attrs))
}
