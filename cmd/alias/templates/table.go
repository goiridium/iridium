package templates

var TableAliasImportTemplate = []string{
	"github.com/goiridium/iridium/core/ref",
	"github.com/goiridium/iridium/core/table",
	"github.com/goiridium/iridium/core/table/column/columns",
	"github.com/goiridium/iridium/core/table/tableactions",
	"github.com/goiridium/iridium/core/driver",
	"github.com/goiridium/iridium/core/context/ctxdriver",
}

var TableAliasTemplate = `
/*#########*/
/*# Table #*/
/*#########*/
type {{.TypeName}}Table = table.TableDefinition[{{.QualifiedTypeName}}]
type TableCellContext = *ctxdriver.TableCell[{{.QualifiedTypeName}}]
type TableGroupedActions = tableactions.RowGroupedActionsResolvable[{{.QualifiedTypeName}}]
type TableMenuAction = tableactions.MenuAction[{{.QualifiedTypeName}}]

// Table returns a new table definition instance. Pass a driver here, or call
// .DriverFn(...) before rendering if the driver is request-scoped.
func Table(d ...driver.IDriver[{{.QualifiedTypeName}}]) *table.TableDefinition[{{.QualifiedTypeName}}] {
	if len(d) == 0 {
		return table.New[{{.QualifiedTypeName}}](nil)
	} else if len(d) == 1 {
		return table.New[{{.QualifiedTypeName}}](d[0])
	} else {
		panic("Table function accepts at most one driver argument")
	}
}


// Columns

// TextColumn will render a new text column in your table. It will retrieve the associated field in your chosen struct by your provided name to populate its data.
func TextColumn[K {{.Key}}](name K) *columns.TextColumnResolvable[{{.QualifiedTypeName}}] {
	return columns.NewText[{{.QualifiedTypeName}}](name)
}

// BadgeColumn will render a new badge column in your table. It will retrieve the associated field in your chosen struct by your provided name to populate its data.
func BadgeColumn[K {{.Key}}](name K) *columns.BadgeColumnResolvable[{{.QualifiedTypeName}}] {
	return columns.NewBadge[{{.QualifiedTypeName}}](name)
}

// ImageColumn will render a new image column in your table. It will retrieve the associated field in your chosen struct by your provided name to insert into it's href tag.
// Be sure to make sure your application is serving that image content to have it be displayed properly.
func ImageColumn[K {{.Key}}](name K) *columns.ImageColumnResolvable[{{.QualifiedTypeName}}] {
	return columns.NewImage[{{.QualifiedTypeName}}](name)
}

// IconColumn will render a new icon column in your table.
// IconColumn requires you to use the Icon/IconFn callbacks to set the icon based on your row's data.
// We do not pull data from your associated struct here.
func IconColumn[K {{.Key}}](name K) *columns.IconColumnResolvable[{{.QualifiedTypeName}}] {
	return columns.NewIcon[{{.QualifiedTypeName}}](name)
}

// CustomColumn accepts a templ component to render in a new column apart of your table.
func CustomColumn[K {{.Key}}](name K) *columns.CustomColumnResolvable[{{.QualifiedTypeName}}] {
	return columns.NewCustom[{{.QualifiedTypeName}}](name)
}

// SelectColumn renders an inline editable select that validates with the same rules as a form select.
func SelectColumn[K {{.Key}}](name K) *columns.SelectColumnResolvable[{{.QualifiedTypeName}}] {
	return columns.NewSelect[{{.QualifiedTypeName}}](name)
}

// Table Actions

// BulkAction is an action that operates over a set of rows. These actions only appear to your user
// if they have selected at least one row in your table.
func BulkAction(name string) *tableactions.BulkAction[{{.QualifiedTypeName}}] {
	return tableactions.NewBulkAction[{{.QualifiedTypeName}}](name)
}

// RowAction is an action placed within a table row.
func RowAction(name string) *tableactions.RowAction[{{.QualifiedTypeName}}] {
	return tableactions.NewRowAction[{{.QualifiedTypeName}}](name)
}

// GroupedActions allows you to specify a menu of actions apart of a table row.
func GroupedActions() *tableactions.RowGroupedActionsResolvable[{{.QualifiedTypeName}}] {
	return tableactions.NewRowGroupedActions[{{.QualifiedTypeName}}]()
}

// MenuAction is a single entry in a table row's grouped-actions menu. Its
// callback receives the row context (Model, RowIndex, ...). Pass these to
// GroupedActions().MenuActions(...).
func MenuAction(name string) *tableactions.MenuAction[{{.QualifiedTypeName}}] {
	return tableactions.NewMenuAction[{{.QualifiedTypeName}}](name)
}

// HeaderAction is an action placed within the table header. Its callback
// receives the table's current state: search, filters, sort, page and the
// table's front-end id (ctx.TableRequest, ctx.TableFEID).
func HeaderAction(name string) *tableactions.HeaderAction[{{.QualifiedTypeName}}] {
	return tableactions.NewHeaderAction[{{.QualifiedTypeName}}](name)
}
`
