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

// TextFilter is a free-form text input — debounced, runs Query on every
// change.  The most flexible filter; pair with .Pinned() to keep it
// inline with the table's search bar.
func TextFilter(name string) *filter.TextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// TimeFilter is a date / date-time picker.  Use .Range() for between-
// dates filtering, .HasTime() to include time-of-day in the picker.
func TimeFilter(name string) *filter.TimeFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTimeFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// TabFilter is a row of mutually-exclusive tab buttons.  Use for
// low-cardinality state toggles (status, role, archived/active) where
// the user wants to switch between "kinds of rows" with one click.
// Place it .AboveTable() — that's its idiomatic position.
func TabFilter(name string) *filter.TabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// SwitchFilter is a single boolean toggle.  Use for "show only X" type
// predicates (e.g. "Show only my records", "Hide archived").
func SwitchFilter(name string) *filter.SwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

// SelectFilter is a dropdown — single or multi-select via .Multiple().
// Use when the option set is too large for tabs but is enumerable up
// front; for free-form text use TextFilter instead.
func SelectFilter(name string) *filter.SelectFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSelectFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}
`
