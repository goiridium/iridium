package widget

import (
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/bootstrap/typed"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/field/layout"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/table"
	table2 "github.com/asosick/iridium/core/widget/table"
	"github.com/asosick/iridium/view/components/columns"
)

func NewTableWidget() *table2.TableWidgetResolvable[models.User] {
	w := table2.NewResolvableTableWidget[models.User]("joe")
	w.Table = *UserResourceTable()
	typed.RegisterWidgetResolvers[models.User]()
	// typed.RegisterWidgetViews()
	return w
}

func UserResourceTable() *UserTable {
	driver := drivers.NewGormDriver[models.User](database.DB)
	return Table("users").Driver(driver).Columns(
		TextColumn("ID").Searchable().Sortable(),
		TextColumn("NameStr").State(
			func(ctx *TableCellContext) string {
				return ctx.Model.Name + " " + ctx.Model.Email
			},
		).Sortable().Searchable(),
		TextColumn("Email").Sortable().Searchable(),
		// columns.NewBooleanColumn("Active")
	)
}

type UserTable = table.TableResolvable[models.User]
type UserForm = form.FormDefinition[models.User]

type FieldContext = context.FieldContext[models.User]
type RecordActionContext = context.RecordActionContext[models.User]
type ActionContext = context.ActionContext
type TableCellContext = context.TableCellContext[models.User, string]

// Helper constructors
func TextColumn(name string) *columns.ResolvableTextColumn[models.User] {
	return columns.NewTextColumn[models.User](name)
}

func FormInput(name string) *components.InputResolvable[*context.FieldContext[models.User]] {
	return components.NewInputResolvable[*context.FieldContext[models.User]](name)
}

func FormGrid(name string) *layout.GridResolvable[*context.FieldContext[models.User]] {
	return layout.NewGridResolvable[*context.FieldContext[models.User]](name)
}

func RecordAction(name string) *action.ActionResolvable[*context.RecordActionContext[models.User]] {
	return action.NewRecordAction[models.User](name)
}

func Action(name string) *action.ActionResolvable[*context.ActionContext] {
	return action.NewAction(name)
}

func Table(route string) *table.TableResolvable[models.User] {
	return table.NewTable[models.User](route)
}

func Form() *form.FormDefinition[models.User] {
	return form.NewForm[models.User]()
}

func init() {
	typed.RegisterTableResolvers[models.User]()

	typed.RegisterFormResolvers[models.User]()
}
