package ctxpanel

import (
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/internal/routeparam"
)

type PanelPage struct {
	ctxbase.Context
}

func NewPanelPageContext(request *http.Request, writer http.ResponseWriter) *PanelPage {
	return &PanelPage{
		Context: ctxbase.NewContext(request, writer),
	}
}

type PanelPageRecord[T core.Model] struct {
	*PanelPage
	Model          *T
	RecordParamStr string
}

// GetRequest returns the request of the record's page, or nil for a context
// built without one: the page's own GetRequest would panic on it.
func (p *PanelPageRecord[T]) GetRequest() *http.Request {
	if p == nil || p.PanelPage == nil {
		return nil
	}
	return p.PanelPage.GetRequest()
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

// Param returns a route value, including the page's configured record target.
func (p *PanelPageRecord[T]) Param(name string) string {
	if name == p.RecordParamStr {
		return p.GetRecordID()
	}
	return p.Context.Param(name)
}

// IntParam validates a bounded integer route value.
func (p *PanelPageRecord[T]) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, p.Param(name), minValue, maxValue)
}
