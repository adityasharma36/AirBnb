package app

import (
	"fmt"
	"net/http"
	"review/config"
	controllers "review/controller"
	"review/db/repositories"
	db "review/db/repositories"
	"review/router"
	"review/service"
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
	
	db,err := config.ConnectToDB()
	if err != nil{
		fmt.Println("Failed to Connect To DB",err);
		return  nil;
	}

	fmt.Println("DB is Connected")
	rr := repositories.NewReviewRepository(db);
	rs := service.NewReviewService(rr);
	rc := controllers.NewReviewController(rs);
	rRouter := router.NewReviewRouter(rc);

	server := &http.Server{
		Addr: app.Config.Addr,
		Handler: router.SetupRouter(rRouter),
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10* time.Second,
	}

	fmt.Println("server succefully setup")
	return server.ListenAndServe()
}