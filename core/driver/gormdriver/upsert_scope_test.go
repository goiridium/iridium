package gormdriver_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

type tenantNote struct {
	ID        uint `gorm:"primarykey"`
	Tenant    string
	Title     string
	DeletedAt gorm.DeletedAt
}

func (n tenantNote) GetID() string {
	if n.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(n.ID), 10)
}

func (n *tenantNote) SetID(id string) {
	value, _ := strconv.ParseUint(id, 10, 64)
	n.ID = uint(value)
}

func tenantScope(tenant string) gormdriver.GormGlobalQuery {
	return func(query *gorm.DB) *gorm.DB { return query.Where("tenant = ?", tenant) }
}

// A soft-deleted row still holds its key, so an upsert conflicts on it; the
// scope check read keys through GORM's default scope, which hides such rows,
// so tenant A's driver took over (and restored) tenant B's deleted row.
func TestScopedUpsertDoesNotTakeOverASoftDeletedRowOutsideTheScope(t *testing.T) {
	db := newSQLiteDB(t, &tenantNote{})
	theirs := &tenantNote{ID: 5, Tenant: "B", Title: "B's note"}
	if err := db.Create(theirs).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(theirs).Error; err != nil {
		t.Fatal(err)
	}

	scoped := gormdriver.NewGormDriver[tenantNote](db).WithGlobalQuery(tenantScope("A"))
	_, err := scoped.Upsert(context.Background(), &tenantNote{ID: 5, Tenant: "A", Title: "A's upsert"})
	if !errors.Is(err, driver.ErrNotFound) {
		t.Errorf("Upsert onto another tenant's deleted row: error %v, want driver.ErrNotFound", err)
	}
	var row tenantNote
	if err := db.Unscoped().First(&row, 5).Error; err != nil {
		t.Fatal(err)
	}
	if row.Tenant != "B" || row.Title != "B's note" || !row.DeletedAt.Valid {
		t.Fatalf("tenant B's deleted row became %+v", row)
	}

	// A deleted row inside the scope can still be upserted (restored).
	ours := &tenantNote{ID: 6, Tenant: "A", Title: "A's note"}
	if err := db.Create(ours).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(ours).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := scoped.Upsert(context.Background(), &tenantNote{ID: 6, Tenant: "A", Title: "restored"}); err != nil {
		t.Fatalf("Upsert onto the scope's own deleted row: %v", err)
	}
}

type tenantCode struct {
	Tenant string `gorm:"primaryKey"`
	Code   string `gorm:"primaryKey"`
	Title  string
}

func (c tenantCode) GetID() string { return c.Tenant + "/" + c.Code }
func (c *tenantCode) SetID(string) {}

// With a composite key the scope check found no single key to look up and let
// the upsert through, unguarded.
func TestScopedUpsertRefusesACompositeKeyModel(t *testing.T) {
	db := newSQLiteDB(t, &tenantCode{})
	if err := db.Create(&tenantCode{Tenant: "B", Code: "x", Title: "B's code"}).Error; err != nil {
		t.Fatal(err)
	}
	scoped := gormdriver.NewGormDriver[tenantCode](db).WithGlobalQuery(tenantScope("A"))
	if _, err := scoped.Upsert(context.Background(), &tenantCode{Tenant: "B", Code: "x", Title: "overwritten"}); err == nil {
		t.Error("a scoped Upsert of a composite-key model was not refused")
	}
	var row tenantCode
	if err := db.First(&row, "tenant = ? AND code = ?", "B", "x").Error; err != nil {
		t.Fatal(err)
	}
	if row.Title != "B's code" {
		t.Fatalf("tenant B's row became %+v", row)
	}
}
