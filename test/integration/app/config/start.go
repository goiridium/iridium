package config

import (
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/_app/database"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/test/intergration/app/config/city"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func run() {
	db := initDB()
	database.DB = db
	mux := http.NewServeMux()

	gormdriver.SetGlobalDB(db)
	iridium.NewIridiumApp().
		RegisterPanels(
			NewTestPanel(mux),
		).
		RegisterConfig(
			config.NewIridiumConfig(),
		).
		Initialize(mux).
		Serve(mux)
}

func initDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	err = db.AutoMigrate(&city.City{})
	if err != nil {
		return nil
	}

	cities := []city.City{
		{Name: "Toronto", Founded: time.Now(), Population: 4_000_000},
		{Name: "Calgary", Founded: time.Now(), Population: 1_000_000},
		{Name: "Vancouver", Founded: time.Now(), Population: 2_000_000},
	}
	db.Create(&cities)
	return db
}
