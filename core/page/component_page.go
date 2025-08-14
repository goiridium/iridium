package page

import (
	"github.com/a-h/templ"
)

type ComponentPage struct {
	BasePage
	BaseComponent templ.Component
}

func (cp *ComponentPage) SetComponent(component templ.Component) {
	cp.BaseComponent = component
}

func (cp *ComponentPage) Component() templ.Component {
	return cp.BaseComponent
}
