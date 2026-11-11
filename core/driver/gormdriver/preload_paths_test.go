package gormdriver_test

import (
	"context"
	"strconv"
	"testing"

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

	d := gormdriver.NewGormDriver[preloadCar](db)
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
