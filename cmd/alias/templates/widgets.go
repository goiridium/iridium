package templates

var WidgetImportTemplate = []string{
	`widgetTable "github.com/iridiumgo/iridium/core/widget/table"`,
}

var WidgetAliasTemplate = `
// TableWidget creates a new widget based on your supplied table definition.
// The slug is the relative slug based on the current page. For example, a page at /admin/appointments
// with a table widget with slug "my-widget", will have its routes registered at /admin/appointments/my-widgets/**
func TableWidget(slug string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *widgetTable.TableWidgetResolvable[{{.QualifiedTypeName}}] {
	return widgetTable.NewResolvableTableWidget(slug, t)
}

// StatWidget
func StatWidget(slug string) *stats.StatsWidgetResolvable{
	return stats.NewStatsWidgetResolvable(slug)
}
`
