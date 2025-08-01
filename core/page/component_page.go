package page

import (
	"github.com/a-h/templ"
	"net/http"
)

type ComponentPage struct {
	BasePage
	BaseComponent templ.Component
}

func (cp *ComponentPage) SetComponent(component templ.Component) {
	cp.BaseComponent = component
}

func (cp *ComponentPage) Component(writer http.ResponseWriter, req *http.Request) templ.Component {
	return cp.BaseComponent
}
