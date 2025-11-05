//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./_app/models/appointment.go
package appointments

import (
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	bootstrapAuth "github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	table2 "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

type CheckArgs struct {
	Appointment models.Appointment
	Name        string
}

func GetAppointmentResource() AppointmentResource {
	//auth.Define("check", func(ctx *context.Context, args ...interface{}) bool {
	//	return ctx.UnwrapUser().Email == "august@sosick.ca"
	//})

	bootstrapAuth.Define("check", func(user *models.User, args CheckArgs) bool {
		return user.Active == true
	})

	bootstrapAuth.Check("check", &models.User{}, CheckArgs{})

	gormDriver := drivers.NewGormDriver[models.Appointment](database.DB)
	r := Resource("Appointments").
		Driver(gormDriver).
		Icon(icons.Calendar).
		//Table(*GetAppointmentTable()).
		//Form(GetAppointmentForm()).
		NavGroup("Resources")
	r.Pages(
		NewListPage(),
		NewViewPage(),
		NewCreatePage(),
		//r.NewListPage().
		//	Icon(icons.CalendarClock).
		//	Title("Appointments").
		//	SubNavigable().
		//	Description("Your appointments"),
		//r.NewListPage().
		//	Title("User").
		//	HeaderWidgets().
		//	HeaderActions(),
		//r.NewCreatePage().
		//	Icon(icons.Pencil).
		//	Title("Create Appointment").
		//	SubNavigable(),
		//r.NewEditPage(),
	)
	return r
}

func GetAppointmentTable() *table2.TableDefinition[models.Appointment] {
	return Table("appointments").
		Driver(drivers.NewGormDriver[models.Appointment](database.DB)).
		ClickUrlFn(func(ctx *context.TableRowContext[models.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		InfiniteScroll().
		Columns(
			TextColumn("Title").
				LabelFn(func(ctx *context.ColumnContext) string {
					auth().Define("check", func(user *models.User) bool {

					})
					//if auth.Can(&ctx.Context, "check", ctx.UnwrapUser()) {
					//	return "Title"
					//}
					//return "Title (hidden)"
					return "Title"
				}).
				Searchable(),
			TextColumn("StartTime").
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
		TextFilter("title"),
		filter.NewTabFilterConcrete[models.Appointment]("status").
			GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
				query.Where("status = ?", ctx.Value)
			}).Tabs(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
			{"scheduled", "Scheduled"},
			{"completed", "Completed"},
			{"cancelled", "Cancelled"},
		})).AboveTable(),
		filter.NewDateFilterConcrete[models.Appointment]("start_date").
			Label("Start Date Above").
			Placeholder("Select a date").
			GormQuery(func(query *gorm.DB, ctx context.FilterQueryContext) {
				query.Where("start_time >= ?", ctx.Value)
			}),
	).RowActions(
		RowAction("hello").Callback(func(ctx *context.TableRowActionContext[models.Appointment]) {
			logger.Warn("In row action!")
		}),
	)
}

func GetAppointmentForm() *form.FormDefinition[models.Appointment] {
	return Form("").
		Driver(drivers.NewGormDriver[models.Appointment](database.DB)).
		Schema(
			FormSelect("User.ID").
				DefaultValue("1").
				Label("User").
				Live().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
					var user models.User
					database.DB.Find(&user, state[0])
					ctx.Set("User.Name", user.Name)
					return state, nil
				}).
				OptionLabelFromValue(func(ctx *context.FieldContext[models.Appointment], value string) string {
					var user models.User
					database.DB.Find(&user, value)
					return user.Name
				}).
				SearchResultsUsing(func(ctx *context.FieldContext[models.Appointment], search string) (collections.IOrderedMap[string, string], error) {
					var users []models.User
					dbQuery := database.DB.Limit(50)

					// Only filter by search if it's not empty
					if strings.TrimSpace(search) != "" {
						dbQuery = dbQuery.Where("name LIKE ?", "%"+search+"%")
					}

					err := dbQuery.Find(&users).Error
					if err != nil {
						return nil, err
					}

					// Create the ordered map
					results := collections.NewOrderedMap[string, string]()
					for _, u := range users {
						results.Set(fmt.Sprint(u.ID), u.Name)
					}

					return results, nil
				}),
			//FormInput("User.ID").
			//	ModeDecimal().
			//	Live().

			FormInput("User.Name").
				Live().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
					logger.Warn("HELLO")
					return state, nil
				}).
				DefaultValue("Harry Smtih").
				ReadOnlyFn(func(ctx *context.FieldContext[models.Appointment]) bool {
					return ctx.Operation == "create" || ctx.Operation == "edit"
				}),
			FormTextArea("Description"),
			FormGrid("dates").Schema(
				FormDateTime("StartTime").Label("Start Time").ColumnSpanFixed(1),
				FormDateTime("EndTime").Label("End Time").ColumnSpanFixed(1),
				FormInput("Title").
					Live().
					Rules(
						RuleRequired(),
					).
					ColumnSpanFixed(1).
					AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
						if len(state) == 0 {
							return state, nil
						}
						ctx.Set("../Description", "Title updated to: "+state[0])
						return state, nil
					}),
			).SchemaColumnsFixed(2),
			FormTabs("options").
				Tabs(
					FormTab("status").
						Title("Status").
						PrefixIcon(icons.SquaresExclude).
						Schema(
							FormRadio("Status").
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
							FormFileUpload("related_files"),
						),
				),
		)
}
