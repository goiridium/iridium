package main

import (
	"errors"
	"fmt"
	"iridium/admin"
	"iridium/app"
	"iridium/network"
	"iridium/network/middleware"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()

	panel := admin.NewAdminPanel()
	panel.Register(
		app.NewUserResource(),
	)

	network.SetupRoutes(panel, mux)

	fmt.Println("Listening on :3333")
	err := http.ListenAndServe(":3333", middleware.Spa(mux))
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}
