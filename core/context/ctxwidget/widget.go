package ctxwidget

import (
	"net/http"

	"github.com/goiridium/iridium/core/context/ctxbase"
)

type Widget struct {
	ctxbase.Context
}

func NewWidgetContext(request *http.Request, writer http.ResponseWriter) *Widget {
	return &Widget{
		Context: ctxbase.NewContext(request, writer),
	}
}
