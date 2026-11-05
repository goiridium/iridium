package defaults

import "github.com/iridiumgo/iridium/bootstrap/views/defaults/hooks"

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
