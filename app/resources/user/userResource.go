//go:generate go run github.com/asosick/iridium/cmd/generate/resource -type=User -source=app/models/user.go
package user

import (
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/app/widget"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/table/filter"
	"github.com/asosick/iridium/view/components/filters"
	"gorm.io/gorm"
	"net/url"
	"strings"
)

func NewUserResource() UserResource {
	gormDriver := drivers.NewGormDriver[models.User](database.DB)
	r := Resource("Users").
		SetDriver(gormDriver).
		SetIcon("users").
		SetTable(*UserResourceTable()).
		SetForm(*userResourceForm()).
		SetHeaderActions(
			Action("create").SetHandler(func(ctx *ActionContext) {
				notification.Notify(ctx.Writer, &notification.Notification{
					Title: "User Created",
					Type:  "info",
					//Description: fmt.Sprintf("Update the user with record id %d", ctx.Record.ID),
					Icon:     "AlarmCheck",
					Position: "bottom-right",
				})
				ctx.HXRedirect("/admin/users/create")
			}).SetLabel(func(ctx *ActionContext) string {
				return "Create"
			}).SetStyle(components.ButtonStyleOutline).SetIcon("calendar").SetRequiresConfirmation(true).SetConfirmation("Are you sure?"),
		)
	r.SetPages(r.NewListPage().SetHeaderWidgets(
		widget.NewStatWidget(),
		widget.NewChart(),
	).SetHeaderActions(
		Action("Joe2").SetLabel("Harry").SetHandler(func(ctx *context.ActionContext) {
			notification.Notify(ctx.Writer, &notification.Notification{
				Title:    "User Created",
				Type:     "info",
				Icon:     "AlarmCheck",
				Position: "bottom-right",
			})
		}),
	), r.NewViewPage().SetHeaderWidgets(
		widget.NewChart(),
	).SetHeaderActions(
		RecordAction("Joe2").SetLabel("Harry").SetHandler(func(ctx *context.RecordActionContext[models.User]) {
			notification.Notify(ctx.Writer, &notification.Notification{
				Title:    ctx.Record.Name,
				Type:     "info",
				Icon:     "AlarmCheck",
				Position: "bottom-right",
			})
		}).SetIcon("users").SetStyle(components.ButtonStyleDestructive),
	), r.NewCreatePage(), r.NewEditPage())

	return r
}

func UserResourceTable() *UserTable {
	return Table("users").SetColumns(
		TextColumn("ID").SetSearchable(true).SetSortable(true),
		TextColumn("Name").SetState(func(ctx *TableCellContext) string {
			return ctx.Model.Name + " " + ctx.Model.Email
		}).SetSortable(true).SetSearchable(true),
		TextColumn("Email").SetSortable(true).SetSearchable(true),
		//columns.NewBooleanColumn("Active")
	).SetBulkActions(
		RecordAction("Joe"),
	).SetFilters(
		filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx filter.FilterQueryContext) {
			query.Where("email LIKE ?", "%"+ctx.Value+"%")
		}).SetPinned(true),
		filters.NewTabFilter("hello").SetAboveTable(true).SetQuery(func(query *gorm.DB, ctx filter.FilterQueryContext) {
			query.Where("name LIKE ?", "%"+ctx.Value+"%")
		}),
	).SetActions(
		RecordAction("Joe").SetLabel("Joe").SetHandler(func(ctx *RecordActionContext) {
			notification.Notify(ctx.Writer, notification.NewNotification("Success").SetType(notification.Danger).SetPosition(notification.BottomLeft))
		}).SetStyle(components.ButtonStyleDestructive).SetIcon("users"),
		Action("Joe2").SetLabel("Harry").SetHandler(func(ctx *context.ActionContext) {
			notification.Notify(ctx.Writer, &notification.Notification{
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
			FormInput("name").SetLabelFn(func(ctx *FieldContext) string {
				return "Name"
			}).SetPrefixIcon("users").SetLive(true).SetAfterStateHydratedFn(func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
				if len(state) > 0 {
					name := state[0]
					name = strings.ToLower(name)
					return []string{name}, nil
				}
				return state, nil

			}).SetDefaultValue("Joe").SetAfterStateUpdatedFn(func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
				if len(state) == 0 {
					return state, nil
				}
				val := strings.ToLower(state[0])
				return []string{val}, nil
			}),
			FormInput("email").SetLabel("Whatever").Required().SetLive(true).
				SetAfterStateHydratedFn(func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
					val, err := ctx.Get("name")
					if err != nil {
						return state, nil
						//panic("FAILURE")
					}
					return []string{val}, nil
				}).SetAfterStateUpdatedFn(func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
				logger.Warn("state: %v", state)
				logger.Warn("UPDATED STATE!")
				ctx.Set("name", state[0])
				return state, nil
			}),
			//FormGrid("personal-info").SetFields(
			//	FormInput("name").SetDefaultValue("Hello!"),
			//	FormInput("email").SetLabelFn(func(ctx *FieldContext) string {
			//		val, err := ctx.Get("name")
			//		if err != nil {
			//			return "Joe"
			//		}
			//		return val
			//	}).SetDefaultValueFn(func(ctx *FieldContext) string {
			//		val, err := ctx.Get("../whatever")
			//		if err != nil {
			//			return "Joe"
			//		}
			//		return val
			//	}).SetAfterStateHydratedFn(func(ctx *context.FieldContext[models.User]) []string {
			//		val, err := ctx.Get("name")
			//		ctx.Set("name", "whatever lmao")
			//		if err != nil {
			//			return []string{"Joe"}
			//		}
			//		return []string{val}
			//	}),
			//	FormInput("larry").SetDefaultValueFn(func(ctx *context.FieldContext[models.User]) string {
			//		return "WHHADHAHDS"
			//	}),
			//).SetFixedColumns(2),
		).SetAfterSave(func(data url.Values, ctx *context.FormSubmitContext[models.User]) error {
		logger.Warn("In before save area!")
		logger.Warn("%v", data)
		data["email"] = []string{"<EMAIL>"}
		return nil
	})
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
