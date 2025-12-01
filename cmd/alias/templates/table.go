package templates

var TableAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/context",
	"github.com/iridiumgo/iridium/core/table",
	`tableComponents "github.com/iridiumgo/iridium/core/table/column/components"`,
	"github.com/iridiumgo/iridium/core/table/action",
	"github.com/iridiumgo/iridium/core/driver",
}

var TableAliasTemplate = `
type {{.TypeName}}Table = table.TableDefinition[{{.QualifiedTypeName}}]
type TableCellContext = *context.TableCellContext[{{.QualifiedTypeName}}]

func Table(route string, driver driver.IDriver[{{.QualifiedTypeName}}]) *table.TableDefinition[{{.QualifiedTypeName}}] {
	return table.NewTable[{{.QualifiedTypeName}}](driver)
}


// Columns

func TextColumn(name string) *tableComponents.TextColumnResolvable[{{.QualifiedTypeName}}]{
	return tableComponents.NewTextColumnResolvable[{{.QualifiedTypeName}}](name)
}

func BadgeColumn(name string) *tableComponents.BadgeColumnResolvable[{{.QualifiedTypeName}}]{
	return tableComponents.NewBadgeColumnResolvable[{{.QualifiedTypeName}}](name)
}

func ImageColumn(name string) *tableComponents.ImageColumnResolvable[{{.QualifiedTypeName}}]{
	return tableComponents.NewImageColumnResolvable[{{.QualifiedTypeName}}](name)
}

func IconColumn(name string) *tableComponents.IconColumnResolvable[{{.QualifiedTypeName}}]{
	return tableComponents.NewIconColumnResolvable[{{.QualifiedTypeName}}](name)
}

func CustomColumn(name string) *tableComponents.CustomColumnResolvable[{{.QualifiedTypeName}}]{
	return tableComponents.NewCustomColumnResolvable[{{.QualifiedTypeName}}](name)
}

// Table Actions
func BulkAction(name string) *action.BulkActionResolvable[{{.QualifiedTypeName}}] {
	return action.NewBulkActionResolvable[{{.QualifiedTypeName}}](name)
}

func RowAction(name string) *action.RowActionResolvable[{{.QualifiedTypeName}}] {
	return action.NewRowActionResolvable[{{.QualifiedTypeName}}](name)
} 

func GroupedActions() *action.RowGroupedActionsResolvable[{{.QualifiedTypeName}}] {
	return action.NewRowGroupedActionsResolvable[{{.QualifiedTypeName}}]()
}
`
