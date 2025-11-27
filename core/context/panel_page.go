package context

import "net/http"
import "github.com/iridiumgo/iridium/core"

type PanelPageContext struct {
	Context
}

func NewPanelPageContext(request *http.Request, writer http.ResponseWriter) *PanelPageContext {
	return &PanelPageContext{
		Context: NewContext(request, writer),
	}
}

type PanelPageRecordContext[T core.Model] struct {
	*PanelPageContext
	Model *T
}

// GetModel will return a model ptr and boolean to indicate if the model is non-null.
func (p *PanelPageRecordContext[T]) GetModel() (model *T, ok bool) {
	ok = p.Model != nil
	model = p.Model
	return
}

func NewPanelPageRecordContext[T core.Model](request *http.Request, writer http.ResponseWriter, model *T) *PanelPageRecordContext[T] {
	return &PanelPageRecordContext[T]{
		PanelPageContext: NewPanelPageContext(request, writer),
		Model:            model,
	}
}
