package router

import (
	"goMod/controllers"
	"goMod/middleware"
	ratelimit "goMod/ratelimiter"

	"github.com/go-chi/chi/v5"
)

// Router defines the contract for registering routes.
type Router interface {
	Register(r chi.Router)
}

func SetUpRouter(
	UserRouter Router,
	RoleRouter Router,
	limiter *ratelimit.TokenBucket,
	rateLimitConfig middleware.RateLimitConfig,
) (*chi.Mux, error) {
	chiRouter := chi.NewRouter()

	chiRouter.Use(
		middleware.RateLimitMiddleware(limiter, rateLimitConfig),
	)

	chiRouter.Get("/ping", controllers.PingHandler)

	UserRouter.Register(chiRouter)
	RoleRouter.Register(chiRouter)

	return chiRouter, nil
}
