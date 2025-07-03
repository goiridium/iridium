package components

import "github.com/a-h/templ"

type IComponent interface {
	Component() templ.Component
	Render() templ.Component
}

type ITableComponent interface {
	IComponent
}

type IFormComponent interface {
	IComponent
}
