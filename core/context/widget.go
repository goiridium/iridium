package context

import "net/http"

type WidgetContext struct {
	Context
}

func NewWidgetContext(request *http.Request, writer http.ResponseWriter) *WidgetContext {
	return &WidgetContext{
		Context: NewContext(request, writer),
	}
}
