package core

import (
	"errors"
	"fmt"
	"github.com/asosick/iridium/network"
	"github.com/asosick/iridium/network/middleware"
	"net/http"
	"os"
)

var Registry = &BaseRegistry{
	panels: make([]Panel, 0),
}

type BaseRegistry struct {
	panels []Panel
}

func (br *BaseRegistry) RegisterPanels(panel ...Panel) *BaseRegistry {
	br.panels = panel
	return br
}

func (br *BaseRegistry) GetPanels() []Panel {
	return br.panels
}

func (br *BaseRegistry) GetPanel(name string) *Panel {
	for _, p := range br.panels {
		if name == p.GetID() {
			return &p
		}
	}
	return nil
}

func (br *BaseRegistry) Run() {
	mux := http.NewServeMux()
	network.GeneralRoutes(mux)
	for _, panel := range br.panels {
		network.PanelRoutes(&panel, mux)
		for _, r := range panel.resources {
			network.SetupResourceRoutes(r, mux)
		}
		for _, p := range panel.pages {
			network.SetupPageRoute(p, mux)
		}
	}
	fmt.Println("Listening on :3333")
	err := http.ListenAndServe(":3333", middleware.Spa(mux))
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}
