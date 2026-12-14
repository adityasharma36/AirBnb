package app

import (
	"fmt"
	"net/http"
	"review/config"
	 db "review/db/repositories"
	"time"
)

type Config struct{
	Addr string
}
type Application struct{
	Config Config
	Store db.Storage
}

func NewApplication(c Config) * Application{
	return &Application{
		Config: c,
		Store: *db.NewStorage(),
	}
}

func NewConfig() Config{

	port := config.GetString("PORT",":8001");
	return Config{
		Addr: port,
	}

}

func (app *Application) Run() error {
	
	_,err := config.ConnectToDB()
	if err != nil{
		fmt.Println("Failed to Connect To DB",err);
		return  nil;
	}

	fmt.Println("DB is Connected")

	server := &http.Server{
		Addr: app.Config.Addr,
		Handler: nil,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10* time.Second,
	}

	fmt.Println("server succefully setup")
	return server.ListenAndServe()
}