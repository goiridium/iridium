//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Job -source=./_app/models/job.go -driver=array
package job

import (
	"fmt"
	"strings"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	table2 "github.com/iridiumgo/iridium/core/table"
)

var jobs []models.Job

func init() {
	for i := range 100_000 {
		x := uint(i)
		jobs = append(jobs, models.Job{
			Id:             x,
			Name:           fmt.Sprintf("Job %d", i),
			Role:           fmt.Sprintf("Role %d", i),
			YearsOfService: i,
		})
	}
}

func GetJobResource() JobResource {

	arrayDriver := arraydriver.NewArrayDriver[models.Job](&jobs)
	return Resource("Jobs").
		Driver(arrayDriver).
		Icon(icons.Briefcase).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewCreatePage(),
			NewViewPage(),
			NewEditPage(),
		)
}

func GetJobTable() *table2.TableDefinition[models.Job] {
	return Table("jobs", arraydriver.NewArrayDriver[models.Job](&jobs)).
		ClickUrlFn(func(ctx *context.TableRowContext[models.Job]) string {
			return "/admin/jobs/" + fmt.Sprint(ctx.Model.Id) + "/view"
		}).
		InfiniteScroll().
		Columns(
			TextColumn("Name").
				Label("Name").
				Sortable().
				Searchable().
				SortQueryUsing(func(a, b *models.Job, ctx *context.ColumnSortQueryContext) bool {
					return strings.Compare(a.Name, b.Name) > 0
				}).
				SearchQueryUsing(func(data *models.Job, ctx *context.ColumnSearchQueryContext) bool {
					return strings.Contains(data.Name, ctx.Value)
				}),
			BadgeColumn("Role"),
			TextColumn("YearsOfService").Sortable(),
		).Filters(
		TextFilter("title").
			Query(func(data *models.Job, ctx *context.FilterQueryContext) bool {
				return data.Name == ctx.Value
			}),
		//filter.NewTabFilterConcrete[models.Job]("job").
		//	Tabs(collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
		//		{"scheduled", "Scheduled"},
		//		{"completed", "Completed"},
		//		{"cancelled", "Cancelled"},
		//	})).
		//	ArrayQuery(func(data []models.Job, ctx context.FilterQueryContext) []models.Job {
		//		var filtered = make([]models.Job, 0)
		//		for _, i := range data {
		//			if i.Name == ctx.Value {
		//				filtered = append(filtered, i)
		//			}
		//		}
		//		return filtered
		//	}).AboveTable(),
		//filter.NewDateFilterConcrete[models.Job]("start_date").
		//	Label("Start Date Above").
		//	Placeholder("Select a date").
		//	ArrayQuery(func(data []models.Job, ctx context.FilterQueryContext) []models.Job {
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

func GetJobForm() *form.FormDefinition[models.Job] {
	return Form("", arraydriver.NewArrayDriver[models.Job](&jobs)).
		Schema(
			FormInput("Name").ModeText().Text(),
			FormInput("Role").
				ModeText().Text().
				Live().
				AfterStateUpdated(func(state []string, ctx *context.FieldContext[models.Job]) ([]string, error) {
					ctx.Set("Name", state[0]+" Joe Smith")
					return []string{state[0] + "Hey this is your new role buddy!"}, nil
				}),
			FormInput("YearsOfService").Number().ModeNumeric(),
		)
}

func NewListPage() page.IPanelPage {

	return panel.NewPanelTablePage[models.Job]("view", "", GetJobTable()).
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
	return panel.NewPanelFormPage[models.Job]("Create", "/create", GetJobForm()).
		Title("Create Job").
		Description("Define a new jov and save it to your interal array.")
}

func NewEditPage() page.IPanelPage {
	return panel.NewPanelFormRecordPage[models.Job]("Create", "/{id}/edit", GetJobForm(), arraydriver.NewArrayDriver[models.Job](&jobs)).
		Title("Edit Job").
		Description("Define a new jov and save it to your interal array.").
		ActionCallback(func(model *models.Job, ctx *context.FormSubmitContext[models.Job]) error {
			driver := arraydriver.NewArrayDriver[models.Job](&jobs)
			driver.Update(model)
			return nil
		})

}

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormRecordPage[models.Job]("view", "/{id}/view", GetJobForm().Disabled(), arraydriver.NewArrayDriver[models.Job](&jobs))
}
