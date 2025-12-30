package context

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

// FormSubmitContext is the context for a form submission.
// On certain pages, namely edit, or view it can retrieve the current record and inject it into *M based on the forms model driver.
// This does not occur on the create page (for example), as the model is not yet created, and hence a null check is required by the end user.
type FormSubmitContext[M core.Model] struct {
	Context
	Model     *M
	Operation enum.FormOperation
	TargetId  string
	Driver    *driver.IDriver[M]
}

func NewFormSubmitContext[M core.Model](request *http.Request, writer http.ResponseWriter, model *M, operation enum.FormOperation) *FormSubmitContext[M] {
	return &FormSubmitContext[M]{
		Context:   NewContext(request, writer),
		Model:     model,
		Operation: operation,
	}
}
func NewFormSubmitContextWithTargetId[M core.Model](request *http.Request, writer http.ResponseWriter, model *M, operation enum.FormOperation, targetId string) *FormSubmitContext[M] {
	return &FormSubmitContext[M]{
		Context:   NewContext(request, writer),
		Model:     model,
		Operation: operation,
		TargetId:  targetId,
	}
}
