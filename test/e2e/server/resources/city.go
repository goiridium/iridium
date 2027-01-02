// E2E test resources - City model with GORM driver and seeded data.
package resources

import (
	"fmt"
	"strconv"
	"time"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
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
	if err := db.AutoMigrate(&City{}, &Entry{}); err != nil {
		panic("e2e: failed to migrate: " + err.Error())
	}
	if err := SeedCities(db); err != nil {
		panic("e2e: failed to seed: " + err.Error())
	}
	if err := SeedEntries(db); err != nil {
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

// NewCityResource constructs the City resource for the E2E panel, on db.
func NewCityResource(db *gorm.DB) resource.IResource[City] {
	source := gormdriver.New[City](db).
		WithFilter("Region", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("region = ?", filter.Get())
		})
	return resource.New[City]("City").
		NavIcon(icons.Building).
		NavGroup("Resources").
		Pages(
			newListPage(source),
			newModalListPage(source),
			newModalTooltipPage(source),
			newMenuTooltipPage(source),
			newShortcutsPage(source),
			newRowMenuPage(source),
			newColumnWidthsPage(source),
			newCompactColumnWidthsPage(source),
			newMiniColumnWidthsPage(source),
			newChartPage(source),
			newCreatePage(source),
			newCreateAnotherPage(source),
			newCreateInPlacePage(source),
			newCreateInModalPage(source),
			newCreateStepsPage(source),
			newCreateStepsInPlacePage(source),
			newCreateStepsInModalPage(source),
			newEditStepsPage(source),
			newEditPage(source),
			newUploadModalPage(source),
			newViewPage(source),
			newInfiniteListPage(source),
			newInfiniteActionsPage(source),
			newPagedActionsPage(source),
			newClickToSelectPage(source),
			newInfiniteRowsPage(source),
			newInfiniteRowsBarPage(source),
			newClearablePage(source),
			newLockingPage(source),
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
			newLiveDatesPage(source),
			newTypedDatesPage(source),
			newDayFirstDatesPage(source),
			newClockLimitsPage(source),
			newDateFilterPage(source),
			newPhoneDatesPage(source),
			newWizardPage(source),
			newErrorsPage(source),
			newManyErrorsPage(source),
			newHandoverPage(source),
			newInlineEditPage(source),
			newColourPage(source),
			newRowColoursPage(source),
			newSelectFiltersPage(source),
			newTwoTablesPage(source),
			newConfirmationsPage(source),
			newTwoFormsPage(source),
			newWidgetRefreshPage(),
			newWidgetsPage(source),
			newSingleLineSelectPage(source),
			newKeyboardSelectPage(source),
			newTabsPage(source),
			newTabButtonsPage(),
			newLongValuesPage(source),
			newFlyoutFixturePage(),
		)
}

func newFlyoutFixturePage() pages.IPanelPage {
	deepPages := make([]pages.IPanelPage, 0, 20)
	for i := 1; i <= 20; i++ {
		deepPages = append(deepPages, pages.NewCustomPanelPage(
			fmt.Sprintf("Deep item %02d", i),
			fmt.Sprintf("deep-item-%02d", i),
		))
	}

	nested := pages.NewCustomPanelPage("Nested group", "nested").
		SubPages(deepPages...)

	fixturePages := make([]pages.IPanelPage, 0, 11)
	for i := 1; i <= 10; i++ {
		fixturePages = append(fixturePages, pages.NewCustomPanelPage(
			fmt.Sprintf("Flyout item %02d", i),
			fmt.Sprintf("flyout-item-%02d", i),
		))
	}
	fixturePages = append(fixturePages, nested)

	// First in the City flyout, whose list scrolls after about a dozen
	// items, so the flyout tests reach it without scrolling.
	return pages.NewCustomPanelPage("Flyout fixture", "flyout-fixture").
		NavIcon(icons.Building).
		NavOrder(1).
		SubPages(fixturePages...)
}

func getCityTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.New[City](driver).
		// The small sizes give the specs of the pager many pages.
		PerPage(10, 25, 50, 1, 2).
		Columns(
			columns.NewText[City]("Name").Sortable().Searchable(),
			columns.NewText[City]("Population").Sortable().Numeric(),
		).
		Filters(
			filters.NewText[City]("Region").Label("City region").AboveTable(),
		).
		BulkActions(
			tableactions.NewBulkAction[City]("verify-selected").
				Label("Verify selected").
				Callback(func(ctx *ctxtable.TableBulkAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-Count", strconv.Itoa(len(ctx.Models)))
					return nil
				}),
		)
}

