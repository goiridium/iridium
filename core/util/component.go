package util

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/view/utils"
)

func UnwrapComponent(component templ.Component, err error) templ.Component {
	if err != nil {
		return utils.RenderingError()
	}
	return component
}
