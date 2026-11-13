package basic_app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/test/integration/basic_app/config"
	"github.com/goiridium/iridium/test/integration/basic_app/config/city"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// The edit page looked its record up for the page and again for the form on
// it: the same SELECT twice for one page load.
func TestARecordPageReadsItsRecordOnce(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&city.City{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&city.City{Name: "Toronto"}).Error; err != nil {
		t.Fatal(err)
	}
	var selects atomic.Int32
	if err := db.Callback().Query().After("gorm:query").Register("count_record_selects", func(tx *gorm.DB) {
		if strings.Contains(tx.Statement.SQL.String(), "cities") {
			selects.Add(1)
		}
	}); err != nil {
		t.Fatal(err)
	}
	gormdriver.SetGlobalDB(db)

	cfg := iridiumconfig.NewIridiumConfig()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = iridiumconfig.EnvTest
	mux := http.NewServeMux()
	iridium.NewIridiumApp(cfg).RegisterPanels(config.NewTestPanel(mux)).Initialize(mux)

	for _, path := range []string{"/test/city/1/edit", "/test/city/1/view"} {
		selects.Store(0)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		if !strings.Contains(w.Body.String(), "Toronto") {
			t.Fatalf("%s: the page does not show the record", path)
		}
		if got := selects.Load(); got != 1 {
			t.Fatalf("%s read the record %d times, want 1", path, got)
		}
	}
}
