package templates

var FilterAliasImportTemplate = []string{
	"github.com/goiridium/iridium/core/ref",
	"github.com/goiridium/iridium/core/table/filters",
}

var FilterAliasTemplate = `
/*###########*/
/*# Filters #*/
/*###########*/
// Filters describe the UI state used to narrow table rows. The active driver
// translates their names and values into its own query operations.

// TextFilter is a free-form text input that updates the table query as it changes.
func TextFilter[K {{.Key}}](name K) *filters.TextFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewText[{{.QualifiedTypeName}}](name)
}

// TimeFilter is a date / date-time picker.
func TimeFilter[K {{.Key}}](name K) *filters.TimeFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewTime[{{.QualifiedTypeName}}](name)
}

// TabFilter is a row of mutually-exclusive tab buttons.
// Usually place .AboveTable().
func TabFilter[K {{.Key}}](name K) *filters.TabFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewTab[{{.QualifiedTypeName}}](name)
}

// SwitchFilter is a single boolean toggle filter.
func SwitchFilter[K {{.Key}}](name K) *filters.SwitchFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewSwitch[{{.QualifiedTypeName}}](name)
}

// SelectFilter is a dropdown; single or multi-select via .Multiple().
func SelectFilter[K {{.Key}}](name K) *filters.SelectFilterResolvable[{{.QualifiedTypeName}}] {
	return filters.NewSelect[{{.QualifiedTypeName}}](name)
}
`
