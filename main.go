package main

import (
	"errors"
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"iridium/app"
	"iridium/app/models"
	"iridium/core"
	"iridium/core/driver/database"
	"iridium/network"
	"iridium/network/middleware"
	"net/http"
	"os"
)

func main() {
	initDB()

	mux := http.NewServeMux()

	panel := core.NewPanel()
	network.GeneralRoutes(panel, mux)

	p := app.NewUserResource()
	appointmentResource := app.NewAppointmentResource()
	panel.RegisterResource(
		app.NewUserResource(),
	)
	panel.RegisterResource(
		appointmentResource,
	)
	core.Registry.RegisterPanel(*panel)

	network.SetupRoutes(p, mux)
	network.SetupRoutes(appointmentResource, mux)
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

	users := []*models.User{
		{Name: "Jinzhu", Email: "joe@gmail.com", Active: true},
		{Name: "Jackson", Email: "larry@gmail.com", Active: false},
	}

	database.DB.Create(users)
}
