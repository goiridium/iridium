package core

import "iridium/core/context"

func SetDefaultFieldValuesFromMap[T any](fields []ResolvableField[context.FieldContext[T]], data map[string]string) []ResolvableField[context.FieldContext[T]] {
	for _, field := range fields {
		value, ok := data[field.GetKey()]
		if ok {
			field.ISetDefaultValue(value)
		}
	}
	return fields
}

func SetFieldsDisabled[T any](fields []ResolvableField[context.FieldContext[T]], disabled bool) []ResolvableField[context.FieldContext[T]] {
	for _, field := range fields {
		field.ISetDisabled(disabled)
	}
	return fields
}
