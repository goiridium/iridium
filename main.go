package main

import (
	"errors"
	"fmt"
	"github.com/asosick/iridium/app"
	"github.com/asosick/iridium/app/models"
	"github.com/asosick/iridium/app/resources/user"
	"github.com/asosick/iridium/core"
	"github.com/asosick/iridium/core/driver/database"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/network"
	"github.com/asosick/iridium/network/middleware"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"net/http"
	"os"
)

func main() {
	initDB()

	mux := http.NewServeMux()

	panel := core.NewPanel()
	network.GeneralRoutes(panel, mux)

	p := user.NewUserResource()
	appointmentResource := app.NewAppointmentResource()
	panel.RegisterResource(
		user.NewUserResource(),
	)
	panel.RegisterResource(
		appointmentResource,
	)
	panel.RegisterPage(
		app.GeneralPage(),
	)
	core.Registry.RegisterPanel(*panel)

	network.SetupRoutes(p, mux)
	network.SetupRoutes(appointmentResource, mux)
	network.SetupPageRoutes(panel.GetPages(), mux)

	loginPage := app.NewLoginPage()
	loginPage.RegisterRoutes(mux)
	network.SetupExternalPages(map[string]page.ResolvablePage{
		"login": loginPage,
	}, mux)
	//network.SetupRoutes(panel, mux)

	fmt.Println("Listening on :3333")
	err := http.ListenAndServe(":3333", middleware.Spa(mux))
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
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
