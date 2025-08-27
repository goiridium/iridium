//go:generate go run github.com/asosick/iridium/cmd/generate/resource -type=User -source=app/models/user.go
package user

import (
	"net/url"
	"strings"

	"gorm.io/gorm"

	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/app/widget"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/table/filter"
)

func NewUserResource() UserResource {
	gormDriver := drivers.NewGormDriver[models.User](database.DB)
	r := Resource("Users").
		Driver(gormDriver).
		Icon("users").
		Table(*UserResourceTable()).
		Form(*userResourceForm()).
		HeaderActions(
			Action("create").
				Handler(
					func(ctx *ActionContext) {
						notification.Notify(
							ctx.Writer, &notification.Notification{
								TitleStr: "User Created",
								TypeStr:  "info",
								// DescriptionStr: fmt.Sprintf("Update the user with record id %d", ctx.Record.ID),
								IconStr:     "AlarmCheck",
								PositionStr: "bottom-right",
							},
						)
						ctx.HXRedirect("/admin/users/create")
					},
				).
				LabelFn(
					func(ctx *ActionContext) string {
						return "Create"
					},
				).
				Style(components.ButtonStyleOutline).
				Icon("calendar").
				RequiresConfirmation().
				Confirmation("Are you sure?"),
		)
	r.Pages(
		r.NewListPage().
			HeaderWidgets(
				widget.NewStatWidget(),
				widget.NewChart(),
			).HeaderActions(
			Action("Joe2").
				Label("Harry").
				Handler(
					func(ctx *context.ActionContext) {
						notification.Notify(
							ctx.Writer, &notification.Notification{
								TitleStr:    "User Created",
								TypeStr:     "info",
								IconStr:     "AlarmCheck",
								PositionStr: "bottom-right",
							},
						)
					},
				),
		),
		r.NewViewPage().
			HeaderWidgets(
				widget.NewChart(),
			).
			HeaderActions(
				RecordAction("Joe2").
					Label("Harry").
					Handler(
						func(ctx *RecordActionContext) {
							notification.Notify(
								ctx.Writer, &notification.Notification{
									TitleStr:    ctx.Record.Name,
									TypeStr:     "info",
									IconStr:     "AlarmCheck",
									PositionStr: "bottom-right",
								},
							)
						},
					).
					Icon("users").
					Style(components.ButtonStyleDestructive),
			),
		r.NewCreatePage(),
		r.NewEditPage(),
	)

	return r
}

func UserResourceTable() *UserTable {
	return Table("users").
		Columns(
			TextColumn("ID").
				Searchable().
				Sortable(),
			TextColumn("Name").
				State(
					func(ctx *TableCellContext) string {
						return ctx.Model.Name + " " + ctx.Model.Email
					},
				).
				Sortable().
				Searchable(),
			TextColumn("Email").
				Sortable().
				Searchable(),
		).
		BulkActions(
			RecordAction("Joe"),
		).
		Filters(
			Filter("email").
				Query(
					func(query *gorm.DB, ctx filter.FilterQueryContext) {
						query.Where("email LIKE ?", "%"+ctx.Value+"%")
					},
				).
				Pinned(),
			TabFilter("hello").
				AboveTable().
				Query(
					func(query *gorm.DB, ctx filter.FilterQueryContext) {
						query.Where("name LIKE ?", "%"+ctx.Value+"%")
					},
				),
		).
		Actions(
			RecordAction("Joe").
				Label("Joe").
				Handler(
					func(ctx *RecordActionContext) {
						notification.Notify(
							ctx.Writer,
							notification.NewNotification("Success").
								Type(notification.Danger).
								Position(notification.BottomLeft),
						)
					},
				).
				Style(components.ButtonStyleDestructive).
				Icon("users"),
			Action("Joe2").
				Label("Harry").
				Handler(
					func(ctx *context.ActionContext) {
						notification.Notify(
							ctx.Writer, &notification.Notification{
								TitleStr:    "User Created",
								TypeStr:     "info",
								IconStr:     "AlarmCheck",
								PositionStr: "bottom-right",
							},
						)
					},
				),
		)
}

func userResourceForm() *UserForm {
	return Form().
		Schema(
			FormInput("name").
				LabelFn(
					func(ctx *FieldContext) string {
						return "name"
					},
				).
				PrefixIcon("users").
				Live().
				AfterStateHydrated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						if len(state) > 0 {
							name := state[0]
							name = strings.ToLower(name)
							return []string{name}, nil
						}
						return state, nil

					},
				).
				DefaultValue("Joe").
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						if len(state) == 0 {
							return state, nil
						}
						val := strings.ToLower(state[0])
						return []string{val}, nil
					},
				),
			FormInput("email").
				Label("Whatever").
				Required().
				Live().
				AfterStateHydrated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						val, err := ctx.Get("name")
						if err != nil {
							return state, nil
							// panic("FAILURE")
						}
						return []string{val}, nil
					},
				).
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						logger.Warn("state: %v", state)
						logger.Warn("UPDATED STATE!")
						ctx.Set("name", state[0])
						return state, nil
					},
				),
			// FormGrid("personal-info").Schema(
			//	FormInput("name").DefaultValueArr("Hello!"),
			//	FormInput("email").LabelFn(func(ctx *FieldContext) string {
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
			// ).SetFixedColumns(2),
		).
		AfterSave(
			func(data url.Values, ctx *context.FormSubmitContext[models.User]) error {
				logger.Warn("In before save area!")
				logger.Warn("%v", data)
				data["email"] = []string{"<EMAIL>"}
				return nil
			},
		)
}

// columns.NewConcreteTextColumn("ID").SortableBool(false).SearchableBool(false),
// columns.NewConcreteTextColumn("NameStr").SearchableBool(true).SetSearchQuery(func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
//	query.Where("name LIKE ?", ctx.ValueStr)
// }),
// columns.NewConcreteTextColumn("Email").SearchableBool(false),
// columns.NewBooleanColumn("Active").SearchableBool(false),

// Table(table.NewConcreteTable[models.User](
// columns.NewConcreteTextColumn("ID").SortableBool(false).SearchableBool(false),
// columns.NewConcreteTextColumn("NameStr").SearchableBool(true).SetSearchQuery(func(query *gorm.DB, ctx context.ColumnSearchQueryContext) {
//	query.Where("name LIKE ?", ctx.ValueStr)
// }),
// columns.NewConcreteTextColumn("Email").SearchableBool(false),
// columns.NewBooleanColumn("Active").SearchableBool(false),
// ).SetPaginationOptions(table.PaginationOptions{
// PerPage: 15,
// }).FiltersMap(
// filters.NewFilter("email").Query(func(query *gorm.DB, ctx table.FilterQueryContext) {
//	query.Where("email LIKE ?", "%"+ctx.ValueStr+"%")
// }).Pinned(true),
// //filters.NewSelectFilter("HiThere!"),
// ).BulkActionsArr(
// action.NewResolvableAction[models.User]("Joe"),
// ),
