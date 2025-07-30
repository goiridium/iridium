package page

import "github.com/a-h/templ"

type RawPage struct {
	BasePage
	BaseComponent templ.Component
}

func (cp *RawPage) SetComponent(component templ.Component) {
	cp.BaseComponent = component
}

func (cp *RawPage) Component() templ.Component {
	return cp.BaseComponent
}
