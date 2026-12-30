package main

import (
	"fmt"
	"review/app"
	"review/config"
)

func main() {
	if err := config.Load(); err != nil {
		fmt.Println("warning: .env not loaded:", err)
	}

	cfg := app.NewConfig()
	application := app.NewApplication(cfg)

	if err := application.Run(); err != nil {
		fmt.Println("Application Stopped:", err)
	}
	fmt.Println("server stopped")
}
