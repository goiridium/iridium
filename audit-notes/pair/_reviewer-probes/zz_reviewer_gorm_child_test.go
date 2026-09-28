package gormdriver_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/iridiumgo/iridium/core/driver/gormdriver"
)

type rvParent struct {
	ID    uint `gorm:"primarykey"`
	Name  string
	Items []rvChild `gorm:"foreignKey:ParentID"`
}

func (m rvParent) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func (m *rvParent) SetID(id string) {
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

type rvChild struct {
	ID       uint `gorm:"primarykey"`
	ParentID uint
	Note     string
}

// Reviewer probe: a form saving parent 1 with an added repeater row that
// carries the key of parent 2's child. Does the driver's Update move that
// child to parent 1 (GORM's has-many upsert sets the foreign key on conflict)?
func TestReviewerGormAddedRowWithAnotherParentsChildKey(t *testing.T) {
	db := newSQLiteDB(t, &rvParent{}, &rvChild{})
	parents := []rvParent{
		{ID: 1, Name: "mine", Items: []rvChild{{ID: 11, Note: "mine"}}},
		{ID: 2, Name: "theirs", Items: []rvChild{{ID: 21, Note: "theirs secret"}}},
	}
	if err := db.Create(&parents).Error; err != nil {
		t.Fatal(err)
	}
	d := gormdriver.NewGormDriver[rvParent](db)
	edited := &rvParent{ID: 1, Name: "mine", Items: []rvChild{{ID: 11, ParentID: 1, Note: "mine"}, {ID: 21, Note: "forged"}}}
	if _, err := d.Update(context.Background(), edited); err != nil {
		t.Logf("Update error: %v", err)
	}
	var child rvChild
	if err := db.First(&child, 21).Error; err != nil {
		t.Fatal(err)
	}
	t.Logf("child 21 after the update: ParentID %d, Note %q", child.ParentID, child.Note)
	var reloaded rvParent
	if err := db.Preload("Items").First(&reloaded, 1).Error; err != nil {
		t.Fatal(err)
	}
	t.Logf("parent 1 items after the update: %+v", reloaded.Items)
	if child.ParentID != 2 {
		t.Errorf("parent 2's child 21 moved to parent %d", child.ParentID)
	}
}
