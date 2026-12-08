package main

import (
	"fmt"
	"goMod/app"
	"goMod/config"

	
)

func main(){

	


	// log := logger.CreateLogger()

	// defer log.Sync()

	// zap.ReplaceGlobals(log);
	

	config.Load()
	fmt.Println("env load successful")

	cfg := app.NewConfig()
	app := app.NewApplication(cfg);
	if err := app.Run(); err != nil {
        fmt.Println("application stopped", err)
    }
	app.Run()
	fmt.Println("Completed here")



}
