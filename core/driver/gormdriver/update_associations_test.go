package gormdriver_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

type assocMake struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

type assocProfile struct {
	ID    uint `gorm:"primarykey"`
	CarID uint
	Notes string
}

type assocLine struct {
	ID    uint `gorm:"primarykey"`
	CarID uint
	Part  string
	Qty   int
}

type assocCar struct {
	ID      uint `gorm:"primarykey"`
	Tenant  string
	Name    string
	MakeID  uint
	Make    *assocMake
	Profile *assocProfile `gorm:"foreignKey:CarID"`
	Lines   []assocLine   `gorm:"foreignKey:CarID"`
}

func (c assocCar) GetID() string {
	if c.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(c.ID), 10)
}

func (c *assocCar) SetID(id string) {
	value, _ := strconv.ParseUint(id, 10, 64)
	c.ID = uint(value)
}

var assocRelations = []string{"Make", "Profile", "Lines"}

func seedAssocCar(t *testing.T) (*gormdriver.GormDriver[assocCar], func() assocCar) {
	t.Helper()
	db := newSQLiteDB(t, &assocMake{}, &assocProfile{}, &assocLine{}, &assocCar{})
	car := &assocCar{
		ID: 1, Tenant: "A", Name: "Civic",
		Make:    &assocMake{ID: 1, Name: "Honda"},
		Profile: &assocProfile{ID: 1, Notes: "old notes"},
		Lines:   []assocLine{{ID: 1, Part: "wheel", Qty: 4}, {ID: 2, Part: "mirror", Qty: 2}},
	}
	if err := db.Create(car).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&assocMake{ID: 2, Name: "Toyota"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&assocCar{ID: 2, Tenant: "A", Name: "Other", MakeID: 1, Lines: []assocLine{{ID: 9, Part: "other's", Qty: 1}}}).Error; err != nil {
		t.Fatal(err)
	}
	stored := func() assocCar {
		var c assocCar
		if err := db.Preload("Make").Preload("Profile").Preload("Lines").First(&c, 1).Error; err != nil {
			t.Fatal(err)
		}
		return c
	}
	return gormdriver.NewWithDB[assocCar](db), stored
}

// Update saved only the record's own columns, so a form's nested field
// (Make.Name, Profile.Notes) and its repeater rows (Lines) were dropped, and
// the record it returned was reloaded without its relationships. #81.
func TestUpdateSavesTheRelationshipsItIsGiven(t *testing.T) {
	ctx := context.Background()
	d, stored := seedAssocCar(t)

	car, err := d.FindByID(ctx, "1", assocRelations...)
	if err != nil {
		t.Fatal(err)
	}
	car.Name = "Civic Si"
	car.Make.Name = "Honda Motor"
	car.Profile.Notes = "new notes"
	car.Lines = []assocLine{
		{ID: 1, Part: "wheel", Qty: 5}, // edited
		{Part: "spoiler", Qty: 1},      // added
	} // mirror (ID 2) removed

	saved, err := d.Update(driver.WithRelations(ctx, assocRelations...), car)
	if err != nil {
		t.Fatal(err)
	}

	got := stored()
	if got.Name != "Civic Si" || got.Make.Name != "Honda Motor" || got.Profile.Notes != "new notes" {
		t.Fatalf("stored %+v make %+v profile %+v", got, got.Make, got.Profile)
	}
	if len(got.Lines) != 2 || got.Lines[0].Qty != 5 || got.Lines[1].Part != "spoiler" || got.Lines[1].CarID != 1 {
		t.Fatalf("stored lines %+v", got.Lines)
	}
	if r := saved[0]; r.Make == nil || r.Make.Name != "Honda Motor" || r.Profile == nil || len(r.Lines) != 2 {
		t.Fatalf("returned record lost its relationships: %+v", r)
	}
}

