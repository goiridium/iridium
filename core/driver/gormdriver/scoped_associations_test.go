package gormdriver_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/driver/gormdriver"
)

type scopedProject struct {
	ID     uint `gorm:"primarykey"`
	Tenant string
	Name   string
	Tasks  []scopedTask `gorm:"foreignKey:ProjectID"`
}

func (p scopedProject) GetID() string {
	if p.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(p.ID), 10)
}

func (p *scopedProject) SetID(id string) {
	value, _ := strconv.ParseUint(id, 10, 64)
	p.ID = uint(value)
}

type scopedTask struct {
	ID        uint `gorm:"primarykey"`
	ProjectID uint
	Title     string
}

// GORM saves a model's associations by their own keys, and a driver's scope
// is only a WHERE on the parent's statement: a scoped Create or Upsert given
// a project holding another tenant's task ID moved that task under the new
// project. A scoped write now leaves associations out unless the driver opts
// in with WithAssociations.
func TestScopedWritesLeaveAssociationsOutUnlessAllowed(t *testing.T) {
	ctx := context.Background()
	db := newSQLiteDB(t, &scopedProject{}, &scopedTask{})
	if err := db.Create(&scopedProject{ID: 1, Tenant: "B", Name: "B's", Tasks: []scopedTask{{ID: 7, Title: "B's task"}}}).Error; err != nil {
		t.Fatal(err)
	}
	scoped := gormdriver.NewGormDriver[scopedProject](db).WithGlobalQuery(tenantScope("A"))

	for name, write := range map[string]func(*scopedProject) error{
		"Create": func(p *scopedProject) error { _, err := scoped.Create(ctx, p); return err },
		"Upsert": func(p *scopedProject) error { _, err := scoped.Upsert(ctx, p); return err },
	} {
		t.Run(name, func(t *testing.T) {
			id := uint(2)
			if name == "Upsert" {
				id = 3
			}
			if err := write(&scopedProject{ID: id, Tenant: "A", Name: "A's", Tasks: []scopedTask{{ID: 7, Title: "taken"}}}); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			var task scopedTask
			if err := db.First(&task, 7).Error; err != nil {
				t.Fatal(err)
			}
			if task.ProjectID != 1 || task.Title != "B's task" {
				t.Fatalf("tenant B's task became %+v", task)
			}
		})
	}
}
