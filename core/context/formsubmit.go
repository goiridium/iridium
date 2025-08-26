package context

import (
	"github.com/asosick/iridium/core/enum"
	"net/http"
)

type FormSubmitContext[M any] struct {
	Context
	Model      M
	Form       M
	FieldNames []string
	Operation  enum.FormOperation
}

func NewFormSubmitContext[M any](request *http.Request, writer http.ResponseWriter) *FormSubmitContext[M] {
	return &FormSubmitContext[M]{
		Context: NewContext(request, writer),
	}
}
