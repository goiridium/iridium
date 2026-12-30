package gormdriver_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// ruledOrder owns rows whose keys aren't the database's to give: lines keyed
// by the order and their number, tags by a code the user types, and parts by
// the shop and a number that a hook gives, as a sequence would.
type ruledOrder struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Lines []ruledLine `gorm:"foreignKey:OrderID"`
	Tags  []ruledTag  `gorm:"foreignKey:OrderID"`
	Parts []ruledPart `gorm:"foreignKey:OrderID"`
}

type ruledLine struct {
	OrderID uint `gorm:"primaryKey"`
	No      int  `gorm:"primaryKey"`
	What    string
}

type ruledTag struct {
	Code    string `gorm:"primaryKey"`
	OrderID uint
	Note    string
}

type ruledPart struct {
	Shop    string `gorm:"primaryKey"`
	ID      uint   `gorm:"primaryKey;autoIncrement:false;default:(-)"`
	OrderID uint
}

func (p *ruledPart) BeforeCreate(tx *gorm.DB) error {
	if p.ID == 0 {
		var last uint
		if err := tx.Session(&gorm.Session{NewDB: true}).Model(&ruledPart{}).Select("coalesce(max(id), 0)").Scan(&last).Error; err != nil {
			return err
		}
		p.ID = last + 1
	}
	return nil
}

func seedRuledOrders(t *testing.T) (*gormdriver.GormDriver[ruledOrder], func() string) {
	t.Helper()
	db := newSQLiteDB(t, &ruledOrder{}, &ruledLine{}, &ruledTag{}, &ruledPart{})
	d := gormdriver.New[ruledOrder](db)
	if _, err := d.Create(context.Background(),
		&ruledOrder{ID: 1, Lines: []ruledLine{{No: 1, What: "cup"}, {No: 2, What: "plate"}}, Tags: []ruledTag{{Code: "red"}}, Parts: []ruledPart{{Shop: "north"}}},
		&ruledOrder{ID: 2, Tags: []ruledTag{{Code: "blue", Note: "of order 2"}}},
	); err != nil {
		t.Fatal(err)
	}
	return d, func() string {
		var orders []ruledOrder
		if err := db.Preload("Lines").Preload("Tags", func(q *gorm.DB) *gorm.DB { return q.Order("code") }).Preload("Parts").Order("id").Find(&orders).Error; err != nil {
			t.Fatal(err)
		}
		var shown strings.Builder
		for _, o := range orders {
			fmt.Fprintf(&shown, "%d:", o.ID)
			for _, l := range o.Lines {
				fmt.Fprintf(&shown, " %d=%s", l.No, l.What)
			}
			for _, tag := range o.Tags {
				fmt.Fprintf(&shown, " #%s%s", tag.Code, tag.Note)
			}
			for _, p := range o.Parts {
				fmt.Fprintf(&shown, " %s/%d", p.Shop, p.ID)
			}
			shown.WriteString("\n")
		}
		return strings.TrimSpace(shown.String())
	}
}

