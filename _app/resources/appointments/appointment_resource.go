//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./_app/models/appointment.go -driver=gorm
package appointments

import (
	"fmt"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	config2 "github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/layout/menu"
	"github.com/iridiumgo/iridium/core/logger"
	table2 "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"gorm.io/gorm"
)

func GetAppointmentResource() AppointmentResource {
	appointmentTable = GetAppointmentTable()
	driver := gormdriver.Get[models.Appointment]()
	driver.AfterSaveCallback = func(model *models.Appointment) {
		logger.Info("After save callback for Appointment ID: %v", model.ID)
	}
	policy.RegisterPolicy(&models.Appointment{}, &AppointmentPolicy{})
	return Resource("Appointments").
		Driver(gormdriver.Get[models.Appointment]()).
		Icon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewViewPage(),
			NewCreatePage(),
			NewEditPage(),
		)
}

/*
Try to figure out if we can keep the interface to get the GetId() method,
but still have eveynthing stored as a model.Appointment, not *model.Appointment
so that our methods can still return nil, instead of have to return a zero type (which i believe is null anyways but fucks up the error flow)


*/

var appointmentTable *table2.TableDefinition[models.Appointment]

func GetAppointmentTable() *table2.TableDefinition[models.Appointment] {
	return Table("appointments", gormdriver.Get[models.Appointment]()).
		Title("Appointments").
		TitleIcon(icons.Send).
		TitleDescription("Manage your appointments").
		ClickUrlFn(func(ctx *context.TableRowContext[models.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		HeaderActions(
			action.NewHeaderActionResolvable[models.Appointment]("hello").
				Style(config2.ButtonStyleGhost).
				Icon(icons.Calendar).
				Attributes(map[string]any{
					"@click": "search= search == '' ? 'hello' : ''",
				}),
		).
		FEId("whatever-man").
		Columns(
			TextColumn("Title").
				LabelFn(func(ctx *context.ColumnContext) string {
					if gate.Can(ctx, "create", &models.Appointment{}, &TestStruct{
						Name: "Whats up",
					}) {
						return "Title"
					}
					return "Title (hidden)"
				}).
				StateFn(func(value string, ctx *context.TableCellContext[models.Appointment]) string {
					if len(value) > 10 {
						return value[:10] + "..."
					}
					return value
				}).
				Searchable(),
			TextColumn("StartTime").
				SortQueryUsing(func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {

				}).
				StateFn(func(value string, ctx *context.TableCellContext[models.Appointment]) string {
					return value[:10]
				}),
			TextColumn("EndTime").
				StateFn(func(value string, ctx *context.TableCellContext[models.Appointment]) string {
					return value[:10]
				}),
			BadgeColumn("Status").
				VariantFn(func(ctx *context.TableCellContext[models.Appointment]) config.BadgeVariant {
					logger.Warn(ctx.Value)
					if ctx.Value == "scheduled" {
						return config.BadgeDestructive
					}
					if ctx.Value == "completed" {
						return config.BadgePrimary
					}
					return config.BadgeDefault
				}),
		).Filters(
		TextFilter("title").Query(func(query *gorm.DB, ctx *context.FilterQueryContext) {
			query.Where("title LIKE ?", "%"+ctx.Value+"%")
		}),
		//filter.NewDateFilterConcrete[models.Appointment]("start_date").
		//	Label("Start Date Above").
		//	Placeholder("Select a date").
		//	GormFilterQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
		//		query.Where("start_time >= ?", ctx.Value)
		//	}),
	).RowActions(
		RowAction("hello").Callback(func(ctx *context.TableRowActionContext[models.Appointment]) {
			logger.Warn("In row action!")
		}),
	).BulkActions(
		action.NewBulkActionResolvable[models.Appointment]("Hello").
			Label("hello"),
	).GroupedActions(
		action.NewRowGroupedActionsResolvable[models.Appointment]().
			MenuActions(
				menu.NewResolvableMenuAction[*context.TableRowActionContext[models.Appointment]]("hello").Callback(func(ctx *context.TableRowActionContext[models.Appointment]) {
					logger.Warn("In row action!")
				}),
			),
	)
}

func GetAppointmentForm() *form.FormDefinition[models.Appointment] {

	return Form("", gormdriver.Get[models.Appointment]()).
		Schema(
			FormSelect("Whatever").
				Live().
				Searchable().
				Nullable().
				SearchResultsUsing(func(ctx *context.SelectSearchContext) (collections.IOrderedMap[string, string], error) {
					if ctx.Search == "Joe" {
						return collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
							{"joe", "Joe"},
						}), nil
					}
					return collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
						{"harry", "Barry"},
						{"jerry", "Smith"},
					}), nil
				}).
				OptionLabelFromValue(func(ctx *context.FieldContext[models.Appointment], value string) (string, error) {
					return value, nil
				}),
			FormSelect("MultiStatus").
				DefaultValue("1").
				Label("User").
				Required().
				Live().
				Multiple().
				Searchable().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
					logger.Warn("state is: %v", state)
					return state, nil
				}).
				Nullable().
				//AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
				//	fmt.Print("%v", state)
				//	return state, nil
				//}).
				//OptionLabelFromValue(func(ctx *context.FieldContext[models.Appointment], value string) (string, error) {
				//	var user models.User
				//	database.DB.Find(&user, value)
				//	return user.Name, nil
				//}).
				//SearchResultsUsing(func(ctx *context.SelectSearchContext) (collections.IOrderedMap[string, string], error) {
				//	var users []models.User
				//	dbQuery := database.DB.Limit(50)
				//
				//	// Only filter by search if it's not empty
				//	if strings.TrimSpace(ctx.Search) != "" {
				//		dbQuery = dbQuery.Where("name LIKE ?", "%"+ctx.Search+"%")
				//	}
				//
				//	err := dbQuery.Find(&users).Error
				//	if err != nil {
				//		return nil, err
				//	}
				//
				//	// Create the ordered map
				//	results := collections.NewOrderedMap[string, string]()
				//	for _, u := range users {
				//		results.Set(fmt.Sprint(u.ID), u.Name)
				//	}
				//
				//	return results, nil
				//}),
				Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
					{"1", "John Doe"},
					{"2", "Jane Smith"},
					{"3", "Alice Johnson"},
					{"4", "Bob Brown"},
					{"5", "Charlie Smith"},
					{"6", "Dave Smith"},
					{"7", "Eve Smith"},
					{"8", "Frank Smith"},
					{"9", "George Smith"},
					{"10", "Harry Smith"},
					{"11", "Ivan Smith"},
					{"12", "Jacob Smith"},
					{"13", "Kevin Smith"},
					{"14", "Larry Smith"},
					{"15", "Michael Smith"},
					{"16", "Nancy Smith"},
					{"17", "Oliver Smith"},
					{"18", "Patrick Smith"},
					{"19", "Quinn Smith"},
					{"20", "Robert Smith"},
					{"21", "Sarah Smith"},
					{"22", "Tim Smith"},
					{"23", "Uma Smith"},
					{"24", "Victor Smith"},
					{"25", "William Smith"},
					{"26", "Xavier Smith"},
				})),
			//Live(),
			//	AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
			//		var user models.User
			//		database.DB.Find(&user, state[0])
			//		ctx.Set("User.Name", user.Name)
			//		return state, nil
			//	}).
			//	OptionLabelFromValue(func(ctx *context.FieldContext[models.Appointment], value string) string {
			//		var user models.User
			//		database.DB.Find(&user, value)
			//		return user.Name
			//	}).
			//	SearchResultsUsing(func(ctx *context.FieldContext[models.Appointment], search string) (collections.IOrderedMap[string, string], error) {
			//		var users []models.User
			//		dbQuery := database.DB.Limit(50)
			//
			//		// Only filter by search if it's not empty
			//		if strings.TrimSpace(search) != "" {
			//			dbQuery = dbQuery.Where("name LIKE ?", "%"+search+"%")
			//		}
			//
			//		err := dbQuery.Find(&users).Error
			//		if err != nil {
			//			return nil, err
			//		}
			//
			//		// Create the ordered map
			//		results := collections.NewOrderedMap[string, string]()
			//		for _, u := range users {
			//			results.Set(fmt.Sprint(u.ID), u.Name)
			//		}
			//
			//		return results, nil
			//	}),
			////FormInput("User.ID").
			//	ModeDecimal().
			//	Live().
			FormInput("Title").
				Required().
				DefaultValue("Whatever").
				Attributes(templ.Attributes{
					"Hello": "World",
				}).
				Live().AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
				ctx.Set("Description", "Title updated to: "+state[0])
				return state, nil
			}),
			FormSelect("joe").Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
				{"joe", "Joe"},
				{"harry", "Larry"},
			})).Native().ReadOnly().DefaultValue("joe"),
			FormRange("a").Label("Whatever").Live(),
			FormRadio("b").OptionsUnordered(map[string]string{
				"apple":  "Apple",
				"orange": "Orange",
			}).ReadOnly().DefaultValue("orange").Grouped(),
			FormSwitch("c").DefaultValue("on"),
			//MutateStateBeforeValidate(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
			//	if len(state) == 0 {
			//		return state, nil
			//	}
			//	logger.Warn("In mutate state before validate! VALUE %v", state)
			//	return []string{state[0] + "-validate"}, nil
			//}).
			//MutateStateBeforeFill(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
			//	if len(state) == 0 {
			//		return state, nil
			//	}
			//	logger.Warn("In mutate state before fill! VALUE %v", state)
			//	return []string{state[0] + "-fill"}, nil
			//}),
			FormInput("User.Name").
				Live().
				Required().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
					ctx.Set("dates/testing/Title", state[0])
					err := ctx.Set("options/status/Status", "scheduled")
					if err != nil {
						logger.Error(err.Error())
					}
					return state, nil
				}).
				DefaultValue("Harry Smtih"),
			FormTextArea("Description").
				DefaultValue("Whatever dude").
				Required(),
			FormCard("dates").
				Collapsable().
				StartCollapsed().
				CollapseDurationMs(2000).
				Label("Dates").
				Description("Set the dates for your appointment").
				Schema(
					FormDateTime("StartTime").Label("Start Time").Required().ColumnSpanFixed(1),
					FormDateTime("EndTime").Label("End Time").Required().ColumnSpanFixed(1),
					FormDateTime("aaa").Label("End Time").Required().ColumnSpanFull(),
					FormDateTime("aaa").Label("End Time").Required().ColumnSpanFixed(1),
					FormGrid("testing").
						Schema(
							//FormInput("Title").
							//	Live().
							//	Rules(
							//		RuleRequired(),
							//	).
							//	ColumnSpanFixed(1).
							//	AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
							//		if len(state) == 0 {
							//			return state, nil
							//		}
							//		ctx.Set("../../Description", "Title updated to: "+state[0])
							//		return state, nil
							//	}),
						),
				).
				SchemaColumnsFixed(2),
			FormFileUpload("related_files").
				Multiple().
				MaxSizeBytes(561926187),
			FormTabs("options").
				Aside().
				Schema(
					FormTab("status").
						Title("Status").
						PrefixIcon(icons.SquaresExclude).
						Schema(
							FormRadio("Status").
								Live().
								AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
									ctx.Set("../../dates/testing/Title", state[0])

									return state, nil
								}).
								Options(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
									{"scheduled", "Scheduled"},
									{"completed", "Completed"},
									{"cancelled", "Cancelled"},
								})).
								Descriptions(
									map[string]string{
										"scheduled": "Scheduled for the future",
										"completed": "Completed your task!",
										"cancelled": "Task was cancelled.",
									},
								),
						),
					FormTab("files").
						PrefixText("24").
						Schema(
							//FormFileUpload("related_files").
							//	Multiple().
							//	Accept([]string{"image/png", "image/jpeg", "image/jpg"}).
							//	StoreUsing(files.StoreFilesUsing[models.Appointment]("test_files")).
							//	FindFilesUsing(files.FindFilesUsing[models.Appointment]("test_files")).
							//	DeleteFilesUsing(files.DeleteFilesUsing[models.Appointment]("test_files")),
						),
				),
		)
}
