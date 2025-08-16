package widget

import "github.com/a-h/templ"

type Widget interface {
	GetName() string
	Component() templ.Component
}

type BaseWidget struct {
	Name string
}