// Without relationships named, Update stays root-only, as app code that
// calls it directly expects, but still writes the root.
func TestUpdateWithoutRelationshipsLeavesThemAlone(t *testing.T) {
	ctx := context.Background()
	d, stored := seedAssocCar(t)
	car, err := d.FindByID(ctx, "1", assocRelations...)
	if err != nil {
		t.Fatal(err)
	}
	car.Name = "renamed"
	car.Make.Name = "ignored"
	car.Lines = nil
	if _, err := d.Update(ctx, car); err != nil {
		t.Fatal(err)
	}
	got := stored()
	if got.Name != "renamed" || got.Make.Name != "Honda" || len(got.Lines) != 2 {
		t.Fatalf("stored %+v make %+v lines %+v", got, got.Make, got.Lines)
	}
}

// A row keyed to another record is not adopted: GORM would move it under
// this one by its key.
func TestUpdateRefusesARowOfAnotherRecord(t *testing.T) {
	ctx := context.Background()
	d, stored := seedAssocCar(t)
	car, err := d.FindByID(ctx, "1", assocRelations...)
	if err != nil {
		t.Fatal(err)
	}
	car.Name = "should roll back"
	car.Lines = append(car.Lines, assocLine{ID: 9, Part: "taken", Qty: 1})
	_, err = d.Update(driver.WithRelations(ctx, "Lines"), car)
	if !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if got := stored(); got.Name != "Civic" || len(got.Lines) != 2 {
		t.Fatalf("a refused update changed the record: %+v", got)
	}
}

// Changing the belongs-to key (a select) wins over the related record still
// loaded on the model: the old make is not edited and the key is kept.
func TestUpdateKeepsAChangedBelongsToKey(t *testing.T) {
	ctx := context.Background()
	d, stored := seedAssocCar(t)
	car, err := d.FindByID(ctx, "1", assocRelations...)
	if err != nil {
		t.Fatal(err)
	}
	car.MakeID = 2
	car.Make.Name = "stale edit"
	if _, err := d.Update(driver.WithRelations(ctx, assocRelations...), car); err != nil {
		t.Fatal(err)
	}
	got := stored()
	if got.MakeID != 2 || got.Make == nil || got.Make.Name != "Toyota" {
		t.Fatalf("MakeID = %d, make %+v; want make 2, Toyota", got.MakeID, got.Make)
	}
}

// A scoped driver leaves associations out unless it opted in (D25), as its
// Create and Upsert do.
func TestScopedUpdateLeavesAssociationsOutUnlessAllowed(t *testing.T) {
	ctx := context.Background()
	d, stored := seedAssocCar(t)
	d.WithGlobalQuery(tenantScope("A"))
	car, err := d.FindByID(ctx, "1", assocRelations...)
	if err != nil {
		t.Fatal(err)
	}
	car.Profile.Notes = "scoped edit"
	if _, err := d.Update(driver.WithRelations(ctx, assocRelations...), car); err != nil {
		t.Fatal(err)
	}
	if got := stored(); got.Profile.Notes != "old notes" {
		t.Fatalf("scoped driver saved an association: %+v", got.Profile)
	}
	d.WithAssociations()
	car.Profile.Notes = "scoped edit" // the first Update returned the stored record
	if _, err := d.Update(driver.WithRelations(ctx, assocRelations...), car); err != nil {
		t.Fatal(err)
	}
	if got := stored(); got.Profile.Notes != "scoped edit" {
		t.Fatalf("opted-in scoped driver dropped the edit: %+v", got.Profile)
	}
}

// A form whose repeater rows were all removed saves a nil slice: the named
// relationship's rows are deleted, not left alone.
func TestUpdateDeletesEveryRowOfANilList(t *testing.T) {
	ctx := context.Background()
	d, stored := seedAssocCar(t)
	car, err := d.FindByID(ctx, "1", assocRelations...)
	if err != nil {
		t.Fatal(err)
	}
	car.Lines = nil
	car.Profile = nil // a has-one is never removed this way
	if _, err := d.Update(driver.WithRelations(ctx, assocRelations...), car); err != nil {
		t.Fatal(err)
	}
	if got := stored(); len(got.Lines) != 0 || got.Profile == nil {
		t.Fatalf("lines %+v profile %+v; want no lines and the profile kept", got.Lines, got.Profile)
	}
}
