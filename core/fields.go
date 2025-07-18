package core

func SetDefaultFieldValuesFromMap(fields []Field, data map[string]string) []Field {
	for _, field := range fields {
		value, ok := data[field.GetName()]
		if ok {
			field.SetDefaultValue(value)
		}
	}
	return fields
}

func SetFieldsDisabled(fields []Field, disabled bool) []Field {
	for _, field := range fields {
		field.SetDisabled(disabled)
	}
	return fields
}
