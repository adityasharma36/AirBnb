package main

import (
	"fmt"
	"goMod/app"
	"goMod/config"
	"goMod/logger"
)

func main(){
	logger := logger.NewLogger()

	defer logger.Sync()
	config.Load()
	fmt.Println("env load successful")
	cfg := app.NewConfig()
	app := app.NewApplication(cfg);
	logger.Info("logger config successful")
	app.Run()
	fmt.Println("Completed here")

}
