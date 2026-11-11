package gormdriver_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

type groupedNote struct {
	ID     uint `gorm:"primarykey"`
	Tenant string
	Owner  string
	Shared bool
	Title  string
	Note   string
}

func (n groupedNote) GetID() string {
	if n.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(n.ID), 10)
}

func (n *groupedNote) SetID(id string) {
	value, _ := strconv.ParseUint(id, 10, 64)
	n.ID = uint(value)
}

func seedGroupedNotes(t *testing.T, db *gorm.DB, notes ...groupedNote) {
	t.Helper()
	for i := range notes {
		if err := db.Create(&notes[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func groupedNoteByID(t *testing.T, db *gorm.DB, id uint) (groupedNote, bool) {
	t.Helper()
	var notes []groupedNote
	if err := db.Where("id = ?", id).Find(&notes).Error; err != nil {
		t.Fatal(err)
	}
	if len(notes) == 0 {
		return groupedNote{}, false
	}
	return notes[0], true
}

// A filter written as Where(a).Or(b) was joined to the scope as
// "tenant AND a OR b", so tenant A's table listed tenant B's row.
func TestCustomFilterWithOrStaysInsideTheScope(t *testing.T) {
	db := newSQLiteDB(t, &groupedNote{})
	seedGroupedNotes(t, db,
		groupedNote{Tenant: "A", Title: "alpha", Note: "plain"},
		groupedNote{Tenant: "B", Title: "bravo", Note: "needle"},
	)
	scoped := gormdriver.NewGormDriver[groupedNote](db).
		WithGlobalQuery(func(query *gorm.DB) *gorm.DB { return query.Where("tenant = ?", "A") }).
		WithFilter("Text", func(query *gorm.DB, filter driver.Filter) *gorm.DB {
			return query.Where("title = ?", filter.Get()).Or("note = ?", filter.Get())
		})

	page, err := scoped.Query(context.Background(), driver.Query{
		Filters: []driver.Filter{{Name: "Text", Values: []string{"needle"}}},
		Limit:   10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 || len(page.Models) != 0 {
		t.Fatalf("tenant A's filtered query returned %d row(s) (total %d): %+v; want none", len(page.Models), page.Total, page.Models)
	}
}

// A scope written as Where(a).Or(b) was joined to the key condition as
// "a OR (b AND key)": FindByID returned another record, and Update and Delete
// of one record also changed every record matching a.
func TestScopeWithOrBindsTheKeyCondition(t *testing.T) {
	newScoped := func(t *testing.T) (*gormdriver.GormDriver[groupedNote], *gorm.DB) {
		db := newSQLiteDB(t, &groupedNote{})
		seedGroupedNotes(t, db,
			groupedNote{Owner: "bob", Shared: true, Title: "bob's shared"},
			groupedNote{Owner: "carol", Shared: true, Title: "carol's shared"},
			groupedNote{Owner: "me", Title: "mine"},
			groupedNote{Owner: "dave", Title: "dave's"},
		)
		scoped := gormdriver.NewGormDriver[groupedNote](db).WithGlobalQuery(func(query *gorm.DB) *gorm.DB {
			return query.Where("shared = ?", true).Or("owner = ?", "me")
		})
		return scoped, db
	}

	t.Run("FindByID", func(t *testing.T) {
		scoped, _ := newScoped(t)
		got, err := scoped.FindByID(context.Background(), "3")
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != 3 {
			t.Fatalf("FindByID(3) returned record %d", got.ID)
		}
	})

	t.Run("Update", func(t *testing.T) {
		scoped, db := newScoped(t)
		if _, err := scoped.Update(context.Background(), &groupedNote{ID: 3, Owner: "me", Title: "mine, edited"}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []uint{1, 2} {
			if note, _ := groupedNoteByID(t, db, id); note.Title == "mine, edited" {
				t.Fatalf("updating record 3 also overwrote record %d: %+v", id, note)
			}
		}
	})

	t.Run("Delete", func(t *testing.T) {
		scoped, db := newScoped(t)
		if err := scoped.Delete(context.Background(), &groupedNote{ID: 3}); err != nil {
			t.Fatal(err)
		}
		for _, id := range []uint{1, 2} {
			if _, ok := groupedNoteByID(t, db, id); !ok {
				t.Fatalf("deleting record 3 also deleted record %d", id)
			}
		}
		if _, ok := groupedNoteByID(t, db, 3); ok {
			t.Fatal("record 3 was not deleted")
		}
	})
}
