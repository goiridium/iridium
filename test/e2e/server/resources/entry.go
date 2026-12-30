package resources

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"gorm.io/gorm"
)

func init() {
	batch.RegisterUserType[Entry]()
}

// Entry is a row of a long result, for the specs of an infinite table whose
// scrollbar covers the rows it hasn't loaded. Rows are in Rank order, so a
// spec can add rows between others.
type Entry struct {
	ID     uint `gorm:"primaryKey"`
	Rank   float64
	Name   string
	Detail string
}

func (e Entry) GetID() uint {
	return e.ID
}

// EntryCount is the number of entries the seed holds.
const EntryCount = 3000

// entriesChanged tells /e2e/reset to seed the entries again.
var entriesChanged atomic.Bool

// SeedEntries replaces every entry with the seed: Entry 0001 to Entry 3000.
func SeedEntries(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&Entry{}).Error; err != nil {
			return err
		}
		entries := make([]Entry, 0, EntryCount)
		for i := 1; i <= EntryCount; i++ {
			entries = append(entries, Entry{ID: uint(i), Rank: float64(i), Name: fmt.Sprintf("Entry %04d", i), Detail: fmt.Sprintf("Detail of entry %d", i)})
		}
		return tx.CreateInBatches(&entries, 500).Error
	})
}

// ResetEntries seeds the entries again when a spec changed them.
func ResetEntries(db *gorm.DB) error {
	if !entriesChanged.Swap(false) {
		return nil
	}
	return SeedEntries(db)
}

// RemoveEntries removes the entries ranked from through to, as another
// user's edit would.
func RemoveEntries(db *gorm.DB, from, through float64) error {
	entriesChanged.Store(true)
	return db.Where("rank >= ? AND rank <= ?", from, through).Delete(&Entry{}).Error
}

// InsertEntries adds count entries right after the one ranked after.
func InsertEntries(db *gorm.DB, after float64, count int) error {
	entriesChanged.Store(true)
	entries := make([]Entry, 0, count)
	for i := 1; i <= count; i++ {
		entries = append(entries, Entry{
			Rank:   after + float64(i)/float64(count+1),
			Name:   fmt.Sprintf("New entry %d after %s", i, strconv.FormatFloat(after, 'f', -1, 64)),
			Detail: "Added by a live update",
		})
	}
	return db.Create(&entries).Error
}

// NewEntryResource has the long tables, and a live paged one of the same
// entries. They are left out of the sidebar.
func NewEntryResource(db *gorm.DB) resource.IResource[Entry] {
	source := gormdriver.New[Entry](db)
	return resource.New[Entry]("Entry").
		NavHidden().
		Pages(
			pages.NewPanelTablePage[Entry]("long", "long", getEntryTable(source, "long-entries", false)).
				Title("Entries (infinite, long)").
				Description("Three thousand rows"),
			pages.NewPanelTablePage[Entry]("long-mixed", "long-mixed", getEntryTable(source, "long-mixed-entries", true)).
				Title("Entries (infinite, rows of different heights)").
				Description("Every third row has a button"),
			pages.NewPanelTablePage[Entry]("long-select", "long-select", getEntryTable(source, "long-select-entries", false).
				Columns(columns.NewText[Entry]("Name").Sortable().Resizable()).
				BulkActions(
					tableactions.NewBulkAction[Entry]("count-selected").
						Label("Count selected").
						Callback(func(ctx *ctxtable.TableBulkAction[Entry]) error {
							ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-Count", strconv.Itoa(len(ctx.Models)))
							return nil
						}),
				)).
				Title("Entries (infinite, selectable)").
				Description("Three thousand rows to select and sort"),
			pages.NewPanelTablePage[Entry]("paged", "paged", table.New[Entry](source).
				ID("paged-entries").
				Live().
				DefaultSort("Rank", driver.Ascending).
				PerPage(10).
				Columns(
					columns.NewText[Entry]("Name"),
					columns.NewText[Entry]("Detail"),
				)).
				Title("Entries (paged)").
				Description("Ten rows to a page"),
			pages.NewPanelTablePage[Entry]("huge", "huge", table.New[Entry](generatedEntries{}).
				ID("huge-entries").
				InfiniteScroll().
				Columns(
					columns.NewText[Entry]("Name"),
					columns.NewText[Entry]("Detail"),
				)).
				Title("Entries (infinite, a million rows)").
				Description("Taller than a browser can draw"),
		)
}

// getEntryTable is a live infinite table of the entries. With mixed, every
// third row has a button, which makes it taller.
func getEntryTable(source *gormdriver.GormDriver[Entry], id string, mixed bool) *table.TableDefinition[Entry] {
	definition := table.New[Entry](source).
		ID(id).
		InfiniteScroll().
		Live().
		DefaultSort("Rank", driver.Ascending).
		Columns(
			columns.NewText[Entry]("Name"),
			columns.NewText[Entry]("Detail"),
		)
	if mixed {
		definition.RowActions(
			tableactions.NewRowAction[Entry]("inspect").
				Label("Inspect").
				Outline().
				HiddenFn(func(ctx *ctxtable.TableRowAction[Entry]) (bool, error) {
					return ctx.Model.ID%3 != 0, nil
				}).
				Callback(func(*ctxtable.TableRowAction[Entry]) error { return nil }),
		)
	}
	return definition
}

// generatedEntries is a result of a million entries, made up as they are
// asked for: taller than a browser can draw, for the spec that its last row
// can still be reached. It only reads.
type generatedEntries struct{}

const generatedEntryCount = 1_000_000

func (generatedEntries) Query(_ context.Context, query driver.Query) (*driver.Page[Entry], error) {
	offset := max(0, query.Offset)
	limit := max(1, query.Limit)
	models := make([]Entry, 0, limit)
	for i := offset; i < min(generatedEntryCount, offset+limit); i++ {
		models = append(models, Entry{ID: uint(i + 1), Rank: float64(i + 1), Name: fmt.Sprintf("Entry %07d", i+1), Detail: fmt.Sprintf("Detail of entry %d", i+1)})
	}
	return &driver.Page[Entry]{Models: models, Total: generatedEntryCount}, nil
}

func (generatedEntries) FindByID(_ context.Context, id string, _ ...string) (*Entry, error) {
	n, err := strconv.Atoi(id)
	if err != nil || n < 1 || n > generatedEntryCount {
		return nil, driver.ErrNotFound
	}
	return &Entry{ID: uint(n), Rank: float64(n), Name: fmt.Sprintf("Entry %07d", n)}, nil
}

func (generatedEntries) Create(context.Context, ...*Entry) ([]*Entry, error) {
	return nil, fmt.Errorf("generated entries are read only")
}

func (generatedEntries) Update(context.Context, ...*Entry) ([]*Entry, error) {
	return nil, fmt.Errorf("generated entries are read only")
}

func (generatedEntries) Upsert(context.Context, ...*Entry) ([]*Entry, error) {
	return nil, fmt.Errorf("generated entries are read only")
}

func (generatedEntries) Delete(context.Context, ...*Entry) error {
	return fmt.Errorf("generated entries are read only")
}
