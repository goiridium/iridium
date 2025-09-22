//go:generate go run github.com/asosick/iridium/cmd/generate/resource -type=User -source=app/models/user.go
package user

import (
	"fmt"
	"net/url"
	"strings"

	"gorm.io/gorm"

	"github.com/asosick/iridium-icons/icon/icons"

	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/app/widget"
	"github.com/asosick/iridium/bootstrap/batch"
	"github.com/asosick/iridium/core/collections"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/driver/drivers"
	"github.com/asosick/iridium/core/field/components"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/rules"
	"github.com/asosick/iridium/core/table/filter"
)

func NewUserResource() UserResource {
	batch.RegisterUserType[models.User]()

	gormDriver := drivers.NewGormDriver[models.User](database.DB)
	r := Resource("Users").
		Driver(gormDriver).
		Icon(icons.Users).
		Table(*UserResourceTable()).
		Form(*userResourceForm()).
		NavGroup("Resources")
	r.Pages(
		r.NewListPage().
			SubNavigable().
			Icon(icons.Hand).
			Title("Users").
			Description("Listing page description").
			HeaderWidgets(
				widget.NewStatWidget(),
				widget.NewChart(),
			).
			HeaderActions(
				Action("createa").
					Handler(
						func(ctx *context.ActionContext) {
							ctx.HXRedirect("/admin/users/create")
						},
					).Button(
					components.NewButtonResolvable[*context.ActionContext]("Whatever").Label("Hi there!"),
				),
			),
		r.NewViewPage().
			TitleFn(
				func(ctx *context.PanelPageContext) string {
					return ctx.Request.URL.Path
				},
			).
			HeaderWidgets(
				widget.NewChart(),
			).
			HeaderActions(
				RecordAction("Joe2").
					Handler(
						func(ctx RecordActionContext) {
							notification.Notify(
								ctx.Writer, &notification.Notification{
									TitleStr:    ctx.Record.Name,
									TypeStr:     "info",
									IconStr:     "AlarmCheck",
									PositionStr: "bottom-right",
								},
							)
						},
					).Button(
					components.NewButtonResolvable[*context.RecordActionContext[models.User]]("Whatever").Label("Hi there!"),
				),
			),
		r.NewCreatePage().Icon(icons.Atom).SubNavigable(),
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
					func(ctx TableCellContext) string {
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
				Button(components.NewButtonResolvable[*context.RecordActionContext[models.User]]("Joe").Label("My Button")).
				Handler(
					func(ctx RecordActionContext) {
						notification.Notify(
							ctx.Writer,
							notification.NewNotification("Success").
								Type(notification.Danger).
								Position(notification.BottomLeft),
						)
					},
				),
			Action("Joe2").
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
	options := collections.NewOrderedMap[string, string]()
	options.Set(
		"hello", "hello",
	)
	options.Set("bye", "bye")
	options.Set(
		"hi", "hi",
	)
	return Form().
		FixedColumn(4).
		Schema(
			FormRange("range").Max(100).Min(0).Step(5),
			FormDateTime("hi").Multiple(),
			FormSwitch("switch").Live().AfterStateUpdated(
				func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
					var checked bool
					if len(state) > 0 {
						checked = true
					}
					ctx.Set("name", fmt.Sprintf("%v", checked))

					return state, nil
				},
			),
			components.NewTextAreaResolvable[models.User]("text-area").
				Live().
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						ctx.Set("name", state[0])
						return state, nil
					},
				),
			FormTextArea("text-area").Live().AfterStateUpdated(
				func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
					ctx.Set("name", state[0])
					return state, nil
				},
			).Placeholder("Hey there, write a message").
				Rules(rules.Decimal[*context.FieldContext[models.User]](2)),
			FormInput("name").
				LabelFn(
					func(ctx FieldContext) string {
						return "name"
					},
				).
				PrefixIcon(icons.Users).
				// Live().
				Rules(
					rules.Custom[*context.FieldContext[models.User]](
						func(val []string, ctx *context.FieldContext[models.User]) (bool, string) {
							if model, err := ctx.GetModel(); err != nil && model.Name != "Joe Smith" {
								return false, "Need to be Joe Smith"
							}
							return true, ""
						},
					),
				).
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
						ctx.Set("./personal-info/name", val)
						// ctx.Set("joe", "bye")
						return []string{val}, nil
					},
				),
			FormSelect("joe").OptionsFn(
				func(ctx *context.FieldContext[models.User]) map[string]string {
					var users []models.User
					// Get first 100 users
					database.DB.
						Model(&models.User{}).
						Limit(20).
						Find(&users)

					// Build options map
					options := make(map[string]string, len(users))
					for _, u := range users {
						options[u.Email] = u.Email
					}

					return options
				},
			).SearchResultsUsing(
				func(ctx *context.FieldContext[models.User], search string) (map[string]string, error) {
					var users []models.User
					// Get first 100 users
					database.DB.
						Model(&models.User{}).
						Where("email LIKE ?", "%"+search+"%").
						Limit(20).
						Find(&users)

					// Build options map
					options := make(map[string]string, len(users))
					for _, u := range users {
						options[u.Email] = u.Email
					}

					return options, nil
				},
			).
				AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						logger.Warn("In here!")
						ctx.Set("name", state[0])
						return state, nil
					},
				).Live(),
			FormInput("email").
				Label("Whatever").
				Required().
				Live().
				AfterStateHydrated(
					func(state []string, ctx FieldContext) ([]string, error) {
						val, err := ctx.Get("name")
						if err != nil {
							return state, nil
						}
						return []string{val}, nil
					},
				).
				AfterStateUpdated(
					func(state []string, ctx FieldContext) ([]string, error) {
						ctx.Set("name", state[0])
						return state, nil
					},
				),
			FormInput("aaaaa").DefaultValue("Hello!"),
			FormSection("section").Schema(
				FormInput("name").DefaultValue("Hello!"),
			).SchemaColumns(2).ColumnsFixed(4),
			FormRadio("efsfy").Options(*options),
			FormGrid("personal-info").Schema(
				FormInput("name").DefaultValue("Hello!"),
				FormInput("email").LabelFn(
					func(ctx FieldContext) string {
						val, err := ctx.Get("name")
						if err != nil {
							return "Joe"
						}
						return val
					},
				).AfterStateUpdated(
					func(state []string, ctx FieldContext) ([]string, error) {
						_, err := ctx.Get("name")
						if err != nil {
							logger.Assert(err.Error())
							return state, nil
						}
						err = ctx.Set("../name", state[0])
						if err != nil {
							logger.Assert(err.Error())
							return nil, err
						}

						return state, nil
					},
				).Live(),
				FormInput("larry").DefaultValueFn(
					func(ctx *context.FieldContext[models.User]) string {
						return "WHHADHAHDS"
					},
				).AfterStateUpdated(
					func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
						ctx.Set("./hi/hey", state[0])
						return state, nil
					},
				).Live(),
				FormGrid("hi").Schema(
					FormInput("hey"),
				),
			).SetFixedColumns(1),
		).
		AfterSave(
			func(data url.Values, ctx *context.FormSubmitContext[models.User]) error {
				data["email"] = []string{"<EMAIL>"}
				return nil
			},
		)
}
