//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=User -source=./_app/models/user.go
package user

import (
	netContext "context"
	"fmt"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/action/actions"
	config2 "github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/widget/chart"
)

func NewUserResource() UserResource {
	batch.RegisterUserType[models.User]()

	gormDriver := drivers.NewGormDriver[models.User](database.DB)
	r := Resource("Users").
		Driver(gormDriver).
		Icon(icons.Users).
		//Table(*UserResourceTable()).
		//Form(*userResourceForm()).
		NavGroup("Resources").
		Pages(NewListPage())

	//r.NewListPage().
	//	SubNavigable().
	//	Icon(icons.Hand).
	//	Title("Users").
	//	Description("Listing page description").
	//	HeaderWidgets(
	//		widget.NewStatWidget(),
	//	).
	//	HeaderActions(),
	//r.NewViewPage().
	//	Title("User").
	//	HeaderWidgets().
	//	HeaderActions(),
	//r.NewCreatePage().Icon(icons.Atom).SubNavigable(),
	//r.NewEditPage(),

	return r
}

func NewListPage() page.IPanelPage {

	return panel.NewPanelTablePage[models.User]("view", "", UserResourceTable()).
		Title("Appointments").
		Description("List of appointments").
		HeaderWidgets(chart.NewResolvableChartWidget[*context.WidgetContext]("joe")).
		HeaderActions(
			actions.NewActionResolvable[*context.PanelPageContext]("create").
				Label("Create Appointments").
				Icon(icons.Hammer).
				Callback(func(ctx *context.PanelPageContext) {
					ctx.HXRedirect("/appointments/create")
				}),
		).ContentSize(enum.PageSize6Xl)
}

