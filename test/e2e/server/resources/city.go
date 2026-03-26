// E2E test resources — City model with GORM driver and seeded data.
package resources

import (
	"strconv"
	"time"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	panelPage "github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/resource"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func init() {
	batch.RegisterUserType[City]()
}

// City is the test model
type City struct {
	gorm.Model
	Name       string
	Founded    time.Time
	Population uint
	Logo       string
}

func (c City) GetId() uint {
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

	cities := []City{
		{Name: "Toronto", Founded: time.Date(1793, 8, 27, 0, 0, 0, 0, time.UTC), Population: 4_000_000},
		{Name: "Calgary", Founded: time.Date(1894, 11, 7, 0, 0, 0, 0, time.UTC), Population: 1_000_000},
		{Name: "Vancouver", Founded: time.Date(1886, 4, 6, 0, 0, 0, 0, time.UTC), Population: 2_000_000},
		{Name: "Montreal", Founded: time.Date(1642, 5, 17, 0, 0, 0, 0, time.UTC), Population: 4_200_000},
		{Name: "Ottawa", Founded: time.Date(1826, 9, 26, 0, 0, 0, 0, time.UTC), Population: 1_000_000},
	}
	db.Create(&cities)
	return db
}

// NewCityResource constructs the City resource for the E2E panel.
func NewCityResource() resource.IResource[City] {
	driver := gormdriver.Get[City]()
	return resource.NewResource[City]("City").
		Driver(driver).
		Icon(icons.Building).
		NavGroup("Resources").
		Pages(
			newListPage(driver),
			newCreatePage(driver),
			newEditPage(driver),
			newViewPage(driver),
		)
}

func getCityTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City, gormdriver.GormSearchQuery[City], gormdriver.GormSortQuery[City]]("Name").Sortable(),
			tableComponents.NewTextColumnResolvable[City, gormdriver.GormSearchQuery[City], gormdriver.GormSortQuery[City]]("Population").Sortable(),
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
		)
}

func newListPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("", "", getCityTable(driver)).
		Title("Cities").
		Description("List of cities")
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
