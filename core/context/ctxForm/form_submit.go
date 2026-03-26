package ctxForm

import (
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

// FormSubmit is the context for a form submission.
// On certain pages, namely edit, or view it can retrieve the current record and inject it into *M based on the forms model driver.
// This does not occur on the create page (for example), as the model is not yet created, and hence a null check is required by the end user.
type FormSubmit[M core.Model] struct {
	context.Context
	Model     *M
	Operation enum.FormOperation
	TargetId  string
	Driver    driver.IDriver[M]
	Data      url.Values
}

func NewFormSubmitContext[M core.Model](request *http.Request, writer http.ResponseWriter, model *M, operation enum.FormOperation, dr driver.IDriver[M]) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:   context.NewContext(request, writer),
		Model:     model,
		Operation: operation,
		Driver:    dr,
	}
}
func NewFormSubmitContextWithTargetId[M core.Model](request *http.Request, writer http.ResponseWriter, model *M, operation enum.FormOperation, targetId string, dr driver.IDriver[M]) *FormSubmit[M] {
	return &FormSubmit[M]{
		Context:   context.NewContext(request, writer),
		Model:     model,
		Operation: operation,
		TargetId:  targetId,
		Driver:    dr,
	}
}

// GetSlugId returns the target record ID so that IdSlugResolver correctly
// substitutes {id} in form action / live routes for record-level forms
// (edit, view).  Without this override the embedded context.Context always
// returns "0", resulting in broken hx-post attributes on edit forms.
func (fs *FormSubmit[M]) GetSlugId() string {
	return fs.TargetId
}
