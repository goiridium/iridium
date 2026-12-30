package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/bootstrap/views/defaults/hooks"
	"github.com/goiridium/iridium/internal/registry"
)

// Change from init to a centralized location to load all the defaults
func RegisterDefaultViews() {
	formViews()
	layoutViews()
	navigationViews()
	widgetViews()
	fieldViews()
	displayFieldViews()
	blockViews()
	staticViews()
	tableViews()
	pageViews()
	exampleViews()
	notificationViews()
	hooks.RegisterHooks()
}

// register registers Iridium's view called name, for the payload its name has.
func register[U any](name views.Name[U], fn func(u U) (templ.Component, error)) {
	registry.RegisterNamedView(string(name), fn)
}