func UserResourceTable() *UserTable {
	return Table("users").
		Driver(drivers.NewGormDriver[models.User](database.DB)).
		Columns(
			TextColumn("Name").
				Sortable().
				Searchable().
				CellAttributesFn(
					func(ctx *context.TableCellContext[models.User]) templ.Attributes {
						if strings.Contains(ctx.Model.Name, "Jane") {
							return templ.Attributes{
								"style": "color:red",
							}
						}
						return templ.Attributes{
							"style": "color:green",
						}
					},
				).
				StateFn(
					func(value string, ctx *context.TableCellContext[models.User]) string {
						return strings.ToUpper(value)
					},
				),
			//IconColumn("Icon").
			//	IconFn(
			//		func(ctx *context.TableCellContext[models.User]) *icon.Icon {
			//			if strings.Contains(ctx.Model.Name, "Jane") {
			//				return icons.Album
			//			}
			//			return icons.User
			//		},
			//	),
			//BadgeColumn("Email").
			//	PrefixIcon(icons.Atom.Copy().SetStroke("#F0F0F0")).
			//	Variant(config.BadgeDestructive),
			//ImageColumn("Image").
			//	Rounded().
			//	PathFn(
			//		func(ctx *context.TableCellContext[models.User]) string {
			//			if strings.Contains(ctx.Model.Name, "Jane") {
			//				return "https://avatars.githubusercontent.com/u/57464533?v=4&size=40"
			//			}
			//			return "https://picsum.photos/200/300"
			//		},
			//	),
			//CustomColumn("Custom").
			//	ComponentFn(
			//		func(ctx *context.TableCellContext[models.User]) templ.Component {
			//			return templ.ComponentFunc(
			//				func(netContext netContext.Context, w io.Writer) error {
			//					_, err := io.WriteString(
			//						w, fmt.Sprintf(
			//							`
			//						<td class="px-4 py-2 text-sm" @click.stop >
			//							<span @click="alert('hello')" class="btn btn-destructive">%s</span>
			//						</td>
			//					`, ctx.Model.Name,
			//						),
			//					)
			//					return err
			//				},
			//			)
			//		},
			//	),
		).
		ClickUrlFn(
			func(ctx *context.TableRowContext[models.User]) string {
				return fmt.Sprintf("/admin/users/%d/view", ctx.Model.ID)
			},
		).
		BulkActions(
			action.NewBulkActionResolvable[models.User]("Hello").
				LabelFn(func(ctx *context.TableContext[models.User]) string {
					return "Hello"
				}).
				HiddenFn(func(ctx *context.TableContext[models.User]) bool {
					for _, f := range ctx.TableRequest.Filters {
						if f.Name == "hello" {
							return true
						}
						if f.Name == "hi_there" {
							return true
						}
					}
					return false
				}).
				Callback(func(ctx *context.TableBulkActionContext[models.User]) {
					for _, model := range ctx.Models {
						logger.Warn("In here!")
						logger.Debug("%v", model.Name)
					}
				}),
		).
		Filters(
		//filter.NewSwitchFilterConcrete[models.User]("hello").
		//	Pinned().
		//	GormFilterQuery(
		//		func(query *gorm.DB, ctx context.FilterQueryContext) {
		//			query.Where("name LIKE ?", "%Jane%")
		//		},
		//	),
		//filter.NewTextFilterConcrete[models.User]("hi_there").
		//	Label("Joe Smith").
		//	GormFilterQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
		//		query.Where("name LIKE ?", "%"+ctx.Value+"%")
		//	}),
		//filter.NewTabFilterConcrete[models.User]("tabs").
		//	AboveTable().
		//	Tabs(collections.NewOrderedMapFromPairs[string, string](
		//		[]collections.Pair[string, string]{
		//			{Key: "jane", Value: "Jane"},
		//			{Key: "joe", Value: "Joe"},
		//			{Key: "larry", Value: "Larry"},
		//		},
		//	)).
		//	GormFilterQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
		//		query.Where("name LIKE ?", "%"+ctx.Value+"%")
		//
		//	}),
		//filter.NewDateFilterConcrete[models.User]("created_before").
		//	Label("Created Before").
		//	Placeholder("Select a date").
		//	GormFilterQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
		//		query.Where("created_at >= ?", ctx.Value)
		//	}),
		).
		RowActions(
			action.NewRowActionResolvable[models.User]("aaa").
				Callback(
					func(ctx *context.TableRowActionContext[models.User]) {
						logger.Warn("In here!")
						logger.Debug("%v", ctx.Model.Name)
					},
				).Label("Action Whatever").Icon(icons.Album),
			action.NewRowActionResolvable[models.User]("larry").
				Callback(
					func(ctx *context.TableRowActionContext[models.User]) {
						logger.Warn("In lammmmoo!")
						logger.Debug("%v", ctx.Model.Name)
					},
				).
				Label("").
				Style(config2.ButtonStyleGhost).
				Icon(icons.Album).
				HiddenFn(func(ctx *context.TableRowActionContext[models.User]) bool {
					logger.Warn("In here! %v", ctx.Model)
					if strings.Contains(ctx.Model.Name, "Jane") {
						return true
					}
					return false
				}).RequiresConfirmation().ConfirmationMessage("Hey! Are you sure you want to do this?").
				ConfirmationTitleFn(func(ctx *context.TableRowActionContext[models.User]) string {
					return fmt.Sprintf("Are you sure you want to %s?", ctx.Model.Name)
				}),
		).GroupedActions(
		action.NewRowGroupedActionsResolvable[models.User]().
			MenuTitle("Hello").
			MenuActions(
				menu.NewResolvableMenuAction[*context.TableRowActionContext[models.User]]("hello").
					Label("Hello").
					Icon(icons.Album).
					ShortCutFn(func(ctx *context.TableRowActionContext[models.User]) string {
						return fmt.Sprintf("CMD+K+%d", ctx.RowIndex)
					}).
					Callback(func(ctx *context.TableRowActionContext[models.User]) {
						logger.Warn("In here!")
					}),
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

	return Form("users").
		FixedColumn(4).
		Schema(
			FormFileUpload("hello").Multiple().ColumnSpanFixed(2),
			FormCustom("see yah!").Component(
				templ.ComponentFunc(
					func(netCtx netContext.Context, w io.Writer) error {
						_, err := io.WriteString(
							w, "<button class='btn'>Hey! This is a custom cell!</button>",
						)
						return err
					},
				),
			),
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
			FormTextArea("text-area"),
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
				Rules(RuleDecimal(2)).Resizeable(),
			FormTabs("my-tabs").
				Schema(
					FormTab("joe").
						PrefixText("24").
						Disabled().
						Schema(
							FormInput("hello"),
						),
					FormTab("harry").
						PostfixIcon(icons.Atom).
						Schema(
							FormRadio("efsfy").
								Options(options).
								Descriptions(
									map[string]string{
										"hello": "Hello there!",
										"bye":   "Bye there!",
										"hi":    "Hi there! We recommend this option!",
									},
								),
						),
				),
			FormInput("name").
				ColumnSpanFull().
				LabelFn(
					func(ctx FieldContext) string {
						ctx.GetModel()
						return "name"
					},
				).
				PostfixIcon(icons.Star).
				// Live().
				Rules(
					RuleAscii(),
				).
				MutateStateBeforeFill(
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
			//FormSelect("joe").
			//	OptionLabelFromValue(func(ctx *context.FieldContext[models.User], value string) string {
			//		return strings.ToUpper(value)
			//	}).
			//	SearchResultsUsing(
			//		func(ctx *context.FieldContext[models.User], search string) (collections.IOrderedMap[string, string], error) {
			//			var users []models.User
			//
			//			// Query the first 20 users whose email contains the search term
			//			if err := database.DB.
			//				Model(&models.User{}).
			//				Where("name LIKE ?", "%"+search+"%").
			//				Limit(20).
			//				Find(&users).Error; err != nil {
			//				// Optionally log/handle the error and return empty options
			//				return collections.NewOrderedMap[string, string](), nil
			//			}
			//			// Create an ordered map to guarantee option order
			//			userPairs := make([]collections.Pair[string, string], len(users))
			//			for _, user := range users {
			//				userPairs = append(
			//					userPairs, collections.Pair[string, string]{
			//						// We'll use their name as the key. The Value can changed to anything for display purposes.
			//						// We're captializaing their names as an example.
			//						Key: user.Name, Value: strings.ToUpper(user.Name),
			//					},
			//				)
			//			}
			//
			//			return collections.NewOrderedMapFromPairs(userPairs), nil
			//		},
			//	).
			//	AfterStateUpdated(
			//		func(state []string, ctx *context.FieldContext[models.User]) ([]string, error) {
			//			logger.Warn("In here!")
			//			ctx.Set("name", state[0])
			//			return state, nil
			//		},
			//	).Live(),
			FormInput("email").
				Label("Whatever").
				Required().
				Live().
				MutateStateBeforeFill(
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
			FormCard("section").
				Schema(
					FormInput("name").DefaultValue("Hello!"),
				).
				SchemaColumnsFixed(2).
				ColumnsFixed(4),
			FormRadio("efsfy").
				Options(options).
				Grouped().
				Descriptions(
					map[string]string{
						"hello": "Hello there!",
						"bye":   "Bye there!",
						"hi":    "Hi there! We recommend this option!",
					},
				),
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
			).ColumnsFixed(1),
		).
		AfterAction(
			func(model *models.User, ctx *context.FormSubmitContext[models.User]) error {

				return nil
			},
		)
}
