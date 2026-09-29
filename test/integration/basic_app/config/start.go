package config

import (
	"net/http"
	"time"

	iridiumconfig "github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/test/integration/basic_app/config/city"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Run(mux *http.ServeMux) *iridium.IridiumApp {
	db := initDB()

	gormdriver.SetGlobalDB(db)

	cfg := iridiumconfig.NewIridiumConfig()
	// Test-only keys - never use these values in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = "test"

	return iridium.NewIridiumApp(cfg).
		RegisterPanels(
			NewTestPanel(mux),
		).
		Initialize(mux)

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
