package context

import (
	"github.com/asosick/iridium/core/enum"
	"net/http"
)

type FormSubmitContext[M any] struct {
	Context
	Model     *M
	Operation enum.FormOperation
}

func NewFormSubmitContext[M any](request *http.Request, writer http.ResponseWriter, model *M, operation enum.FormOperation) *FormSubmitContext[M] {
	return &FormSubmitContext[M]{
		Context:   NewContext(request, writer),
		Model:     model,
		Operation: operation,
	}
}
