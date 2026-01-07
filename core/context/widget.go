package context

import "net/http"

type Widget struct {
	Context
}

func NewWidgetContext(request *http.Request, writer http.ResponseWriter) *Widget {
	return &Widget{
		Context: NewContext(request, writer),
	}
}
