package router

import (
	"proxy/controllers"
	"proxy/middleware"
	ratelimit "proxy/ratelimiter"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

// Router defines the contract for registering routes.
type Router interface {
	Register(r chi.Router)
}

func SetUpRouter(
	routers []Router,
	limiter *ratelimit.TokenBucket,
	rateLimitConfig middleware.RateLimitConfig,
) (*chi.Mux, error) {
	chiRouter := chi.NewRouter()

	chiRouter.Use(chiMiddleware.Logger)
	chiRouter.Use(middleware.CORSMiddleware)
	chiRouter.Use(middleware.StripIdentityHeaders)
	chiRouter.Use(middleware.RateLimitMiddleware(limiter, rateLimitConfig))

	chiRouter.Get("/ping", controllers.PingHandler)

	for _, r := range routers {
		r.Register(chiRouter)
	}

	return chiRouter, nil
}
