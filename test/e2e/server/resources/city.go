// E2E test resources - City model with GORM driver and seeded data.
package resources

import (
	"fmt"
	"strconv"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/page/panel"
	panelPage "github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	tableAction "github.com/goiridium/iridium/core/table/action"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	tableFilter "github.com/goiridium/iridium/core/table/filter"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func init() {
	batch.RegisterUserType[City]()
}

// City is the test model
type City struct {
	gorm.Model
	Name               string
	Region             string
	Founded            time.Time
	Inspected          time.Time
	Population         uint
	Logo               string
	DataFile           string
	Description        string
	Notes              string
	ArchivedPopulation uint
	Featured           bool
	Tags               []string                           `gorm:"-"`
	FixedSlots         []CityFixedSlot                    `gorm:"-"`
	Attributes         []collections.Pair[string, string] `gorm:"serializer:json"`
}

type CityFixedSlot struct {
	Label     string
	StartTime time.Time
	EndTime   time.Time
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
	// Every connection to ":memory:" opens its own empty database, so the pool
	// must never grow past one or a concurrent request would see no data.
	sqlDB, err := db.DB()
	if err != nil {
		panic("e2e: failed to get sql.DB: " + err.Error())
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&City{}); err != nil {
		panic("e2e: failed to migrate: " + err.Error())
	}
	if err := SeedCities(db); err != nil {
		panic("e2e: failed to seed: " + err.Error())
	}
	return db
}

// SeedCities replaces every city with the seed data, restarting IDs at 1 so
// tests can rely on fixed record URLs such as /test/city/1/edit.
func SeedCities(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(&City{}).Error; err != nil {
			return err
		}
		// sqlite_sequence only exists for AUTOINCREMENT tables; without it,
		// SQLite already reuses rowids once the table is empty.
		if tx.Migrator().HasTable("sqlite_sequence") {
			if err := tx.Exec("DELETE FROM sqlite_sequence WHERE name = ?", "cities").Error; err != nil {
				return err
			}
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
		return tx.Create(&cities).Error
	})
}

// NewCityResource constructs the City resource for the E2E panel.
func NewCityResource() resource.IResource[City] {
	source := gormdriver.Get[City]().
		WithFilter("Region", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("region = ?", filter.Get())
		})
	return resource.NewResource[City]("City").
		NavigationIcon(icons.Building).
		NavigationGroup("Resources").
		Pages(
			newListPage(source),
			newModalListPage(source),
			newModalTooltipPage(source),
			newShortcutsPage(source),
			newRowMenuPage(source),
			newChartPage(source),
			newCreatePage(source),
			newEditPage(source),
			newViewPage(source),
			newInfiniteListPage(source),
			newInfiniteActionsPage(source),
			newPagedActionsPage(source),
			newClearablePage(source),
			newLayoutPage(source),
			newQuietFormPage(source),
			newRepeaterPage(source),
			newRepeaterValidationPage(source),
			newKeyValuePage(source),
			newReadOnlyPickerPage(source),
			newDatesPage(source),
			newLivePage(source),
			newLivePasswordPage(source),
			newLiveRangePage(source),
			newWizardPage(source),
			newColourPage(source),
			newWidgetsPage(source),
			newSingleLineSelectPage(source),
			newKeyboardSelectPage(source),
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

	// First in the City flyout, whose list scrolls after about a dozen
	// items, so the flyout tests reach it without scrolling.
	return panel.NewCustomPanelPage("Flyout fixture", "flyout-fixture").
		NavigationIcon(icons.Building).
		NavigationOrder(1).
		SubPages(fixturePages...)
}

func getCityTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name").Sortable().Searchable(),
			tableComponents.NewTextColumnResolvable[City]("Population").Sortable().Numeric(),
		).
		Filters(
			tableFilter.NewTextFilterResolvable[City]("Region").Label("City region").AboveTable(),
		).
		BulkActions(
			tableAction.NewBulkActionResolvable[City]("verify-selected", nil).
				Label("Verify selected").
				Callback(func(ctx *ctxTable.TableBulkAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-Count", strconv.Itoa(len(ctx.Models)))
					return nil
				}),
		)
}

