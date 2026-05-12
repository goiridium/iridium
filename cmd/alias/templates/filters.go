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
func TextFilter(name string) *filter.TextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// TimeFilter is a date / date-time picker.
func TimeFilter(name string) *filter.TimeFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTimeFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// TabFilter is a row of mutually-exclusive tab buttons. 
// Usually place .AboveTable().
func TabFilter(name string) *filter.TabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// SwitchFilter is a single boolean toggle filter.
func SwitchFilter(name string) *filter.SwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// SelectFilter is a dropdown; single or multi-select via .Multiple().
func SelectFilter(name string) *filter.SelectFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSelectFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}
`
