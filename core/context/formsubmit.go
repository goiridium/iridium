package context

import "github.com/asosick/iridium/core/enum"

type FormSubmitContext[M any] struct {
	Context
	Model      M
	Form       M
	FieldNames []string
	Operation  enum.FormOperation
}
