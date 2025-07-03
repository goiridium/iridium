package main

import (
	"context"
	"errors"
	"fmt"
	"iridium/components"
	"net/http"
	"os"
)

func main() {

	http.HandleFunc("/", render)

	err := http.ListenAndServe(":3333", nil)
	if errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("server closed\n")
	} else if err != nil {
		fmt.Printf("error starting server: %s\n", err)
		os.Exit(1)
	}
}

func render(w http.ResponseWriter, r *http.Request) {
	c := []components.IComponent{
		components.NewButton().SetMessage("Hi!").SetMode("Hello!"),
	}

	for _, v := range c {
		w.Header().Set("Content-Type", "text/html")
		v.Render().Render(context.Background(), w)
	}
}
