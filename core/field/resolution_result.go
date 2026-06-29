package field

import "github.com/iridiumgo/iridium/core/collections"

type FormResolutionResult struct {
	Fields              []IField
	FieldsMap           map[string]IField
	AllValidationPassed bool
	// TouchedFields keeps track of fields the user changed during this form resolution.
	TouchedFields collections.Set[string]
}

func (frr *FormResolutionResult) GetValidFields() collections.Set[string] {
	set := collections.SetOf[string]()
	for key, field := range frr.FieldsMap {
		if !field.IsDisabled() && !field.IsHidden() && !field.HasFailedValidation() && (!field.IsReadOnly() || field.IsDehydrated()) {
			set.Add(key)
		}
	}
	return set
}
