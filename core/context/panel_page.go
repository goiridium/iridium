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

type PanelPageRecordContext[T any] struct {
	*PanelPageContext
	Model *T
}

func NewPanelPageRecordContext[T any](request *http.Request, writer http.ResponseWriter, model *T) *PanelPageRecordContext[T] {
	return &PanelPageRecordContext[T]{
		PanelPageContext: *NewPanelPageContext(request, writer),
		Model:            model,
	}
}
