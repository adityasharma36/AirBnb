package main

import (
	"fmt"
	"goMod/app"
	"goMod/config"
)

func main() {
	if err := config.Load(); err != nil {
		fmt.Println("warning: .env not loaded, using defaults/environment:", err)
	} else {
		fmt.Println("env load successful")
	}

	cfg := app.NewConfig()
	application := app.NewApplication(cfg)
	if err := application.Run(); err != nil {
		fmt.Println("application stopped:", err)
	}
	fmt.Println("Completed here")
}