// getCityShortcutTable has plain-letter shortcuts on a header action, a row
// action and the items of a row menu, next to the table search, for the
// keyboard shortcut specs. Each action names itself in a response header. A
// header action, a row action and a menu item open a form in a modal, and a
// header action and a menu item ask for a confirmation.
func getCityShortcutTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	noteForm := func() *form.FormDefinitionResolvable[City] {
		return form.New[City](driver).
			Schema(fields.NewInput[City]("Notes")).
			Action(func(ctx *ctxform.FormSubmit[City]) error { return nil })
	}
	nameRow := func(name string) func(ctx *ctxtable.TableRowAction[City]) error {
		return func(ctx *ctxtable.TableRowAction[City]) error {
			ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", name+"-"+strconv.Itoa(int(ctx.Model.ID)))
			return nil
		}
	}
	return table.New[City](driver).
		Columns(
			columns.NewText[City]("Name").Sortable().Searchable(),
		).
		HeaderActions(
			tableactions.NewHeaderAction[City]("shortcut-new").
				Label("New").
				Shortcut("N").
				Callback(func(ctx *ctxtable.Table[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "new")
					return nil
				}),
			tableactions.NewHeaderAction[City]("shortcut-note").
				Label("Add note").
				ModalForm(noteForm()),
			tableactions.NewHeaderAction[City]("shortcut-clear").
				Label("Clear notes").
				RequiresConfirmation().
				ConfirmationMessage("Clear every note?").
				Callback(func(ctx *ctxtable.Table[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "clear")
					return nil
				}),
		).
		BulkActions(
			tableactions.NewBulkAction[City]("shortcut-archive").
				Label("Archive").
				Shortcut("Shift+A").
				Callback(func(ctx *ctxtable.TableBulkAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "archive-"+strconv.Itoa(len(ctx.Models)))
					return nil
				}),
		).
		RowActions(
			tableactions.NewRowAction[City]("shortcut-edit").
				Label("Edit").
				Shortcut("E").
				Callback(nameRow("edit")),
			tableactions.NewRowAction[City]("shortcut-note-on").
				Label("Note").
				ModalForm(noteForm()),
		).
		GroupedActions(tableactions.NewRowGroupedActions[City]().MenuActions(
			cityMenuItem("duplicate").Label("Duplicate").Shortcut("D").Callback(nameRow("duplicate")),
			cityMenuItem("remove").Label("Remove").Shortcut("R").RequiresConfirmation().Callback(nameRow("remove")),
			cityMenuItem("write").Label("Write").Shortcut("W").ModalForm(noteForm()),
			cityMenuItem("move").Label("Move").Submenu(
				cityMenuItem("up").Label("Up").Shortcut("U").Callback(nameRow("up")),
			),
			cityMenuItem("mark").Label("Mark").Shortcut("M").Submenu(
				cityMenuItem("seen").Label("Seen").Callback(nameRow("seen")),
				cityMenuItem("later").Label("Later").Shortcut("L").Submenu(
					cityMenuItem("today").Label("Today").Callback(nameRow("today")),
				),
			),
		))
}

func getCityModalTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.New[City](driver).
		Columns(
			columns.NewText[City]("Name").Sortable(),
			columns.NewText[City]("Population").Sortable().Numeric(),
		).
		ClickModalForm(getCityModalForm(driver)).
		ClickModalTitle("Preview city").
		ClickModalDescription("Submit keeps this preview open and rerenders the form.")
}

func getCityModalForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		RerenderAfterSubmit().
		Schema(
			fields.NewInput[City]("Name").Required(),
			// A disabled date-only picker: the browser must send it back as
			// the server rendered it, and a save must keep the stored time
			// (a spec stores one with a time of day).
			fields.NewTime[City]("Founded").Disabled(),
			fields.NewInput[City]("Population").
				Numeric().
				Live().
				Debounce(150*time.Millisecond).
				AfterStateUpdatedAs(func(state int, ctx *ctxform.Field[City]) (int, error) {
					if state > 0 {
						_ = ctx.Set("Description", "population set")
					}
					return state, nil
				}),
			fields.NewInput[City]("Description"),
		)
}

