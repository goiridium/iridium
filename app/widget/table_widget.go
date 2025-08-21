package widget

import (
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/bootstrap/defaults"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/core/widget/resolvable"
	"github.com/asosick/iridium/view/components/columns"
	"github.com/asosick/iridium/view/components/fields"
)

func NewTableWidget() *resolvable.ResolvableTableWidget[models.User] {
	w := resolvable.NewResolvableTableWidget[models.User]("joe")
	w.Table = *UserResourceTable()
	defaults.RegisterWidgetResolvers[models.User]()
	defaults.RegisterWidgetViews()
	return w

}

func UserResourceTable() *UserTable {
	driver := drivers.NewGormDriver[models.User](database.DB)
	return Table("users").SetDriver(driver).SetColumns(
		TextColumn("ID").SetSearchable(true).SetSortable(true),
		TextColumn("Name").SetState(func(ctx *TableCellContext) string {
			return ctx.Model.Name + " " + ctx.Model.Email
		}).SetSortable(true).SetSearchable(true),
		TextColumn("Email").SetSortable(true).SetSearchable(true),
		//columns.NewBooleanColumn("Active")
	)
}

type UserTable = table.ResolvableTable[models.User]
type UserForm = form.ResolvableForm[models.User]

type FieldContext = context.FieldContext[models.User]
type RecordActionContext = context.RecordActionContext[models.User]
type ActionContext = context.ActionContext
type TableCellContext = context.TableCellContext[models.User, string]

// Helper constructors
func TextColumn(name string) *columns.ResolvableTextColumn[models.User] {
	return columns.NewTextColumn[models.User](name)
}

func FormInput(name string) *components.ResolvableInput[models.User, context.FieldContext[models.User]] {
	return components.NewFormInput[models.User](name)
}

func FormGrid(name string) *fields.ResolvableGrid[models.User, context.FieldContext[models.User]] {
	return fields.NewFormGrid[models.User](name)
}

func RecordAction(name string) *action.ResolvableAction[context.RecordActionContext[models.User]] {
	return action.NewRecordAction[models.User](name)
}

func Action(name string) *action.ResolvableAction[context.ActionContext] {
	return action.NewAction(name)
}

func Table(route string) *table.ResolvableTable[models.User] {
	return table.NewTable[models.User](route)
}

func Form() *form.ResolvableForm[models.User] {
	return form.NewForm[models.User]()
}

func init() {
	defaults.RegisterTableResolvers[models.User]()

	defaults.RegisterFormResolvers[models.User]()
	defaults.RegisterFormViews[models.User]()
}
