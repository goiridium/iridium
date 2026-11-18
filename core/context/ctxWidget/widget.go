package ctxWidget

import (
	"net/http"

	"github.com/goiridium/iridium/core/context/ctxBase"
)

type Widget struct {
	ctxBase.Context
}

func NewWidgetContext(request *http.Request, writer http.ResponseWriter) *Widget {
	return &Widget{
		Context: ctxBase.NewContext(request, writer),
	}
}
