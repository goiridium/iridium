package app

import (
	"fmt"
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/resource"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/view/components/columns"
	"github.com/asosick/iridium/view/components/fields"
	"github.com/asosick/iridium/view/components/filters"
	"gorm.io/gorm"
)

type UserResource resource.Resource[models.User]

func NewUserResource() UserResource {
	gormDriver := drivers.NewGormDriver[models.User](database.DB)
	r := resource.NewResource[models.User]("Users").
		SetDriver(gormDriver).
		SetIcon("users").
		SetTable(*table.NewTable[models.User]("/admin/users").SetColumns(
			columns.NewTextColumn[models.User]("ID").SetSearchable(true).SetSortable(true),
			columns.NewTextColumn[models.User]("Name").SetState(func(ctx *context.TableCellContext[models.User, string]) string {
				return ctx.Model.Name + " " + ctx.Model.Email
			}).SetSortable(true).SetSearchable(true),
			columns.NewTextColumn[models.User]("Email").SetSortable(true).SetSearchable(true),
			//columns.NewBooleanColumn("Active")
		).SetBulkActions(
			action.NewRecordAction[models.User]("Joe"),
		).SetFilters(
			filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx table.FilterQueryContext) {
				query.Where("email LIKE ?", "%"+ctx.Value+"%")
			}).SetPinned(true),
			filters.NewTabFilter("hello").SetAboveTable(true).SetQuery(func(query *gorm.DB, ctx table.FilterQueryContext) {
				query.Where("name LIKE ?", "%"+ctx.Value+"%")
			}),
		).SetActions(
			action.NewRecordAction[models.User]("Joe").SetLabel("Joe").SetHandler(func(ctx *context.RecordActionContext[models.User]) {
				notification.Notify(ctx.Writer, notification.Notification{
					Title:       "User Created",
					Type:        "info",
					Description: fmt.Sprintf("Update the user with record id %d", ctx.Record.ID),
					Icon:        "AlarmCheck",
					Position:    "bottom-right",
				})
			}),
			action.NewAction("Joe2").SetLabel("Joe").SetHandler(func(ctx *context.ActionContext) {
				notification.Notify(ctx.Writer, notification.Notification{
					Title:    "User Created",
					Type:     "info",
					Icon:     "AlarmCheck",
					Position: "bottom-right",
				})
			}),
		).SetInfiniteScroll(true),
		).
		SetForm(*form.NewForm[models.User]().
			SetFields(
				fields.NewFormInput[models.User]("Name").SetLabel(func(ctx *context.FieldContext[models.User]) string {

					return "Name"
				}).SetRules(rules.In[models.User]([]string{"Joe"})).SetDefaultValue("Hello!").SetPrefixIcon("users"),
				fields.NewFormInput[models.User]("email").SetLabel("Whatever").SetRules(rules.In[models.User]([]string{"Joe"})).SetLive(true),
				fields.NewFormGrid[models.User]("personal-info").SetFields(
					fields.NewFormInput[models.User]("email").SetLabel(func(ctx *context.FieldContext[models.User]) string {
						return "Email"
					}),
					fields.NewFormInput[models.User]("Phone").SetDefaultValue(func(ctx *context.FieldContext[models.User]) string {
						ctx.Get("../Name")
						return ""
					}).SetLabel("Phone"),
				).SetFixedColumns(2),
				fields.NewFormInput[models.User]("Active").SetLabel("joe4").SetDefaultValue(true),
			),
		).
		SetHeaderActions(
			action.NewRecordAction[models.User]("Create").SetHandler(func(ctx *context.RecordActionContext[models.User]) {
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
