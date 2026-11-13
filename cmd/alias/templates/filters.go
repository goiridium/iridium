package templates

var FilterAliasImportTemplate = []string{
	"github.com/goiridium/iridium/core/table/filters",
}

var FilterAliasTemplate = `
/*###########*/
/*# Filters #*/
/*###########*/
// Filters describe the UI state used to narrow table rows. The active driver
// translates their names and values into its own query operations.

// TextFilter is a free-form text input that updates the table query as it changes.
func TextFilter(name string) *filters.TextFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewTextFilterResolvable[{{.QualifiedTypeName}}](name)
}

// TimeFilter is a date / date-time picker.
func TimeFilter(name string) *filters.TimeFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewTimeFilterResolvable[{{.QualifiedTypeName}}](name)
}

// TabFilter is a row of mutually-exclusive tab buttons.
// Usually place .AboveTable().
func TabFilter(name string) *filters.TabFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewTabFilterResolvable[{{.QualifiedTypeName}}](name)
}

// SwitchFilter is a single boolean toggle filter.
func SwitchFilter(name string) *filters.SwitchFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewSwitchFilterResolvable[{{.QualifiedTypeName}}](name)
}

// SelectFilter is a dropdown; single or multi-select via .Multiple().
func SelectFilter(name string) *filters.SelectFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewSelectFilterResolvable[{{.QualifiedTypeName}}](name)
}
`
