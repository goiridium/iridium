package templates

var FilterAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table/filter",
}

var FilterAliasTemplate = `
/*###########*/
/*# Filters #*/
/*###########*/
// Filters narrow the rows shown in a table.  Each filter type comes with
// its own UI affordance (text input, date picker, tab strip, etc.) and
// a Query callback that translates the filter's value into a driver-
// specific predicate.  Pass them to a table via .Filters(...).

// TextFilter is a free-form text input - debounced, runs Query on every
// change. 
func TextFilter(name string) *filter.TextFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTextFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// TimeFilter is a date / date-time picker.
func TimeFilter(name string) *filter.TimeFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTimeFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// TabFilter is a row of mutually-exclusive tab buttons.
// Usually place .AboveTable().
func TabFilter(name string) *filter.TabFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTabFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// SwitchFilter is a single boolean toggle filter.
func SwitchFilter(name string) *filter.SwitchFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSwitchFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// SelectFilter is a dropdown; single or multi-select via .Multiple().
func SelectFilter(name string) *filter.SelectFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSelectFilterResolvable[{{.QualifiedTypeName}}, {{.Option3}}](name)
}
`
