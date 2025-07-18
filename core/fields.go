package core

func SetDefaultFieldValuesFromMap(fields []ResolvableField, data map[string]string) []ResolvableField {
	for _, field := range fields {
		value, ok := data[field.GetKey()]
		if ok {
			field.ISetDefaultValue(value)
		}
	}
	return fields
}

func SetFieldsDisabled(fields []ResolvableField, disabled bool) []ResolvableField {
	for _, field := range fields {
		field.ISetDisabled(disabled)
	}
	return fields
}
