//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Job -source=./core/driver/jobdriver/job_driver.go -driver=jobs -config=./iridium.json
package job_exact

import (
	"fmt"
	"sort"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/jobdriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	table2 "github.com/iridiumgo/iridium/core/table"
)

var driver = jobdriver.NewJobArrayDriver()

func GetJobResource() JobResource {
	driver = jobdriver.NewJobArrayDriver()
	return Resource("Jobs Exact").
		Driver(driver).
		Icon(icons.Briefcase).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewCreatePage(),
			NewViewPage(),
		)
}

func GetJobTable() *table2.TableDefinition[jobdriver.Job] {
	return Table("jobs", driver).
		ClickUrlFn(func(ctx *context.TableRowContext[jobdriver.Job]) string {
			return "/admin/jobs/" + fmt.Sprint(ctx.Model.Id) + "/view"
		}).
		Columns(
			TextColumn("Name").
				Label("Name").
				Sortable().
				SortQueryUsing(func(data []jobdriver.Job, ctx *context.ColumnSortQueryContext) []jobdriver.Job {
					sort.Slice(data, func(i, j int) bool {
						return data[i].Name < data[j].Name
					})
					return data
				}).
				Searchable(),
			BadgeColumn("Role"),
			TextColumn("YearsOfService").Sortable(),
		).Filters(
		TextFilter("title").
			Query(func(data []jobdriver.Job, ctx *context.FilterQueryContext) []jobdriver.Job {
				return data
			}),
		//filter.NewTabFilterConcrete[jobdriver.Job]("job").
		//	Tabs(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
		//		{"scheduled", "Scheduled"},
		//		{"completed", "Completed"},
		//		{"cancelled", "Cancelled"},
		//	})).
		//	ArrayQuery(func(data []jobdriver.Job, ctx context.FilterQueryContext) []jobdriver.Job {
		//		var filtered = make([]jobdriver.Job, 0)
		//		for _, i := range data {
		//			if i.Name == ctx.Value {
		//				filtered = append(filtered, i)
		//			}
		//		}
		//		return filtered
		//	}).AboveTable(),
		//filter.NewDateFilterConcrete[jobdriver.Job]("start_date").
		//	Label("Start Date Above").
		//	Placeholder("Select a date").
		//	ArrayQuery(func(data []jobdriver.Job, ctx context.FilterQueryContext) []jobdriver.Job {
		//		return data
		//	}),
	).RowActions(
	//RowAction("hello").Callback(func(ctx *context.TableRowActionContext[models.Appointment]) {
	//	logger.Warn("In row action!")
	//}),
	).BulkActions(
	//action.NewBulkActionResolvable[models.Appointment]("Hello").
	//	Label("hello"),
	)
}

func GetJobForm() *form.FormDefinition[jobdriver.Job] {
	return Form("", driver).
		Schema(
			FormInput("Name").ModeText().Text(),
			FormInput("Role").
				ModeText().Text().
				Live().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[jobdriver.Job]) ([]string, error) {
					ctx.Set("Name", state[0]+" Joe Smith")
					return []string{state[0] + "Hey this is your new role buddy!"}, nil
				}),
			FormInput("YearsOfService").Number().ModeNumeric(),
		)
}

func NewListPage() page.IPanelPage {

	return panel.NewPanelTablePage[jobdriver.Job]("view", "", GetJobTable()).
		Title("Jobs").
		Description("List of jobs powered by an in-memory array").
		HeaderActions(
			actions.NewActionResolvable[*context.PanelPageContext]("create").
				Label("Create Job").
				Icon(icons.Hammer).
				Callback(func(ctx *context.PanelPageContext) {
					ctx.HXRedirect("/jobs/create")
				}),
		).
		ContentSize(enum.PageSize6Xl)
}

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[jobdriver.Job]("Create", "/create", GetJobForm()).
		Title("Create Job").
		Description("Define a new jov and save it to your interal array.")
}

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormRecordPage[jobdriver.Job]("view", "/{id}/view", GetJobForm(), driver)
}
