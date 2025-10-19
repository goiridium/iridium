package defaults

// Change from init to a centralized location to load all the defaults
func init() {
	actionViews()
	formViews()
	layoutViews()
	navigationViews()
	widgetViews()
	fieldViews()
	fieldsetViews()
	blockViews()
}