func getCityInfiniteTable(driver *gormdriver.GormDriver[City]) *table.TableDefinition[City] {
	return table.New[City](driver).
		PerPage(10, 2).
		InfiniteScroll().
		Live().
		Columns(
			columns.NewText[City]("Name").Sortable(),
			columns.NewText[City]("Population").Sortable().Numeric(),
		).
		Filters(
			filters.NewSelect[City]("Region").Hidden(),
		)
}

func getCityForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		WarnOnUnsavedChanges().
		Schema(
			fields.NewInput[City]("Name").
				Required().
				MinLength(2).
				MaxLength(100),
			fields.NewInput[City]("Population").
				Numeric().
				Live().
				Debounce(300*time.Millisecond),
			fields.NewFileUpload[City]("Logo").
				Path("city_logos").
				StorageMaxFileCount(1).
				MaxSizeBytes(5*1024*1024).
				Accept([]string{"image/jpeg", "image/png", "image/gif"}).
				BlockedExtensions([]string{".exe", ".sh", ".bat"}).
				MaxFilenameLength(100).
				Draggable().
				Deletable(),
			fields.NewFileUpload[City]("DataFile").
				Path("city_data").
				AllowedExtensions([]string{".csv"}).
				StorageMaxFileCount(1).
				MaxSizeBytes(1024*1024).
				Draggable().
				Deletable(),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			_, err := ctx.Save()
			return err
		})
}

func newListPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("", "", getCityTable(driver)).
		Title("Cities").
		Description("List of cities")
}

func newShortcutsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("shortcuts", "shortcuts", getCityShortcutTable(driver)).
		Title("Keyboard shortcuts").
		Description("Actions with plain-letter shortcuts")
}

func newModalListPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("modal", "modal", getCityModalTable(driver)).
		Title("Modal Form Test").
		Description("Tests modal forms that rerender after submit")
}

func newInfiniteListPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelTablePage[City]("Infinite", "infinite", getCityInfiniteTable(driver)).
		Title("Cities (Infinite Scroll)").
		Description("Cities with infinite scroll")
}

func newViewPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormRecordPage[City]("view", "{id}/view", getCityForm(driver).Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[City]) (string, error) {
			return "Viewing #" + strconv.Itoa(int(ctx.Model.ID)) + " City", nil
		}).
		Description("Viewing a city")
}

func newCreatePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("create", "create", getCityForm(driver)).
		Title("Create City").
		Description("Create a new city")
}

func newEditPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormRecordPage[City]("edit", "{id}/edit", getCityForm(driver)).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[City]) (string, error) {
			return "Editing #" + strconv.Itoa(int(ctx.Model.ID)) + " City", nil
		}).
		Description("Edit a city")
}

// newUploadModalPage edits a city under an action that adds another in a
// modal, so the page's form and the modal's have the same upload fields.
func newUploadModalPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormRecordPage[City]("upload-modal", "{id}/upload-modal", getCityForm(driver)).
		Title("Uploads under a modal").
		HeaderActions(
			page.NewHeaderRecordAction[City]("add").
				Label("Add city").
				ModalForm(getCityForm(driver).Operation(enum.FormOperationCreate.String())),
		)
}

// newQuietFormPage renders the city form with unsaved-change protection
// explicitly disabled, so E2E can confirm the opt-out.
func newQuietFormPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("quiet", "quiet", getCityForm(driver).WarnOnUnsavedChanges(false)).
		Title("Quiet Form").
		Description("City form without unsaved-change protection")
}

