package formstate

// ValidateSubmittedValues applies the request bounds to the ordinary complete
// control map before a form lifecycle can copy any browser value into draft
// state. It intentionally does not decide whether a control is authorised;
// the authenticated submission contract owns that decision. Nor does it refuse
// a value for its length (Limits.TooLong): only that value's field is refused,
// not the form.
func ValidateSubmittedValues(values map[string][]string, limits Limits) error {
	limits = limits.withDefaults()
	if len(values) > limits.MaxFields {
		return ErrTooLarge
	}
	for name, items := range values {
		if len(name) > limits.MaxStringBytes {
			return ErrTooLarge
		}
		if err := validateString(name, limits.MaxStringBytes); err != nil {
			return err
		}
		if len(items) > limits.MaxValuesPerField {
			return ErrTooLarge
		}
		for _, item := range items {
			if err := validateString(item, 0); err != nil {
				return err
			}
		}
	}
	return nil
}
