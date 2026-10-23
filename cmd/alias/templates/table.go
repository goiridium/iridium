package templates

var TableAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table",
	`tableComponents "github.com/iridiumgo/iridium/core/table/column/components"`,
	"github.com/iridiumgo/iridium/core/table/action",
	"github.com/iridiumgo/iridium/core/driver",
	"github.com/iridiumgo/iridium/core/context/ctxDriver",
	"github.com/iridiumgo/iridium/core/context/ctxTable",
	"github.com/iridiumgo/iridium/core/action/actions",
}

var TableAliasTemplate = `
/*#########*/
/*# Table #*/
/*#########*/
type {{.TypeName}}Table = table.TableDefinition[{{.QualifiedTypeName}}]
type TableCellContext = *ctxDriver.TableCell[{{.QualifiedTypeName}}]
type TableGroupedActions = action.RowGroupedActionsResolvable[{{.QualifiedTypeName}}]
type TableMenuAction = actions.MenuActionResolvable[*ctxTable.TableRowAction[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}]

// Table returns a new table definition instance. Pass a driver here, or call
// .DriverFn(...) before rendering if the driver is request-scoped. It also
// registers the views the model's tables render through.
func Table(d ...driver.IDriver[{{.QualifiedTypeName}}]) *table.TableDefinition[{{.QualifiedTypeName}}] {
	batch.RegisterTableViews[{{.QualifiedTypeName}}]()
	if len(d) == 0 {
		return table.NewTable[{{.QualifiedTypeName}}](nil)
	} else if len(d) == 1 {
		return table.NewTable[{{.QualifiedTypeName}}](d[0])
	} else {
		panic("Table function accepts at most one driver argument")
	}
}


// Columns

// TextColumn will render a new text column in your table. It will retrieve the associated field in your chosen struct by your provided name to populate its data.
func TextColumn(name string) *tableComponents.TextColumnResolvable[{{.QualifiedTypeName}}] {
	return tableComponents.NewTextColumnResolvable[{{.QualifiedTypeName}}](name)
}

// BadgeColumn will render a new badge column in your table. It will retrieve the associated field in your chosen struct by your provided name to populate its data.
func BadgeColumn(name string) *tableComponents.BadgeColumnResolvable[{{.QualifiedTypeName}}] {
	return tableComponents.NewBadgeColumnResolvable[{{.QualifiedTypeName}}](name)
}

// ImageColumn will render a new image column in your table. It will retrieve the associated field in your chosen struct by your provided name to insert into it's href tag.
// Be sure to make sure your application is serving that image content to have it be displayed properly.
func ImageColumn(name string) *tableComponents.ImageColumnResolvable[{{.QualifiedTypeName}}] {
	return tableComponents.NewImageColumnResolvable[{{.QualifiedTypeName}}](name)
}

// IconColumn will render a new icon column in your table.
// IconColumn requires you to use the Icon/IconFn callbacks to set the icon based on your row's data.
// We do not pull data from your associated struct here.
func IconColumn(name string) *tableComponents.IconColumnResolvable[{{.QualifiedTypeName}}] {
	return tableComponents.NewIconColumnResolvable[{{.QualifiedTypeName}}](name)
}

// CustomColumn accepts a templ component to render in a new column apart of your table.
func CustomColumn(name string) *tableComponents.CustomColumnResolvable[{{.QualifiedTypeName}}] {
	return tableComponents.NewCustomColumnResolvable[{{.QualifiedTypeName}}](name)
}

// SelectColumn renders an inline editable select that validates with the same rules as a form select.
func SelectColumn(name string) *tableComponents.SelectColumnResolvable[{{.QualifiedTypeName}}] {
	return tableComponents.NewSelectColumnResolvable[{{.QualifiedTypeName}}](name)
}

// Table Actions

// BulkAction is an action that operates over a set of rows. These actions only appear to your user
// if they have selected at least one row in your table.
func BulkAction(name string) *actions.ActionResolvable[*ctxTable.TableBulkAction[{{.QualifiedTypeName}}], *ctxTable.Table[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] { 
	// Driver is set to null here. Will be provided when passing into the table itself. This is a QOL tradeoff
	return action.NewBulkActionResolvable[{{.QualifiedTypeName}}](name, nil)
}

// RowAction is an action placed within a table row.
func RowAction(name string) *actions.ActionResolvable[*ctxTable.TableRowAction[{{.QualifiedTypeName}}], *ctxTable.TableRowAction[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	// Driver is set to null here. Will be provided when passing into the table itself. This is a QOL tradeoff
	return action.NewRowActionResolvable[{{.QualifiedTypeName}}](name, nil)
}

// GroupedActions allows you to specify a menu of actions apart of a table row.
func GroupedActions() *action.RowGroupedActionsResolvable[{{.QualifiedTypeName}}] {
	return action.NewRowGroupedActionsResolvable[{{.QualifiedTypeName}}]()
}

// MenuAction is a single entry in a table row's grouped-actions menu. Its
// callback receives the row context (Model, RowIndex, ...). Pass these to
// GroupedActions().MenuActions(...).
func MenuAction(name string) *actions.MenuActionResolvable[*ctxTable.TableRowAction[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	return actions.NewMenuActionResolvable[*ctxTable.TableRowAction[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}](name)
}

// HeaderAction is an action placed within the table header. Its callback
// receives the table's current state: search, filters, sort, page and the
// table's front-end id (ctx.TableRequest, ctx.TableFEID).
func HeaderAction(name string) *actions.ActionResolvable[*ctxTable.Table[{{.QualifiedTypeName}}], *ctxTable.Table[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	return action.NewHeaderActionResolvable[{{.QualifiedTypeName}}](name)
}
`
