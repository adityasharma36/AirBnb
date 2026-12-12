package router

import (
	
	"goMod/controllers"           // Imports HTTP controllers.
	"goMod/middleware"            // Imports custom middleware.
	ratelimit "goMod/ratelimiter" // Imports Token Bucket implementation.
	"goMod/utils/helper"          // Imports service proxy helpers.

	"github.com/go-chi/chi/v5" // Imports Chi router.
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

    // Create one main Chi router.
    chiRouter := chi.NewRouter()

    // Apply rate limiting to all registered routes.
    chiRouter.Use(
        middleware.RateLimitMiddleware(limiter, rateLimitConfig),
    )

    // Register application routes.
    chiRouter.Handle("/api/v1/products",helper.ProxyToService("http://localhost:8081",""))

    chiRouter.Handle("/api/v1/products/*",helper.ProxyToService("http://localhost:8081",""))

    chiRouter.Get("/ping", controllers.PingHandler)

    UserRouter.Register(chiRouter)
    RoleRouter.Register(chiRouter)

    return chiRouter, nil
}
