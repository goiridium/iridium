package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/_app/iridium"
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver/database"

	"github.com/iridiumgo/iridium/core/panel_registry"
)

func main() {
	initDB()
	mux := http.NewServeMux()

	core.InitDefaultBootstraps()
	iridiumRegistry := panel_registry.Registry.RegisterPanels(
		iridium.NewAdminPanel(mux),
		//iridium.NewAppPanel(mux),
	).RegisterExternalPages(
	// app.NewLoginPage(),
	)

	mux.HandleFunc(
		"/events", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache, no-transform")
			w.Header().Set("Connection", "keep-alive")
			// Optional but helpful behind certain proxies/reverse proxies:
			w.Header().Set("X-Accel-Buffering", "no")
			// Set CORS only if you actually need cross-origin:
			// w.Header().Set("Access-Control-Allow-Origin", "*")

			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
				return
			}

			// Let the browser know how long to wait before reconnect attempts.
			// This line defines the retry interval for future automatic reconnects.
			fmt.Fprint(w, "retry: 5000\n\n")
			flusher.Flush()

			// Initial connection event
			fmt.Fprint(w, "data: {\"type\": \"connected\"}\n\n")
			flusher.Flush()

			ticker := time.NewTicker(1000 * time.Millisecond)
			defer ticker.Stop()

			for {
				select {
				case <-ticker.C:
					value := rand.Intn(200)
					date := time.Now().UTC().Format(time.RFC3339Nano)

					// Each SSE event ends with an extra newline
					fmt.Fprintf(w, "data: {\"date\": \"%s\", \"value\": %d}\n\n", date, value)
					flusher.Flush()

				case <-r.Context().Done():
					return
				}
			}
		},
	)

	core.InitAndServe(mux, iridiumRegistry)
}

func initDB() {
	db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	database.SetDB(db)
	database.DB.AutoMigrate(&models.User{})

	// Check if we already have records to avoid duplicates
	var count int64
	database.DB.Model(&models.User{}).Count(&count)
	if count >= 450_000 {
		return // Already initialized
	}

	// Clear existing records if any
	database.DB.Where("1 = 1").Delete(&models.User{})

	// Generate 100,000 unique users
	batchSize := 1000
	totalRecords := 500_000

	for batch := 0; batch < totalRecords/batchSize; batch++ {
		users := make([]*models.User, batchSize)

		for i := 0; i < batchSize; i++ {
			recordIndex := batch*batchSize + i + 1

			users[i] = &models.User{
				Name:   generateName(recordIndex),
				Email:  generateEmail(recordIndex),
				Active: recordIndex%2 == 0, // Alternate between true and false
			}
		}

		// Batch insert for better performance
		database.DB.CreateInBatches(users, batchSize)
	}
}

// generateName creates unique names
func generateName(index int) string {
	firstNames := []string{
		"John", "Jane", "Michael", "Sarah", "David", "Emily", "Robert", "Ashley",
		"James", "Jessica", "William", "Amanda", "Christopher", "Stephanie", "Daniel",
		"Melissa", "Matthew", "Nicole", "Anthony", "Elizabeth", "Mark", "Helen",
		"Donald", "Deborah", "Steven", "Dorothy", "Paul", "Lisa", "Andrew", "Nancy",
		"Joshua", "Karen", "Kenneth", "Betty", "Kevin", "Sandra", "Brian", "Donna",
		"George", "Carol", "Timothy", "Ruth", "Ronald", "Sharon", "Jason", "Michelle",
		"Edward", "Laura", "Jeffrey", "Sarah", "Ryan", "Kimberly", "Jacob", "Deborah",
	}

	lastNames := []string{
		"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
		"Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson",
		"Thomas", "Taylor", "Moore", "Jackson", "Martin", "Lee", "Perez", "Thompson",
		"White", "Harris", "Sanchez", "Clark", "Ramirez", "Lewis", "Robinson", "Walker",
		"Young", "Allen", "King", "Wright", "Scott", "Torres", "Nguyen", "Hill",
		"Flores", "Green", "Adams", "Nelson", "Baker", "Hall", "Rivera", "Campbell",
		"Mitchell", "Carter", "Roberts", "Gomez", "Phillips", "Evans", "Turner", "Diaz",
	}

	firstName := firstNames[index%len(firstNames)]
	lastName := lastNames[(index/len(firstNames))%len(lastNames)]

	// Add number suffix for uniqueness when we cycle through names
	suffix := index / (len(firstNames) * len(lastNames))
	if suffix > 0 {
		return fmt.Sprintf("%s %s %d", firstName, lastName, suffix)
	}

	return fmt.Sprintf("%s %s", firstName, lastName)
}

// generateEmail creates unique email addresses
func generateEmail(index int) string {
	domains := []string{
		"gmail.com", "yahoo.com", "hotmail.com", "outlook.com", "aol.com",
		"icloud.com", "protonmail.com", "mail.com", "zoho.com", "yandex.com",
		"fastmail.com", "tutanota.com", "gmx.com", "live.com", "msn.com",
	}

	// Create unique username based on index
	username := fmt.Sprintf("user%d", index)
	domain := domains[index%len(domains)]

	return fmt.Sprintf("%s@%s", username, domain)
}
