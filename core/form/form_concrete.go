package form

import (
	"iridium/core/action"
	"iridium/core/field"
)

type ConcreteForm[T any] struct {
	Fields  []field.Field
	Actions []action.ResolvableAction[T] // Convert to actual concrete actions when refactored properly.
}
