package gormdriver_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// reservedGroup's table is group, a word SQL reserves: GORM's singular naming
// names a Group model's table so.
type reservedGroup struct {
	ID      uint `gorm:"primaryKey"`
	Name    string
	Members []reservedMember `gorm:"foreignKey:GroupID"`
}

func (reservedGroup) TableName() string { return "group" }

type reservedMember struct {
	ID      uint `gorm:"primaryKey"`
	GroupID uint
	Name    string
}

// capitalArea's table has a capital in its name, which Postgres folds to lower
// case unless the name is quoted.
type capitalArea struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

func (capitalArea) TableName() string { return "Areas" }

// A lookup by key named the table unquoted, so in a table named group each
// one was a syntax error: the record's page answered 404, and a save, the
// load before it and the reload after it all failed.
func TestKeyLookupsFindRecordsInATableNamedWithAReservedWord(t *testing.T) {
	ctx := context.Background()
	db := newSQLiteDB(t, &reservedGroup{}, &reservedMember{})
	d := gormdriver.New[reservedGroup](db)
	created, err := d.Create(ctx, &reservedGroup{Name: "Founders", Members: []reservedMember{{Name: "Ada"}}}, &reservedGroup{Name: "Sales"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	first, second := fmt.Sprint(created[0].ID), fmt.Sprint(created[1].ID)

	found, err := d.FindByID(ctx, first, "Members")
	if err != nil || found.Name != "Founders" || len(found.Members) != 1 {
		t.Fatalf("FindByID: %v, %+v", err, found)
	}
	both, err := d.FindByIDs(ctx, []string{first, second})
	if err != nil || len(both) != 2 {
		t.Fatalf("FindByIDs: %v, %d records", err, len(both))
	}

	// With a relationship named, Update loads the record before it saves.
	found.Name = "Founders and friends"
	found.Members = append(found.Members, reservedMember{Name: "Grace"})
	updated, err := d.Update(driver.WithRelations(ctx, "Members"), found)
	if err != nil || len(updated) != 1 || updated[0].Name != "Founders and friends" || len(updated[0].Members) != 2 {
		t.Fatalf("Update: %v, %+v", err, updated)
	}
	upserted, err := d.Upsert(ctx, &reservedGroup{ID: created[1].ID, Name: "Sales team"})
	if err != nil || len(upserted) != 1 || upserted[0].Name != "Sales team" {
		t.Fatalf("Upsert: %v, %+v", err, upserted)
	}
}

// Postgres reads an unquoted Areas.id as areas.id, a table that doesn't
// exist, so no record of a table named with a capital could be looked up.
func TestKeyLookupsQuoteATableNamedWithCapitalsOnPostgres(t *testing.T) {
	db, statements := postgresDryRun(t)
	d := gormdriver.New[capitalArea](db)
	_, _ = d.FindByID(context.Background(), "1")
	_, _ = d.FindByIDs(context.Background(), []string{"1", "2"})
	if len(*statements) != 2 {
		t.Fatalf("expected two statements, got %q", *statements)
	}
	for _, sql := range *statements {
		if !strings.Contains(sql, `"Areas"."id"`) {
			t.Errorf("the key isn't named on the quoted table: %s", sql)
		}
	}
}
