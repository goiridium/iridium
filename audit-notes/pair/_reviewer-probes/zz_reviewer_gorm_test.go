package gormdriver_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"gorm.io/gorm"
)

type rvItem struct {
	ID          uint `gorm:"primarykey"`
	TenantID    uint
	Name        string
	CountryCode string
}

func (m rvItem) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func (m *rvItem) SetID(id string) {
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

func rvSeed(t *testing.T) (*gorm.DB, []rvItem) {
	t.Helper()
	db := newSQLiteDB(t, &rvItem{})
	rows := []rvItem{
		{ID: 1, TenantID: 1, Name: "100% cotton", CountryCode: "de"},
		{ID: 2, TenantID: 1, Name: "plain", CountryCode: "fr"},
		{ID: 3, TenantID: 1, Name: "a_b", CountryCode: "de"},
		{ID: 4, TenantID: 2, Name: "theirs", CountryCode: "it"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return db, rows
}

func rvCount(t *testing.T, db *gorm.DB) int64 {
	var n int64
	if err := db.Model(&rvItem{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// Reviewer probe: a driver scoped with WithGlobalQuery (a tenant) asked to
// delete nothing, or a model without an ID, must not delete the whole scope.
func TestReviewerGormDeleteWithNothingToDelete(t *testing.T) {
	for name, items := range map[string][]*rvItem{
		"no items":         nil,
		"a model with ID 0": {{Name: "unsaved"}},
	} {
		t.Run(name, func(t *testing.T) {
			db, _ := rvSeed(t)
			d := gormdriver.NewGormDriver[rvItem](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
				return q.Where("tenant_id = ?", 1)
			})
			err := d.Delete(context.Background(), items...)
			left := rvCount(t, db)
			t.Logf("Delete(%s): err=%v, rows left %d of 4", name, err, left)
			if left != 4 {
				t.Errorf("deleting %s removed %d rows of the tenant's scope", name, 4-left)
			}
		})
	}
}

// Reviewer probe: filter and search on a multi-word field, and search values
// with LIKE wildcards, compared with the slice driver.
func TestReviewerGormQueryParityWithSliceDriver(t *testing.T) {
	queries := map[string]driver.Query{
		"filter CountryCode=de":  {Filters: []driver.Filter{{Name: "CountryCode", Values: []string{"de"}}}, Limit: 10},
		"search CountryCode fr":  {Search: driver.Search{Value: "fr", Fields: []string{"CountryCode"}}, Limit: 10},
		"search Name for %":      {Search: driver.Search{Value: "%", Fields: []string{"Name"}}, Limit: 10},
		"search Name for _":      {Search: driver.Search{Value: "_", Fields: []string{"Name"}}, Limit: 10},
		"search Name for PLAIN":  {Search: driver.Search{Value: "PLAIN", Fields: []string{"Name"}}, Limit: 10},
		"filter Name=plain (exact value)": {Filters: []driver.Filter{{Name: "Name", Values: []string{"plain"}}}, Limit: 10},
		"filter Name=a (a value no row has)": {Filters: []driver.Filter{{Name: "Name", Values: []string{"a"}}}, Limit: 10},
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			db, rows := rvSeed(t)
			gd := gormdriver.NewGormDriver[rvItem](db)
			sliceRows := append([]rvItem(nil), rows...)
			sd := slicedriver.NewSliceDriver(&sliceRows, nil)

			gp, gerr := gd.Query(context.Background(), query)
			sp, serr := sd.Query(context.Background(), query)
			ids := func(p *driver.Page[rvItem]) []uint {
				if p == nil {
					return nil
				}
				out := []uint{}
				for _, m := range p.Models {
					out = append(out, m.ID)
				}
				return out
			}
			t.Logf("gorm: %v err=%v; slice: %v err=%v", ids(gp), gerr, ids(sp), serr)
			if gerr != nil || serr != nil || len(ids(gp)) != len(ids(sp)) {
				t.Errorf("drivers disagree")
			}
		})
	}
}
