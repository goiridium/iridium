package ctxWidget

import (
	"net/http"

	"github.com/goiridium/iridium/core/context"
)

type Widget struct {
	context.Context
}

func NewWidgetContext(request *http.Request, writer http.ResponseWriter) *Widget {
	return &Widget{
		Context: context.NewContext(request, writer),
	}
}
