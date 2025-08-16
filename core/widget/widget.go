package widget

import (
	"github.com/asosick/iridium/network/wrapper"
	"github.com/asosick/iridium/view/widgets"
	"net/http"
)

type Widget interface {
	GetSlug() string
	GetName() string
	RegisterRoutes(mux wrapper.Mux)
}

type BaseWidget struct {
	Slug string
	Name string
}

func (bw *BaseWidget) GetName() string {
	return bw.Name
}
