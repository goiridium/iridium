package templates

var FilterAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table/filter",
}

var FilterAliasTemplate = `
/*###########*/
/*# Filters #*/
/*###########*/
// Filters describe the UI state used to narrow table rows. The active driver
// translates their names and values into its own query operations.

// TextFilter is a free-form text input that updates the table query as it changes.
func TextFilter(name string) *filter.TextFilterResolvable[{{.QualifiedTypeName}}] {
	return filter.NewTextFilterResolvable[{{.QualifiedTypeName}}](name)
}

// TimeFilter is a date / date-time picker.
func TimeFilter(name string) *filter.TimeFilterResolvable[{{.QualifiedTypeName}}] {
	return filter.NewTimeFilterResolvable[{{.QualifiedTypeName}}](name)
}

// TabFilter is a row of mutually-exclusive tab buttons.
// Usually place .AboveTable().
func TabFilter(name string) *filter.TabFilterResolvable[{{.QualifiedTypeName}}] {
	return filter.NewTabFilterResolvable[{{.QualifiedTypeName}}](name)
}

// SwitchFilter is a single boolean toggle filter.
func SwitchFilter(name string) *filter.SwitchFilterResolvable[{{.QualifiedTypeName}}] {
	return filter.NewSwitchFilterResolvable[{{.QualifiedTypeName}}](name)
}

// SelectFilter is a dropdown; single or multi-select via .Multiple().
func SelectFilter(name string) *filter.SelectFilterResolvable[{{.QualifiedTypeName}}] {
	return filter.NewSelectFilterResolvable[{{.QualifiedTypeName}}](name)
}
`
