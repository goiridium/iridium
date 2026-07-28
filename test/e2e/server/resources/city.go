// E2E test resources - City model with GORM driver and seeded data.
package resources

import (
	"fmt"
	"strconv"
	"time"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	tableFilter "github.com/iridiumgo/iridium/core/table/filter"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func init() {
	batch.RegisterUserType[City]()
}

// City is the test model
type City struct {
	gorm.Model
	Name        string
	Region      string
	Founded     time.Time
	Population  uint
	Logo        string
	DataFile    string
	Description string
	Notes       string
}

func (c City) GetID() uint {
	return c.ID
}

// InitDB creates an in-memory SQLite DB seeded with cities.
func InitDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("e2e: failed to open database: " + err.Error())
	}
	if err := db.AutoMigrate(&City{}); err != nil {
		panic("e2e: failed to migrate: " + err.Error())
	}

	// 15 cities with alphabetically spread names so sort tests are deterministic.
	cities := []City{
		{Name: "Auckland", Region: "Edmonton", Population: 1_700_000},
		{Name: "Berlin", Region: "Edmonton", Population: 3_700_000},
		{Name: "Calgary", Region: "Edmonton", Population: 1_300_000},
		{Name: "Dallas", Region: "Edmonton", Population: 1_300_000},
		{Name: "Edinburgh", Region: "Edmonton", Population: 530_000},
		{Name: "Frankfurt", Region: "Red Deer", Population: 760_000},
		{Name: "Glasgow", Region: "Red Deer", Population: 633_000},
		{Name: "Helsinki", Region: "Red Deer", Population: 660_000},
		{Name: "Istanbul", Region: "Red Deer", Population: 15_000_000},
		{Name: "Jakarta", Region: "Red Deer", Population: 10_500_000},
		// These 5 appear only on page 2 (with default per-page of 10)
		{Name: "Montreal", Region: "Kamloops", Population: 4_200_000},
		{Name: "Ottawa", Region: "Kamloops", Population: 1_000_000},
		{Name: "Toronto", Region: "Kamloops", Population: 4_000_000},
		{Name: "Vancouver", Region: "Kamloops", Population: 2_000_000},
		{Name: "Zurich", Region: "Kamloops", Population: 415_000},
	}
	db.Create(&cities)
	return db
}

// NewCityResource constructs the City resource for the E2E panel.
func NewCityResource() resource.IResource[City] {
	driver := gormdriver.Get[City]()
	return resource.NewResource[City]("City").
		Driver(driver).
		NavigationIcon(icons.Building).
		NavigationGroup("Resources").
		Pages(
			newListPage(driver),
			newCreatePage(driver),
			newEditPage(driver),
			newViewPage(driver),
			newInfiniteListPage(driver),
			newLayoutPage(driver),
			newFlyoutFixturePage(),
		)
}

func newFlyoutFixturePage() panelPage.IPanelPage {
	deepPages := make([]panelPage.IPanelPage, 0, 20)
	for i := 1; i <= 20; i++ {
		deepPages = append(deepPages, panel.NewCustomPanelPage(
			fmt.Sprintf("Deep item %02d", i),
			fmt.Sprintf("deep-item-%02d", i),
		))
	}

	nested := panel.NewCustomPanelPage("Nested group", "nested").
		SubPages(deepPages...)

	fixturePages := make([]panelPage.IPanelPage, 0, 11)
	for i := 1; i <= 10; i++ {
		fixturePages = append(fixturePages, panel.NewCustomPanelPage(
			fmt.Sprintf("Flyout item %02d", i),
			fmt.Sprintf("flyout-item-%02d", i),
		))
	}
	fixturePages = append(fixturePages, nested)

	return panel.NewCustomPanelPage("Flyout fixture", "flyout-fixture").
		NavigationIcon(icons.Building).
		SubPages(fixturePages...)
}

func getCityTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City, gormdriver.GormSearchQuery[City], gormdriver.GormSortQuery[City]]("Name").Sortable(),
			tableComponents.NewTextColumnResolvable[City, gormdriver.GormSearchQuery[City], gormdriver.GormSortQuery[City]]("Population").Sortable(),
		)
}

func getCityInfiniteTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		InfiniteScroll().
		Live().
		Columns(
			tableComponents.NewTextColumnResolvable[City, gormdriver.GormSearchQuery[City], gormdriver.GormSortQuery[City]]("Name").Sortable(),
			tableComponents.NewTextColumnResolvable[City, gormdriver.GormSearchQuery[City], gormdriver.GormSortQuery[City]]("Population").Sortable(),
		).
		Filters(
			tableFilter.NewSelectFilterResolvable[City, gormdriver.GormFilterQuery[City]]("Region").
				Hidden().
				Query(func(query *gorm.DB, ctx *ctxTable.FilterQuery) {
					query.Where("region = ?", ctx.Get())
				}),
		)
}

func getCityForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		Schema(
			components.NewInputResolvable[City, string]("Name").
				Required().
				MinLength(2).
				MaxLength(100),
			components.NewInputResolvable[City, int]("Population").
				Numeric().
				Live().
				DebounceMs(300),
			components.NewFileUploadResolvable[City]("Logo").
				Path("city_logos").
				StorageMaxFileCount(1).
				MaxSizeBytes(5*1024*1024).
				Accept([]string{"image/jpeg", "image/png", "image/gif"}).
				BlockedExtensions([]string{".exe", ".sh", ".bat"}).
				MaxFilenameLength(100).
				Draggable().
				Deletable(),
			components.NewFileUploadResolvable[City]("DataFile").
				Path("city_data").
				AllowedExtensions([]string{".csv"}).
				StorageMaxFileCount(1).
				MaxSizeBytes(1024*1024).
				Draggable().
				Deletable(),
		).
		Action(func(model *City, ctx *ctxForm.FormSubmit[City]) error {
			// E2E submissions exercise the lifecycle without mutating the shared fixture.
			return nil
		})
}

func newListPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("", "", getCityTable(driver)).
		Title("Cities").
		Description("List of cities")
}

func newInfiniteListPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("Infinite", "infinite", getCityInfiniteTable(driver)).
		Title("Cities (Infinite Scroll)").
		Description("Cities with infinite scroll")
}

func newViewPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormRecordPage[City]("view", "{id}/view", getCityForm(driver)).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[City]) string {
			return "Viewing #" + strconv.Itoa(int(ctx.Model.ID)) + " City"
		}).
		Description("Viewing a city")
}

func newCreatePage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("create", "create", getCityForm(driver)).
		Title("Create City").
		Description("Create a new city")
}

func newEditPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormRecordPage[City]("edit", "{id}/edit", getCityForm(driver)).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[City]) string {
			return "Editing #" + strconv.Itoa(int(ctx.Model.ID)) + " City"
		}).
		Description("Edit a city")
}

// getLayoutForm builds a form that exercises column spans, grid nesting,
// card sections, and the textarea component for E2E layout testing.
func getLayoutForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		SchemaColumnsFixed(2).
		Schema(
			// Full-width name field
			components.NewInputResolvable[City, string]("Name").
				Required().
				Label("City Name").
				ColumnSpanFull(),

			// Two side-by-side fields (each spans 1 column in the 2-col grid)
			components.NewInputResolvable[City, int]("Population").
				Numeric().
				Label("Population"),

			components.NewInputResolvable[City, string]("Logo").
				Label("Logo URL"),

			// Full-width textarea with 4 rows
			components.NewTextAreaResolvable[City, string]("Description").
				Label("Description").
				Rows(4).
				Placeholder("Enter a description...").
				ColumnSpanFull(),

			// Card section containing two nested fields
			layout.NewCardResolvable[City]("details-card").
				Label("Additional Details").
				SchemaColumnsFixed(2).
				ColumnSpanFull().
				Schema(
					components.NewTextAreaResolvable[City, string]("Notes").
						Label("Internal Notes").
						Rows(3).
						Placeholder("Notes..."),

					components.NewInputResolvable[City, int]("Population").
						Numeric().
						Label("Population (in card)").
						Disabled(),
				),
		)
}

func newLayoutPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("layout", "layout", getLayoutForm(driver)).
		Title("Layout Test").
		Description("Tests form layout features")
}
