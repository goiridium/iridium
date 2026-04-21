package defaults

// Change from init to a centralized location to load all the defaults
func RegisterDefaultViews() {
	actionViews()
	formViews()
	layoutViews()
	navigationViews()
	widgetViews()
	fieldViews()
	blockViews()
	staticViews()
	tableViews()
	pageViews()
	exampleViews()
	notificationViews()
	registerHooks()
}
