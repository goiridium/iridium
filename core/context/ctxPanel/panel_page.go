package ctxPanel

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/context"
)
import "github.com/iridiumgo/iridium/core"

type PanelPage struct {
	context.Context
}

func NewPanelPageContext(request *http.Request, writer http.ResponseWriter) *PanelPage {
	return &PanelPage{
		Context: context.NewContext(request, writer),
	}
}

type PanelPageRecordContext[T core.Model] struct {
	*PanelPage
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
		PanelPage: NewPanelPageContext(request, writer),
		Model:     model,
	}
}

func (p *PanelPageRecordContext[T]) GetSlugId() string {
	return p.Request.PathValue("id")
}
