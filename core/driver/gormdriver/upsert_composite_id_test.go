package gormdriver_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

type tenantDoc struct {
	TenantID string `gorm:"primaryKey"`
	ID       string `gorm:"primaryKey"`
	Title    string
}

func (d tenantDoc) GetID() string    { return d.ID }
func (d *tenantDoc) SetID(id string) { d.ID = id }

// GORM prioritises the ID field of a (TenantID, ID) key, so the scope check
// looked the key up by ID alone, found tenant A's doc-1 and let the upsert
// overwrite tenant B's doc-1.
func TestScopedUpsertRefusesACompositeKeyThatIncludesID(t *testing.T) {
	db := newSQLiteDB(t, &tenantDoc{})
	for _, doc := range []tenantDoc{{TenantID: "A", ID: "doc-1", Title: "A's doc"}, {TenantID: "B", ID: "doc-1", Title: "B's doc"}} {
		if err := db.Create(&doc).Error; err != nil {
			t.Fatal(err)
		}
	}
	scoped := gormdriver.NewGormDriver[tenantDoc](db).WithGlobalQuery(func(query *gorm.DB) *gorm.DB {
		return query.Where("tenant_id = ?", "A")
	})

	_, err := scoped.Upsert(context.Background(), &tenantDoc{TenantID: "B", ID: "doc-1", Title: "written through tenant A's driver"})
	if err == nil {
		t.Error("Upsert of a composite-key model on a scoped driver succeeded; want it refused")
	}
	var b tenantDoc
	if err := db.Where("tenant_id = ? AND id = ?", "B", "doc-1").First(&b).Error; err != nil {
		t.Fatal(err)
	}
	if b.Title != "B's doc" {
		t.Fatalf("tenant B's doc-1 was overwritten through tenant A's driver: %+v", b)
	}
}
