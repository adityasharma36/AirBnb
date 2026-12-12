package main

import (

"fmt"
"review/app"
"review/config"
)
func main(){
	config.Load()

	cfg := app.NewConfig();

	app := app.NewApplication(cfg);

	if err := app.Run(); err != nil{
		fmt.Println("Application Stopped ", err);
	}
	fmt.Println("server is Running");
	app.Run()
	

}