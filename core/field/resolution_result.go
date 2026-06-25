package field

import "github.com/iridiumgo/iridium/core/collections"

type FormResolutionResult struct {
	Fields              []IField
	FieldsMap           map[string]IField
	AllValidationPassed bool
	// TouchedFields keeps track of which fields where touched during the form resolution by
	// Iridium itself. Meaning fields along an AfterStateUpdated chain that were not directly interacted with by the user.
	// These then must be added to the list of touched fields by the user and Iridium before rendering out the final form.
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