// getLayoutForm builds a form that exercises column spans, grid nesting,
// card sections, and the textarea component for E2E layout testing.
func getLayoutForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		SchemaColumnsFixed(2).
		Schema(
			// Full-width name field
			fields.NewInput[City]("Name").
				Required().
				Label("City Name").
				ColumnSpanFull(),

			// Two side-by-side fields (each spans 1 column in the 2-col grid)
			fields.NewInput[City]("Population").
				Numeric().
				Label("Population"),

			fields.NewInput[City]("Logo").
				Label("Logo URL"),

			// Full-width textarea with 4 rows
			fields.NewTextArea[City]("Description").
				Label("Description").
				Rows(4).
				Placeholder("Enter a description...").
				ColumnSpanFull(),

			// Card section containing two nested fields
			layout.NewCard[City]("details-card").
				Label("Additional Details").
				Collapsible().
				SchemaColumnsFixed(2).
				ColumnSpanFull().
				Schema(
					fields.NewTextArea[City]("Notes").
						Label("Internal Notes").
						Rows(3).
						Placeholder("Notes..."),

					fields.NewInput[City]("ArchivedPopulation").
						Numeric().
						Label("Population (in card)").
						Disabled(),
				),
		)
}

func newLayoutPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("layout", "layout", getLayoutForm(driver)).
		Title("Layout Test").
		Description("Tests form layout features")
}

// getRepeaterForm builds a create form whose repeater is seeded with three
// items in the draft. Values live in form state only; the test never submits.
func getRepeaterForm(driver *gormdriver.GormDriver[City]) *form.FormDefinitionResolvable[City] {
	return form.New[City](driver).
		FillState(func(ctx *ctxform.FormSubmit[City]) error {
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
			repeater.NewRepeater[City]("Items").
				Reorderable().
				Deletable().
				Duplicable().
				Schema(
					fields.NewInput[City]("Name"),
				),
			repeater.NewRepeater[City]("FixedSlots").
				FixedCount(1).
				Schema(
					fields.NewInput[City]("Label"),
					fields.NewTime[City]("StartTime").
						HideCalendar().
						DefaultHour(9).
						DefaultMinute(0),
					fields.NewTime[City]("EndTime").
						HideCalendar().
						DefaultHour(12).
						DefaultMinute(0),
				),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			return nil
		})
}

func newRepeaterPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	return pages.NewPanelFormPage[City]("repeater", "repeater", getRepeaterForm(driver)).
		Title("Repeater Test").
		Description("Tests repeater structural commands")
}

func newRepeaterValidationPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	definition := form.New[City](driver).
		FillState(func(ctx *ctxform.FormSubmit[City]) error {
			return ctx.SetStateCollection("Items", []string{"item-a"})
		}).
		Schema(
			repeater.NewRepeater[City]("Items").
				Deletable().
				Schema(fields.NewInput[City]("Name").Required()),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error { return nil })
	return pages.NewPanelFormPage[City]("repeater-validation", "repeater-validation", definition).
		Title("Repeater Validation Test")
}

// newKeyValuePage is a create form whose key-value field is seeded with three
// pairs in the draft. Its action saves nothing.
func newKeyValuePage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	definition := form.New[City](driver).
		FillState(func(ctx *ctxform.FormSubmit[City]) error {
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
			repeater.NewKeyValue[City]("Attributes").
				Label("Attributes").
				Reorderable(),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error { return nil })
	return pages.NewPanelFormPage[City]("key-value", "key-value", definition).
		Title("Key-value Test")
}

// newDatesPage edits a city's founding date (a date-only picker) and its last
// inspection (a date-and-time picker). A spec stores both with a time of day,
// so the date-only field holds a kept instant, and refreshes the form as a
// live update would.
func newDatesPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	definition := form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name").Required(),
			fields.NewTime[City]("Founded"),
			fields.NewTime[City]("Inspected").ShowTime(),
		)
	return pages.NewPanelFormRecordPage[City]("dates", "{id}/dates", definition).
		Title("City Dates")
}

// newReadOnlyPickerPage seeds a read-only multiple date-time picker. Its
// calendar still opens for browsing, but the server rejects any change to a
// read-only field, so nothing clicked there may reach the submission.
func newReadOnlyPickerPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	definition := form.New[City](driver).
		RerenderAfterSubmit().
		FillState(func(ctx *ctxform.FormSubmit[City]) error {
			return ctx.SetStateValue("Occurrences", formstate.Present(
				"2026-09-22T09:30:00.000",
				"2026-09-24T09:30:00.000",
			))
		}).
		Schema(
			fields.NewInput[City]("Name"),
			fields.NewTime[City]("Occurrences").
				Multiple().
				ShowTime().
				ReadOnly(),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error { return nil })
	return pages.NewPanelFormPage[City]("read-only-picker", "read-only-picker", definition).
		Title("Read-only Picker Test")
}
