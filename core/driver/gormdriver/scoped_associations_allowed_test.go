package gormdriver_test

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// A scoped driver that opts in with WithAssociations saves them, as GORM
// does by default.
func TestScopedDriverSavesAssociationsWhenAllowed(t *testing.T) {
	db := newSQLiteDB(t, &scopedProject{}, &scopedTask{})
	allowed := gormdriver.NewGormDriver[scopedProject](db).WithGlobalQuery(tenantScope("A")).WithAssociations()
	if _, err := allowed.Create(context.Background(), &scopedProject{ID: 4, Tenant: "A", Name: "A's", Tasks: []scopedTask{{Title: "new"}}}); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&scopedTask{}).Where("project_id = ?", 4).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("an opted-in Create saved %d tasks, want 1", count)
	}
}
