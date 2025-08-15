package resource

import (
	"github.com/asosick/iridium/core/resource"
	"github.com/asosick/iridium/network/wrapper"
)

func SetupResourceRoutes[T any](resource resource.Resource[T], mux wrapper.Mux) resource.Resource[T] {
	for _, action := range resource.GetHeaderActions() {
		route := action.GetSlug()
		mux.HandleFunc(route, action.HandleRegisterFunc)
	}

	for _, page := range resource.GetPages() {
		page.RegisterRoutes(mux)
	}
	return resource
}
