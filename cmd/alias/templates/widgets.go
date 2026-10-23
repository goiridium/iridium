package templates

var WidgetImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table",
	`widgetTable "github.com/iridiumgo/iridium/core/widget/table"`,
	`github.com/iridiumgo/iridium/core/widget/stats`,
}

var WidgetAliasTemplate = `
// TableWidget creates a new widget based on your supplied table definition.
// The slug is the relative slug based on the current page. For example, a page at /admin/appointments
// with a table widget with slug "my-widget", will have its routes registered at /admin/appointments/my-widgets/**
func TableWidget(slug string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *widgetTable.TableWidgetResolvable[{{.QualifiedTypeName}}] {
	batch.RegisterTableViews[{{.QualifiedTypeName}}]()
	return widgetTable.NewTableWidgetResolvable(slug, t)
}

// StatWidget creates a new basic statistics widget. You can provide a list of Stats via the Stats
// method.
func StatWidget(slug string) *stats.StatsWidgetResolvable{
	return stats.NewStatsWidgetResolvable(slug)
}
// Stat is a particular stat that is attached to a StatWidget inside that Widget's Stats method.
func Stat(name string) *stats.StatResolvable{
	return stats.NewStatResolvable(name)
}
`
