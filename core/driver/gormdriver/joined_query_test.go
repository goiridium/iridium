package gormdriver_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"gorm.io/gorm"
)

type joinedCustomer struct {
	ID   uint
	Name string
}

type joinedOrder struct {
	ID         uint
	CustomerID uint
	Customer   joinedCustomer
}

// The driver breaks sort ties by the record's id, written unqualified, so a
// global query that joins a relation (Joins("Customer")) failed every query
// with "ambiguous column name: id".
func TestGormDriver_QueryWithAJoinedGlobalQuery(t *testing.T) {
	db := newSQLiteDB(t, &joinedCustomer{}, &joinedOrder{})
	if err := db.Create(&joinedOrder{Customer: joinedCustomer{Name: "Ann"}}).Error; err != nil {
		t.Fatal(err)
	}
	d := gormdriver.NewGormDriver[joinedOrder](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
		return q.Joins("Customer")
	})
	page, err := d.Query(context.Background(), driver.Query{Limit: 10})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(page.Models) != 1 || page.Models[0].Customer.Name != "Ann" {
		t.Fatalf("rows %+v, want the order with its customer", page.Models)
	}
}
