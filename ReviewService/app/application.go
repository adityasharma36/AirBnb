package app

import (
	"fmt"
	"net/http"
	"review/config"
	"time"
)

type Config struct{
	Addr string
}
type Application struct{
	Config Config
}

func NewApplication(c Config) * Application{
	return &Application{
		Config: c,
	}
}

func NewConfig() Config{

	port := config.GetString("PORT","8001");
	return Config{
		Addr: port,
	}

}

func (app *Application) Run() error {
	

	server := &http.Server{
		Addr: app.Config.Addr,
		Handler: nil,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10* time.Second,
	}

	fmt.Println("server succefully setup")
	return server.ListenAndServe()
}