// getCityShortcutTable has plain-letter shortcuts on a header action and a
// row action, next to the table search, for the keyboard shortcut specs.
// Each action names itself in a response header.
func getCityShortcutTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name").Sortable().Searchable(),
		).
		HeaderActions(
			tableAction.NewHeaderActionResolvable[City]("shortcut-new").
				Label("New").
				Shortcut("N").
				Callback(func(ctx *ctxTable.Table[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "new")
					return nil
				}),
			tableAction.NewHeaderActionResolvable[City]("shortcut-note").
				Label("Add note").
				ModalForm(form.NewForm[City](driver).
					Schema(components.NewInputResolvable[City, string]("Notes")).
					Action(func(ctx *ctxForm.FormSubmit[City]) error { return nil })),
		).
		RowActions(
			tableAction.NewRowActionResolvable[City]("shortcut-edit", nil).
				Label("Edit").
				Shortcut("E").
				Callback(func(ctx *ctxTable.TableRowAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "edit-"+strconv.Itoa(int(ctx.Model.ID)))
					return nil
				}),
		)
}

func getCityModalTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name").Sortable(),
			tableComponents.NewTextColumnResolvable[City]("Population").Sortable().Numeric(),
		).
		ClickModalForm(getCityModalForm(driver)).
		ClickModalTitle("Preview city").
		ClickModalDescription("Submit keeps this preview open and rerenders the form.")
}

func getCityModalForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		RerenderAfterSubmit().
		Schema(
			components.NewInputResolvable[City, string]("Name").Required(),
			// A disabled date-only picker: the browser must send it back as
			// the server rendered it, and a save must keep the stored time
			// (a spec stores one with a time of day).
			components.NewTimeResolvable[City, time.Time]("Founded").Disabled(),
			components.NewInputResolvable[City, int]("Population").
				Numeric().
				Live().
				DebounceMs(150).
				AfterStateUpdated(func(state int, ctx *ctxForm.Field[City]) (int, error) {
					if state > 0 {
						_ = ctx.Set("Description", "population set")
					}
					return state, nil
				}),
			components.NewInputResolvable[City, string]("Description"),
		)
}

func getCityInfiniteTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.NewTable[City](driver).
		InfiniteScroll().
		Live().
		Columns(
			tableComponents.NewTextColumnResolvable[City]("Name").Sortable(),
			tableComponents.NewTextColumnResolvable[City]("Population").Sortable().Numeric(),
		).
		Filters(
			tableFilter.NewSelectFilterResolvable[City]("Region").Hidden(),
		)
}

func getCityForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		WarnOnUnsavedChanges().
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
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			_, err := ctx.Save()
			return err
		})
}

func newListPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("", "", getCityTable(driver)).
		Title("Cities").
		Description("List of cities")
}

func newShortcutsPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("shortcuts", "shortcuts", getCityShortcutTable(driver)).
		Title("Keyboard shortcuts").
		Description("Actions with plain-letter shortcuts")
}

func newModalListPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("modal", "modal", getCityModalTable(driver)).
		Title("Modal Form Test").
		Description("Tests modal forms that rerender after submit")
}

func newInfiniteListPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelTablePage[City]("Infinite", "infinite", getCityInfiniteTable(driver)).
		Title("Cities (Infinite Scroll)").
		Description("Cities with infinite scroll")
}

func newViewPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormRecordPage[City]("view", "{id}/view", getCityForm(driver).Disabled()).
		Operation(enum.FormOperationView.String()).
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

// newQuietFormPage renders the city form with unsaved-change protection
// explicitly disabled, so E2E can confirm the opt-out.
func newQuietFormPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("quiet", "quiet", getCityForm(driver).WarnOnUnsavedChanges(false)).
		Title("Quiet Form").
		Description("City form without unsaved-change protection")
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

					components.NewInputResolvable[City, int]("ArchivedPopulation").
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

// getRepeaterForm builds a create form whose repeater is seeded with three
// items in the draft. Values live in form state only; the test never submits.
func getRepeaterForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.NewForm[City](driver).
		FillState(func(ctx *ctxForm.FormSubmit[City]) error {
			if err := ctx.SetStateCollection("Items", []string{"item-a", "item-b", "item-c"}); err != nil {
				return err
			}
			names := []string{"first", "second", "third"}
			for index, name := range names {
				if err := ctx.SetStateValue(fmt.Sprintf("Items[%d].Name", index), formstate.Present(name)); err != nil {
					return err
				}
			}
			if err := ctx.SetStateCollection("FixedSlots", []string{"slot-a"}); err != nil {
				return err
			}
			for path, value := range map[string]string{
				"FixedSlots[0].Label":     "Morning",
				"FixedSlots[0].StartTime": "0000-01-01T09:00:00.000",
				"FixedSlots[0].EndTime":   "0000-01-01T12:00:00.000",
			} {
				if err := ctx.SetStateValue(path, formstate.Present(value)); err != nil {
					return err
				}
			}
			return nil
		}).
		Schema(
			repeater.NewRepeaterResolvable[City]("Items").
				Reorderable().
				Deletable().
				Duplicable().
				Schema(
					components.NewInputResolvable[City, string]("Name"),
				),
			repeater.NewRepeaterResolvable[City]("FixedSlots").
				FixedCount(1).
				Schema(
					components.NewInputResolvable[City, string]("Label"),
					components.NewTimeResolvable[City, time.Time]("StartTime").
						HideCalendar().
						DefaultHour(9).
						DefaultMinute(0),
					components.NewTimeResolvable[City, time.Time]("EndTime").
						HideCalendar().
						DefaultHour(12).
						DefaultMinute(0),
				),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			return nil
		})
}

func newRepeaterPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	return panel.NewPanelFormPage[City]("repeater", "repeater", getRepeaterForm(driver)).
		Title("Repeater Test").
		Description("Tests repeater structural commands")
}

func newRepeaterValidationPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	definition := form.NewForm[City](driver).
		FillState(func(ctx *ctxForm.FormSubmit[City]) error {
			return ctx.SetStateCollection("Items", []string{"item-a"})
		}).
		Schema(
			repeater.NewRepeaterResolvable[City]("Items").
				Deletable().
				Schema(components.NewInputResolvable[City, string]("Name").Required()),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error { return nil })
	return panel.NewPanelFormPage[City]("repeater-validation", "repeater-validation", definition).
		Title("Repeater Validation Test")
}

// newKeyValuePage is a create form whose key-value field is seeded with three
// pairs in the draft. Its action saves nothing.
func newKeyValuePage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	definition := form.NewForm[City](driver).
		FillState(func(ctx *ctxForm.FormSubmit[City]) error {
			if err := ctx.SetStateCollection("Attributes", []string{"attr-a", "attr-b", "attr-c"}); err != nil {
				return err
			}
			for index, pair := range [][2]string{{"colour", "red"}, {"size", "L"}, {"fit", "slim"}} {
				if err := ctx.SetStateValue(fmt.Sprintf("Attributes[%d].Key", index), formstate.Present(pair[0])); err != nil {
					return err
				}
				if err := ctx.SetStateValue(fmt.Sprintf("Attributes[%d].Value", index), formstate.Present(pair[1])); err != nil {
					return err
				}
			}
			return nil
		}).
		Schema(
			repeater.NewKeyValueResolvable[City]("Attributes").
				Label("Attributes").
				Reorderable(),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error { return nil })
	return panel.NewPanelFormPage[City]("key-value", "key-value", definition).
		Title("Key-value Test")
}

// newDatesPage edits a city's founding date (a date-only picker) and its last
// inspection (a date-and-time picker). A spec stores both with a time of day,
// so the date-only field holds a kept instant, and refreshes the form as a
// live update would.
func newDatesPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	definition := form.NewForm[City](driver).
		Schema(
			components.NewInputResolvable[City, string]("Name").Required(),
			components.NewTimeResolvable[City, time.Time]("Founded"),
			components.NewTimeResolvable[City, time.Time]("Inspected").ShowTime(),
		)
	return panel.NewPanelFormRecordPage[City]("dates", "{id}/dates", definition).
		Title("City Dates")
}

// newReadOnlyPickerPage seeds a read-only multiple date-time picker. Its
// calendar still opens for browsing, but the server rejects any change to a
// read-only field, so nothing clicked there may reach the submission.
func newReadOnlyPickerPage(driver *gormdriver.GormDriver[City]) panelPage.IPanelPage {
	definition := form.NewForm[City](driver).
		RerenderAfterSubmit().
		FillState(func(ctx *ctxForm.FormSubmit[City]) error {
			return ctx.SetStateValue("Occurrences", formstate.Present(
				"2026-09-22T09:30:00.000",
				"2026-09-24T09:30:00.000",
			))
		}).
		Schema(
			components.NewInputResolvable[City, string]("Name"),
			components.NewTimeResolvable[City, time.Time]("Occurrences").
				Multiple().
				ShowTime().
				ReadOnly(),
		).
		Action(func(ctx *ctxForm.FormSubmit[City]) error { return nil })
	return panel.NewPanelFormPage[City]("read-only-picker", "read-only-picker", definition).
		Title("Read-only Picker Test")
}
