package app

import (
	"fmt"
	"goMod/config"
	dbConfig "goMod/config/db"
	"goMod/controllers"
	db "goMod/db/repositories"
	"goMod/middleware"
	"goMod/queue"
	ratelimit "goMod/ratelimiter"
	"goMod/router"
	"goMod/service"
	appError "goMod/utils/errors"
	"net/http"
	"net/netip"
	"time"

	"github.com/redis/go-redis/v9"
)
 

type Config struct{
	Addr string
}

type Application struct{

	Config Config
	Store db.Storage
	Redis redis.Client

}

// this is Constructor to connect config to application
func NewApplication(c  Config) *Application{
	return &Application{
		Config: c,
		Store: *db.NewStorage(),
		Redis: *&redis.Client{},
	
	}
}


// config Constructor 
func NewConfig() Config{
	port := config.GetString("PORT",":8080")
	return Config{
		Addr: port,
	}

}

func (app *Application) Run() error {

	database,err := dbConfig.ConectToDb()

	 config.ConnectToRedis()

	fmt.Println("redis is Connected")
	if err := queue.InitMailerQueue(); err != nil{
		fmt.Println("queue not  setup")
		return nil;
	}
	fmt.Println("queue is  setup")
	if err != nil{
	
		return &appError.DatabaseError{
			Message: "failed to established database connection",
			Err: err,
		};
	}
		ur:= db.NewUserRepository(database)
		rr := db.NewRoleRepository(database)
		rpr := db.NewRolePermissionRepository(database)
		urr := db.NewUserRoleRepository(database)

		us:= service.NewUserService(ur);
		rs := service.NewRoleService(rr,rpr,urr)

		uc := controllers.NewUserController(us);
		rc := controllers.NewRoleController(rs)

		uRouter := router.NewUserRouter(uc);
		rRouter := router.NewRoleRouter(rc)
		
	// Create the rate limiter.
    limiter, err := ratelimit.NewTokenBucket(2, 5)
    if err != nil {
        return fmt.Errorf("failed to initialize rate limiter: %w", err)
    }

    // Ensure the rate limiter cleanup goroutine stops
    // when the application shuts down.
    defer limiter.Close()

    // Configure trusted proxies.
    rateLimitConfig := middleware.RateLimitConfig{
        TrustedProxies: []netip.Prefix{},
    }

    // Setup the main router with the rate limiter.
    chiRouter,  err := router.SetUpRouter(
        uRouter,
        rRouter,
        limiter,
        rateLimitConfig,
    )
    if err != nil {
        return fmt.Errorf("failed to setup router: %w", err)
    }

	server := &http.Server{
		Addr: app.Config.Addr,
		Handler: chiRouter,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10* time.Second,
	}

	fmt.Println("successful setup")

	return server.ListenAndServe();

}