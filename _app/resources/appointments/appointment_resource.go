//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Appointment -source=./_app/models/appointment.go
package appointments

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	table2 "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
	"github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/gorm"
)

func GetAppointmentResource() AppointmentResource {
	policy.RegisterPolicy(&models.Appointment{}, &AppointmentPolicy{})
	gormDriver := drivers.NewGormDriver[models.Appointment](database.DB)
	return Resource("Appointments").
		Driver(gormDriver).
		Icon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewViewPage(),
			NewCreatePage(),
		)
}

func GetAppointmentTable() *table2.TableDefinition[models.Appointment] {
	return Table("appointments").
		Driver(drivers.NewGormDriver[models.Appointment](database.DB)).
		ClickUrlFn(func(ctx *context.TableRowContext[models.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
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
	).BulkActions(
		action.NewBulkActionResolvable[models.Appointment]("Hello").
			Label("hello"),
	)
}

func GetAppointmentForm() *form.FormDefinition[models.Appointment] {
	return Form("").
		Driver(drivers.NewGormDriver[models.Appointment](database.DB)).
		Schema(
			FormSelect("MultiStatus").
				DefaultValue("1").
				Label("User").
				Live().
				Searchable().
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

			FormInput("User.Name").
				Live().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Appointment]) ([]string, error) {
					logger.Warn("HELLO")
					return state, nil
				}).
				DefaultValue("Harry Smtih"),
			FormTextArea("Description").Required(),
			FormCard("dates").
				Collapsable().
				StartCollapsed().
				CollapseDurationMs(2000).
				Label("Dates").
				Description("Set the dates for your appointment").
				Schema(
					FormDateTime("StartTime").Label("Start Time").ColumnSpanFixed(1),
					FormDateTime("EndTime").Label("End Time").ColumnSpanFixed(1),
					FormDateTime("aaa").Label("End Time").ColumnSpanFull(),
					FormDateTime("aaa").Label("End Time").ColumnSpanFixed(1),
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
				).
				SchemaColumnsFixed(2),
			FormTabs("options").
				Aside().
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
							FormFileUpload("related_files").
								Multiple().
								Accept([]string{"image/png", "image/jpeg", "image/jpg"}).
								StoreUsing(func(ctx *context.FormSubmitContext[models.Appointment], fhs []*multipart.FileHeader) error {
									for _, fh := range fhs {
										src, err := fh.Open()
										if err != nil {
											return err
										}

										dest := "test_files/" + fh.Filename
										out, err := os.Create(dest)
										if err != nil {
											src.Close()
											return err
										}

										if _, err := io.Copy(out, src); err != nil {
											src.Close()
											out.Close()
											return err
										}

										src.Close()
										out.Close()
									}
									return nil
								}).
								FindFilesUsing(func(ctx *context.FieldContext[models.Appointment]) ([]field.IFileUploadFile, error) {
									dir := "test_files"
									entries, err := os.ReadDir(dir)
									if err != nil {
										return nil, err
									}

									files := make([]field.IFileUploadFile, 0, len(entries))
									for _, entry := range entries {
										if entry.IsDir() {
											continue
										}

										info, err := entry.Info()
										if err != nil {
											continue
										}

										files = append(files, &field.FileUploadFile{
											ID:   info.Name(),
											Name: info.Name(),
											Size: info.Size(),
											Type: "",                           // optionally detect MIME type
											URL:  "/test_files/" + info.Name(), // adjust based on your server setup
										})
									}

									return files, nil
								}).
								DeleteFilesUsing(func(ctx *context.FormSubmitContext[models.Appointment], paths []string) error {
									var err error
									for _, p := range paths {
										err = os.Remove("test_files/" + p)
										if err != nil {
											return err
										}
									}
									return nil
								}),
						),
				),
		)
}
