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

type Config struct {
	Addr string
}

type Application struct {
	Config Config
	Store  db.Storage
	Redis  *redis.Client
}

// NewApplication is a constructor to connect config to application.
func NewApplication(c Config) *Application {
	return &Application{
		Config: c,
		Store:  *db.NewStorage(),
	}
}

// NewConfig constructs application configuration from env.
func NewConfig() Config {
	port := config.GetString("PORT", ":8080")
	return Config{
		Addr: port,
	}
}

func (app *Application) Run() error {
	database, err := dbConfig.ConectToDb()
	if err != nil {
		return &appError.DatabaseError{
			Message: "failed to establish database connection",
			Err:     err,
		}
	}
	defer database.Close()

	app.Redis = config.ConnectToRedis()
	fmt.Println("redis client initialized")

	if err := queue.InitMailerQueue(); err != nil {
		fmt.Println("warning: mailer queue not setup:", err)
	} else {
		fmt.Println("queue is setup")
	}

	ur := db.NewUserRepository(database)
	rr := db.NewRoleRepository(database)
	rpr := db.NewRolePermissionRepository(database)
	urr := db.NewUserRoleRepository(database)
	tr := db.NewTokenRepository(database)

	authMiddleware := middleware.NewAuthMiddleware(urr)

	us := service.NewUserService(ur, tr)
	rs := service.NewRoleService(rr, rpr, urr)

	uc := controllers.NewUserController(us)
	rc := controllers.NewRoleController(rs)

	uRouter := router.NewUserRouter(uc, authMiddleware)
	rRouter := router.NewRoleRouter(rc, authMiddleware)

	// Create the rate limiter.
	limiter, err := ratelimit.NewTokenBucket(2, 5)
	if err != nil {
		return fmt.Errorf("failed to initialize rate limiter: %w", err)
	}
	defer limiter.Close()

	// Configure trusted proxies.
	rateLimitConfig := middleware.RateLimitConfig{
		TrustedProxies: []netip.Prefix{},
	}

	// Setup the main router with the rate limiter.
	chiRouter, err := router.SetUpRouter(
		uRouter,
		rRouter,
		limiter,
		rateLimitConfig,
	)
	if err != nil {
		return fmt.Errorf("failed to setup router: %w", err)
	}

	server := &http.Server{
		Addr:         app.Config.Addr,
		Handler:      chiRouter,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	fmt.Println("auth server listening on", app.Config.Addr)
	return server.ListenAndServe()
}
