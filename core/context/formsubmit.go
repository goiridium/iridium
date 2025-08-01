package context

import (
	"net/http"
)

type FormSubmitContext[M any] struct {
	Writer     http.ResponseWriter
	Request    *http.Request
	Model      M
	FieldNames []string
}

func (a *FormSubmitContext[M]) HXRedirect(url string) {
	a.Writer.Header().Set("HX-Redirect", url)
}
