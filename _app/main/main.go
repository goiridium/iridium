package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/_app/database"
	iridium2 "github.com/iridiumgo/iridium/_app/iridium"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/iridium"
	"github.com/iridiumgo/iridium/network/core/files"
	"github.com/iridiumgo/iridium/network/sse"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/_app/models"
)

/*
Question: Form mutations? Or in general page mutations in callbacks?
I am mutating state, but in theory if a user uploads a file, like a csv, it would be amazing
to load it into memory in an array driver (for file driver) and then update the screen instantely with a table widget
allowing them to control the file's content and then re-download it... That's probably possible if I allow callbacks to change
other field's permissions and the entire form's schema. I should be able to make that work, though perhaps its a V2 thingy?

Would allow for previewing files and open up even deeper levels of customization for users...


*/

func main() {
	db := initDB()
	database.DB = db
	mux := http.NewServeMux()

	auth.SetUserResolver[*models.User]()
	gormdriver.SetGlobalDB(db)
	app := iridium.NewIridiumApp().
		RegisterPanels(
			iridium2.NewAdminPanel(mux),
		).
		RegisterConfig(
			config.NewIridiumConfig(),
		).
		Initialize(mux)

	b := sse.NewBroker()
	b.Start()
	mux.HandleFunc("/events", b.ServeHTTP)

	// For testing filepond uploads
	mux.HandleFunc("/filepond", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && r.URL.Query().Get("_method") == "DELETE" {
			r.Method = "DELETE"
		}
		uploader := files.NewLocalFileUploader[*models.Appointment](
			"test_files/tmp", "test_files/final", false,
		)
		err := r.ParseMultipartForm(32 << 20)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = uploader.HandleServerRequest("related_files", &context.FieldContext[*models.Appointment]{
			FormSubmitContext: context.FormSubmitContext[*models.Appointment]{
				Context: context.NewContext(r, w),
			},
		}, r.MultipartForm.File)
		if err != nil {
			fmt.Println(err)
		}
	})
	http.ListenAndServe(app.Config.AppHost+":"+app.Config.AppPort, mux)
}

func initDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("gorm.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&models.User{}, &models.Appointment{})

	// Check if we already have records to avoid duplicates
	var count int64
	db.Model(&models.User{}).Count(&count)
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	passwordHashStr := string(passwordHash)
	if count < 10_000_000 {
		// Clear existing records if any
		db.Where("1 = 1").Delete(&models.User{})

		// Generate 100,000 unique users
		batchSize := 1000
		totalRecords := 10_000_000

		for batch := 0; batch < totalRecords/batchSize; batch++ {
			users := make([]*models.User, batchSize)

			for i := 0; i < batchSize; i++ {
				recordIndex := batch*batchSize + i + 1

				users[i] = &models.User{
					Name:         generateName(recordIndex),
					Email:        generateEmail(recordIndex),
					PasswordHash: passwordHashStr,
					Active:       recordIndex%2 == 0, // Alternate between true and false
				}
			}

			// Batch insert for better performance
			db.CreateInBatches(users, batchSize)
		}
		// Create default user
		db.Create(&models.User{
			Name:         "August",
			Email:        "august@sosick.ca",
			PasswordHash: passwordHashStr,
			Active:       true,
		})
	}

	db.Model(&models.Appointment{}).Count(&count)
	if count < 1 {
		now := time.Now()
		appointments := []models.Appointment{
			{UserID: 1, Title: "Product Demo", Description: "Demonstration of new product features", StartTime: now.Add(24 * time.Hour), EndTime: now.Add(25 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Sales Meeting", Description: "Quarterly sales review meeting", StartTime: now.Add(48 * time.Hour), EndTime: now.Add(50 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Training Session", Description: "New employee training", StartTime: now.Add(-24 * time.Hour), EndTime: now.Add(-22 * time.Hour), Status: "completed"},
			{UserID: 1, Title: "Client Consultation", Description: "Initial consultation with new client", StartTime: now.Add(72 * time.Hour), EndTime: now.Add(73 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Team Standup", Description: "Daily team synchronization", StartTime: now.Add(12 * time.Hour), EndTime: now.Add(12*time.Hour + 30*time.Minute), Status: "scheduled"},
			{UserID: 1, Title: "Project Review", Description: "Monthly project progress review", StartTime: now.Add(96 * time.Hour), EndTime: now.Add(98 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Workshop", Description: "Technical workshop on new tools", StartTime: now.Add(120 * time.Hour), EndTime: now.Add(124 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Interview", Description: "Job interview for senior developer", StartTime: now.Add(36 * time.Hour), EndTime: now.Add(37 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Planning Meeting", Description: "Sprint planning for next iteration", StartTime: now.Add(-48 * time.Hour), EndTime: now.Add(-46 * time.Hour), Status: "completed"},
			{UserID: 1, Title: "Code Review", Description: "Peer code review session", StartTime: now.Add(60 * time.Hour), EndTime: now.Add(61 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Client Presentation", Description: "Presenting quarterly results", StartTime: now.Add(84 * time.Hour), EndTime: now.Add(86 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Onboarding", Description: "New team member onboarding", StartTime: now.Add(108 * time.Hour), EndTime: now.Add(112 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "System Maintenance", Description: "Scheduled system maintenance window", StartTime: now.Add(144 * time.Hour), EndTime: now.Add(146 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Budget Review", Description: "Department budget review", StartTime: now.Add(-72 * time.Hour), EndTime: now.Add(-70 * time.Hour), Status: "completed"},
			{UserID: 1, Title: "Customer Support Call", Description: "Addressing customer concerns", StartTime: now.Add(18 * time.Hour), EndTime: now.Add(19 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Architecture Discussion", Description: "Discussing system architecture changes", StartTime: now.Add(54 * time.Hour), EndTime: now.Add(56 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Team Lunch", Description: "Team building lunch", StartTime: now.Add(66 * time.Hour), EndTime: now.Add(68 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Performance Review", Description: "Annual performance review", StartTime: now.Add(132 * time.Hour), EndTime: now.Add(134 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Security Audit", Description: "Quarterly security audit", StartTime: now.Add(-96 * time.Hour), EndTime: now.Add(-92 * time.Hour), Status: "completed"},
			{UserID: 1, Title: "Vendor Meeting", Description: "Meeting with software vendors", StartTime: now.Add(42 * time.Hour), EndTime: now.Add(43 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Marketing Sync", Description: "Sync with marketing team", StartTime: now.Add(78 * time.Hour), EndTime: now.Add(79 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Infrastructure Review", Description: "Cloud infrastructure review", StartTime: now.Add(102 * time.Hour), EndTime: now.Add(104 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "UX Research Session", Description: "User experience research", StartTime: now.Add(126 * time.Hour), EndTime: now.Add(128 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Release Planning", Description: "Planning next release cycle", StartTime: now.Add(-120 * time.Hour), EndTime: now.Add(-118 * time.Hour), Status: "completed"},
			{UserID: 1, Title: "Database Optimization", Description: "Optimizing database queries", StartTime: now.Add(30 * time.Hour), EndTime: now.Add(32 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Partnership Discussion", Description: "Discussing potential partnerships", StartTime: now.Add(90 * time.Hour), EndTime: now.Add(92 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Documentation Sprint", Description: "Writing technical documentation", StartTime: now.Add(114 * time.Hour), EndTime: now.Add(118 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "API Design Review", Description: "Reviewing API design decisions", StartTime: now.Add(138 * time.Hour), EndTime: now.Add(140 * time.Hour), Status: "scheduled"},
			{UserID: 1, Title: "Incident Postmortem", Description: "Reviewing recent incident", StartTime: now.Add(-12 * time.Hour), EndTime: now.Add(-10 * time.Hour), Status: "completed"},
			{UserID: 1, Title: "Strategy Session", Description: "Quarterly strategy planning", StartTime: now.Add(156 * time.Hour), EndTime: now.Add(160 * time.Hour), Status: "scheduled"},
		}

		if err := db.Create(&appointments).Error; err != nil {
			panic("Error seeding appointments")
		}
	}
	return db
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
