package config

import (
	"net/http"
	"time"

	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/test/integration/basic_app/config/city"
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
	cfg.AppEnv = iridiumconfig.EnvTest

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

	if err := db.AutoMigrate(&city.City{}); err != nil {
		panic("failed to migrate database: " + err.Error())
	}

	cities := []city.City{
		{Name: "Toronto", Founded: time.Now(), Population: 4_000_000},
		{Name: "Calgary", Founded: time.Now(), Population: 1_000_000},
		{Name: "Vancouver", Founded: time.Now(), Population: 2_000_000},
	}
	if err := db.Create(&cities).Error; err != nil {
		panic("failed to seed database: " + err.Error())
	}
	return db
}