// An edit refused every new row that came with a key, as a row that isn't
// under this record: an order couldn't be given a third line.
func TestAnEditSavesNewRowsWithKeysOfTheirOwn(t *testing.T) {
	ctx := driver.WithRelations(context.Background(), "Lines", "Tags", "Parts")
	d, stored := seedRuledOrders(t)
	edited := func() *ruledOrder {
		order, err := d.FindByID(ctx, "1", "Lines", "Tags", "Parts")
		if err != nil {
			t.Fatal(err)
		}
		return order
	}

	order := edited()
	order.Lines = append(order.Lines, ruledLine{No: 3, What: "fork"})
	order.Tags = append(order.Tags, ruledTag{Code: "green"})
	order.Parts = append(order.Parts, ruledPart{Shop: "north"}, ruledPart{Shop: "north"})
	if _, err := d.Update(ctx, order); err != nil {
		t.Errorf("rows added: %v", err)
	}
	if got, want := stored(), "1: 1=cup 2=plate 3=fork #green #red north/1 north/2 north/3\n2: #blueof order 2"; got != want {
		t.Errorf("after rows were added, stored\n%s\nwant\n%s", got, want)
	}

	// A line taken out and another added under its number.
	order = edited()
	order.Lines = []ruledLine{order.Lines[0], {No: 2, What: "bowl"}}
	if _, err := d.Update(ctx, order); err != nil {
		t.Errorf("a line in the place of another: %v", err)
	}
	want := "1: 1=cup 2=bowl #green #red north/1 north/2 north/3\n2: #blueof order 2"
	if got := stored(); got != want {
		t.Errorf("after a line took another's number, stored\n%s\nwant\n%s", got, want)
	}

	for name, refused := range map[string]struct {
		change func(order *ruledOrder)
		why    string
	}{
		"a tag that another order has": {func(order *ruledOrder) {
			order.Tags = append(order.Tags, ruledTag{Code: "blue", Note: "taken"})
		}, "relationship Tags"},
		"a line with another's number": {func(order *ruledOrder) {
			order.Lines = append(order.Lines, ruledLine{No: 1, What: "a second cup"})
		}, "two rows have the key 1, 1"},
		"two new lines with one number": {func(order *ruledOrder) {
			order.Lines = append(order.Lines, ruledLine{No: 7, What: "x"}, ruledLine{No: 7, What: "y"})
		}, "two rows have the key 1, 7"},
		"a tag before the one it repeats": {func(order *ruledOrder) {
			order.Tags = append([]ruledTag{{Code: "red", Note: "new"}}, order.Tags...)
		}, "two rows have the key red"},
		"a part twice": {func(order *ruledOrder) {
			order.Parts = append(order.Parts, order.Parts[0])
		}, "two rows have the key north, 1"},
	} {
		order := edited()
		refused.change(order)
		if _, err := d.Update(ctx, order); err == nil || !strings.Contains(err.Error(), refused.why) || errors.Is(err, driver.ErrNotFound) {
			t.Errorf("%s: %v, want a refusal that says %q", name, err, refused.why)
		}
		if got := stored(); got != want {
			t.Errorf("%s: stored\n%s\nwant\n%s", name, got, want)
		}
	}

	// The database numbers parts, so one it doesn't know was deleted, or is
	// under another shop's order.
	order = edited()
	order.Parts = append(order.Parts, ruledPart{Shop: "north", ID: 40})
	if _, err := d.Update(ctx, order); !errors.Is(err, driver.ErrNotFound) {
		t.Errorf("a part with an unknown number: %v, want driver.ErrNotFound", err)
	}
	if got := stored(); got != want {
		t.Errorf("after the refusals, stored\n%s\nwant\n%s", got, want)
	}
}

// guest is one of a party's, each on the list once.
type party struct {
	ID     uint `gorm:"primaryKey"`
	Name   string
	Guests []guest `gorm:"foreignKey:PartyID"`
}

type guest struct {
	ID      uint   `gorm:"primaryKey"`
	PartyID uint   `gorm:"uniqueIndex:once"`
	Email   string `gorm:"uniqueIndex:once"`
}

// The rows an edit adds were saved before the ones it takes out were deleted,
// so a guest taken off and put on again was refused as on the list already.
func TestARowTakenOutMakesRoomForAnother(t *testing.T) {
	db := newSQLiteDB(t, &party{}, &guest{})
	d := gormdriver.New[party](db)
	if _, err := d.Create(context.Background(), &party{ID: 1, Guests: []guest{{Email: "ada"}, {Email: "grace"}}}); err != nil {
		t.Fatal(err)
	}
	for name, guests := range map[string][]guest{
		"one taken off and put on again": {{ID: 1, Email: "ada"}, {Email: "grace"}},
		"one renamed to one taken off":   {{ID: 1, Email: "grace"}},
	} {
		if _, err := d.Update(driver.WithRelations(context.Background(), "Guests"), &party{ID: 1, Guests: guests}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A row the user adds and leaves blank is stored with a new record, and an
// edit dropped it without a word.
func TestAnEditSavesABlankRow(t *testing.T) {
	ctx := driver.WithRelations(context.Background(), "Guests")
	db := newSQLiteDB(t, &party{}, &guest{})
	d := gormdriver.New[party](db)
	if _, err := d.Create(ctx, &party{ID: 1, Guests: []guest{{}}}, &party{ID: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Update(ctx, &party{ID: 2, Guests: []guest{{}}}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"1", "2"} {
		saved, err := d.FindByID(ctx, id, "Guests")
		if err != nil || len(saved.Guests) != 1 {
			t.Errorf("party %s: %+v (%v), want one blank guest", id, saved, err)
		}
	}
}
