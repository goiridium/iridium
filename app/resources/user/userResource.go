//go:generate go run github.com/asosick/iridium/cmd/generate/resource -type=User -source=app/models/user.go
package user

import (
	"fmt"
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/view/components/filters"
	"gorm.io/gorm"
)

func NewUserResource() UserResource {
	gormDriver := drivers.NewGormDriver[models.User](database.DB)
	r := Resource("Users").
		SetDriver(gormDriver).
		SetIcon("users").
		SetTable(*userResourceTable()).
		SetForm(*userResourceForm()).
		SetHeaderActions(
			RecordAction("Create").SetHandler(func(ctx *RecordActionContext) {
				//notification.Notify(ctx.Writer, notification.Notification{
				//	Title:       "User Created",
				//	Type:        "info",
				//	Description: fmt.Sprintf("Update the user with record id %d", ctx.Record.ID),
				//	Icon:        "AlarmCheck",
				//	Position:    "bottom-right",
				//})
				ctx.HXRedirect("/admin/users/create")
			}).SetLabel(func(ctx *context.ActionContext) string {
				return "Create"
			}),
		)
	r.SetPages(*r.NewViewPage(), *r.NewCreatePage(), *r.NewEditPage())
	return r
}

func userResourceTable() *UserTable {
	return Table("/admin/users").SetColumns(
		TextColumn("ID").SetSearchable(true).SetSortable(true),
		TextColumn("Name").SetState(func(ctx *TableCellContext) string {
			return ctx.Model.Name + " " + ctx.Model.Email
		}).SetSortable(true).SetSearchable(true),
		TextColumn("Email").SetSortable(true).SetSearchable(true),
		//columns.NewBooleanColumn("Active")
	).SetBulkActions(
		RecordAction("Joe"),
	).SetFilters(
		filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx table.FilterQueryContext) {
			query.Where("email LIKE ?", "%"+ctx.Value+"%")
		}).SetPinned(true),
		filters.NewTabFilter("hello").SetAboveTable(true).SetQuery(func(query *gorm.DB, ctx table.FilterQueryContext) {
			query.Where("name LIKE ?", "%"+ctx.Value+"%")
		}),
	).SetActions(
		RecordAction("Joe").SetLabel("Joe").SetHandler(func(ctx *RecordActionContext) {
			notification.Notify(ctx.Writer, notification.Notification{
				Title:       "User Created",
				Type:        "info",
				Description: fmt.Sprintf("Update the user with record id %d", ctx.Record.ID),
				Icon:        "AlarmCheck",
				Position:    "bottom-right",
			})
		}),
		Action("Joe2").SetLabel("Joe").SetHandler(func(ctx *context.ActionContext) {
			notification.Notify(ctx.Writer, notification.Notification{
				Title:    "User Created",
				Type:     "info",
				Icon:     "AlarmCheck",
				Position: "bottom-right",
			})
		}),
	)
}

func userResourceForm() *UserForm {
	return Form().
		SetFields(
			FormInput("Name").SetLabelFn(func(ctx *FieldContext) string {
				return "Name"
			}).
				//SetRules(rules.In[Model]([]string{"Joe"})).
				SetDefaultValue("Hello!").
				SetPrefixIcon("users"),
			FormInput("email").SetLabel("Whatever").Required().SetLive(true),
			FormGrid("personal-info").SetFields(
				FormInput("email").SetLabelFn(func(ctx *FieldContext) string {
					return "Email"
				}),
				FormInput("Phone").SetDefaultValue(func(ctx *FieldContext) string {
					ctx.Get("../Name")
					return ""
				}).SetLabel("Phone"),
			).SetFixedColumns(2),
			FormInput("Active").SetLabel("joe4").SetDefaultValue(true),
		)
}

//columns.NewConcreteTextColumn("ID").SetSortable(false).SetSearchable(false),
//columns.NewConcreteTextColumn("Name").SetSearchable(true).SetSearchQuery(func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
//	query.Where("name LIKE ?", ctx.Value)
//}),
//columns.NewConcreteTextColumn("Email").SetSearchable(false),
//columns.NewBooleanColumn("Active").SetSearchable(false),

//SetTable(table.NewConcreteTable[models.User](
//columns.NewConcreteTextColumn("ID").SetSortable(false).SetSearchable(false),
//columns.NewConcreteTextColumn("Name").SetSearchable(true).SetSearchQuery(func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
//	query.Where("name LIKE ?", ctx.Value)
//}),
//columns.NewConcreteTextColumn("Email").SetSearchable(false),
//columns.NewBooleanColumn("Active").SetSearchable(false),
//).SetPaginationOptions(table.PaginationOptions{
//PerPage: 15,
//}).SetFilters(
//filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx table.FilterQueryContext) {
//	query.Where("email LIKE ?", "%"+ctx.Value+"%")
//}).SetPinned(true),
////filters.NewSelectFilter("HiThere!"),
//).SetBulkActions(
//action.NewResolvableAction[models.User]("Joe"),
//),
