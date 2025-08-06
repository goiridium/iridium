//go:generate go run github.com/asosick/iridium/cmd/generate/resource -type=Model userResource.go
package user

import (
	"fmt"
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/resource"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/table"
	"github.com/asosick/iridium/view/components/fields"
	"github.com/asosick/iridium/view/components/filters"
	"gorm.io/gorm"
)

type UserResource resource.Resource[Model]

type Model struct {
	models.User
}

func NewUserResource() UserResource {
	gormDriver := drivers.NewGormDriver[Model](database.DB)
	r := Resource("Users").
		SetDriver(gormDriver).
		SetIcon("users").
		SetTable(*userResourceTable()).
		SetForm(userResourceForm()).
		SetHeaderActions(
			RecordAction("Create").SetHandler(func(ctx *context.RecordActionContext[Model]) {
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

func userResourceTable() *table.ResolvableTable[Model] {
	return Table("/admin/users").SetColumns(
		TextColumn("ID").SetSearchable(true).SetSortable(true),
		TextColumn("Name").SetState(func(ctx *context.TableCellContext[Model, string]) string {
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
		RecordAction("Joe").SetLabel("Joe").SetHandler(func(ctx *context.RecordActionContext[Model]) {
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

func userResourceForm() form.ResolvableForm[Model] {
	return *Form().
		SetFields(
			FormInput("Name").SetLabelFn(func(ctx *context.FieldContext[Model]) string {
				return "Name"
			}).
				//SetRules(rules.In[Model]([]string{"Joe"})).
				SetDefaultValue("Hello!").
				SetPrefixIcon("users"),
			FormInput("email").SetLabel("Whatever").Required().SetRules(rules.In[Model]([]string{"Joe"})).SetLive(true),
			FormGrid("personal-info").SetFields(
				fields.NewFormInput[Model]("email").SetLabelFn(func(ctx *context.FieldContext[Model]) string {
					return "Email"
				}),
				fields.NewFormInput[Model]("Phone").SetDefaultValue(func(ctx *context.FieldContext[Model]) string {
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
