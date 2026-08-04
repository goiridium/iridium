package ctxPanel

import (
	"net/http"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/internal/routeparam"
)

type PanelPage struct {
	context.Context
}

func NewPanelPageContext(request *http.Request, writer http.ResponseWriter) *PanelPage {
	return &PanelPage{
		Context: context.NewContext(request, writer),
	}
}

type PanelPageRecord[T core.Model] struct {
	*PanelPage
	Model          *T
	RecordParamStr string
}

// GetModel will return a model ptr and boolean to indicate if the model is non-null.
func (p *PanelPageRecord[T]) GetModel() (model *T, ok bool) {
	ok = p.Model != nil
	model = p.Model
	return
}

func NewPanelPageRecordContext[T core.Model](request *http.Request, writer http.ResponseWriter, model *T) *PanelPageRecord[T] {
	return &PanelPageRecord[T]{
		PanelPage:      NewPanelPageContext(request, writer),
		Model:          model,
		RecordParamStr: "id",
	}
}

func (p *PanelPageRecord[T]) GetRecordID() string {
	return p.Request.PathValue(p.RecordParamStr)
}

func (p *PanelPageRecord[T]) GetRouteValue(name string) string {
	if name == p.RecordParamStr {
		return p.GetRecordID()
	}
	return p.Context.GetRouteValue(name)
}

// Param returns a route value, including the page's configured record target.
func (p *PanelPageRecord[T]) Param(name string) string {
	return p.GetRouteValue(name)
}

// IntParam validates a bounded integer route value.
func (p *PanelPageRecord[T]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, p.Param(name), minValue, maxValue)
}
