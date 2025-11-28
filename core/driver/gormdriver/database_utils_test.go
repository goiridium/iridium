package gormdriver_test

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type BasicGormModel struct {
	gorm.Model
	Name string
	Age  int
	Job  string
}

func (b BasicGormModel) GetId() uint { return b.ID }

func CreateTempSqlDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to in-memory sqlite: %v", err)
	}

	// Auto-migrate your models
	if err := db.AutoMigrate(&BasicGormModel{}); err != nil {
		log.Fatalf("failed to migrate schema: %v", err)
	}

	if err := db.Migrator().AutoMigrate(&BasicGormModel{}); err != nil {
		log.Fatalf("failed to migrate schema: %v", err)
	}
	return db
}

func (b *BasicGormModel) Compare(m *BasicGormModel) bool {
	if b.Name != m.Name {
		return false
	}
	if b.Age != m.Age {
		return false
	}
	if b.ID != m.ID {
		return false
	}
	if b.Job != m.Job {
		return false
	}
	return true
}
