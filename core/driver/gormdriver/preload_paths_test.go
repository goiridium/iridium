package gormdriver_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/driver/drivertest"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

type preloadProduct struct {
	ID   uint
	Name string
}

type preloadLine struct {
	ID        uint
	CarID     uint
	Note      string
	ProductID uint
	Product   preloadProduct
}

type preloadCar struct {
	ID    uint
	Name  string
	Lines []preloadLine `gorm:"foreignKey:CarID"`
	Tags  []string      `gorm:"serializer:json"`
}

// Forms pass the relationships their fields read, which includes a repeater
// over a serialized slice ("Tags") and nested relationships ("Lines.Product").
// GORM refuses to preload a field that is not a relationship, which failed the
// whole lookup, so only real relationships are preloaded.
func TestGormDriver_PreloadsOnlyRelationships(t *testing.T) {
	db := newSQLiteDB(t, &preloadProduct{}, &preloadLine{}, &preloadCar{})
	car := preloadCar{Name: "Roadster", Tags: []string{"red", "fast"}, Lines: []preloadLine{
		{Note: "first", Product: preloadProduct{Name: "Wheel"}},
	}}
	if err := db.Create(&car).Error; err != nil {
		t.Fatal(err)
	}

	d := gormdriver.New[preloadCar](db)
	found, err := d.FindByID(context.Background(), strconv.Itoa(int(car.ID)), "Lines", "Lines.Product", "Tags", "Missing.Path")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if len(found.Lines) != 1 || found.Lines[0].Product.Name != "Wheel" {
		t.Fatalf("lines = %+v, want the line with its product preloaded", found.Lines)
	}
	if len(found.Tags) != 2 {
		t.Fatalf("tags = %v, want the serialized slice", found.Tags)
	}
}

type preloadAddress struct {
	City    string
	Country string
}

type preloadPerson struct {
	ID      uint
	Name    string
	Address preloadAddress `gorm:"embedded;embeddedPrefix:address_"`
}

// A column on an embedded struct's field ("Address.City") names no
// relationship: its first segment was preloaded as one, and GORM's refusal
// failed the whole table.
func TestGormDriver_ListPreloadsOnlyRelationships(t *testing.T) {
	db := newSQLiteDB(t, &preloadPerson{})
	if err := db.Create(&preloadPerson{Name: "Grace", Address: preloadAddress{City: "Arlington"}}).Error; err != nil {
		t.Fatal(err)
	}

	d := gormdriver.New[preloadPerson](db)
	res, err := drivertest.ListQuery(d,
		drivertest.Cols[preloadPerson](
			drivertest.Col[preloadPerson]("Name"),
			drivertest.Col[preloadPerson]("Address.City"),
		),
		nil,
		drivertest.DefaultCtx(),
	)
	if err != nil {
		t.Fatalf("ListQuery: %v", err)
	}
	if res.Count != 1 || res.Rows[0].Model.Address.City != "Arlington" {
		t.Fatalf("rows = %+v, want Grace with her city", res.Rows)
	}
}
