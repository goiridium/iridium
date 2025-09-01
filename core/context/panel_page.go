package context

import "net/http"

type PanelPageContext struct {
	Context
}

func NewPanelPageContext(request *http.Request, writer http.ResponseWriter) *PanelPageContext {
	return &PanelPageContext{
		Context: NewContext(request, writer),
	}
}
